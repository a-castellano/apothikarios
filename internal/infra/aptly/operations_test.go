//go:build integration_tests || unit_tests || aptly_tests || aptly_unit_tests

package aptly

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// sampleMirror is a mirror of the configuration for the tests.
var sampleMirror = domain.Mirror{
	Name: "debian",
	Original: domain.OriginalRepo{
		URL: "http://deb.debian.org/debian/", Distribution: "bookworm",
		Components: []string{"main", "contrib"}, Architectures: []string{"amd64"}, DownloadSources: true,
	},
	VerifySignatures: true,
	Comment:          "only for Apothikarios",
}

// TestRequestsOfOperations checks the request that each operation that
// changes aptly sends: its method, path, query and body, from the domain to
// the API. Long operations run as tasks, with _async=true, and deletions of
// mirrors, local repos, snapshots and publications are never forced.
//
// This test was written by an AI agent (Claude).
func TestRequestsOfOperations(t *testing.T) {
	signed := &domain.SigningKey{Name: "release", KeyID: "5C967C80FED2AD34", Keyring: "/keys/pass.gpg", PassphraseFile: "/keys/pass.passphrase"}
	publication := domain.Publication{Name: "tools", Prefix: "my_tools/debian", Distribution: "bookworm/updates"}
	root := domain.Publication{Name: "root", Prefix: ".", Distribution: "stable"}
	snapshots := map[string]string{"main": "main-1", "extra": "extra-1"}
	unverified := sampleMirror
	unverified.VerifySignatures = false

	cases := []struct {
		name string
		run  func(ctx context.Context, c *Client) error
		want []call
	}{
		{"create mirror", func(ctx context.Context, c *Client) error { return c.CreateMirror(ctx, sampleMirror) },
			[]call{{"POST", "/api/mirrors", "", `{"Name":"debian","ArchiveURL":"http://deb.debian.org/debian/","Distribution":"bookworm","Components":["main","contrib"],"Architectures":["amd64"],"DownloadSources":true,"IgnoreSignatures":false}`}}},
		{"create unverified mirror", func(ctx context.Context, c *Client) error { return c.CreateMirror(ctx, unverified) },
			[]call{{"POST", "/api/mirrors", "", `{"Name":"debian","ArchiveURL":"http://deb.debian.org/debian/","Distribution":"bookworm","Components":["main","contrib"],"Architectures":["amd64"],"DownloadSources":true,"IgnoreSignatures":true}`}}},
		{"update mirror", func(ctx context.Context, c *Client) error { return c.UpdateMirror(ctx, unverified) },
			[]call{{"PUT", "/api/mirrors/debian", "_async=true", `{"IgnoreSignatures":true}`}}},
		{"delete mirror", func(ctx context.Context, c *Client) error { return c.DeleteMirror(ctx, "debian") },
			[]call{{"DELETE", "/api/mirrors/debian", "_async=true", ""}}},
		{"create local repo", func(ctx context.Context, c *Client) error {
			return c.CreateLocalRepo(ctx, domain.LocalRepo{Name: "tools", Comment: "only for Apothikarios"})
		}, []call{{"POST", "/api/repos", "", `{"Name":"tools"}`}}},
		{"delete local repo", func(ctx context.Context, c *Client) error { return c.DeleteLocalRepo(ctx, "tools") },
			[]call{{"DELETE", "/api/repos/tools", "_async=true", ""}}},
		{"remove packages", func(ctx context.Context, c *Client) error {
			return c.RemovePackages(ctx, "tools", []string{"Pamd64 hello 1.0 abc", "Pall data 2 def"})
		}, []call{{"DELETE", "/api/repos/tools/packages", "_async=true", `{"PackageRefs":["Pamd64 hello 1.0 abc","Pall data 2 def"]}`}}},
		{"remove no packages", func(ctx context.Context, c *Client) error { return c.RemovePackages(ctx, "tools", nil) }, nil},
		{"snapshot of a mirror", func(ctx context.Context, c *Client) error {
			return c.CreateSnapshot(ctx, domain.ResourceRef{Kind: domain.KindMirror, Name: "debian"}, "debian-1")
		}, []call{{"POST", "/api/mirrors/debian/snapshots", "_async=true", `{"Name":"debian-1"}`}}},
		{"snapshot of a local repo", func(ctx context.Context, c *Client) error {
			return c.CreateSnapshot(ctx, domain.ResourceRef{Kind: domain.KindLocalRepo, Name: "my tools"}, "tools-1")
		}, []call{{"POST", "/api/repos/my%20tools/snapshots", "_async=true", `{"Name":"tools-1"}`}}},
		{"merge in source order", func(ctx context.Context, c *Client) error {
			return c.MergeSnapshots(ctx, "merged-1", []string{"a-1", "b-1"}, domain.MergeRuleSourceOrder)
		}, []call{{"POST", "/api/snapshots/merged-1/merge", "_async=true", `{"Sources":["a-1","b-1"]}`}}},
		{"merge without rule", func(ctx context.Context, c *Client) error {
			return c.MergeSnapshots(ctx, "merged-1", []string{"a-1"}, "")
		}, []call{{"POST", "/api/snapshots/merged-1/merge", "_async=true", `{"Sources":["a-1"]}`}}},
		{"merge latest", func(ctx context.Context, c *Client) error {
			return c.MergeSnapshots(ctx, "merged-1", []string{"a-1", "b-1"}, domain.MergeRuleLatest)
		}, []call{{"POST", "/api/snapshots/merged-1/merge", "_async=true&latest=1", `{"Sources":["a-1","b-1"]}`}}},
		{"merge without removing", func(ctx context.Context, c *Client) error {
			return c.MergeSnapshots(ctx, "merged-1", []string{"a-1", "b-1"}, domain.MergeRuleNoRemove)
		}, []call{{"POST", "/api/snapshots/merged-1/merge", "_async=true&no-remove=1", `{"Sources":["a-1","b-1"]}`}}},
		{"delete snapshot", func(ctx context.Context, c *Client) error { return c.DeleteSnapshot(ctx, "debian-1") },
			[]call{{"DELETE", "/api/snapshots/debian-1", "_async=true", ""}}},
		{"force delete snapshot", func(ctx context.Context, c *Client) error { return c.ForceDeleteSnapshot(ctx, "debian-1") },
			[]call{{"DELETE", "/api/snapshots/debian-1", "_async=true&force=1", ""}}},
		{"create signed publication", func(ctx context.Context, c *Client) error {
			return c.CreatePublication(ctx, publication, signed, snapshots)
		}, []call{{"POST", "/api/publish/my__tools_debian", "_async=true",
			`{"SourceKind":"snapshot","Sources":[{"Component":"extra","Name":"extra-1"},{"Component":"main","Name":"main-1"}],"Distribution":"bookworm/updates","Signing":{"GpgKey":"5C967C80FED2AD34","Keyring":"/keys/pass.gpg","PassphraseFile":"/keys/pass.passphrase"}}`}}},
		{"create unsigned publication at the root", func(ctx context.Context, c *Client) error {
			return c.CreatePublication(ctx, root, nil, map[string]string{"main": "main-1"})
		}, []call{{"POST", "/api/publish/:.", "_async=true",
			`{"SourceKind":"snapshot","Sources":[{"Component":"main","Name":"main-1"}],"Distribution":"stable","Signing":{"Skip":true}}`}}},
		{"switch publication", func(ctx context.Context, c *Client) error {
			return c.SwitchPublication(ctx, publication, &domain.SigningKey{KeyID: "5B4B3A52E3AB63E5", SecretKeyring: "/keys/secret.gpg"}, snapshots)
		}, []call{{"PUT", "/api/publish/my__tools_debian/bookworm_updates", "_async=true",
			`{"Snapshots":[{"Component":"extra","Name":"extra-1"},{"Component":"main","Name":"main-1"}],"Signing":{"GpgKey":"5B4B3A52E3AB63E5","SecretKeyring":"/keys/secret.gpg"}}`}}},
		{"delete publication", func(ctx context.Context, c *Client) error { return c.DeletePublication(ctx, root.Key()) },
			[]call{{"DELETE", "/api/publish/:./stable", "_async=true", ""}}},
		{"add armored key", func(ctx context.Context, c *Client) error {
			return c.AddVerificationKey(ctx, domain.VerificationKey{Name: "test", ArmoredKey: "-----BEGIN PGP PUBLIC KEY BLOCK-----"})
		}, []call{{"POST", "/api/gpg/key", "", `{"GpgKeyArmor":"-----BEGIN PGP PUBLIC KEY BLOCK-----"}`}}},
		{"add key from a keyserver", func(ctx context.Context, c *Client) error {
			return c.AddVerificationKey(ctx, domain.VerificationKey{Name: "test", Keyserver: "hkp://keys.example.org", KeyIDs: []string{"3F4AEF2547056F49", "5B4B3A52E3AB63E5"}})
		}, []call{{"POST", "/api/gpg/key", "", `{"Keyserver":"hkp://keys.example.org","GpgKeyID":"3F4AEF2547056F49 5B4B3A52E3AB63E5"}`}}},
		{"clean up the database", func(ctx context.Context, c *Client) error { return c.CleanupDatabase(ctx) },
			[]call{{"POST", "/api/db/cleanup", "_async=true", ""}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeAptly{}
			server := newTestServer(t, fake.handle)
			client, _ := testClient(t, server, nil)
			if err := c.run(t.Context(), client); err != nil {
				t.Fatal(err)
			}
			if got := server.apiCalls(); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %v\nwant %v", got, c.want)
			}
		})
	}
	t.Run("remove upload directory", func(t *testing.T) {
		fake := &fakeAptly{}
		server := newTestServer(t, fake.handle)
		client, _ := testClient(t, server, nil)
		if err := client.RemoveUploadDirectory(t.Context()); err != nil {
			t.Fatal(err)
		}
		want := []call{{"DELETE", "/api/files/" + client.uploadDirectory, "", ""}}
		if got := server.apiCalls(); !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v", got)
		}
	})
}

