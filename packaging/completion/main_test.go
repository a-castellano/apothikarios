//go:build integration_tests || unit_tests || packaging_tests || packaging_unit_tests

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a-castellano/apothikarios/internal/cli"
)

// TestRun checks that the program creates the directory and writes the
// script of each shell, readable by everyone, with the name that its shell
// looks for (decision 0014).
//
// This test was written by an AI agent (Claude).
func TestRun(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "package", "completion")
	var stderr bytes.Buffer
	if code := run([]string{directory}, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit code %d, stderr %s", code, stderr.String())
	}
	entries, err := os.ReadDir(directory)
	if err != nil || len(entries) != 3 {
		t.Fatalf("entries %v, error %v", entries, err)
	}
	for shell, name := range map[cli.Shell]string{cli.Bash: "apothikarios", cli.Zsh: "_apothikarios", cli.Fish: "apothikarios.fish"} {
		var want bytes.Buffer
		if err := cli.WriteCompletionScript(shell, &want); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(directory, name)
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want.Bytes()) {
			t.Fatalf("%s: the script is not the one of the shell, error %v", shell, err)
		}
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != scriptMode {
			t.Fatalf("%s: info %v, error %v", shell, info, err)
		}
	}
}

// TestRunFailures checks the usage error without exactly one directory, and
// the error of a directory or a script that cannot be written.
//
// This test was written by an AI agent (Claude).
func TestRunFailures(t *testing.T) {
	for _, args := range [][]string{nil, {"one", "two"}} {
		var stderr bytes.Buffer
		if code := run(args, &stderr); code != 2 || !strings.HasPrefix(stderr.String(), "usage:") {
			t.Fatalf("%q: exit code %d, stderr %q", args, code, stderr.String())
		}
	}

	// A file where the directory should be.
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// Directories with the names of the scripts.
	occupied := t.TempDir()
	for _, name := range scriptFiles {
		if err := os.Mkdir(filepath.Join(occupied, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, directory := range []string{file, occupied} {
		var stderr bytes.Buffer
		if code := run([]string{directory}, &stderr); code != 1 || !strings.Contains(stderr.String(), "cannot be written") {
			t.Fatalf("%s: exit code %d, stderr %q", directory, code, stderr.String())
		}
	}
}
