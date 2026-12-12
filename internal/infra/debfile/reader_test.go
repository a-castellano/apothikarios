//go:build integration_tests || unit_tests || debfile_tests || debfile_unit_tests

package debfile

import (
	"bufio"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/a-castellano/apothikarios/internal/domain"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// testdataDirectory is where development/testdata/download.sh leaves the
// test data, from the directory of this package.
const testdataDirectory = "../../../development/.testdata/v1/deb"

// sumsFile is the SHA256 of every file of the test data.
const sumsFile = "../../../development/testdata/SHA256SUMS"

// testdata returns the path of a file of the test data, and stops the test
// with a hint when the test data has not been downloaded.
//
// This function was written by an AI agent (Claude).
func testdata(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(testdataDirectory, name)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the test data is missing (%v): download it with podman compose -f development/docker-compose.yml run --rm testdata", err)
	}
	return path
}

// expectedSums returns the SHA256 of each file of the test data, by name,
// from the SHA256SUMS of the repository.
//
// This function was written by an AI agent (Claude).
func expectedSums(t *testing.T) map[string]string {
	t.Helper()
	file, err := os.Open(sumsFile)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	sums := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		sum, path, found := strings.Cut(scanner.Text(), "  ")
		if found {
			sums[filepath.Base(path)] = sum
		}
	}
	return sums
}

// copyFile copies a file, creating the directories of the copy.
//
// This function was written by an AI agent (Claude).
func copyFile(t *testing.T, from, to string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	source, err := os.Open(from)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	target, err := os.Create(to)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(target, source); err != nil {
		t.Fatal(err)
	}
	if err := target.Close(); err != nil {
		t.Fatal(err)
	}
}

// identity is what is read from a package file, without its path and its
// SHA256.
//
// This type was written by an AI agent (Claude).
type identity struct {
	// name is the package name.
	name string
	// version is the package version.
	version string
	// architecture is the package architecture.
	architecture string
}

// identityOf returns the identity of a package file.
//
// This function was written by an AI agent (Claude).
func identityOf(file domain.PackageFile) identity {
	return identity{file.Name, file.Version, file.Architecture}
}

// TestReadTestData checks the name, the version, the architecture and the
// SHA256 of every package of the test data, whose control archives are
// compressed with gzip, xz and zstd and which include a real package of
// Ubuntu, and that the files that are not packages, without a control file
// or cut are each reported as an error of that file while the others are
// still read.
//
// This test was written by an AI agent (Claude).
func TestReadTestData(t *testing.T) {
	testdata(t, "valid-gzip.deb")
	files, failed, err := NewReader().ReadPackageFiles(context.Background(), testdataDirectory)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]identity{
		"conflict-a.deb":        {"apothikarios-test-conflict", "1.0.0", "amd64"},
		"conflict-b.deb":        {"apothikarios-test-conflict", "1.0.0", "amd64"},
		"hello-1.0.0.deb":       {"apothikarios-test-hello", "1.0.0", "all"},
		"hello-1.1.0.deb":       {"apothikarios-test-hello", "1.1.0", "all"},
		"real-ubuntu-hello.deb": {"hello", "2.10-5build1", "amd64"},
		"valid-gzip.deb":        {"apothikarios-test-gzip", "1.0.0", "amd64"},
		"valid-xz.deb":          {"apothikarios-test-xz", "1.0.0", "arm64"},
		"valid-zstd.deb":        {"apothikarios-test-zstd", "1.0.0", "all"},
	}
	sums := expectedSums(t)
	if len(files) != len(want) {
		t.Fatalf("read %d packages, want %d: %+v", len(files), len(want), files)
	}
	for _, file := range files {
		name := filepath.Base(file.Path)
		if identityOf(file) != want[name] {
			t.Fatalf("%s: got %+v, want %+v", name, identityOf(file), want[name])
		}
		if file.SHA256 != sums[name] {
			t.Fatalf("%s: SHA256 %s, want %s", name, file.SHA256, sums[name])
		}
		if file.Path != filepath.Join(testdataDirectory, name) {
			t.Fatalf("path %s", file.Path)
		}
	}

	wantFailed := map[string]error{
		"no-control.deb":    ErrNoControl,
		"not-a-package.deb": ErrNotPackage,
		"truncated.deb":     ErrInvalidControl,
	}
	if len(failed) != len(wantFailed) {
		t.Fatalf("failed: %+v", failed)
	}
	for _, failure := range failed {
		name := filepath.Base(failure.Path)
		if !errors.Is(failure.Err, wantFailed[name]) {
			t.Fatalf("%s: got %v, want %v", name, failure.Err, wantFailed[name])
		}
	}
}