// TestRejectedOperations checks the operations that fail before sending
// anything: a snapshot of a resource that has none of its own, and a merge
// rule that does not exist.
//
// This test was written by an AI agent (Claude).
func TestRejectedOperations(t *testing.T) {
	fake := &fakeAptly{}
	server := newTestServer(t, fake.handle)
	client, _ := testClient(t, server, nil)
	if err := client.CreateSnapshot(t.Context(), domain.ResourceRef{Kind: domain.KindMerge, Name: "all"}, "all-1"); !errors.Is(err, ErrUnsupportedSource) || !errors.Is(err, domain.ErrAptlyRefused) {
		t.Fatalf("snapshot: got %v", err)
	}
	if err := client.MergeSnapshots(t.Context(), "all-1", []string{"a"}, "newest"); !errors.Is(err, domain.ErrAptlyRefused) {
		t.Fatalf("merge: got %v", err)
	}
	if calls := server.apiCalls(); len(calls) != 0 {
		t.Fatalf("sent %v", calls)
	}
}

// TestListings checks that each listing asks aptly for what it lists and
// translates its answer to the domain.
//
// This test was written by an AI agent (Claude).
func TestListings(t *testing.T) {
	fake := &fakeAptly{routes: map[string]reply{
		"GET /api/mirrors":                          {http.StatusOK, `[{"Name":"debian","ArchiveRoot":"http://deb.debian.org/debian/","Distribution":"bookworm","Components":["main"],"Architectures":["amd64"],"DownloadSources":true,"Filter":""}]`},
		"GET /api/mirrors/debian/packages":          {http.StatusOK, `["Pamd64 hello 1.0 abc"]`},
		"GET /api/repos":                            {http.StatusOK, `[{"Name":"tools","Comment":"","DefaultDistribution":""}]`},
		"GET /api/repos/tools/packages":             {http.StatusOK, `[{"Key":"Pamd64 hello 1.0 abc","Package":"hello","Version":"1.0","Architecture":"amd64","SHA256":"aa","Maintainer":"x"}]`},
		"GET /api/snapshots":                        {http.StatusOK, `[{"Name":"debian-1","CreatedAt":"2026-12-01T10:00:00Z","Description":"x"}]`},
		"GET /api/snapshots/debian-1/packages":      {http.StatusOK, `["Pamd64 hello 1.0 abc","Pamd64 world 2 def"]`},
		"GET /api/snapshots/debian-1/diff/debian-2": {http.StatusOK, `[{"Left":null,"Right":"Pamd64 world 2 def"},{"Left":"Pamd64 hello 1.0 abc","Right":null},{"Left":"Pamd64 x 1 a","Right":"Pamd64 x 2 b"}]`},
		"GET /api/publish": {http.StatusOK, `[{"Storage":"","Prefix":".","Distribution":"stable","SourceKind":"snapshot","Sources":[{"Component":"main","Name":"debian-1"}]},` +
			`{"Storage":"s3:bucket","Prefix":"debian","Distribution":"testing","SourceKind":"local","Sources":[]}]`},
		"GET /api/gpg/keys": {http.StatusOK, `{"Keys":[{"KeyID":"3F4AEF2547056F49","UserIDs":["Test repository"],"Fingerprint":"x"}]}`},
	}}
	server := newTestServer(t, fake.handle)
	client, _ := testClient(t, server, nil)
	ctx := t.Context()

	mirrors, err := client.ListMirrors(ctx)
	check(t, "mirrors", mirrors, err, []domain.AptlyMirror{{Name: "debian", ArchiveURL: "http://deb.debian.org/debian/", Distribution: "bookworm",
		Components: []string{"main"}, Architectures: []string{"amd64"}, DownloadSources: true}})
	mirrorKeys, err := client.MirrorPackageKeys(ctx, "debian")
	check(t, "mirror packages", mirrorKeys, err, []string{"Pamd64 hello 1.0 abc"})
	repos, err := client.ListLocalRepos(ctx)
	check(t, "local repos", repos, err, []domain.AptlyLocalRepo{{Name: "tools"}})
	packages, err := client.LocalRepoPackages(ctx, "tools")
	check(t, "local repo packages", packages, err, []domain.Package{{Key: "Pamd64 hello 1.0 abc", Name: "hello", Version: "1.0", Architecture: "amd64", SHA256: "aa"}})
	snapshots, err := client.ListSnapshots(ctx)
	check(t, "snapshots", snapshots, err, []domain.Snapshot{{Name: "debian-1", CreatedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}})
	snapshotKeys, err := client.SnapshotPackageKeys(ctx, "debian-1")
	check(t, "snapshot packages", snapshotKeys, err, []string{"Pamd64 hello 1.0 abc", "Pamd64 world 2 def"})
	pairs, err := client.DiffSnapshots(ctx, "debian-1", "debian-2")
	check(t, "diff", pairs, err, []domain.PackageKeyPair{{Right: "Pamd64 world 2 def"}, {Left: "Pamd64 hello 1.0 abc"}, {Left: "Pamd64 x 1 a", Right: "Pamd64 x 2 b"}})
	publications, err := client.ListPublications(ctx)
	check(t, "publications", publications, err, []domain.AptlyPublication{
		{Prefix: ".", Distribution: "stable", SourceKind: "snapshot", Sources: map[string]string{"main": "debian-1"}},
		{Prefix: "s3:bucket:debian", Distribution: "testing", SourceKind: "local", Sources: map[string]string{}},
	})
	keys, err := client.ListVerificationKeys(ctx)
	check(t, "verification keys", keys, err, []domain.AptlyVerificationKey{{KeyID: "3F4AEF2547056F49", UserIDs: []string{"Test repository"}}})

	if got := server.received()[3].query; got != "format=details" {
		t.Fatalf("packages of a local repo asked with %q", got)
	}
}

