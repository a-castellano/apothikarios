//go:build integration_tests || unit_tests || packaging_tests || packaging_unit_tests

package main

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// releaseRequest is the body of the request that creates a release, as the
// API of GitLab defines it.
//
// This type was written by an AI agent (Claude).
type releaseRequest struct {
	// TagName is the tag of the release.
	TagName string `json:"tag_name"`
	// Name is the title of the release.
	Name string `json:"name"`
	// Description is the Markdown text of the release.
	Description string `json:"description"`
	// Assets are the files of the release.
	Assets struct {
		// Links are the links to the packages.
		Links []releaseLink `json:"links"`
	} `json:"assets"`
}

// releaseLink is a link of a release to a file.
//
// This type was written by an AI agent (Claude).
type releaseLink struct {
	// Name is the text of the link.
	Name string `json:"name"`
	// URL is where the file is served.
	URL string `json:"url"`
	// Path is the path of the permanent link inside the release.
	Path string `json:"direct_asset_path"`
	// Type is the kind of file.
	Type string `json:"link_type"`
}

// fakeGitLab is a GitLab that records what a job sends to it.
//
// This type was written by an AI agent (Claude).
type fakeGitLab struct {
	// requests are the method and the path of each request, in order.
	requests []string
	// files are the contents of the files uploaded, by their path.
	files map[string]string
	// release is the body of the request that creates the release.
	release []byte
	// fail is the path that answers with an error, or empty.
	fail string
}

// ServeHTTP records a request. It refuses those without the token of the
// job, and those to the path that fails.
//
// This function was written by an AI agent (Claude).
func (g *fakeGitLab) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.requests = append(g.requests, r.Method+" "+r.URL.Path)
	if r.Header.Get("JOB-TOKEN") != "job-token" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.URL.Path == g.fail {
		w.WriteHeader(http.StatusConflict)
		_, _ = io.WriteString(w, `{"message":"Release already exists"}`)
		return
	}
	body, _ := io.ReadAll(r.Body)
	if r.Method == http.MethodPut {
		g.files[r.URL.Path] = string(body)
	} else {
		g.release = body
	}
	w.WriteHeader(http.StatusCreated)
}

// releaseChangelog has a note with characters that JSON escapes, one of two
// lines, and an older version.
const releaseChangelog = `# Changelog
- semver: 1.2.0
  date: 2026-12-17T21:00:00Z
  changes:
    - note: |-
        Complete "names" with a \ in them
      author:
        name: Somebody
    - note: |-
        Second note
        in two lines
      author:
        name: Somebody
- semver: 1.1.0
  changes:
    - note: |-
        Older note
      author:
        name: Somebody
`

// replacementCurlVariable makes TestReplacementCurl act as curl.
const replacementCurlVariable = "APOTHIKARIOS_TEST_REPLACEMENT_CURL"

// TestReplacementCurl is not a test: it is the curl of the machines without
// it, such as the development container. installCurl runs the test binary
// again with it as the only test. It knows the options that
// packaging/release.sh uses, and exits like curl: 22 when the server answers
// with an error, whose body it shows.
//
// This function was written by an AI agent (Claude).
func TestReplacementCurl(t *testing.T) {
	if os.Getenv(replacementCurlVariable) == "" {
		t.Skip("only runs as the curl of packaging/release.sh")
	}
	method, url, body := http.MethodGet, "", io.Reader(nil)
	headers := http.Header{}
	args := os.Args[slices.Index(os.Args, "--")+1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--silent", "--show-error", "--fail-with-body":
		case "--header":
			i++
			name, value, _ := strings.Cut(args[i], ": ")
			headers.Set(name, value)
		case "--data":
			i++
			method, body = http.MethodPost, strings.NewReader(args[i])
		case "--upload-file":
			i++
			content, err := os.ReadFile(args[i])
			if err != nil {
				os.Exit(26)
			}
			method, body = http.MethodPut, strings.NewReader(string(content))
		default:
			url = args[i]
		}
	}
	request, err := http.NewRequest(method, url, body)
	if err != nil {
		os.Exit(3)
	}
	request.Header = headers
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		os.Exit(7)
	}
	_, _ = io.Copy(os.Stdout, response.Body)
	if response.StatusCode >= http.StatusBadRequest {
		_, _ = io.WriteString(os.Stderr, "the server answered "+response.Status+"\n")
		os.Exit(22)
	}
	os.Exit(0)
}

