//go:build integration_tests || unit_tests || cli_tests || cli_unit_tests

package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
)

// logLikeAUseCase writes a record at every level, as the use cases and the
// adapters write them, through the logger of the context.
//
// This function was written by an AI agent (Claude).
func logLikeAUseCase(ctx context.Context) {
	log := logger.FromContext(ctx).With(logKeyOperation, "App.ListMirrors")
	log.DebugContext(ctx, "mirrors have been listed")
	log.InfoContext(ctx, "info record of a use case")
	log.WarnContext(ctx, "warn record of a use case")
	log.ErrorContext(ctx, "mirrors cannot be listed", logKeyError, errors.New("boom"))
}

// TestJSONDocument checks that, with --output json, the standard output
// carries a single JSON document, with the result, the warnings and the
// errors inside it, and no log record: neither those of the use case nor
// the errors that the command reports.
//
// This test was written by an AI agent (Claude).
func TestJSONDocument(t *testing.T) {
	h := newHarness(t)
	h.useCases.EXPECT().ListMirrors(gomock.Any()).DoAndReturn(func(ctx context.Context) ([]app.MirrorInfo, error) {
		logLikeAUseCase(ctx)
		return nil, fmt.Errorf("%w: connection refused", domain.ErrAptlyUnavailable)
	})
	if code := h.run(t, "mirror", "list", "--output", "json"); code != ExitAptlyUnavailable {
		t.Fatalf("exit code %d", code)
	}
	doc := h.document(t)
	if _, found := doc["result"]; found {
		t.Fatalf("result of a failed command in %v", doc)
	}
	if errs := stringsOf(t, doc["errors"]); !slices.Equal(errs, []string{"mirrors cannot be listed: aptly is not available: connection refused"}) {
		t.Fatalf("errors %q", errs)
	}

	h = newHarness(t)
	h.useCases.EXPECT().InspectMirror(gomock.Any(), "nodejs").DoAndReturn(func(ctx context.Context, _ string) (app.MirrorInfo, error) {
		logLikeAUseCase(ctx)
		return app.MirrorInfo{Mirror: domain.AptlyMirror{Name: "nodejs"}, Managed: true}, nil
	})
	if code := h.run(t, "mirror", "inspect", "nodejs", "--output", "json"); code != ExitOK {
		t.Fatalf("exit code %d", code)
	}
	doc = h.document(t)
	result := doc["result"].(map[string]any)
	if result["name"] != "nodejs" || result["managed"] != true || len(stringsOf(t, doc["warnings"])) != 0 || len(stringsOf(t, doc["errors"])) != 0 {
		t.Fatalf("document %v", doc)
	}
}

// TestPrinterJSON checks the JSON document of a report with warnings and
// errors, at each level: the result only when the level lets info through,
// the warnings only when it lets warn through, and the errors always.
//
// This test was written by an AI agent (Claude).
func TestPrinterJSON(t *testing.T) {
	r := report{result: map[string]string{"name": "nodejs"}}
	r.warn("mirror %s is in aptly but not in the configuration", "old")
	r.fail("step has failed", errors.New("mirror.updated mirror nodejs: download failed"))
	tests := []struct {
		level    slog.Level
		result   bool
		warnings int
	}{
		{slog.LevelDebug, true, 1},
		{slog.LevelInfo, true, 1},
		{slog.LevelWarn, false, 1},
		{slog.LevelError, false, 0},
	}
	for _, tc := range tests {
		var output bytes.Buffer
		if err := (printer{output: &output, format: outputJSON, level: tc.level}).print(t.Context(), r); err != nil {
			t.Fatal(err)
		}
		h := &harness{stdout: output}
		doc := h.document(t)
		_, hasResult := doc["result"]
		if hasResult != tc.result || len(stringsOf(t, doc["warnings"])) != tc.warnings ||
			!slices.Equal(stringsOf(t, doc["errors"]), []string{"step has failed: mirror.updated mirror nodejs: download failed"}) {
			t.Fatalf("level %v: document %s", tc.level, output.String())
		}
	}
}