// check fails the test when a listing failed or differs from what is
// wanted.
//
// This function was written by an AI agent (Claude).
func check[T any](t *testing.T, what string, got T, err error, want T) {
	t.Helper()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%s: got %+v, %v\nwant %+v", what, got, err, want)
	}
}

// TestEmptyListings checks that aptly's empty answers, including the null
// list of keys of a keyring with none, are empty listings.
//
// This test was written by an AI agent (Claude).
func TestEmptyListings(t *testing.T) {
	fake := &fakeAptly{routes: map[string]reply{
		"GET /api/mirrors":  {http.StatusOK, `[]`},
		"GET /api/repos":    {http.StatusOK, `[]`},
		"GET /api/gpg/keys": {http.StatusOK, `{"Keys":null}`},
	}}
	server := newTestServer(t, fake.handle)
	client, _ := testClient(t, server, nil)
	if mirrors, err := client.ListMirrors(t.Context()); err != nil || len(mirrors) != 0 {
		t.Fatalf("mirrors: got %v, %v", mirrors, err)
	}
	if repos, err := client.ListLocalRepos(t.Context()); err != nil || len(repos) != 0 {
		t.Fatalf("local repos: got %v, %v", repos, err)
	}
	if keys, err := client.ListVerificationKeys(t.Context()); err != nil || len(keys) != 0 {
		t.Fatalf("keys: got %v, %v", keys, err)
	}
}

