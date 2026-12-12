//go:build integration_tests || unit_tests || systemd_tests || systemd_unit_tests

package systemd

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// fakeRunner records the commands that the manager runs, instead of running
// them, and answers each one with its output or its error.
//
// This type was written by an AI agent (Claude).
type fakeRunner struct {
	// mutex protects calls.
	mutex sync.Mutex
	// calls are the commands run, each one as a line with its arguments.
	calls []string
	// outputs are the outputs of the commands, by line.
	outputs map[string]string
	// failures are the errors of the commands, by line.
	failures map[string]error
}

// Run records the command and returns its output and its error.
//
// This function was written by an AI agent (Claude).
func (f *fakeRunner) Run(_ context.Context, name string, args ...string) (string, error) {
	line := strings.Join(append([]string{name}, args...), " ")
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.calls = append(f.calls, line)
	return f.outputs[line], f.failures[line]
}

// testManager returns a manager of user units, or of system units when
// root is true, that writes into a temporary directory and runs no command.
//
// This function was written by an AI agent (Claude).
func testManager(t *testing.T, root bool) (*Manager, *fakeRunner) {
	t.Helper()
	runner := &fakeRunner{outputs: map[string]string{}, failures: map[string]error{}}
	directory := t.TempDir() + "/systemd/user"
	return &Manager{
		directory: directory,
		user:      !root,
		runner:    runner,
		username:  func() (string, error) { return "builder", nil },
	}, runner
}

// settings returns the settings of a timer with the configuration file and
// the schedule, with the state file in its default location.
//
// This function was written by an AI agent (Claude).
func settings(configPath string, schedule *domain.Schedule) domain.TimerSettings {
	return domain.TimerSettings{ConfigPath: configPath, Schedule: schedule, StateInDefaultLocation: true}
}

// errCommand is the error of a command that fails in the tests.
var errCommand = errors.New("exit status 1")

// testLogger is a logger.Client over a slog.Logger, so that tests read
// what the manager logs.
//
// This type was written by an AI agent (Claude).
type testLogger struct {
	*slog.Logger
}

// With returns a logger that adds the attributes to every record.
//
// This function was written by an AI agent (Claude).
func (l testLogger) With(args ...any) logger.Client {
	return testLogger{l.Logger.With(args...)}
}

// captureLogs returns a context whose logger writes every record, from the
// Debug level, as JSON to the returned buffer.
//
// This function was written by an AI agent (Claude).
func captureLogs(t *testing.T) (context.Context, *bytes.Buffer) {
	t.Helper()
	buffer := &bytes.Buffer{}
	handler := slog.NewJSONHandler(buffer, &slog.HandlerOptions{Level: slog.LevelDebug})
	return logger.WithLogger(t.Context(), testLogger{slog.New(handler)}), buffer
}

// recordSpans makes the global tracer provider record the spans, until the
// test ends.
//
// This function was written by an AI agent (Claude).
func recordSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })
	return recorder
}

// spanAttributes returns the attributes of a span as a map.
//
// This function was written by an AI agent (Claude).
func spanAttributes(span sdktrace.ReadOnlySpan) map[attribute.Key]attribute.Value {
	values := make(map[attribute.Key]attribute.Value)
	for _, kv := range span.Attributes() {
		values[kv.Key] = kv.Value
	}
	return values
}
