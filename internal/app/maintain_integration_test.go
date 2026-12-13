//go:build integration_tests || app_tests

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/aptly"
	"github.com/a-castellano/apothikarios/internal/infra/config"
	"github.com/a-castellano/apothikarios/internal/infra/debfile"
	"github.com/a-castellano/apothikarios/internal/infra/state"
	"github.com/a-castellano/apothikarios/internal/infra/systemd"
	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
	"github.com/a-castellano/apothikarios/internal/infra/webhook"
)

// Environment variables with the addresses of the test environment, set by
// development/docker-compose.yml in the golang container and by the CI jobs.
const (
	envAptlyURL          = "APOTHIKARIOS_TEST_APTLY_URL"
	envTestRepositoryURL = "APOTHIKARIOS_TEST_REPOSITORY_URL"
)

// Facts of the test images (development/images/) and of the test data
// (development/testdata/README.md) that the integration test relies on.
const (
	// testRepositoryFingerprint is the fingerprint of the signing key of
	// the test repository, which its fake keyserver serves.
	testRepositoryFingerprint = "EDD33E42C5BB182558923F493F4AEF2547056F49"
	// testRepositoryKeyserver is the fake keyserver of the test repository.
	testRepositoryKeyserver = "hkp://test-repository:8080"
	// signingKeyNoPassphrase is the fingerprint of the signing key without
	// passphrase of the aptly image, in its default keyring.
	signingKeyNoPassphrase = "8000717677FFA160656793D85B4B3A52E3AB63E5"
	// testDebDirectory holds the test .deb files, from this package.
	testDebDirectory = "../../development/.testdata/v1/deb"
	// readyTimeout is how long the test waits for aptly while it starts, as
	// the CI services may be.
	readyTimeout = 30 * time.Second
	// requestTimeout bounds every request the test sends by itself.
	requestTimeout = 10 * time.Second
)

// integrationConfiguration is the configuration of the integration test: a
// verification key, a local repo, a mirror of the testing distribution of
// the test repository, a merge of both and a signed publication of the
// merge and of the local repo, so that it has every kind of resource. The
// mirror is updated every minute. The placeholders are, in order: the
// aptly URL, the state file, the name prefix, the packages folder and the
// test repository URL.
const integrationConfiguration = `api:
  url: %[1]q
state_file: %[2]q
execution_schedule:
  weekday: "*"
  hour: "*"
  minute: "*/15"
gpg:
  signing_keys:
    nopass:
      key_id: ` + signingKeyNoPassphrase + `
  verification_keys:
    keys:
      test-repository:
        key_ids:
          - ` + testRepositoryFingerprint + `
        keyserver: ` + testRepositoryKeyserver + `
local_repos:
  %[3]s-tools:
    packages_folder: %[4]q
    maintain_sync_with_folder: true
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 1
mirrors:
  %[3]s-testing:
    original_repo:
      url: %[5]q
      distribution: "testing"
      components:
        - main
        - extra
      architectures:
        - amd64
    verify_signatures: true
    update_schedule:
      weekday: "*"
      hour: "*"
      minute: "*"
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 2
merges:
  %[3]s-all:
    sources:
      - mirror: %[3]s-testing
        snapshots: "latest"
      - local_repo: %[3]s-tools
    merge_rule: "latest"
    regenerate_on_new_snapshot: true
    snapshot_retention:
      keep_last: 1
publications:
  %[3]s-pub:
    prefix: %[3]q
    distribution: "testing"
    signing_key: nopass
    sign: true
    update_trigger: "update_on_new_snapshot"
    components:
      main:
        merge: %[3]s-all
      tools:
        local_repo: %[3]s-tools
`

// requireEnv returns the value of the environment variable name, and fails
// the test when it is not set.
//
// This function was written by an AI agent (Claude).
func requireEnv(t *testing.T, name string) string {
	t.Helper()
	value := os.Getenv(name)
	if value == "" {
		t.Fatalf("%s is not set: run the integration tests in the development container or in the CI", name)
	}
	return value
}

// waitForAptly asks aptly for its version until it answers, or fails the
// test after readyTimeout.
//
// This function was written by an AI agent (Claude).
func waitForAptly(t *testing.T, client *aptly.Client) {
	t.Helper()
	deadline := time.Now().Add(readyTimeout)
	for {
		err := client.CheckVersion(t.Context())
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("aptly does not answer: %v", err)
		}
		time.Sleep(time.Second)
	}
}

// copyDeb copies a test .deb file into a directory.
//
// This function was written by an AI agent (Claude).
func copyDeb(t *testing.T, name, directory string) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(testDebDirectory, name))
	if err != nil {
		t.Fatalf("reading the test .deb file %s: %v", name, err)
	}
	if err := os.WriteFile(filepath.Join(directory, name), content, 0o644); err != nil {
		t.Fatalf("copying the test .deb file %s: %v", name, err)
	}
}