// TestFailedListings checks that a listing that fails returns the error.
//
// This test was written by an AI agent (Claude).
func TestFailedListings(t *testing.T) {
	fake := &fakeAptly{routes: map[string]reply{}}
	for _, path := range []string{"/api/mirrors", "/api/mirrors/debian/packages", "/api/repos", "/api/repos/tools/packages", "/api/snapshots",
		"/api/snapshots/a/packages", "/api/snapshots/a/diff/b", "/api/publish", "/api/gpg/keys"} {
		fake.routes["GET "+path] = reply{http.StatusNotFound, `{"error":"not found"}`}
	}
	server := newTestServer(t, fake.handle)
	client, _ := testClient(t, server, nil)
	ctx := t.Context()
	listings := map[string]func() error{
		"mirrors":         func() error { _, err := client.ListMirrors(ctx); return err },
		"mirror packages": func() error { _, err := client.MirrorPackageKeys(ctx, "debian"); return err },
		"local repos":     func() error { _, err := client.ListLocalRepos(ctx); return err },
		"repo packages":   func() error { _, err := client.LocalRepoPackages(ctx, "tools"); return err },
		"snapshots":       func() error { _, err := client.ListSnapshots(ctx); return err },
		"snapshot keys":   func() error { _, err := client.SnapshotPackageKeys(ctx, "a"); return err },
		"diff":            func() error { _, err := client.DiffSnapshots(ctx, "a", "b"); return err },
		"publications":    func() error { _, err := client.ListPublications(ctx); return err },
		"keys":            func() error { _, err := client.ListVerificationKeys(ctx); return err },
	}
	for name, list := range listings {
		if err := list(); !errors.Is(err, domain.ErrAptlyRefused) {
			t.Fatalf("%s: got %v", name, err)
		}
	}
}

