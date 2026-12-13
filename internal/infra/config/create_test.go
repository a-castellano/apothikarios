//go:build integration_tests || unit_tests || config_tests || config_unit_tests

package config

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestSchemaLineURL checks that the schema line of a binary built from a tag,
// whose version is the version of the package without the v of the tag,
// points to v<version>.schema.json, the name of the tag, and that of any
// other binary to dev.schema.json (packaging milestone).
//
// This test was written by an AI agent (Claude).
func TestSchemaLineURL(t *testing.T) {
	cases := map[string]string{
		"1.2.0":                                 "https://apothikarios.windmaker.net/v1.2.0.schema.json",
		"0.1.0-rc1":                             "https://apothikarios.windmaker.net/v0.1.0-rc1.schema.json",
		"v1.2.0":                                "https://apothikarios.windmaker.net/v1.2.0.schema.json",
		"":                                      "https://apothikarios.windmaker.net/dev.schema.json",
		"dev":                                   "https://apothikarios.windmaker.net/dev.schema.json",
		"1.2.0+git3.abc1234":                    "https://apothikarios.windmaker.net/dev.schema.json",
		"1.2.0+git3.abc1234.dirty":              "https://apothikarios.windmaker.net/dev.schema.json",
		"1.2.0+git0.abc1234.dirty":              "https://apothikarios.windmaker.net/dev.schema.json",
		"0.0.0~git20261213120000.abc1234":       "https://apothikarios.windmaker.net/dev.schema.json",
		"0.0.0~git20261213120000.abc1234.dirty": "https://apothikarios.windmaker.net/dev.schema.json",
	}
	for version, want := range cases {
		if got := SchemaLineURL(version); got != want {
			t.Fatalf("version %q: got %s, want %s", version, got, want)
		}
	}
}

// TestCreateWritesSchemaLineAndCommentedExample checks that the file that
// config init creates has the schema line first, followed by the example
// configuration entirely commented out, for a tagged and an untagged
// binary.
//
// This test was written by an AI agent (Claude).
func TestCreateWritesSchemaLineAndCommentedExample(t *testing.T) {
	for version, line := range map[string]string{
		"1.2.0": "# yaml-language-server: $schema=https://apothikarios.windmaker.net/v1.2.0.schema.json",
		"":      "# yaml-language-server: $schema=https://apothikarios.windmaker.net/dev.schema.json",
	} {
		path := filepath.Join(t.TempDir(), FileName)
		if err := Create(context.Background(), path, version); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
		if lines[0] != line {
			t.Fatalf("first line: got %q, want %q", lines[0], line)
		}
		for number, current := range lines[1:] {
			if current != "" && !strings.HasPrefix(current, "#") {
				t.Fatalf("line %d is not commented out: %q", number+2, current)
			}
		}
		if !strings.Contains(string(text), "# api:\n#   url:") {
			t.Fatalf("the example is not in the file:\n%s", text)
		}

		// Read as it is, the file is a configuration without anything: only
		// comments, which fails the schema because api is required.
		var schemaErr *SchemaError
		if _, err := read(path); !errors.As(err, &schemaErr) {
			t.Fatalf("got %v, want the schema error of an empty configuration", err)
		}
	}
}