// TestSamePackageDifferentContent checks that two files with the same name,
// version and architecture and a different content have different SHA256
// (REQ-041).
//
// This test was written by an AI agent (Claude).
func TestSamePackageDifferentContent(t *testing.T) {
	directory := t.TempDir()
	copyFile(t, testdata(t, "conflict-a.deb"), filepath.Join(directory, "conflict-a.deb"))
	copyFile(t, testdata(t, "conflict-b.deb"), filepath.Join(directory, "conflict-b.deb"))
	files, failed, err := NewReader().ReadPackageFiles(context.Background(), directory)
	if err != nil || len(failed) != 0 || len(files) != 2 {
		t.Fatalf("got %+v, %+v, %v", files, failed, err)
	}
	if identityOf(files[0]) != identityOf(files[1]) || files[0].SHA256 == files[1].SHA256 {
		t.Fatalf("got %+v", files)
	}
}

// TestIdentifiedByContents checks that a package is identified by what it
// holds, whatever the name of its file.
//
// This test was written by an AI agent (Claude).
func TestIdentifiedByContents(t *testing.T) {
	directory := t.TempDir()
	copyFile(t, testdata(t, "valid-gzip.deb"), filepath.Join(directory, "apothikarios-test-xz_9.9.9_arm64.deb"))
	copyFile(t, testdata(t, "valid-xz.deb"), filepath.Join(directory, "valid-gzip.deb"))
	files, _, err := NewReader().ReadPackageFiles(context.Background(), directory)
	if err != nil || len(files) != 2 {
		t.Fatalf("got %+v, %v", files, err)
	}
	if got := identityOf(files[0]); got != (identity{"apothikarios-test-gzip", "1.0.0", "amd64"}) {
		t.Fatalf("misleading name: got %+v", got)
	}
	if got := identityOf(files[1]); got != (identity{"apothikarios-test-xz", "1.0.0", "arm64"}) {
		t.Fatalf("name of another package: got %+v", got)
	}
}

