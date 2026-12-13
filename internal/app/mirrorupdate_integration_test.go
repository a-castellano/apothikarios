//go:build integration_tests || app_tests

package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/aptly"
	"github.com/a-castellano/apothikarios/internal/infra/state"
)

// TestUpdateMirrorIntegration runs mirror update against the aptly of the
// test environment, with the configuration of TestMaintainStateIntegration
// and the mirror updated every hour, at minute 0 (REQ-105, REQ-106). The
// clock of the executions is fixed, so that the schedule can be checked.
//
// state maintain at 09:50 creates every resource; the mirror waits for its
// first update, so the merge and the publication wait too. mirror update at
// 10:05 updates the mirror, although the 10:00 occurrence of its schedule
// is left for state maintain, snapshots it, generates the merge and creates
// the signed publication, in a single execution; it records the update in
// the state file and leaves the last execution of state maintain as it was.
// state maintain at 10:10 then does not update the mirror again: the
// manual update counts as the update that was due at 10:00 (decision 0007).
//
// Everything the test creates in aptly is removed at the end.
//
// This test was written by an AI agent (Claude).
func TestUpdateMirrorIntegration(t *testing.T) {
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
	prefix := fmt.Sprintf("app-mu-%d", time.Now().UnixNano())
	path := filepath.Join(directory, "apothikarios.yaml")
	stateFile := filepath.Join(directory, "state")
	everyMinute := "    update_schedule:\n      weekday: \"*\"\n      hour: \"*\"\n      minute: \"*\"\n"
	hourly := "    update_schedule:\n      weekday: \"*\"\n      hour: \"*\"\n      minute: 0\n"
	template := strings.Replace(integrationConfiguration, everyMinute, hourly, 1)
	if template == integrationConfiguration {
		t.Fatal("the update schedule of the mirror was not found in the configuration of the integration test")
	}
	content := fmt.Sprintf(template, aptlyURL, stateFile, prefix, folder, repositoryURL)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { removeIntegrationResources(t, client, prefix) })

	repo := domain.ResourceRef{Kind: domain.KindLocalRepo, Name: prefix + "-tools"}
	mirror := domain.ResourceRef{Kind: domain.KindMirror, Name: prefix + "-testing"}
	merge := domain.ResourceRef{Kind: domain.KindMerge, Name: prefix + "-all"}
	publication := domain.PublicationKey{Prefix: prefix, Distribution: "testing"}
	started := time.Date(2026, 1, 5, 9, 50, 0, 0, time.UTC)
	at := started
	app := integrationApp(t, path, func() time.Time { return at })
	ctx := t.Context()

	// state maintain at 09:50 creates everything but the mirror's packages.
	if result, err := app.MaintainState(ctx, false); err != nil || result.Failed() {
		t.Fatalf("state maintain at 09:50: %v, %+v", err, result)
	}
	repoSnapshot := snapshotName(repo, domain.OriginManaged, at)
	checkSnapshots(t, "state maintain at 09:50", client, prefix, repoSnapshot)
	checkPublication(t, "state maintain at 09:50", client, publication, nil)

	// mirror update at 10:05 updates the mirror and its chain.
	at = started.Add(15 * time.Minute)
	result, err := app.UpdateMirror(ctx, mirror.Name, false)
	if err != nil || result.Failed() {
		t.Fatalf("mirror update: %v, %+v", err, result)
	}
	mirrorSnapshot := snapshotName(mirror, domain.OriginManaged, at)
	mergeSnapshot := snapshotName(merge, domain.OriginManaged, at)
	checkChanges(t, result.Changes,
		"mirror.updated mirror "+mirror.Name,
		"snapshot.created mirror "+mirror.Name+" "+mirrorSnapshot,
		"merge.created merge "+merge.Name+" "+mergeSnapshot,
		"publication.created publication "+prefix+"-pub",
	)
	mirrorKeys, err := client.MirrorPackageKeys(ctx, mirror.Name)
	if err != nil || !slices.ContainsFunc(mirrorKeys, func(k string) bool { return strings.Contains(k, " cowsay ") }) {
		t.Errorf("mirror update: packages of the mirror %v, %v", err, mirrorKeys)
	}
	checkSnapshots(t, "mirror update", client, prefix, repoSnapshot, mirrorSnapshot, mergeSnapshot)
	checkPublication(t, "mirror update", client, publication, map[string]string{"main": mergeSnapshot, "tools": repoSnapshot})

	saved, err := state.NewStore(stateFile).LoadState(ctx)
	if err != nil {
		t.Fatalf("reading the state file: %v", err)
	}
	record := saved.Actions[domain.ActionKey{Resource: mirror, Field: fieldUpdateSchedule}]
	if !record.LastSuccess.Equal(at) || !record.FirstSeen.Equal(started) {
		t.Errorf("state file: update of the mirror %+v", record)
	}
	if saved.LastExecution == nil || !saved.LastExecution.StartedAt.Equal(started) {
		t.Errorf("state file: last execution %+v, want the one of state maintain at 09:50", saved.LastExecution)
	}

	// state maintain at 10:10 does not update the mirror again.
	at = started.Add(20 * time.Minute)
	after, err := app.MaintainState(ctx, false)
	if err != nil || after.Failed() {
		t.Fatalf("state maintain at 10:10: %v, %+v", err, after)
	}
	if slices.ContainsFunc(after.Changes, func(c domain.Change) bool { return c.Event == domain.EventMirrorUpdated }) {
		t.Errorf("state maintain at 10:10 updated the mirror again: %v", changeLines(after.Changes))
	}
}