// TestMirrorNeverDownloaded checks that a mirror that has never been
// downloaded, for whose packages aptly answers 404, has no packages, while
// a mirror that has been downloaded, or that aptly does not have, still
// fails.
//
// This test was written by an AI agent (Claude).
func TestMirrorNeverDownloaded(t *testing.T) {
	notDownloaded := reply{http.StatusNotFound, `{"error":"unable to show package list, mirror hasn't been downloaded yet"}`}
	fake := &fakeAptly{routes: map[string]reply{
		"GET /api/mirrors/fresh/packages":      notDownloaded,
		"GET /api/mirrors/fresh":               {http.StatusOK, `{"Name":"fresh","LastDownloadDate":"0001-01-01T00:00:00Z"}`},
		"GET /api/mirrors/downloaded/packages": notDownloaded,
		"GET /api/mirrors/downloaded":          {http.StatusOK, `{"Name":"downloaded","LastDownloadDate":"2026-12-01T10:00:00Z"}`},
		"GET /api/mirrors/absent/packages":     {http.StatusNotFound, `{"error":"unable to show: mirror with name absent not found"}`},
		"GET /api/mirrors/absent":              {http.StatusNotFound, `{"error":"mirror with name absent not found"}`},
	}}
	server := newTestServer(t, fake.handle)
	client, _ := testClient(t, server, nil)
	if keys, err := client.MirrorPackageKeys(t.Context(), "fresh"); err != nil || len(keys) != 0 {
		t.Fatalf("mirror never downloaded: got %v, %v", keys, err)
	}
	for _, name := range []string{"downloaded", "absent"} {
		if _, err := client.MirrorPackageKeys(t.Context(), name); !errors.Is(err, domain.ErrAptlyRefused) {
			t.Fatalf("%s: got %v", name, err)
		}
	}
}