// TestDirectoryTree checks that the .deb files of nested subdirectories are
// found, that files that are not .deb files are ignored, including names
// that end in .DEB and named pipes, that a symbolic link to a .deb file is
// read and a symbolic link to a directory is not followed, that a link that
// points nowhere is an error of that file, and that the directory itself
// may be a symbolic link.
//
// This test was written by an AI agent (Claude).
func TestDirectoryTree(t *testing.T) {
	root := filepath.Join(t.TempDir(), "packages")
	outside := t.TempDir()
	copyFile(t, testdata(t, "valid-gzip.deb"), filepath.Join(root, "valid-gzip.deb"))
	copyFile(t, testdata(t, "valid-xz.deb"), filepath.Join(root, "one", "two", "three", "valid-xz.deb"))
	copyFile(t, testdata(t, "hello-1.1.0.deb"), filepath.Join(root, "dir.deb", "hello-1.1.0.deb"))
	copyFile(t, testdata(t, "valid-gzip.deb"), filepath.Join(root, "one", "package.DEB"))
	copyFile(t, testdata(t, "valid-gzip.deb"), filepath.Join(root, "one", "package.deb.orig"))
	copyFile(t, testdata(t, "valid-zstd.deb"), filepath.Join(outside, "valid-zstd.deb"))
	copyFile(t, testdata(t, "hello-1.0.0.deb"), filepath.Join(outside, "directory", "hello-1.0.0.deb"))
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("not a package\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	links := map[string]string{
		filepath.Join(root, "one", "two", "link.deb"): filepath.Join(outside, "valid-zstd.deb"),
		filepath.Join(root, "linked-directory"):       filepath.Join(outside, "directory"),
		filepath.Join(root, "linked-directory.deb"):   filepath.Join(outside, "directory"),
		filepath.Join(root, "broken.deb"):             filepath.Join(outside, "missing.deb"),
	}
	for link, target := range links {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	if err := syscall.Mkfifo(filepath.Join(root, "pipe.deb"), 0o644); err != nil {
		t.Fatal(err)
	}
	linkedRoot := filepath.Join(t.TempDir(), "linked-root")
	if err := os.Symlink(root, linkedRoot); err != nil {
		t.Fatal(err)
	}

	for _, directory := range []string{root, linkedRoot} {
		files, failed, err := NewReader().ReadPackageFiles(context.Background(), directory)
		if err != nil {
			t.Fatal(err)
		}
		var paths []string
		for _, file := range files {
			paths = append(paths, file.Path)
		}
		want := []string{
			filepath.Join(directory, "dir.deb", "hello-1.1.0.deb"),
			filepath.Join(directory, "one", "two", "link.deb"),
			filepath.Join(directory, "one", "two", "three", "valid-xz.deb"),
			filepath.Join(directory, "valid-gzip.deb"),
		}
		if !reflect.DeepEqual(paths, want) {
			t.Fatalf("got\n%v\nwant\n%v", paths, want)
		}
		if files[1].Name != "apothikarios-test-zstd" {
			t.Fatalf("link: got %+v", files[1])
		}
		if len(failed) != 1 || failed[0].Path != filepath.Join(directory, "broken.deb") || !errors.Is(failed[0].Err, fs.ErrNotExist) {
			t.Fatalf("failed: %+v", failed)
		}
	}
}

// TestDirectoryErrors checks that a package directory that does not exist,
// that is a file, or whose reading is cancelled, is an error of the whole
// directory.
//
// This test was written by an AI agent (Claude).
func TestDirectoryErrors(t *testing.T) {
	reader := NewReader()
	missing := filepath.Join(t.TempDir(), "missing")
	if _, _, err := reader.ReadPackageFiles(context.Background(), missing); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing: got %v", err)
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := reader.ReadPackageFiles(context.Background(), file); !errors.Is(err, ErrNotDirectory) {
		t.Fatalf("file: got %v", err)
	}

	directory := t.TempDir()
	copyFile(t, testdata(t, "valid-gzip.deb"), filepath.Join(directory, "valid-gzip.deb"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	files, failed, err := reader.ReadPackageFiles(ctx, directory)
	if !errors.Is(err, context.Canceled) || files != nil || failed != nil {
		t.Fatalf("cancelled: got %+v, %+v, %v", files, failed, err)
	}
}

// unreadableVariable tells the test binary, run again as another user by
// TestUnreadableSubdirectory, to run the check.
const unreadableVariable = "APOTHIKARIOS_TEST_UNREADABLE_SUBDIRECTORY"

// nobody is the user and group ID that TestUnreadableSubdirectory uses when
// the tests run as root.
const nobody = 65534

// checkUnreadableSubdirectory checks that a subdirectory that cannot be
// read is an error of the whole directory, and that nothing else is
// returned. It needs a user other than root, who can read anything.
//
// This function was written by an AI agent (Claude).
func checkUnreadableSubdirectory(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.deb"), []byte("not a package\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(root, "locked")
	if err := os.Mkdir(locked, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	files, failed, err := NewReader().ReadPackageFiles(context.Background(), root)
	if !errors.Is(err, fs.ErrPermission) || !strings.Contains(err.Error(), locked) || files != nil || failed != nil {
		t.Fatalf("got %+v, %+v, %v", files, failed, err)
	}
}

// TestUnreadableSubdirectory checks that a subdirectory that cannot be read
// is an error of the whole directory. Root can read any directory, so when
// the tests run as root, as they do in the development container, the test
// binary runs the check again as the user nobody.
//
// This test was written by an AI agent (Claude).
func TestUnreadableSubdirectory(t *testing.T) {
	if os.Geteuid() != 0 {
		checkUnreadableSubdirectory(t)
		return
	}
	directory, err := os.MkdirTemp("", "apothikarios-unreadable-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	if err := os.Chmod(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(directory, "debfile.test")
	copyFile(t, os.Args[0], binary)
	if err := os.Chmod(binary, 0o755); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(binary, "-test.run=^TestUnreadableSubdirectoryAsAnotherUser$", "-test.v", "-test.count=1")
	command.Dir = directory
	command.Env = append(os.Environ(), unreadableVariable+"=1")
	command.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: nobody, Gid: nobody}}
	output, err := command.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "--- PASS: TestUnreadableSubdirectoryAsAnotherUser") {
		t.Fatalf("the check as user %d failed: %v\n%s", nobody, err, output)
	}
}

// TestUnreadableSubdirectoryAsAnotherUser is the half of
// TestUnreadableSubdirectory that runs as the user nobody: it only runs when
// that test starts it.
//
// This test was written by an AI agent (Claude).
func TestUnreadableSubdirectoryAsAnotherUser(t *testing.T) {
	if _, found := os.LookupEnv(unreadableVariable); !found {
		t.Skip("only run by TestUnreadableSubdirectory")
	}
	checkUnreadableSubdirectory(t)
}

// TestSpanConventions checks the tracing conventions of the project: a span
// for the directory and one for each file, from the tracer of the package,
// named after the operation, with the operation attribute equal to the span
// name; the error of a file is recorded once, in its span, without failing
// the span of the directory, and the error of the directory is recorded in
// the span of the directory.
//
// This test was written by an AI agent (Claude).
func TestSpanConventions(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	directory := t.TempDir()
	copyFile(t, testdata(t, "valid-gzip.deb"), filepath.Join(directory, "a.deb"))
	copyFile(t, testdata(t, "not-a-package.deb"), filepath.Join(directory, "b.deb"))
	missing := filepath.Join(directory, "missing")
	_, _, _ = NewReader().ReadPackageFiles(context.Background(), directory)
	_, _, _ = NewReader().ReadPackageFiles(context.Background(), missing)

	wants := []expectedSpan{
		{"readPackageFile", attributeFilePath, filepath.Join(directory, "a.deb"), false},
		{"readPackageFile", attributeFilePath, filepath.Join(directory, "b.deb"), true},
		{"Reader.ReadPackageFiles", attributeFileDirectory, directory, false},
		{"Reader.ReadPackageFiles", attributeFileDirectory, missing, true},
	}
	spans := recorder.Ended()
	if len(spans) != len(wants) {
		t.Fatalf("got %d spans, want %d", len(spans), len(wants))
	}
	for i, want := range wants {
		checkSpan(t, spans[i], want)
	}
	if counts := attributesOf(spans[2]); counts[attributeDebFiles].AsInt64() != 1 || counts[attributeDebFailedFiles].AsInt64() != 1 {
		t.Fatalf("counts: %v", counts)
	}
}

// expectedSpan is a span that TestSpanConventions expects.
//
// This type was written by an AI agent (Claude).
type expectedSpan struct {
	// name is the name of the span.
	name string
	// key is the attribute of the path that the span carries.
	key attribute.Key
	// value is the path.
	value string
	// failed says whether the span has the error status and one event.
	failed bool
}

// checkSpan checks a span against what is expected of it.
//
// This function was written by an AI agent (Claude).
func checkSpan(t *testing.T, span sdktrace.ReadOnlySpan, want expectedSpan) {
	t.Helper()
	values := attributesOf(span)
	if span.Name() != want.name || span.InstrumentationScope().Name != tracerName {
		t.Fatalf("got %s from %s, want %s", span.Name(), span.InstrumentationScope().Name, want.name)
	}
	if values[attributeOperation].AsString() != want.name || values[want.key].AsString() != want.value {
		t.Fatalf("%s: attributes %v", want.name, values)
	}
	failed := span.Status().Code == codes.Error
	if failed != want.failed || (failed && len(span.Events()) != 1) || (!failed && len(span.Events()) != 0) {
		t.Fatalf("%s: status %v, %d events", want.name, span.Status(), len(span.Events()))
	}
}

// attributesOf returns the attributes of a span as a map.
//
// This function was written by an AI agent (Claude).
func attributesOf(span sdktrace.ReadOnlySpan) map[attribute.Key]attribute.Value {
	values := make(map[attribute.Key]attribute.Value)
	for _, kv := range span.Attributes() {
		values[kv.Key] = kv.Value
	}
	return values
}
