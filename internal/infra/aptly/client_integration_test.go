//go:build integration_tests || aptly_tests

package aptly

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// Facts of the test images (development/images/) and of the test data
// (development/testdata/README.md) that the integration tests rely on.
const (
	// testRepositoryKeyID is the key ID of the signing key of the test
	// repository.
	testRepositoryKeyID = "3F4AEF2547056F49"
	// testRepositoryFingerprint is the fingerprint of that key, which gpg
	// needs to delete it in batch mode.
	testRepositoryFingerprint = "EDD33E42C5BB182558923F493F4AEF2547056F49"
	// testRepositoryKeyserver is the fake keyserver of the test repository.
	testRepositoryKeyserver = "hkp://test-repository:8080"
	// signingKeyNoPassphrase is the key ID of the signing key without
	// passphrase of the aptly image, in its default keyring.
	signingKeyNoPassphrase = "5B4B3A52E3AB63E5"
	// signingKeyPassphrase is the key ID of the signing key with passphrase
	// of the aptly image.
	signingKeyPassphrase = "5C967C80FED2AD34"
	// signingKeyPassphraseKeyring is the keyring of its own of the signing
	// key with passphrase.
	signingKeyPassphraseKeyring = "/var/lib/aptly-api/keyrings/signing-pass.gpg"
	// signingKeyPassphraseFile is the file with the passphrase of that key.
	signingKeyPassphraseFile = "/var/lib/aptly-api/signing-pass.passphrase"
	// testDebDirectory holds the test .deb files, from this package.
	testDebDirectory = "../../../development/.testdata/v1/deb"
)

// integrationClient returns a client of the aptly of the test environment,
// once it answers.
//
// This function was written by an AI agent (Claude).
func integrationClient(t *testing.T) *Client {
	t.Helper()
	baseURL := requireEnv(t, envAptlyURL)
	waitForAptlyVersion(t, &http.Client{Timeout: requestTimeout}, baseURL, nil)
	client, err := NewIntegrationClient(domain.API{URL: baseURL})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// testDeb returns a test .deb file as a package file, with its SHA256.
//
// This function was written by an AI agent (Claude).
func testDeb(t *testing.T, name string) domain.PackageFile {
	t.Helper()
	path := filepath.Join(testDebDirectory, name)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the test data (development/testdata/README.md): %v", err)
	}
	sum := sha256.Sum256(content)
	return domain.PackageFile{Path: path, SHA256: hex.EncodeToString(sum[:])}
}