// writeDebs writes files with the given paths, relative to a temporary
// directory, and returns them as package files.
//
// This function was written by an AI agent (Claude).
func writeDebs(t *testing.T, paths ...string) []domain.PackageFile {
	t.Helper()
	directory := t.TempDir()
	var files []domain.PackageFile
	for _, path := range paths {
		full := filepath.Join(directory, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("content of "+path), 0o600); err != nil {
			t.Fatal(err)
		}
		files = append(files, domain.PackageFile{Path: full})
	}
	return files
}

// TestAddPackageFiles checks how files are added to a local repo: each one
// is uploaded as it is, with its name, to the upload directory of the
// execution, the directory is added to the repo as a task, and it is removed
// after that. Files of different directories with the same name are added
// in separate rounds.
//
// This test was written by an AI agent (Claude).
func TestAddPackageFiles(t *testing.T) {
	fake := &fakeAptly{returnValue: `{"FailedFiles":[],"Report":{"Warnings":[],"Added":["hello_1.0_amd64 added"],"Removed":[]}}`}
	server := newTestServer(t, fake.handle)
	client, _ := testClient(t, server, nil)
	files := writeDebs(t, "a/hello.deb", "b/hello.deb", "a/world.deb")
	if err := client.AddPackageFiles(t.Context(), "tools", files); err != nil {
		t.Fatal(err)
	}
	upload := "/api/files/" + client.uploadDirectory
	want := []call{
		{"PUT", upload + "/hello.deb", "", "content of a/hello.deb"},
		{"PUT", upload + "/world.deb", "", "content of a/world.deb"},
		{"POST", "/api/repos/tools/file/" + client.uploadDirectory, "_async=true", ""},
		{"DELETE", upload, "", ""},
		{"PUT", upload + "/hello.deb", "", "content of b/hello.deb"},
		{"POST", "/api/repos/tools/file/" + client.uploadDirectory, "_async=true", ""},
		{"DELETE", upload, "", ""},
	}
	if got := server.apiCalls(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
	for _, r := range server.received() {
		if r.method == http.MethodPut && r.contentType != "application/octet-stream" {
			t.Fatalf("uploaded with %q", r.contentType)
		}
	}
	if !slices.Contains(taskRequests(server), "GET /api/tasks/1/return_value") {
		t.Fatalf("the result of the addition was not read: %v", taskRequests(server))
	}
}

// TestAddPackageFilesFails checks that a file that aptly does not add makes
// the operation fail, naming the file and the reason, and that the upload
// directory is removed anyway; and that a failed upload stops the
// operation.
//
// This test was written by an AI agent (Claude).
func TestAddPackageFilesFails(t *testing.T) {
	t.Run("not added", func(t *testing.T) {
		fake := &fakeAptly{returnValue: `{"FailedFiles":["/var/lib/aptly/upload/dir/world.deb"],"Report":{"Warnings":["Unable to add package to repo tools: conflict in world"]}}`}
		server := newTestServer(t, fake.handle)
		client, _ := testClient(t, server, nil)
		err := client.AddPackageFiles(t.Context(), "tools", writeDebs(t, "hello.deb", "world.deb"))
		if !errors.Is(err, domain.ErrAptlyRefused) || !strings.Contains(err.Error(), "world.deb") || strings.Contains(err.Error(), "/var/lib") ||
			!strings.Contains(err.Error(), "conflict in world") {
			t.Fatalf("got %v", err)
		}
		if calls := server.apiCalls(); calls[len(calls)-1] != (call{"DELETE", "/api/files/" + client.uploadDirectory, "", ""}) {
			t.Fatalf("calls %v", calls)
		}
	})
	t.Run("unreadable result", func(t *testing.T) {
		fake := &fakeAptly{returnValue: `"text"`}
		server := newTestServer(t, fake.handle)
		client, _ := testClient(t, server, nil)
		if err := client.AddPackageFiles(t.Context(), "tools", writeDebs(t, "hello.deb")); !errors.Is(err, domain.ErrAptlyRefused) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("task failed", func(t *testing.T) {
		fake := &fakeAptly{finish: func(int) (taskState, string) { return taskFailed, "Task failed with error: no such repo" }}
		server := newTestServer(t, fake.handle)
		client, _ := testClient(t, server, nil)
		err := client.AddPackageFiles(t.Context(), "tools", writeDebs(t, "hello.deb"))
		if !errors.Is(err, domain.ErrAptlyRefused) || !strings.Contains(err.Error(), "no such repo") {
			t.Fatalf("got %v", err)
		}
		if calls := server.apiCalls(); calls[len(calls)-1].method != http.MethodDelete {
			t.Fatalf("calls %v", calls)
		}
	})
	t.Run("directory not removed", func(t *testing.T) {
		fake := &fakeAptly{returnValue: `{"FailedFiles":[]}`, routes: map[string]reply{}}
		server := newTestServer(t, fake.handle)
		client, _ := testClient(t, server, nil)
		fake.routes["DELETE /api/files/"+client.uploadDirectory] = reply{http.StatusServiceUnavailable, "down"}
		if err := client.AddPackageFiles(t.Context(), "tools", writeDebs(t, "hello.deb")); !errors.Is(err, domain.ErrAptlyUnavailable) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("upload refused", func(t *testing.T) {
		fake := &fakeAptly{routes: map[string]reply{}}
		server := newTestServer(t, fake.handle)
		client, _ := testClient(t, server, nil)
		fake.routes["PUT /api/files/"+client.uploadDirectory+"/hello.deb"] = reply{http.StatusRequestEntityTooLarge, "too large"}
		if err := client.AddPackageFiles(t.Context(), "tools", writeDebs(t, "hello.deb")); !errors.Is(err, domain.ErrAptlyRefused) {
			t.Fatalf("got %v", err)
		}
		if calls := server.apiCalls(); len(calls) != 1 {
			t.Fatalf("calls %v", calls)
		}
	})
}

// TestUploadRounds checks that files are split into rounds in which no two
// have the same name, keeping their order.
//
// This test was written by an AI agent (Claude).
func TestUploadRounds(t *testing.T) {
	files := []domain.PackageFile{{Path: "a/x.deb"}, {Path: "b/x.deb"}, {Path: "a/y.deb"}, {Path: "c/x.deb"}, {Path: "b/y.deb"}}
	want := [][]domain.PackageFile{
		{{Path: "a/x.deb"}, {Path: "a/y.deb"}},
		{{Path: "b/x.deb"}, {Path: "b/y.deb"}},
		{{Path: "c/x.deb"}},
	}
	if got := uploadRounds(files); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
	if got := uploadRounds(nil); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

// TestUploadTimeout checks that the upload of a file is not bounded by the
// time an answer may take, since the upload of a large file can take longer,
// but that its answer must start in that time.
//
// This test was written by an AI agent (Claude).
func TestUploadTimeout(t *testing.T) {
	release := make(chan struct{})
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
		answer(w, http.StatusOK, `{}`)
	})
	defer close(release)
	client, _ := testClient(t, server, nil)
	files := writeDebs(t, "hello.deb")
	err := client.upload(t.Context(), files[0].Path)
	if !errors.Is(err, domain.ErrAptlyUnavailable) || !strings.Contains(err.Error(), "no answer in time") {
		t.Fatalf("got %v", err)
	}
}

// TestPublicationEscaping checks how prefixes and distributions are put in
// paths: an underscore is doubled, a slash becomes an underscore, and the
// root is ":.".
//
// This test was written by an AI agent (Claude).
func TestPublicationEscaping(t *testing.T) {
	cases := map[domain.PublicationKey]string{
		{Prefix: ".", Distribution: "stable"}:                  "/publish/:./stable",
		{Prefix: "debian", Distribution: "bookworm"}:           "/publish/debian/bookworm",
		{Prefix: "my_tools/debian", Distribution: "a_b/c"}:     "/publish/my__tools_debian/a__b_c",
		{Prefix: "with space", Distribution: "stable"}:         "/publish/with%20space/stable",
		{Prefix: "s3:bucket:debian", Distribution: "bookworm"}: "/publish/s3:bucket:debian/bookworm",
	}
	for key, want := range cases {
		if got := publicationPath(key); got != want {
			t.Fatalf("%v: got %q, want %q", key, got, want)
		}
	}
}
