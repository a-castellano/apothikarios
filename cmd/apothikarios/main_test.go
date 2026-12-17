//go:build integration_tests || unit_tests || cli_tests || cli_unit_tests

package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-castellano/apothikarios/internal/cli"
)

// validConfiguration is a configuration that passes every check.
var validConfiguration = filepath.Join("..", "..", "internal", "infra", "config", "testdata", "full.yaml")

// clearTelemetryEnvironment leaves the variables of the logs and the
// telemetry as a user who sets none of them has them, until the test ends.
//
// This function was written by an AI agent (Claude).
func clearTelemetryEnvironment(t *testing.T) {
	t.Helper()
	for _, variable := range []string{"APP_NAME", "SLOG_LEVEL", "SLOG_FORMAT", "SLOG_ADD_SOURCE", "ENABLE_TELEMETRY", "OTEL_EXPORTER_OTLP_ENDPOINT", "OTEL_SERVICE_NAME", "OTEL_RESOURCE_ATTRIBUTES"} {
		t.Setenv(variable, "")
		if err := os.Unsetenv(variable); err != nil {
			t.Fatal(err)
		}
	}
}

// runCaptured runs run with the arguments and /dev/null as the standard
// input, as a systemd service has it, and returns its exit code, its
// standard output and its standard error.
//
// This function was written by an AI agent (Claude).
func runCaptured(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	stdin, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	output := make(chan string)
	go func() {
		text, _ := io.ReadAll(reader)
		output <- string(text)
	}()
	stdout := os.Stdout
	os.Stdout = writer
	var stderr bytes.Buffer
	code := run(t.Context(), args, stdin, &stderr)
	os.Stdout = stdout
	_ = writer.Close()
	return code, <-output, stderr.String()
}

// TestRunWithoutTelemetry checks that the executable starts and runs a
// command when the telemetry cannot be set up: the failure is logged at the
// error level, and the command prints its result and exits as usual.
//
// This test was written by an AI agent (Claude).
func TestRunWithoutTelemetry(t *testing.T) {
	clearTelemetryEnvironment(t)
	t.Setenv("OTEL_SERVICE_NAME", "rejected-by-go-types")
	code, stdout, _ := runCaptured(t, "config", "check", "--config", validConfiguration)
	if code != cli.ExitOK || !strings.Contains(stdout, `"msg":"telemetry configuration is not valid"`) || !strings.Contains(stdout, "configuration "+validConfiguration+" is valid\n") {
		t.Fatalf("exit code %d, output %s", code, stdout)
	}
}

// TestRunWithTelemetry checks that the executable sets up the telemetry
// when it is enabled, runs the command and shuts the telemetry down, and
// that a shutdown that cannot reach the exporter is only logged.
//
// This test was written by an AI agent (Claude).
func TestRunWithTelemetry(t *testing.T) {
	clearTelemetryEnvironment(t)
	t.Setenv("ENABLE_TELEMETRY", "true")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:1")
	code, stdout, _ := runCaptured(t, "config", "check", "--config", validConfiguration)
	if code != cli.ExitOK || !strings.Contains(stdout, "configuration "+validConfiguration+" is valid\n") {
		t.Fatalf("exit code %d, output %s", code, stdout)
	}
}

// TestDefaultAppName checks that APP_NAME is apothikarios when it is not
// set, so that the executable starts from a terminal and from the systemd
// service, and that a value the user sets is kept (settled by the developer
// for the command line milestone). With the default level, the command
// prints only its result.
//
// This test was written by an AI agent (Claude).
func TestDefaultAppName(t *testing.T) {
	clearTelemetryEnvironment(t)
	code, stdout, _ := runCaptured(t, "config", "check", "--config", validConfiguration)
	if code != cli.ExitOK || os.Getenv(appNameVariable) != defaultAppName || stdout != "configuration "+validConfiguration+" is valid\n" {
		t.Fatalf("exit code %d, APP_NAME %q, output %q", code, os.Getenv(appNameVariable), stdout)
	}
	clearTelemetryEnvironment(t)
	t.Setenv(appNameVariable, "repository-manager")
	code, stdout, _ = runCaptured(t, "config", "check", "--config", "/nonexistent/config.yaml")
	if code != cli.ExitNotStarted || !strings.Contains(stdout, `"app":"repository-manager"`) {
		t.Fatalf("exit code %d, output %s", code, stdout)
	}
}

