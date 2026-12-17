//go:build integration_tests || unit_tests || packaging_tests || packaging_unit_tests

package main

import (
	"bytes"
	"compress/gzip"
	"debug/elf"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/a-castellano/apothikarios/internal/cli"
	"github.com/a-castellano/apothikarios/internal/infra/config"
)

// gitRepository is a Git repository made for a test, in a temporary
// directory.
type gitRepository struct {
	// t is the test that uses the repository.
	t *testing.T
	// directory is the working tree of the repository.
	directory string
}

// newGitRepository creates an empty Git repository with an author, so that
// commits need nothing from the environment.
//
// This function was written by an AI agent (Claude).
func newGitRepository(t *testing.T) *gitRepository {
	t.Helper()
	repository := &gitRepository{t: t, directory: t.TempDir()}
	repository.git("init", "--quiet")
	repository.git("config", "user.name", "Test")
	repository.git("config", "user.email", "test@example.com")
	repository.git("config", "commit.gpgsign", "false")
	repository.git("config", "tag.gpgsign", "false")
	return repository
}

// git runs a Git command in the repository and returns its output.
//
// This function was written by an AI agent (Claude).
func (r *gitRepository) git(args ...string) string {
	r.t.Helper()
	return runCommand(r.t, r.directory, "git", args...)
}

// commit writes content into the tracked file of the repository and commits
// it.
//
// This function was written by an AI agent (Claude).
func (r *gitRepository) commit(content string) {
	r.t.Helper()
	r.write(content)
	r.git("add", "file")
	r.git("commit", "--quiet", "-m", content)
}

// write writes content into the tracked file of the repository, without
// committing it.
//
// This function was written by an AI agent (Claude).
func (r *gitRepository) write(content string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.directory, "file"), []byte(content), 0o600); err != nil {
		r.t.Fatal(err)
	}
}

// hash returns the short hash of the last commit, as packaging/version.sh
// writes it.
//
// This function was written by an AI agent (Claude).
func (r *gitRepository) hash() string {
	r.t.Helper()
	return r.git("rev-parse", "--short", "HEAD")
}

// version returns the version that packaging/version.sh prints for the
// repository.
//
// This function was written by an AI agent (Claude).
func (r *gitRepository) version() string {
	r.t.Helper()
	return runCommand(r.t, r.directory, filepath.Join(repositoryRoot(r.t), "packaging", "version.sh"), r.directory)
}

// checkDebianVersion fails the test when dpkg does not take version as a
// valid Debian version.
//
// This function was written by an AI agent (Claude).
func checkDebianVersion(t *testing.T, version string) {
	t.Helper()
	if output, err := exec.Command("dpkg", "--validate-version", version).CombinedOutput(); err != nil {
		t.Fatalf("%q is not a valid Debian version: %v\n%s", version, err, output)
	}
}

// checkVersionOrder fails the test unless dpkg sorts the versions in the
// order given.
//
// This function was written by an AI agent (Claude).
func checkVersionOrder(t *testing.T, versions ...string) {
	t.Helper()
	for i := 1; i < len(versions); i++ {
		if err := exec.Command("dpkg", "--compare-versions", versions[i-1], "lt", versions[i]).Run(); err != nil {
			t.Fatalf("dpkg does not sort %q before %q", versions[i-1], versions[i])
		}
	}
}