// installCurl returns the PATH for packaging/release.sh: the one of the
// test when it has curl, and otherwise one that starts with a directory
// whose curl is TestReplacementCurl.
//
// This function was written by an AI agent (Claude).
func installCurl(t *testing.T) string {
	t.Helper()
	path := os.Getenv("PATH")
	if _, err := exec.LookPath("curl"); err == nil {
		return path
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	script := "#!/bin/sh\n" + replacementCurlVariable + "=1 exec '" + binary + "' -test.run='^TestReplacementCurl$' -- \"$@\"\n"
	if err := os.WriteFile(filepath.Join(directory, "curl"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return directory + string(os.PathListSeparator) + path
}

// runRelease runs packaging/release.sh for a tag against a fake GitLab, in
// a directory with the changelog and the packages of version 1.2.0 for the
// given architectures. It returns its output and its error.
//
// This function was written by an AI agent (Claude).
func runRelease(t *testing.T, gitlab *fakeGitLab, tag string, architectures ...string) (string, string, error) {
	t.Helper()
	server := httptest.NewServer(gitlab)
	defer server.Close()
	gitlab.files = map[string]string{}

	directory := t.TempDir()
	contents := map[string]string{"packaging/nfpm/changelog.yaml": releaseChangelog}
	for _, architecture := range architectures {
		contents["build/package/apothikarios_1.2.0_"+architecture+".deb"] = "package for " + architecture
	}
	for name, content := range contents {
		path := filepath.Join(directory, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command(filepath.Join(repositoryRoot(t), "packaging", "release.sh"))
	command.Dir = directory
	command.Env = append(os.Environ(), "PATH="+installCurl(t), "CI_COMMIT_TAG="+tag, "CI_API_V4_URL="+server.URL+"/api/v4", "CI_PROJECT_ID=109", "CI_JOB_TOKEN=job-token")
	output, err := command.CombinedOutput()
	return server.URL, string(output), err
}

// TestRelease checks that the release of a tag is created with the notes of
// its version as the description and a link to the package of each
// architecture, once both have been uploaded to the package registry.
//
// This test was written by an AI agent (Claude).
func TestRelease(t *testing.T) {
	gitlab := &fakeGitLab{}
	url, output, err := runRelease(t, gitlab, "v1.2.0", "amd64", "arm64")
	if err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	registry := "/api/v4/projects/109/packages/generic/apothikarios/1.2.0/"
	want := []string{
		"PUT " + registry + "apothikarios_1.2.0_amd64.deb",
		"PUT " + registry + "apothikarios_1.2.0_arm64.deb",
		"POST /api/v4/projects/109/releases",
	}
	if !slices.Equal(gitlab.requests, want) {
		t.Fatalf("requests %q, want %q", gitlab.requests, want)
	}
	var release releaseRequest
	if err := json.Unmarshal(gitlab.release, &release); err != nil {
		t.Fatalf("%v\n%s", err, gitlab.release)
	}
	if release.TagName != "v1.2.0" || release.Name != "v1.2.0" || release.Description != "- Complete \"names\" with a \\ in them\n- Second note\n  in two lines" {
		t.Fatalf("release %+v", release)
	}
	if len(release.Assets.Links) != 2 {
		t.Fatalf("links %+v", release.Assets.Links)
	}
	for i, architecture := range []string{"amd64", "arm64"} {
		name := "apothikarios_1.2.0_" + architecture + ".deb"
		if got := gitlab.files[registry+name]; got != "package for "+architecture {
			t.Fatalf("%s: uploaded %q", name, got)
		}
		if link := (releaseLink{Name: name, URL: url + registry + name, Path: "/" + name, Type: "package"}); release.Assets.Links[i] != link {
			t.Fatalf("link %+v, want %+v", release.Assets.Links[i], link)
		}
	}
}

// TestReleaseFailures checks that nothing is sent when the changelog has no
// notes for the version or a package is missing, that a failed upload
// leaves no release, and that a release that already exists is an error
// that shows the answer of GitLab.
//
// This test was written by an AI agent (Claude).
func TestReleaseFailures(t *testing.T) {
	tests := map[string]struct {
		// tag is the tag of the pipeline.
		tag string
		// architectures are the packages that exist.
		architectures []string
		// fail is the path that GitLab refuses.
		fail string
		// requests is how many requests are sent.
		requests int
		// output is part of what the script prints.
		output string
	}{
		"version without notes": {"v1.3.0", []string{"amd64", "arm64"}, "", 0, "has no notes for the version 1.3.0"},
		"missing package":       {"v1.2.0", []string{"amd64"}, "", 0, "apothikarios_1.2.0_arm64.deb does not exist"},
		"failed upload": {"v1.2.0", []string{"amd64", "arm64"},
			"/api/v4/projects/109/packages/generic/apothikarios/1.2.0/apothikarios_1.2.0_arm64.deb", 2, "409"},
		"existing release": {"v1.2.0", []string{"amd64", "arm64"}, "/api/v4/projects/109/releases", 3, "Release already exists"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			gitlab := &fakeGitLab{fail: tc.fail}
			_, output, err := runRelease(t, gitlab, tc.tag, tc.architectures...)
			if err == nil || len(gitlab.requests) != tc.requests || gitlab.release != nil || !strings.Contains(output, tc.output) {
				t.Fatalf("error %v, requests %q, output %s", err, gitlab.requests, output)
			}
		})
	}
}