// integrationApp returns the use cases wired to the real adapters: the
// configuration file, the aptly of the test environment, through a client
// that asks for the state of its tasks more often, the .deb reader,
// a notifier without endpoints, the state file and the lock in a temporary
// directory, and a timer manager whose user units would be written in
// another one. There is no terminal, as in a scheduled execution. now
// returns the moment each execution starts.
//
// This function was written by an AI agent (Claude).
func integrationApp(t *testing.T, path string, now func() time.Time) *App {
	t.Helper()
	directory := t.TempDir()
	environment := userdirs.Environment{
		LookupEnv: func(key string) (string, bool) {
			if key == "XDG_CONFIG_HOME" {
				return filepath.Join(directory, "config"), true
			}
			return "", false
		},
		HomeDir: func() (string, error) { return directory, nil },
	}
	connect := func(_ context.Context, configuration domain.Configuration) (Services, error) {
		client, err := aptly.NewIntegrationClient(configuration.API)
		if err != nil {
			return Services{}, err
		}
		timer, err := systemd.NewManager(environment)
		if err != nil {
			return Services{}, err
		}
		return Services{
			Version: client, Mirrors: client, LocalRepos: client, Snapshots: client, Publications: client,
			VerificationKeys: client, Database: client,
			PackageFiles: debfile.NewReader(),
			Notifier:     webhook.NewNotifier(configuration.Webhooks, configuration.API.Credentials),
			State:        state.NewStore(configuration.StateFile),
			Lock:         state.NewLock(filepath.Join(directory, "lock")),
			Timer:        timer,
		}, nil
	}
	return New(Dependencies{
		Configuration: config.NewReader(path),
		Creator:       config.NewCreator(path, "test"),
		Connect:       connect,
		ConfigPath:    path,
		Now:           now,
		Location:      time.UTC,
	})
}

