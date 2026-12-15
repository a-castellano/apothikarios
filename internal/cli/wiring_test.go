//go:build integration_tests || unit_tests || cli_tests || cli_unit_tests

package cli

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	logger "github.com/a-castellano/go-services/infra/logger"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
)

// testEnvironment returns the environment of a user other than root whose
// home and XDG directories are in a temporary directory, with the given
// variables.
//
// This function was written by an AI agent (Claude).
func testEnvironment(t *testing.T, variables ...string) userdirs.Environment {
	t.Helper()
	home := t.TempDir()
	values := map[string]string{"XDG_CONFIG_HOME": filepath.Join(home, "config"), "XDG_STATE_HOME": filepath.Join(home, "state")}
	for i := 0; i+1 < len(variables); i += 2 {
		values[variables[i]] = variables[i+1]
	}
	return userdirs.Environment{
		LookupEnv: func(key string) (string, bool) {
			value, found := values[key]
			return value, found
		},
		HomeDir: func() (string, error) { return home, nil },
	}
}

// homelessEnvironment returns the environment of a user without a home
// directory or XDG variables, where nothing can be located.
//
// This function was written by an AI agent (Claude).
func homelessEnvironment() userdirs.Environment {
	return userdirs.Environment{
		LookupEnv: func(string) (string, bool) { return "", false },
		HomeDir:   func() (string, error) { return "", errors.New("no home directory") },
	}
}

// captureContext returns a context whose logger writes records from the
// info level, the default one, as JSON to the given writer.
//
// This function was written by an AI agent (Claude).
func captureContext(t *testing.T, output io.Writer) context.Context {
	t.Helper()
	level := &slog.LevelVar{}
	handler := slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level})
	return logger.WithLogger(t.Context(), testLogger{Logger: slog.New(handler), level: level})
}

// devNull opens /dev/null, the standard input of a systemd service.
//
// This function was written by an AI agent (Claude).
func devNull(t *testing.T) *os.File {
	t.Helper()
	file, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	return file
}

// TestFactoryLocatesConfiguration checks the path of the configuration
// file: --config, else APOTHIKARIOS_CONFIG, else the default location of
// the user (decision 0006), and that it cannot be located without a home
// directory.
//
// This test was written by an AI agent (Claude).
func TestFactoryLocatesConfiguration(t *testing.T) {
	environment := testEnvironment(t, "APOTHIKARIOS_CONFIG", "/srv/apothikarios.yaml")
	backend, err := NewFactory("1.2.3", environment)(Settings{ConfigFlag: "/etc/flag.yaml"})
	if err != nil || backend.ConfigPath != "/etc/flag.yaml" || backend.UseCases == nil || backend.DryRun == nil {
		t.Fatalf("backend %+v, error %v", backend, err)
	}
	if backend, _ = NewFactory("1.2.3", environment)(Settings{}); backend.ConfigPath != "/srv/apothikarios.yaml" {
		t.Fatalf("path %s", backend.ConfigPath)
	}
	environment = testEnvironment(t)
	configHome, _ := environment.LookupEnv("XDG_CONFIG_HOME")
	if backend, _ = NewFactory("1.2.3", environment)(Settings{}); backend.ConfigPath != filepath.Join(configHome, "apothikarios", "config.yaml") {
		t.Fatalf("path %s", backend.ConfigPath)
	}
	if _, err := NewFactory("1.2.3", homelessEnvironment())(Settings{}); err == nil {
		t.Fatal("no error without a home directory")
	}
}

// TestConnect checks that the services are built from the configuration,
// that the dry-run reporter turns the changes into the webhooks of the
// configuration once it has been read, and that the services cannot be
// built from an API without a location or without the directories of the
// user.
//
// This test was written by an AI agent (Claude).
func TestConnect(t *testing.T) {
	w := &wiring{environment: testEnvironment(t)}
	change := domain.Change{Event: domain.EventMirrorUpdated, At: time.Now(), Resource: domain.ResourceRef{Kind: domain.KindMirror, Name: "nodejs"}}
	if webhooks := w.Webhooks(t.Context(), []domain.Change{change}); webhooks != nil {
		t.Fatalf("webhooks before the configuration was read: %v", webhooks)
	}
	configuration := domain.Configuration{
		API:      domain.API{URL: "http://127.0.0.1:1"},
		Webhooks: domain.Webhooks{Endpoints: []domain.WebhookEndpoint{{Name: "alerts", URL: "http://127.0.0.1:1/hook"}}},
	}
	services, err := w.connect(t.Context(), configuration)
	if err != nil {
		t.Fatal(err)
	}
	if services.Version == nil || services.Mirrors == nil || services.LocalRepos == nil || services.Snapshots == nil || services.Publications == nil ||
		services.VerificationKeys == nil || services.Database == nil || services.PackageFiles == nil || services.Notifier == nil ||
		services.State == nil || services.Lock == nil || services.Timer == nil {
		t.Fatalf("services %+v", services)
	}
	webhooks := w.Webhooks(t.Context(), []domain.Change{change})
	if len(webhooks) != 1 || webhooks[0].Event != string(domain.EventMirrorUpdated) {
		t.Fatalf("webhooks %+v", webhooks)
	}

	if _, err := w.connect(t.Context(), domain.Configuration{}); err == nil {
		t.Fatal("no error for an API without a location")
	}
	homeless := &wiring{environment: homelessEnvironment()}
	if _, err := homeless.connect(t.Context(), configuration); err == nil {
		t.Fatal("no error without a state directory")
	}
	configuration.StateFile = filepath.Join(t.TempDir(), "state.json")
	if _, err := homeless.connect(t.Context(), configuration); err == nil {
		t.Fatal("no error without a directory for the systemd units")
	}
}

// TestConfigCheckOnRealAdapters checks config check on the real use cases
// and adapters, with the default level of the logs: a valid configuration
// prints its result and nothing else, since every other record is at the
// debug level.
//
// This test was written by an AI agent (Claude).
func TestConfigCheckOnRealAdapters(t *testing.T) {
	path, err := filepath.Abs(filepath.Join("..", "infra", "config", "testdata", "full.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	code := Run(captureContext(t, &output), Environment{
		Stdout:   &output,
		Stderr:   &output,
		Terminal: NewTerminal(devNull(t), &output),
		Level:    slog.LevelInfo,
		Factory:  NewFactory("1.2.3", testEnvironment(t)),
	}, []string{"config", "check", "--config", path})
	if code != ExitOK || output.String() != "configuration "+path+" is valid\n" {
		t.Fatalf("exit code %d, output %q", code, output.String())
	}
}