// TestDefaultLevel checks that, with the default level of the logs, a
// command prints only its result and its errors: the records that the use
// cases write at the debug level do not reach the standard output. Each
// higher level hides the result, then the warnings, as if they were log
// records, and the errors always show.
//
// This test was written by an AI agent (Claude).
func TestDefaultLevel(t *testing.T) {
	maintain := func(ctx context.Context, _ bool) (app.ExecutionResult, error) {
		logger.FromContext(ctx).DebugContext(ctx, "internal step of the use case")
		return app.ExecutionResult{
			Changes:   []domain.Change{{Event: domain.EventSnapshotCreated, Resource: domain.ResourceRef{Kind: domain.KindMirror, Name: "nodejs"}, Snapshot: "s1"}, {Event: domain.EventMirrorUpdated, Resource: domain.ResourceRef{Kind: domain.KindMirror, Name: "web"}, Err: errors.New("download failed")}},
			Unmanaged: []domain.UnmanagedResource{{Kind: domain.KindMirror, Name: "old"}},
		}, nil
	}
	tests := []struct {
		level   slog.Level
		lines   []string
		records int
	}{
		{slog.LevelInfo, []string{"done: snapshot.created  mirror nodejs  snapshot s1", "failed: mirror.updated  mirror web", "warning: mirror old is in aptly but not in the configuration"}, 1},
		{slog.LevelWarn, []string{"warning: mirror old is in aptly but not in the configuration"}, 1},
		{slog.LevelError, nil, 1},
		{slog.LevelDebug, []string{"done: snapshot.created  mirror nodejs  snapshot s1", "failed: mirror.updated  mirror web", "warning: mirror old is in aptly but not in the configuration"}, 2},
	}
	for _, tc := range tests {
		h := newHarness(t)
		h.level = tc.level
		h.useCases.EXPECT().MaintainState(gomock.Any(), false).DoAndReturn(maintain)
		if code := h.run(t, "state", "maintain"); code != ExitFailed {
			t.Fatalf("level %v: exit code %d", tc.level, code)
		}
		records, lines := h.logRecords(t)
		if !slices.Equal(lines, tc.lines) || len(records) != tc.records {
			t.Fatalf("level %v: lines %q, records %v", tc.level, lines, records)
		}
		last := records[len(records)-1]
		if last["level"] != "ERROR" || last["msg"] != messageStepFailed || !strings.HasSuffix(last["error"].(string), "download failed") {
			t.Fatalf("level %v: error record %v", tc.level, last)
		}
	}
}

// failingWriter is a writer that always fails.
//
// This type was written by an AI agent (Claude).
type failingWriter struct{}

// Write fails.
//
// This function was written by an AI agent (Claude).
func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("disk full")
}

// TestUnwritableOutput checks that a result that cannot be written makes a
// successful command fail with 2, in text and in JSON.
//
// This test was written by an AI agent (Claude).
func TestUnwritableOutput(t *testing.T) {
	for _, format := range []string{outputText, outputJSON} {
		h := newHarness(t)
		h.useCases.EXPECT().ListMerges(gomock.Any()).Return([]app.MergeInfo{{Name: "ubuntu"}, {Name: "web"}}, nil)
		var logs bytes.Buffer
		ctx := logger.WithLogger(t.Context(), testLogger{Logger: slog.New(slog.NewJSONHandler(&logs, nil)), level: &slog.LevelVar{}})
		code := Run(ctx, Environment{
			Stdout: failingWriter{}, Stderr: &h.stderr, Level: slog.LevelInfo,
			Factory: func(Settings) (Backend, error) { return Backend{UseCases: h.useCases, ConfigPath: h.configPath}, nil },
		}, []string{"merge", "list", "--output", format})
		if code != ExitFailed || !strings.Contains(logs.String(), "result cannot be written") {
			t.Fatalf("%s: exit code %d, logs %s", format, code, logs.String())
		}
	}
}

// TestFactoryFails checks that a configuration file that cannot be located
// stops the command with 1.
//
// This test was written by an AI agent (Claude).
func TestFactoryFails(t *testing.T) {
	var output bytes.Buffer
	level := &slog.LevelVar{}
	ctx := logger.WithLogger(t.Context(), testLogger{Logger: slog.New(slog.NewJSONHandler(&output, &slog.HandlerOptions{Level: level})), level: level})
	code := Run(ctx, Environment{
		Stdout: &output, Stderr: &output, Level: slog.LevelInfo,
		Factory: func(Settings) (Backend, error) { return Backend{}, errors.New("no home directory") },
	}, []string{"state", "check"})
	if code != ExitNotStarted || !strings.Contains(output.String(), `"msg":"configuration file cannot be located"`) {
		t.Fatalf("exit code %d, output %s", code, output.String())
	}
}