// TestVersion checks the version that packaging/version.sh gives, which is
// the version of the package and the one that --version prints, for a
// repository without tags, a tagged build, a build after a tag and builds
// from a working tree with changes, that each one is a valid Debian version,
// and that they sort as releases and development builds should (packaging
// milestone).
//
// This test was written by an AI agent (Claude).
func TestVersion(t *testing.T) {
	repository := newGitRepository(t)
	repository.commit("first")

	untagged := repository.version()
	if !regexp.MustCompile(`^0\.0\.0~git[0-9]{14}\.` + regexp.QuoteMeta(repository.hash()) + `$`).MatchString(untagged) {
		t.Fatalf("without tags: got %q", untagged)
	}
	commitDate := runCommand(t, repository.directory, "env", "TZ=UTC", "git", "log", "-1", "--format=%cd", "--date=format-local:%Y%m%d%H%M%S")
	if !strings.Contains(untagged, "~git"+commitDate+".") {
		t.Fatalf("without tags: %q does not carry the date of the commit in UTC, %s", untagged, commitDate)
	}

	// A tag that does not start with v and a digit is not a version.
	repository.git("tag", "latest")
	if got := repository.version(); got != untagged {
		t.Fatalf("with a tag that is not a version: got %q, want %q", got, untagged)
	}

	repository.git("tag", "v0.1.0")
	tagged := repository.version()
	if tagged != "0.1.0" {
		t.Fatalf("on a tag: got %q, want 0.1.0", tagged)
	}

	repository.write("changed")
	taggedDirty := repository.version()
	if want := "0.1.0+git0." + repository.hash() + ".dirty"; taggedDirty != want {
		t.Fatalf("on a tag with changes: got %q, want %q", taggedDirty, want)
	}

	repository.commit("second")
	repository.commit("third")
	after := repository.version()
	if want := "0.1.0+git2." + repository.hash(); after != want {
		t.Fatalf("after a tag: got %q, want %q", after, want)
	}

	repository.write("changed again")
	afterDirty := repository.version()
	if afterDirty != after+".dirty" {
		t.Fatalf("after a tag with changes: got %q, want %q", afterDirty, after+".dirty")
	}
	repository.commit("fourth")

	repository.git("tag", "v0.2.0")
	next := repository.version()
	if next != "0.2.0" {
		t.Fatalf("on the next tag: got %q, want 0.2.0", next)
	}

	for _, version := range []string{untagged, tagged, taggedDirty, after, afterDirty, next} {
		checkDebianVersion(t, version)
	}
	checkVersionOrder(t, untagged, tagged, after, next)
}

// TestVersionWithoutTagsWhenDirty checks that a repository without tags and
// with changes gives 0.0.0~git<date>.<hash>.dirty, a valid Debian version.
//
// This test was written by an AI agent (Claude).
func TestVersionWithoutTagsWhenDirty(t *testing.T) {
	repository := newGitRepository(t)
	repository.commit("first")
	repository.write("changed")
	version := repository.version()
	if !regexp.MustCompile(`^0\.0\.0~git[0-9]{14}\.` + regexp.QuoteMeta(repository.hash()) + `\.dirty$`).MatchString(version) {
		t.Fatalf("got %q", version)
	}
	checkDebianVersion(t, version)
}

// TestVersionRejectsTagsThatAreNotDebianVersions checks that a tag that
// starts with v and a digit but would not give a valid Debian version, such
// as one with an underscore, makes packaging/version.sh fail instead of
// printing it.
//
// This test was written by an AI agent (Claude).
func TestVersionRejectsTagsThatAreNotDebianVersions(t *testing.T) {
	repository := newGitRepository(t)
	repository.commit("first")
	repository.git("tag", "v1_0")
	command := exec.Command(filepath.Join(repositoryRoot(t), "packaging", "version.sh"), repository.directory)
	output, err := command.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "does not give a valid Debian version") {
		t.Fatalf("output %q, error %v", output, err)
	}
}

// packageFiles returns the files, not the directories, that a .deb package
// installs, without the leading ".".
//
// This function was written by an AI agent (Claude).
func packageFiles(t *testing.T, path string) []string {
	t.Helper()
	var files []string
	for line := range strings.SplitSeq(runCommand(t, ".", "dpkg-deb", "--contents", path), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || !strings.HasPrefix(fields[0], "-") {
			continue
		}
		files = append(files, strings.TrimPrefix(fields[len(fields)-1], "."))
	}
	slices.Sort(files)
	return files
}

// readGzip returns the uncompressed content of a gzip file.
//
// This function was written by an AI agent (Claude).
func readGzip(t *testing.T, path string) string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// elfMachines is the ELF machine of the executable of each architecture of
// the packages.
var elfMachines = map[string]elf.Machine{
	"amd64": elf.EM_X86_64,
	"arm64": elf.EM_AARCH64,
}