// must fails the test when an operation fails.
//
// This function was written by an AI agent (Claude).
func must(t *testing.T, what string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

// TestClientAgainstAptly runs every operation of the client against aptly
// 1.6.3, in the order an execution would: it adds the verification key of
// the test repository, from a keyserver and armored; creates, updates and
// lists a mirror of it, which checks its signatures; creates a local repo,
// uploads .deb files to it and removes a package; creates snapshots of both,
// compares two of them and merges them; publishes them signed with the key
// without passphrase and switches the publication to a snapshot signed with
// the key with passphrase; publishes unsigned under a prefix that has to be
// escaped; checks that a mirror or a local repo with snapshots is not
// deleted; deletes everything and cleans up the database. The deletion of
// snapshots by force, refused for a published snapshot and needed for the
// source of a merge, which keeps its packages, was added for the milestone
// of the snapshots of removed resources.
//
// This test was written by an AI agent (Claude).
func TestClientAgainstAptly(t *testing.T) {
	client := integrationClient(t)
	ctx := t.Context()
	suffix := fmt.Sprint(time.Now().UnixNano())
	name := func(base string) string { return base + "-" + suffix }

	must(t, "checking the version", client.CheckVersion(ctx))

	// Verification key of the test repository, from its keyserver and
	// armored. It is deleted afterwards (removeTestRepositoryKey).
	t.Cleanup(func() { removeTestRepositoryKey(t) })
	must(t, "adding the key from the keyserver", client.AddVerificationKey(ctx,
		domain.VerificationKey{Name: "test-repository", Keyserver: testRepositoryKeyserver, KeyIDs: []string{testRepositoryKeyID}}))
	armored := fetchKey(t)
	must(t, "adding the armored key", client.AddVerificationKey(ctx, domain.VerificationKey{Name: "test-repository", ArmoredKey: armored}))
	keys, err := client.ListVerificationKeys(ctx)
	must(t, "listing the keys", err)
	if !slices.ContainsFunc(keys, func(k domain.AptlyVerificationKey) bool { return strings.HasSuffix(k.KeyID, testRepositoryKeyID) }) {
		t.Fatalf("the key is not listed: %+v", keys)
	}

	// Mirror of the testing distribution, which no test switches.
	mirror := domain.Mirror{
		Name: name("mirror"),
		Original: domain.OriginalRepo{URL: requireEnv(t, envTestRepositoryURL), Distribution: "testing",
			Components: []string{"main", "extra"}, Architectures: []string{"amd64"}},
		VerifySignatures: true,
	}
	must(t, "creating the mirror", client.CreateMirror(ctx, mirror))
	mirrors, err := client.ListMirrors(ctx)
	must(t, "listing the mirrors", err)
	index := slices.IndexFunc(mirrors, func(m domain.AptlyMirror) bool { return m.Name == mirror.Name })
	if index < 0 || mirrors[index].Distribution != "testing" || !slices.Equal(mirrors[index].Components, mirror.Original.Components) ||
		!slices.Equal(mirrors[index].Architectures, []string{"amd64"}) || mirrors[index].ArchiveURL != mirror.Original.URL {
		t.Fatalf("the mirror is not listed as created: %+v", mirrors)
	}
	// A mirror that has never been downloaded has no packages.
	mirrorKeys, err := client.MirrorPackageKeys(ctx, mirror.Name)
	if err != nil || len(mirrorKeys) != 0 {
		t.Fatalf("packages of the mirror before its first update: %v, %v", mirrorKeys, err)
	}
	must(t, "updating the mirror", client.UpdateMirror(ctx, mirror))
	mirrorKeys, err = client.MirrorPackageKeys(ctx, mirror.Name)
	must(t, "listing the packages of the mirror", err)
	if !slices.ContainsFunc(mirrorKeys, func(k string) bool { return strings.Contains(k, " hello ") }) {
		t.Fatalf("packages of the mirror: %v", mirrorKeys)
	}
	mirrorSnapshot := name("mirror-snapshot")
	must(t, "creating a snapshot of the mirror", client.CreateSnapshot(ctx, domain.ResourceRef{Kind: domain.KindMirror, Name: mirror.Name}, mirrorSnapshot))

	// Local repo with uploaded .deb files.
	repo := name("repo")
	must(t, "creating the local repo", client.CreateLocalRepo(ctx, domain.LocalRepo{Name: repo, Comment: "only for Apothikarios"}))
	repos, err := client.ListLocalRepos(ctx)
	must(t, "listing the local repos", err)
	if !slices.Contains(repos, domain.AptlyLocalRepo{Name: repo}) {
		t.Fatalf("the local repo is not listed: %+v", repos)
	}
	hello, gzip, conflictA, conflictB := testDeb(t, "hello-1.0.0.deb"), testDeb(t, "valid-gzip.deb"), testDeb(t, "conflict-a.deb"), testDeb(t, "conflict-b.deb")
	must(t, "adding package files", client.AddPackageFiles(ctx, repo, []domain.PackageFile{hello, gzip, conflictA}))
	packages, err := client.LocalRepoPackages(ctx, repo)
	must(t, "listing the packages of the local repo", err)
	sums := map[string]string{}
	for _, p := range packages {
		sums[p.Name] = p.SHA256
	}
	if len(packages) != 3 || sums["apothikarios-test-hello"] != hello.SHA256 || sums["apothikarios-test-gzip"] != gzip.SHA256 ||
		sums["apothikarios-test-conflict"] != conflictA.SHA256 {
		t.Fatalf("packages of the local repo: %+v", packages)
	}
	err = client.AddPackageFiles(ctx, repo, []domain.PackageFile{conflictB})
	if !errors.Is(err, domain.ErrAptlyRefused) || !strings.Contains(err.Error(), "conflict-b.deb") {
		t.Fatalf("adding a package that replaces another: got %v", err)
	}
	must(t, "removing what is left in the upload directory", client.RemoveUploadDirectory(ctx))

	before := name("repo-before")
	must(t, "creating a snapshot of the local repo", client.CreateSnapshot(ctx, domain.ResourceRef{Kind: domain.KindLocalRepo, Name: repo}, before))
	var gzipKey string
	for _, p := range packages {
		if p.Name == "apothikarios-test-gzip" {
			gzipKey = p.Key
		}
	}
	must(t, "removing a package", client.RemovePackages(ctx, repo, []string{gzipKey}))
	after := name("repo-after")
	must(t, "creating another snapshot of the local repo", client.CreateSnapshot(ctx, domain.ResourceRef{Kind: domain.KindLocalRepo, Name: repo}, after))

	snapshots, err := client.ListSnapshots(ctx)
	must(t, "listing the snapshots", err)
	for _, want := range []string{mirrorSnapshot, before, after} {
		if !slices.ContainsFunc(snapshots, func(s domain.Snapshot) bool { return s.Name == want && !s.CreatedAt.IsZero() }) {
			t.Fatalf("snapshot %s is not listed: %+v", want, snapshots)
		}
	}
	afterKeys, err := client.SnapshotPackageKeys(ctx, after)
	must(t, "listing the packages of a snapshot", err)
	if len(afterKeys) != 2 || slices.Contains(afterKeys, gzipKey) {
		t.Fatalf("packages of %s: %v", after, afterKeys)
	}
	pairs, err := client.DiffSnapshots(ctx, before, after)
	must(t, "comparing snapshots", err)
	if !slices.Equal(pairs, []domain.PackageKeyPair{{Left: gzipKey}}) {
		t.Fatalf("diff: %+v", pairs)
	}

	merged := name("merged")
	must(t, "merging snapshots", client.MergeSnapshots(ctx, merged, []string{mirrorSnapshot, after}, domain.MergeRuleLatest))
	mergedKeys, err := client.SnapshotPackageKeys(ctx, merged)
	must(t, "listing the packages of the merge", err)
	mirrorSnapshotKeys, err := client.SnapshotPackageKeys(ctx, mirrorSnapshot)
	must(t, "listing the packages of the snapshot of the mirror", err)
	if len(mergedKeys) != len(mirrorSnapshotKeys)+len(afterKeys) {
		t.Fatalf("packages of the merge: %v", mergedKeys)
	}

	// Publications: signed without passphrase, switched to a signature
	// with passphrase, and unsigned under a prefix that has to be escaped.
	signed := domain.Publication{Prefix: name("signed"), Distribution: "stable"}
	must(t, "creating a signed publication", client.CreatePublication(ctx, signed, &domain.SigningKey{KeyID: signingKeyNoPassphrase},
		map[string]string{"main": merged, "extra": before}))
	must(t, "switching the publication", client.SwitchPublication(ctx, signed,
		&domain.SigningKey{KeyID: signingKeyPassphrase, Keyring: signingKeyPassphraseKeyring, PassphraseFile: signingKeyPassphraseFile},
		map[string]string{"main": mirrorSnapshot, "extra": after}))
	unsigned := domain.Publication{Prefix: "apothikarios_" + suffix + "/nested", Distribution: "dist_" + suffix}
	must(t, "creating an unsigned publication", client.CreatePublication(ctx, unsigned, nil, map[string]string{"main": after}))
	publications, err := client.ListPublications(ctx)
	must(t, "listing the publications", err)
	want := []domain.AptlyPublication{
		{Prefix: signed.Prefix, Distribution: "stable", SourceKind: "snapshot", Sources: map[string]string{"main": mirrorSnapshot, "extra": after}},
		{Prefix: unsigned.Prefix, Distribution: unsigned.Distribution, SourceKind: "snapshot", Sources: map[string]string{"main": after}},
	}
	for _, w := range want {
		if !slices.ContainsFunc(publications, func(p domain.AptlyPublication) bool {
			return p.Prefix == w.Prefix && p.Distribution == w.Distribution && p.SourceKind == w.SourceKind && fmt.Sprint(p.Sources) == fmt.Sprint(w.Sources)
		}) {
			t.Fatalf("publication %+v is not listed: %+v", w, publications)
		}
	}

	// A mirror or a local repo with snapshots is never deleted by force.
	if err := client.DeleteLocalRepo(ctx, repo); !errors.Is(err, domain.ErrAptlyRefused) {
		t.Fatalf("deleting a local repo with snapshots: got %v", err)
	}
	if err := client.DeleteMirror(ctx, mirror.Name); !errors.Is(err, domain.ErrAptlyRefused) {
		t.Fatalf("deleting a mirror with snapshots: got %v", err)
	}

	// Even by force, a published snapshot is never deleted (REQ-107).
	if err := client.ForceDeleteSnapshot(ctx, mirrorSnapshot); !errors.Is(err, domain.ErrAptlyRefused) {
		t.Fatalf("deleting a published snapshot by force: got %v", err)
	}

	must(t, "deleting the signed publication", client.DeletePublication(ctx, signed.Key()))
	must(t, "deleting the unsigned publication", client.DeletePublication(ctx, unsigned.Key()))

	// A snapshot that a merge was made from is only deleted by force, and
	// the merge keeps its packages (REQ-107).
	if err := client.DeleteSnapshot(ctx, mirrorSnapshot); !errors.Is(err, domain.ErrAptlyRefused) {
		t.Fatalf("deleting the source of a merge: got %v", err)
	}
	must(t, "deleting the source of a merge by force", client.ForceDeleteSnapshot(ctx, mirrorSnapshot))
	keptKeys, err := client.SnapshotPackageKeys(ctx, merged)
	must(t, "listing the packages of the merge", err)
	slices.Sort(keptKeys)
	if !slices.Equal(keptKeys, slices.Sorted(slices.Values(mergedKeys))) {
		t.Fatalf("packages of the merge after deleting its source: %v, want %v", keptKeys, mergedKeys)
	}
	for _, snapshot := range []string{merged, before, after} {
		must(t, "deleting snapshot "+snapshot, client.DeleteSnapshot(ctx, snapshot))
	}
	must(t, "deleting the local repo", client.DeleteLocalRepo(ctx, repo))
	must(t, "deleting the mirror", client.DeleteMirror(ctx, mirror.Name))
	must(t, "cleaning up the database", client.CleanupDatabase(ctx))
	publications, err = client.ListPublications(ctx)
	must(t, "listing the publications", err)
	if slices.ContainsFunc(publications,
		func(p domain.AptlyPublication) bool { return p.Prefix == signed.Prefix || p.Prefix == unsigned.Prefix }) {
		t.Fatalf("publications left: %+v", publications)
	}
}

// removeTestRepositoryKey deletes the key of the test repository from the
// keyring of aptly, with DELETE /api/gpg/key, which Apothikarios never uses,
// so that the keyring is left empty for other tests, as the aptly image
// comes (REQ-023), and checks that it is no longer listed.
//
// This function was written by an AI agent (Claude).
func removeTestRepositoryKey(t *testing.T) {
	t.Helper()
	baseURL := requireEnv(t, envAptlyURL)
	client := &http.Client{Timeout: requestTimeout}
	ctx := context.WithoutCancel(t.Context())
	status, body, err := do(ctx, client, http.MethodDelete, baseURL+"/api/gpg/key", map[string]string{"GpgKeyID": testRepositoryFingerprint}, nil)
	if err != nil || status != http.StatusOK {
		t.Errorf("deleting the key of the test repository: status %d, error %v, body %q", status, err, body)
		return
	}
	status, body, err = do(ctx, client, http.MethodGet, baseURL+"/api/gpg/keys", nil, nil)
	if err != nil || status != http.StatusOK || strings.Contains(string(body), testRepositoryKeyID) {
		t.Errorf("the key of the test repository is still listed: status %d, error %v, body %q", status, err, body)
	}
}

// fetchKey downloads the armored public key of the test repository.
//
// This function was written by an AI agent (Claude).
func fetchKey(t *testing.T) string {
	t.Helper()
	response, err := (&http.Client{Timeout: requestTimeout}).Get(strings.TrimSuffix(requireEnv(t, envTestRepositoryURL), "/") + "/key.asc")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	key, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("downloading the key: %d, %v", response.StatusCode, err)
	}
	return string(key)
}