// uncomment removes the comment mark that commentOut adds to the lines of a
// text that were not comments in the example.
//
// This function was written by an AI agent (Claude).
func uncomment(text string) string {
	exampleLines := strings.Split(strings.TrimSuffix(example, "\n"), "\n")
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	for i, line := range lines {
		if i < len(exampleLines) && !strings.HasPrefix(exampleLines[i], "#") {
			lines[i] = strings.TrimPrefix(line, "# ")
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// TestExampleConfigurationIsValid checks that the example configuration
// that config init writes, once uncommented, passes the schema and the
// configuration checks, and has the API and one resource of each kind.
//
// This test was written by an AI agent (Claude).
func TestExampleConfigurationIsValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := Create(context.Background(), path, "1.0.0"); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	header, body, _ := strings.Cut(string(text), "\n\n")
	uncommented := uncomment(body)
	if uncommented != example {
		t.Fatalf("uncommented, the file is not the example:\n%s", uncommented)
	}

	configuration, err := readText(t, header+"\n\n"+uncommented)
	if err != nil {
		t.Fatalf("the example does not pass the schema: %v", err)
	}
	if err := domain.CheckConfiguration(context.Background(), configuration); err != nil {
		t.Fatalf("the example does not pass the checks: %v", err)
	}
	resources := configuration.Resources
	if configuration.API.URL == "" || len(resources.LocalRepos) != 1 || len(resources.Mirrors) != 1 || len(resources.Merges) != 1 || len(resources.Publications) != 1 {
		t.Fatalf("the example lacks the API or a resource of some kind: %+v", configuration)
	}
}

// mode returns the permission bits of a file or a directory.
//
// This function was written by an AI agent (Claude).
func mode(t *testing.T, path string) fs.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

// TestCreateModes checks that creating the file creates the missing
// directories with mode 0700 and the file with mode 0600, whatever the
// umask, and leaves the existing directories as they were (decision 0006).
//
// This test was written by an AI agent (Claude).
func TestCreateModes(t *testing.T) {
	for _, umask := range []int{0o022, 0o377} {
		base := t.TempDir()
		if err := os.Chmod(base, 0o755); err != nil {
			t.Fatal(err)
		}
		existing := filepath.Join(base, "existing")
		if err := os.Mkdir(existing, 0o751); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(existing, 0o751); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(existing, "new", "apothikarios", FileName)

		previous := syscall.Umask(umask)
		err := Create(context.Background(), path, "")
		syscall.Umask(previous)
		if err != nil {
			t.Fatalf("umask %o: unexpected error: %v", umask, err)
		}

		for directory, want := range map[string]fs.FileMode{
			base:                           0o755,
			existing:                       0o751,
			filepath.Join(existing, "new"): 0o700,
			filepath.Dir(path):             0o700,
		} {
			if got := mode(t, directory); got != want {
				t.Fatalf("umask %o: directory %s has mode %o, want %o", umask, directory, got, want)
			}
		}
		if got := mode(t, path); got != 0o600 {
			t.Fatalf("umask %o: the file has mode %o, want 600", umask, got)
		}
	}
}

// TestCreateNeverOverwrites checks that creating the file where one already
// exists is an error and leaves the file as it was (decision 0004).
//
// This test was written by an AI agent (Claude).
func TestCreateNeverOverwrites(t *testing.T) {
	path := writeFile(t, minimalConfiguration)
	if err := Create(context.Background(), path, ""); !errors.Is(err, ErrExists) {
		t.Fatalf("got %v, want ErrExists", err)
	}
	text, err := os.ReadFile(path)
	if err != nil || string(text) != minimalConfiguration {
		t.Fatalf("the file changed: %q, %v", text, err)
	}
}

// TestCreateErrors checks the errors of a directory that cannot be created
// or checked, and of a file that cannot be created.
//
// This test was written by an AI agent (Claude).
func TestCreateErrors(t *testing.T) {
	file := writeFile(t, minimalConfiguration)
	cases := map[string]string{
		"a parent is a file":         filepath.Join(file, "apothikarios", FileName),
		"a name too long":            filepath.Join(t.TempDir(), strings.Repeat("a", 300)),
		"a missing parent of a file": filepath.Join(file, FileName),
	}
	for name, path := range cases {
		t.Run(name, func(t *testing.T) {
			if err := Create(context.Background(), path, ""); err == nil || errors.Is(err, ErrExists) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

// TestWriteNewFileErrors checks that writing a file that is already closed
// reports the errors.
//
// This test was written by an AI agent (Claude).
func TestWriteNewFileErrors(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), FileName))
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := writeNewFile(file, "text"); err == nil {
		t.Fatal("expected an error")
	}
}

// TestCreator checks that the creator writes the configuration file at its
// path, with the schema line of its version, and never overwrites it.
//
// This test was written by an AI agent (Claude).
func TestCreator(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apothikarios", "config.yaml")
	creator := NewCreator(path, "1.2.0")
	if err := creator.CreateConfiguration(t.Context()); err != nil {
		t.Fatalf("creating the configuration: %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the configuration: %v", err)
	}
	if !strings.Contains(string(content), SchemaLineURL("1.2.0")) {
		t.Errorf("the file has no schema line of its version:\n%s", content)
	}
	if err := creator.CreateConfiguration(t.Context()); !errors.Is(err, ErrExists) {
		t.Errorf("creating it again: got %v, want ErrExists", err)
	}
}