// TestInvalidLogConfiguration checks that a log configuration that is not
// valid stops the command with 1 and is reported on the standard error.
//
// This test was written by an AI agent (Claude).
func TestInvalidLogConfiguration(t *testing.T) {
	clearTelemetryEnvironment(t)
	t.Setenv("SLOG_LEVEL", "Loud")
	code, stdout, stderr := runCaptured(t, "config", "check")
	if code != cli.ExitNotStarted || stdout != "" || !strings.Contains(stderr, "the log configuration is not valid") {
		t.Fatalf("exit code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// build builds the executable with the given arguments of go build and
// returns its path.
//
// This function was written by an AI agent (Claude).
func build(t *testing.T, args ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "apothikarios")
	command := exec.Command("go", append(append([]string{"build"}, args...), "-o", path, ".")...)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
	return path
}

// TestVersionInjected checks that --version prints the version injected at
// build time with -ldflags, which is how the Makefile and the CI build the
// executable.
//
// This test was written by an AI agent (Claude).
func TestVersionInjected(t *testing.T) {
	executable := build(t, "-ldflags", "-X main.version=9.8.7-test")
	output, err := exec.Command(executable, "--version").Output()
	if err != nil || string(output) != "apothikarios 9.8.7-test\n" {
		t.Fatalf("output %q, error %v", output, err)
	}
}

// TestMakefileBuild checks that make build builds the executable with the
// version that packaging/version.sh gives for the working tree, from its Git
// tags (packaging milestone).
//
// This test was written by an AI agent (Claude); the version of
// packaging/version.sh replaced the one of git describe in the packaging
// milestone.
func TestMakefileBuild(t *testing.T) {
	root := repositoryRoot(t)
	version := runCommand(t, root, filepath.Join(root, "packaging", "version.sh"))
	directory := t.TempDir()
	if output, err := exec.Command("make", "-C", root, "build", "BUILD_DIR="+directory).CombinedOutput(); err != nil {
		t.Fatalf("make build: %v\n%s", err, output)
	}
	output, err := exec.Command(filepath.Join(directory, "apothikarios"), "--version").Output()
	want := "apothikarios " + version + "\n"
	if err != nil || string(output) != want {
		t.Fatalf("output %q, want %q, error %v", output, want, err)
	}
}

// TestExecutableWithoutTelemetry checks, on the built executable, that it
// starts and runs a command when the telemetry cannot be set up, from
// /dev/null as a systemd service runs it.
//
// This test was written by an AI agent (Claude).
func TestExecutableWithoutTelemetry(t *testing.T) {
	executable := build(t)
	command := exec.Command(executable, "config", "check", "--config", validConfiguration)
	command.Env = append(os.Environ(), "OTEL_SERVICE_NAME=rejected-by-go-types")
	output, err := command.Output()
	if err != nil || !strings.Contains(string(output), "telemetry configuration is not valid") || !strings.Contains(string(output), "is valid\n") {
		t.Fatalf("output %s, error %v", output, err)
	}
}

// TestCompletionWithoutLogsOrTelemetry checks that a request of the
// completion scripts prints nothing but the suggestions, whatever the
// variables of the logs say, even when they are not valid, and that it does
// not start the telemetry when it is enabled: nothing reaches its server
// (decision 0014).
//
// This test was written by an AI agent (Claude).
func TestCompletionWithoutLogsOrTelemetry(t *testing.T) {
	var requests atomic.Int32
	collector := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	defer collector.Close()
	environments := map[string]map[string]string{
		"debug logs":        {"SLOG_LEVEL": "Debug"},
		"invalid logs":      {"SLOG_LEVEL": "Loud"},
		"telemetry":         {"ENABLE_TELEMETRY": "true", "OTEL_EXPORTER_OTLP_ENDPOINT": collector.URL},
		"invalid telemetry": {"OTEL_SERVICE_NAME": "rejected-by-go-types"},
	}
	for name, variables := range environments {
		t.Run(name, func(t *testing.T) {
			clearTelemetryEnvironment(t)
			for variable, value := range variables {
				t.Setenv(variable, value)
			}
			code, stdout, stderr := runCaptured(t, "__complete", "--config", validConfiguration, "mirror", "inspect", "")
			if code != cli.ExitOK || stdout != "nodejs\nresolute\n:4\n" || strings.Contains(stderr, "not valid") {
				t.Fatalf("exit code %d, stdout %q, stderr %q", code, stdout, stderr)
			}
			code, stdout, _ = runCaptured(t, "__complete", "--config", "/nonexistent/config.yaml", "mirror", "inspect", "")
			if code != cli.ExitOK || stdout != ":4\n" {
				t.Fatalf("without a configuration: exit code %d, stdout %q", code, stdout)
			}
		})
	}
	if requests.Load() != 0 {
		t.Fatalf("%d requests reached the telemetry server", requests.Load())
	}
}
