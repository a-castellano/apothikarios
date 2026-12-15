//go:build integration_tests || unit_tests || cli_tests || cli_unit_tests || packaging_tests || packaging_unit_tests || docs_tests

package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// repositoryRoot returns the absolute path of the root of the repository.
//
// This function was written by an AI agent (Claude).
func repositoryRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// runCommand runs a command in a directory and returns its standard output
// without the final newline, failing the test when it fails.
//
// This function was written by an AI agent (Claude).
func runCommand(t *testing.T, directory string, name string, args ...string) string {
	t.Helper()
	command := exec.Command(name, args...)
	command.Dir = directory
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSuffix(string(output), "\n")
}
