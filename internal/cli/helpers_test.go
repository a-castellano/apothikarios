//go:build integration_tests || unit_tests || cli_tests || cli_unit_tests

package cli

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/cli/mocks"
	"github.com/a-castellano/apothikarios/internal/domain"
)

// testLogger is a logger for the tests, with the level that silenceLogs
// changes, like the logger of go-services.
//
// This type was written by an AI agent (Claude).
type testLogger struct {
	*slog.Logger
	// level is the level of the records it writes.
	level *slog.LevelVar
}

// With returns a logger that adds the attributes to every record and
// shares the level.
//
// This function was written by an AI agent (Claude).
func (l testLogger) With(args ...any) logger.Client {
	return testLogger{Logger: l.Logger.With(args...), level: l.level}
}

// SetLevel changes the level of the records it writes.
//
// This function was written by an AI agent (Claude).
func (l testLogger) SetLevel(level slog.Level) {
	l.level.Set(level)
}

// fakeTerminal is a terminal that answers with a fixed answer and counts
// the questions.
//
// This type was written by an AI agent (Claude).
type fakeTerminal struct {
	// interactive says whether it is interactive.
	interactive bool
	// answer is the answer to every question.
	answer bool
	// err is the error of every question.
	err error
	// questions are the questions asked.
	questions []string
}

// Interactive reports whether the terminal is interactive.
//
// This function was written by an AI agent (Claude).
func (f *fakeTerminal) Interactive() bool {
	return f.interactive
}

// Confirm records the question and returns the fixed answer.
//
// This function was written by an AI agent (Claude).
func (f *fakeTerminal) Confirm(_ context.Context, question string) (bool, error) {
	f.questions = append(f.questions, question)
	return f.answer, f.err
}

// harness runs the command line on mocks of the use cases.
//
// This type was written by an AI agent (Claude).
type harness struct {
	// useCases is the mock of the use cases.
	useCases *mocks.MockUseCases
	// dryRun is the mock of the dry-run reporter.
	dryRun *mocks.MockDryRunReporter
	// terminal is the terminal of the command line; nil means none.
	terminal domain.Terminal
	// level is the level of the logs.
	level slog.Level
	// configPath is the path of the configuration file, which exists
	// unless a test removes it.
	configPath string
	// settings are the settings that each command gave to the factory.
	settings []Settings
	// stdout is the standard output, where the logs go too, as with the
	// logger of go-services.
	stdout bytes.Buffer
	// stderr is the standard error.
	stderr bytes.Buffer
}

// newHarness returns a harness with an existing configuration file, no
// terminal and the default level of the logs.
//
// This function was written by an AI agent (Claude).
func newHarness(t *testing.T) *harness {
	t.Helper()
	ctrl := gomock.NewController(t)
	h := &harness{
		useCases:   mocks.NewMockUseCases(ctrl),
		dryRun:     mocks.NewMockDryRunReporter(ctrl),
		level:      slog.LevelInfo,
		configPath: filepath.Join(t.TempDir(), "config.yaml"),
	}
	if err := os.WriteFile(h.configPath, []byte("api: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return h
}

// run runs the command line with the arguments and returns the exit code.
//
// This function was written by an AI agent (Claude).
func (h *harness) run(t *testing.T, args ...string) int {
	t.Helper()
	level := &slog.LevelVar{}
	level.Set(h.level)
	handler := slog.NewJSONHandler(&h.stdout, &slog.HandlerOptions{Level: level})
	ctx := logger.WithLogger(t.Context(), testLogger{Logger: slog.New(handler), level: level})
	return Run(ctx, Environment{
		Stdout:   &h.stdout,
		Stderr:   &h.stderr,
		Terminal: h.terminal,
		Level:    h.level,
		Version:  "1.2.3",
		Factory: func(settings Settings) (Backend, error) {
			h.settings = append(h.settings, settings)
			return Backend{UseCases: h.useCases, DryRun: h.dryRun, ConfigPath: h.configPath}, nil
		},
	}, args)
}

// logRecords returns the JSON log records of the standard output, and the
// lines that are not log records.
//
// This function was written by an AI agent (Claude).
func (h *harness) logRecords(t *testing.T) ([]map[string]any, []string) {
	t.Helper()
	var records []map[string]any
	var lines []string
	for line := range strings.Lines(h.stdout.String()) {
		var record map[string]any
		if strings.HasPrefix(line, "{\"time\"") && json.Unmarshal([]byte(line), &record) == nil {
			records = append(records, record)
			continue
		}
		lines = append(lines, strings.TrimSuffix(line, "\n"))
	}
	return records, lines
}

// document decodes the standard output as the single JSON document of
// --output json.
//
// This function was written by an AI agent (Claude).
func (h *harness) document(t *testing.T) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(h.stdout.Bytes(), &doc); err != nil {
		t.Fatalf("standard output is not a single JSON document: %v\n%s", err, h.stdout.String())
	}
	return doc
}

// stringsOf returns a JSON array of the document as strings.
//
// This function was written by an AI agent (Claude).
func stringsOf(t *testing.T, value any) []string {
	t.Helper()
	items, ok := value.([]any)
	if !ok {
		t.Fatalf("%v is not an array", value)
	}
	values := make([]string, 0, len(items))
	for _, item := range items {
		values = append(values, item.(string))
	}
	return values
}