// TestMaintainStateIntegration runs state maintain three times against the
// aptly of the test environment, with a configuration that has every kind
// of resource, and checks the result in aptly after each run.
//
// The first run adds the verification key, creates the local repo, adds
// the package of its folder and snapshots it, and creates the mirror,
// whose update waits for the first occurrence of its schedule, so the
// merge and the publication wait for snapshots. The second run, two
// minutes later, updates the mirror and snapshots it, generates the merge
// and creates the signed publication. The third one finds a new package in
// the folder: it adds it to the local repo and snapshots it, generates the
// merge again, keeping only the latest version of the package, and
// switches the publication. The cleaning removes the previous snapshot of
// the merge and then the previous snapshot of the local repo, which it was
// merged from, since both keep only one, and cleans up the database.
//
// Everything the test creates in aptly is removed at the end, the
// verification key included, so that aptly is left as the other tests
// expect it.
//
// This test was written by an AI agent (Claude).
func TestMaintainStateIntegration(t *testing.T) {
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
	prefix := fmt.Sprintf("app-it-%d", time.Now().UnixNano())
	path := filepath.Join(directory, "apothikarios.yaml")
	stateFile := filepath.Join(directory, "state")
	content := fmt.Sprintf(integrationConfiguration, aptlyURL, stateFile, prefix, folder, repositoryURL)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { removeIntegrationResources(t, client, prefix) })

	repo := domain.ResourceRef{Kind: domain.KindLocalRepo, Name: prefix + "-tools"}
	mirror := domain.ResourceRef{Kind: domain.KindMirror, Name: prefix + "-testing"}
	merge := domain.ResourceRef{Kind: domain.KindMerge, Name: prefix + "-all"}
	publication := domain.PublicationKey{Prefix: prefix, Distribution: "testing"}
	started := time.Now().UTC().Truncate(time.Second)
	at := started
	app := integrationApp(t, path, func() time.Time { return at })
	run := func(name string) ExecutionResult {
		t.Helper()
		result, err := app.MaintainState(t.Context(), false)
		if err != nil || result.Failed() {
			t.Fatalf("%s: %v, %+v", name, err, result)
		}
		return result
	}
	ctx := t.Context()

	// First run.
	first := run("first run")
	if result := first.Timer; result != domain.TimerNotInstalled {
		t.Errorf("first run: timer %q", result)
	}
	keys, err := client.ListVerificationKeys(ctx)
	if err != nil || !slices.ContainsFunc(keys, func(k domain.AptlyVerificationKey) bool { return strings.HasSuffix(testRepositoryFingerprint, k.KeyID) }) {
		t.Errorf("first run: verification keys %v, %+v", err, keys)
	}
	packages, err := client.LocalRepoPackages(ctx, repo.Name)
	if err != nil || len(packages) != 1 || packages[0].Name != "apothikarios-test-hello" || packages[0].Version != "1.0.0" {
		t.Errorf("first run: packages of the local repo %v, %+v", err, packages)
	}
	mirrorKeys, err := client.MirrorPackageKeys(ctx, mirror.Name)
	if err != nil || len(mirrorKeys) != 0 {
		t.Errorf("first run: packages of the mirror before its first update %v, %v", err, mirrorKeys)
	}
	repoFirst := snapshotName(repo, domain.OriginManaged, started)
	checkSnapshots(t, "first run", client, prefix, repoFirst)
	if len(first.Waiting) != 2 || first.Waiting[0].Resource != merge {
		t.Errorf("first run: waiting %+v", first.Waiting)
	}
	checkPublication(t, "first run", client, publication, nil)

	// Second run, once the mirror update is due.
	at = started.Add(2 * time.Minute)
	run("second run")
	mirrorKeys, err = client.MirrorPackageKeys(ctx, mirror.Name)
	if err != nil || !slices.ContainsFunc(mirrorKeys, func(k string) bool { return strings.Contains(k, " hello 2.10-5build1 ") }) ||
		!slices.ContainsFunc(mirrorKeys, func(k string) bool { return strings.Contains(k, " cowsay ") }) {
		t.Errorf("second run: packages of the mirror %v, %v", err, mirrorKeys)
	}
	mirrorSnapshot := snapshotName(mirror, domain.OriginManaged, at)
	mergeFirst := snapshotName(merge, domain.OriginManaged, at)
	checkSnapshots(t, "second run", client, prefix, repoFirst, mirrorSnapshot, mergeFirst)
	mergeKeys, err := client.SnapshotPackageKeys(ctx, mergeFirst)
	if err != nil || !slices.ContainsFunc(mergeKeys, func(k string) bool { return strings.Contains(k, " cowsay ") }) ||
		!slices.ContainsFunc(mergeKeys, func(k string) bool { return strings.Contains(k, " apothikarios-test-hello 1.0.0 ") }) {
		t.Errorf("second run: packages of the merge %v, %v", err, mergeKeys)
	}
	checkPublication(t, "second run", client, publication, map[string]string{"main": mergeFirst, "tools": repoFirst})

	// Third run, with a new package in the folder of the local repo.
	copyDeb(t, "hello-1.1.0.deb", folder)
	at = started.Add(4 * time.Minute)
	third := run("third run")
	packages, err = client.LocalRepoPackages(ctx, repo.Name)
	if err != nil || len(packages) != 2 {
		t.Errorf("third run: packages of the local repo %v, %+v", err, packages)
	}
	mergeKeys, err = client.SnapshotPackageKeys(ctx, snapshotName(merge, domain.OriginManaged, at))
	if err != nil || !slices.ContainsFunc(mergeKeys, func(k string) bool { return strings.Contains(k, " apothikarios-test-hello 1.1.0 ") }) ||
		slices.ContainsFunc(mergeKeys, func(k string) bool { return strings.Contains(k, " apothikarios-test-hello 1.0.0 ") }) {
		t.Errorf("third run: packages of the merge %v, %v", err, mergeKeys)
	}
	repoSecond := snapshotName(repo, domain.OriginManaged, at)
	mergeSecond := snapshotName(merge, domain.OriginManaged, at)
	checkSnapshots(t, "third run", client, prefix, repoSecond, mirrorSnapshot, mergeSecond)
	checkPublication(t, "third run", client, publication, map[string]string{"main": mergeSecond, "tools": repoSecond})
	if !third.DatabaseCleaned || len(third.Kept) != 0 {
		t.Errorf("third run: database cleaned %v, kept %+v", third.DatabaseCleaned, third.Kept)
	}

	saved, err := state.NewStore(stateFile).LoadState(ctx)
	if err != nil || saved.LastExecution == nil || !saved.LastExecution.StartedAt.Equal(at) || saved.LastExecution.Result != domain.ExecutionSuccess {
		t.Errorf("state file: %v, %+v", err, saved.LastExecution)
	}
}

// checkSnapshots checks that the snapshots in aptly whose names contain
// the prefix are exactly the given ones.
//
// This function was written by an AI agent (Claude).
func checkSnapshots(t *testing.T, run string, client *aptly.Client, prefix string, want ...string) {
	t.Helper()
	snapshots, err := client.ListSnapshots(t.Context())
	if err != nil {
		t.Fatalf("%s: listing the snapshots: %v", run, err)
	}
	var names []string
	for _, snapshot := range snapshots {
		if strings.Contains(snapshot.Name, prefix) {
			names = append(names, snapshot.Name)
		}
	}
	slices.Sort(names)
	want = slices.Clone(want)
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Errorf("%s: snapshots %v, want %v", run, names, want)
	}
}

