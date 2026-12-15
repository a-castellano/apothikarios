//go:build integration_tests || app_tests

package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/aptly"
)

// answeringTerminal is a terminal that accepts removing the resources whose
// question starts with accept, declines any other, and records every
// question asked.
//
// This type was written by an AI agent (Claude).
type answeringTerminal struct {
	// accept is the start of the questions to accept, such as "mirror x ".
	accept string
	// asked are the questions asked.
	asked *[]string
}

// Interactive reports that there is a terminal.
//
// This function was written by an AI agent (Claude).
func (t answeringTerminal) Interactive() bool { return true }

// Confirm records the question and accepts it when it starts with accept.
//
// This function was written by an AI agent (Claude).
func (t answeringTerminal) Confirm(_ context.Context, question string) (bool, error) {
	*t.asked = append(*t.asked, question)
	return strings.HasPrefix(question, t.accept), nil
}

// TestRemoveUnmanagedIntegration runs state maintain against the aptly of
// the test environment to remove a mirror missing from the configuration,
// with its snapshots (REQ-107, decision 0008).
//
// With the configuration of TestMaintainStateIntegration, state maintain
// creates every resource and mirror update fills the mirror, snapshots it,
// generates the merge from that snapshot and the snapshot of the local
// repo, and creates the publication. The mirror is then removed from the
// configuration, and from the sources of the merge, and state maintain runs
// in a terminal that accepts removing it: the snapshot of the mirror, which
// aptly only removes by force since the merge was made from it, is removed,
// and then the mirror. The merge keeps its packages, and the publication
// keeps publishing it.
//
// Everything the test creates in aptly is removed at the end.
//
// This test was written by an AI agent (Claude).
func TestRemoveUnmanagedIntegration(t *testing.T) {
	aptlyURL := requireEnv(t, envAptlyURL)
	repositoryURL := requireEnv(t, envTestRepositoryURL)
	client, err := aptly.NewIntegrationClient(domain.API{URL: aptlyURL})
	if err != nil {
		t.Fatal(err)
	}
	waitForAptly(t, client)

	directory := t.TempDir()
	folder := filepath.Join(directory, "tools")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	copyDeb(t, "hello-1.0.0.deb", folder)
	prefix := fmt.Sprintf("app-rm-%d", time.Now().UnixNano())
	path := filepath.Join(directory, "apothikarios.yaml")
	stateFile := filepath.Join(directory, "state")
	writeConfiguration := func(template string) {
		t.Helper()
		content := fmt.Sprintf(template, aptlyURL, stateFile, prefix, folder, repositoryURL)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeConfiguration(integrationConfiguration)
	t.Cleanup(func() { removeIntegrationResources(t, client, prefix) })

	mirror := domain.ResourceRef{Kind: domain.KindMirror, Name: prefix + "-testing"}
	merge := domain.ResourceRef{Kind: domain.KindMerge, Name: prefix + "-all"}
	publication := domain.PublicationKey{Prefix: prefix, Distribution: "testing"}
	at := time.Date(2026, 1, 5, 9, 50, 0, 0, time.UTC)
	app := integrationApp(t, path, func() time.Time { return at })
	ctx := t.Context()

	if result, err := app.MaintainState(ctx, false); err != nil || result.Failed() {
		t.Fatalf("state maintain: %v, %+v", err, result)
	}
	at = at.Add(time.Minute)
	if result, err := app.UpdateMirror(ctx, mirror.Name, false); err != nil || result.Failed() {
		t.Fatalf("mirror update: %v, %+v", err, result)
	}
	mirrorSnapshot := snapshotName(mirror, domain.OriginManaged, at)
	mergeSnapshot := snapshotName(merge, domain.OriginManaged, at)
	mergeKeys, err := client.SnapshotPackageKeys(ctx, mergeSnapshot)
	if err != nil || len(mergeKeys) == 0 {
		t.Fatalf("packages of the merge %s: %v, %v", mergeSnapshot, mergeKeys, err)
	}

	// The mirror leaves the configuration, and the sources of the merge.
	withoutMirror, err := removeMirrorFromConfiguration(integrationConfiguration)
	if err != nil {
		t.Fatal(err)
	}
	writeConfiguration(withoutMirror)
	var asked []string
	app.dependencies.Terminal = answeringTerminal{accept: "mirror " + mirror.Name + " ", asked: &asked}
	at = at.Add(4 * time.Minute)
	result, err := app.MaintainState(ctx, false)
	if err != nil || result.Failed() {
		t.Fatalf("state maintain without the mirror: %v, %+v", err, result)
	}
	question := "mirror " + mirror.Name + " is in aptly but not in the configuration, with 1 snapshot. Remove it?"
	if !slices.Contains(asked, question) {
		t.Errorf("questions %q, want %q", asked, question)
	}
	lines := changeLines(result.Changes)
	for _, want := range []string{"snapshot.removed mirror " + mirror.Name + " " + mirrorSnapshot, "mirror.removed mirror " + mirror.Name} {
		if !slices.Contains(lines, want) {
			t.Errorf("changes %q, want %q", lines, want)
		}
	}

	mirrors, err := client.ListMirrors(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(mirrors, func(m domain.AptlyMirror) bool { return m.Name == mirror.Name }) {
		t.Errorf("the mirror %s is still in aptly", mirror.Name)
	}
	snapshots, err := client.ListSnapshots(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(snapshots, func(s domain.Snapshot) bool { return s.Name == mirrorSnapshot }) {
		t.Errorf("the snapshot %s of the mirror is still in aptly", mirrorSnapshot)
	}
	keptKeys, err := client.SnapshotPackageKeys(ctx, mergeSnapshot)
	if err != nil {
		t.Fatalf("packages of the merge after removing the mirror: %v", err)
	}
	slices.Sort(keptKeys)
	if !slices.Equal(keptKeys, slices.Sorted(slices.Values(mergeKeys))) {
		t.Errorf("packages of the merge: %v, want %v", keptKeys, mergeKeys)
	}
	checkPublication(t, "after removing the mirror", client, publication, map[string]string{"main": mergeSnapshot, "tools": snapshotName(domain.ResourceRef{Kind: domain.KindLocalRepo, Name: prefix + "-tools"}, domain.OriginManaged, at.Add(-5*time.Minute))})
}

// removeMirrorFromConfiguration returns the configuration of the
// integration tests without its mirror, neither among the mirrors nor among
// the sources of the merge.
//
// This function was written by an AI agent (Claude).
func removeMirrorFromConfiguration(configuration string) (string, error) {
	start := strings.Index(configuration, "mirrors:\n")
	end := strings.Index(configuration, "merges:\n")
	source := "      - mirror: %[3]s-testing\n        snapshots: \"latest\"\n"
	if start < 0 || end < start || !strings.Contains(configuration, source) {
		return "", fmt.Errorf("the mirror was not found in the configuration of the integration tests")
	}
	without := configuration[:start] + configuration[end:]
	return strings.Replace(without, source, "", 1), nil
}