// TestClientRefusals checks how the client classifies the refusals of
// aptly 1.6.3: a resource that does not exist and one that already exists.
//
// This test was written by an AI agent (Claude), who later fixed the
// removal of its local repo, which used a canceled context.
func TestClientRefusals(t *testing.T) {
	client := integrationClient(t)
	ctx := t.Context()
	repo := fmt.Sprintf("refusals-%d", time.Now().UnixNano())
	if err := client.DeleteSnapshot(ctx, repo); !errors.Is(err, domain.ErrAptlyRefused) {
		t.Fatalf("deleting a snapshot that does not exist: got %v", err)
	}
	if _, err := client.LocalRepoPackages(ctx, repo); !errors.Is(err, domain.ErrAptlyRefused) {
		t.Fatalf("listing a local repo that does not exist: got %v", err)
	}
	must(t, "creating the local repo", client.CreateLocalRepo(ctx, domain.LocalRepo{Name: repo}))
	t.Cleanup(func() {
		// t.Context() is canceled before the cleanup functions run.
		if err := client.DeleteLocalRepo(context.WithoutCancel(t.Context()), repo); err != nil {
			t.Errorf("deleting the local repo: %v", err)
		}
	})
	if err := client.CreateLocalRepo(ctx, domain.LocalRepo{Name: repo}); !errors.Is(err, domain.ErrAptlyRefused) {
		t.Fatalf("creating a local repo that exists: got %v", err)
	}
}