// checkPublication checks the snapshot each component of a publication
// publishes, or that there is no such publication when sources is nil.
//
// This function was written by an AI agent (Claude).
func checkPublication(t *testing.T, run string, client *aptly.Client, key domain.PublicationKey, sources map[string]string) {
	t.Helper()
	publications, err := client.ListPublications(t.Context())
	if err != nil {
		t.Fatalf("%s: listing the publications: %v", run, err)
	}
	index := slices.IndexFunc(publications, func(p domain.AptlyPublication) bool {
		return p.Prefix == key.Prefix && p.Distribution == key.Distribution
	})
	switch {
	case sources == nil && index >= 0:
		t.Errorf("%s: publication %+v exists", run, publications[index])
	case sources != nil && index < 0:
		t.Errorf("%s: publication %s/%s does not exist: %+v", run, key.Prefix, key.Distribution, publications)
	case sources != nil && (publications[index].SourceKind != "snapshot" || !maps.Equal(publications[index].Sources, sources)):
		t.Errorf("%s: publication %+v, want sources %v", run, publications[index], sources)
	}
}

// removeIntegrationResources removes from aptly what the integration test
// created: the publication, the snapshots, the mirror and the local repo
// whose names contain the prefix, the verification key, with
// DELETE /api/gpg/key, which Apothikarios never uses, and the packages no
// longer referenced. It reports what it cannot remove. Skipping a mirror
// that a test removed already was added for the milestone of the snapshots
// of removed resources.
//
// This function was written by an AI agent (Claude).
func removeIntegrationResources(t *testing.T, client *aptly.Client, prefix string) {
	t.Helper()
	ctx := context.WithoutCancel(t.Context())
	if publications, err := client.ListPublications(ctx); err == nil {
		for _, publication := range publications {
			if publication.Prefix == prefix {
				key := domain.PublicationKey{Prefix: publication.Prefix, Distribution: publication.Distribution}
				if err := client.DeletePublication(ctx, key); err != nil {
					t.Errorf("deleting publication %+v: %v", key, err)
				}
			}
		}
	}
	if snapshots, err := client.ListSnapshots(ctx); err == nil {
		// aptly refuses to remove a snapshot that others were merged from:
		// the merges go first.
		slices.SortStableFunc(snapshots, func(a, b domain.Snapshot) int {
			return strings.Compare(snapshotKind(b.Name), snapshotKind(a.Name))
		})
		for _, snapshot := range snapshots {
			if strings.Contains(snapshot.Name, prefix) {
				if err := client.DeleteSnapshot(ctx, snapshot.Name); err != nil {
					t.Errorf("deleting snapshot %s: %v", snapshot.Name, err)
				}
			}
		}
	}
	mirrors, err := client.ListMirrors(ctx)
	if err != nil {
		t.Errorf("listing the mirrors: %v", err)
	}
	// A test may have removed the mirror already.
	if slices.ContainsFunc(mirrors, func(m domain.AptlyMirror) bool { return m.Name == prefix+"-testing" }) {
		if err := client.DeleteMirror(ctx, prefix+"-testing"); err != nil {
			t.Errorf("deleting the mirror: %v", err)
		}
	}
	if err := client.DeleteLocalRepo(ctx, prefix+"-tools"); err != nil {
		t.Errorf("deleting the local repo: %v", err)
	}
	removeTestRepositoryKey(ctx, t)
	if err := client.CleanupDatabase(ctx); err != nil {
		t.Errorf("cleaning up the database: %v", err)
	}
}

// snapshotKind returns "merge" for the name of a snapshot of a merge and
// an empty string for any other.
//
// This function was written by an AI agent (Claude).
func snapshotKind(name string) string {
	if strings.HasPrefix(name, string(domain.KindMerge)+"~") {
		return string(domain.KindMerge)
	}
	return ""
}

// removeTestRepositoryKey deletes the key of the test repository from the
// keyring of aptly, so that the keyring is left empty for other tests, as
// the aptly image comes (REQ-023).
//
// This function was written by an AI agent (Claude).
func removeTestRepositoryKey(ctx context.Context, t *testing.T) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"GpgKeyID": testRepositoryFingerprint})
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodDelete, requireEnv(t, envAptlyURL)+"/api/gpg/key", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := (&http.Client{Timeout: requestTimeout}).Do(request)
	if err != nil {
		t.Errorf("deleting the key of the test repository: %v", err)
		return
	}
	defer response.Body.Close()
	if answer, _ := io.ReadAll(response.Body); response.StatusCode != http.StatusOK {
		t.Errorf("deleting the key of the test repository: status %d, body %q", response.StatusCode, answer)
	}
}