// TestMakefilePackage checks that make package builds, inside the
// development container, a package for amd64 and one for arm64 whose
// fields carry the name, version, architecture and the dependency on
// bash-completion, whose files are exactly the executable, the schema, the
// changelog and the completion scripts, whose schema is the one embedded in
// the executable, whose scripts are the same in every architecture, whose
// executable is built for its architecture and prints the version of the
// package, and whose changelog has the releases (packaging and shell
// completion milestones).
//
// This test was written by an AI agent (Claude).
func TestMakefilePackage(t *testing.T) {
	const version = "0.1.0+git3.abc1234"
	build := t.TempDir()
	if output, err := exec.Command("make", "-C", repositoryRoot(t), "package", "BUILD_DIR="+build, "VERSION="+version).CombinedOutput(); err != nil {
		t.Fatalf("make package: %v\n%s", err, output)
	}
	wantFiles := []string{
		"/usr/bin/apothikarios",
		"/usr/share/apothikarios/config.schema.json",
		"/usr/share/bash-completion/completions/apothikarios",
		"/usr/share/doc/apothikarios/changelog.Debian.gz",
		"/usr/share/fish/vendor_completions.d/apothikarios.fish",
		"/usr/share/zsh/vendor-completions/_apothikarios",
	}
	scripts := map[string]cli.Shell{
		"/usr/share/bash-completion/completions/apothikarios":    cli.Bash,
		"/usr/share/zsh/vendor-completions/_apothikarios":        cli.Zsh,
		"/usr/share/fish/vendor_completions.d/apothikarios.fish": cli.Fish,
	}
	for architecture, machine := range elfMachines {
		t.Run(architecture, func(t *testing.T) {
			path := filepath.Join(build, "package", "apothikarios_"+version+"_"+architecture+".deb")
			fields := runCommand(t, ".", "dpkg-deb", "--field", path, "Package", "Version", "Architecture", "Depends")
			if want := "Package: apothikarios\nVersion: " + version + "\nArchitecture: " + architecture + "\nDepends: bash-completion"; fields != want {
				t.Fatalf("fields:\n%s\nwant:\n%s", fields, want)
			}
			if files := packageFiles(t, path); !slices.Equal(files, wantFiles) {
				t.Fatalf("files %v, want %v", files, wantFiles)
			}

			extracted := t.TempDir()
			runCommand(t, ".", "dpkg-deb", "--extract", path, extracted)
			schema, err := os.ReadFile(filepath.Join(extracted, "usr", "share", "apothikarios", "config.schema.json"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(schema, config.Schema()) {
				t.Fatal("the packaged schema is not the one embedded in the executable")
			}

			for file, shell := range scripts {
				var want bytes.Buffer
				if err := cli.WriteCompletionScript(shell, &want); err != nil {
					t.Fatal(err)
				}
				if got, err := os.ReadFile(filepath.Join(extracted, file)); err != nil || !bytes.Equal(got, want.Bytes()) {
					t.Fatalf("%s is not the completion script of %s, error %v", file, shell, err)
				}
			}

			executable := filepath.Join(extracted, "usr", "bin", "apothikarios")
			binary, err := elf.Open(executable)
			if err != nil {
				t.Fatal(err)
			}
			defer binary.Close()
			if binary.Machine != machine {
				t.Fatalf("the executable is built for %v, want %v", binary.Machine, machine)
			}
			if architecture == runtime.GOARCH {
				if output := runCommand(t, ".", executable, "--version"); output != "apothikarios "+version {
					t.Fatalf("--version printed %q", output)
				}
			}

			changelog := readGzip(t, filepath.Join(extracted, "usr", "share", "doc", "apothikarios", "changelog.Debian.gz"))
			for _, text := range []string{"apothikarios (0.1.1)", "Depend on bash-completion", "apothikarios (0.1.0)", "First release"} {
				if !strings.Contains(changelog, text) {
					t.Fatalf("the changelog does not have %q:\n%s", text, changelog)
				}
			}
		})
	}
}

// TestMakefilePackageNeedsVersion checks that make package refuses to build
// a package without a version, which nfpm would otherwise write empty.
//
// This test was written by an AI agent (Claude).
func TestMakefilePackageNeedsVersion(t *testing.T) {
	output, err := exec.Command("make", "-C", repositoryRoot(t), "package", "BUILD_DIR="+t.TempDir(), "VERSION=").CombinedOutput()
	if err == nil || !strings.Contains(string(output), "the version cannot be computed") {
		t.Fatalf("output %q, error %v", output, err)
	}
}