// TestClientThroughProxy checks that the client reaches aptly through the
// proxy that asks for basic authentication, and that a wrong password is a
// refusal whose error does not show it.
//
// This test was written by an AI agent (Claude).
func TestClientThroughProxy(t *testing.T) {
	baseURL := requireEnv(t, envAptlyProxyURL)
	username := requireEnv(t, envAptlyProxyUsername)
	password := requireEnv(t, envAptlyProxyPassword)
	waitForAptlyVersion(t, &http.Client{Timeout: requestTimeout}, baseURL, func(r *http.Request) { r.SetBasicAuth(username, password) })

	client, err := NewClient(domain.API{URL: baseURL, Credentials: &domain.Credentials{Username: username, Password: password}})
	if err != nil {
		t.Fatal(err)
	}
	must(t, "checking the version through the proxy", client.CheckVersion(t.Context()))
	_, err = client.ListLocalRepos(t.Context())
	must(t, "listing the local repos through the proxy", err)

	wrong := password + "-wrong"
	client, err = NewClient(domain.API{URL: baseURL, Credentials: &domain.Credentials{Username: username, Password: wrong}})
	if err != nil {
		t.Fatal(err)
	}
	err = client.CheckVersion(t.Context())
	if !errors.Is(err, domain.ErrAptlyRefused) || !strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), wrong) {
		t.Fatalf("wrong password: got %v", err)
	}
}

// TestClientThroughSocket checks that the client reaches aptly through its
// Unix socket. The socket cannot be shared between containers, so it is only
// checked in a CI job of its own; elsewhere it is skipped.
//
// This test was written by an AI agent (Claude).
func TestClientThroughSocket(t *testing.T) {
	socket := os.Getenv(envAptlySocket)
	if socket == "" {
		t.Skipf("%s is not set: the socket is only checked in its own CI job", envAptlySocket)
	}
	client, err := NewClient(domain.API{Socket: socket})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(readyTimeout)
	for err = client.CheckVersion(t.Context()); errors.Is(err, domain.ErrAptlyUnavailable) && time.Now().Before(deadline); err = client.CheckVersion(t.Context()) {
		time.Sleep(time.Second)
	}
	must(t, "checking the version through the socket", err)
	_, err = client.ListLocalRepos(t.Context())
	must(t, "listing the local repos through the socket", err)
}
