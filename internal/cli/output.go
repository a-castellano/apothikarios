package cli

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"

	logger "github.com/a-castellano/go-services/infra/logger"

	"github.com/a-castellano/apothikarios/internal/app"
)

// The values of --output (decision 0008).
const (
	// outputText is readable text, the default.
	outputText = "text"
	// outputJSON is a single JSON document, for scripts.
	outputJSON = "json"
)

// silentLevel is a level above every level the logger writes, which stops
// it writing to the standard output with --output json, so that the JSON
// document is all that the standard output carries (decision 0008).
// Telemetry keeps receiving the records: its handler has a level of its
// own.
const silentLevel = slog.LevelError + 4

// Log keys of this package.
const (
	// logKeyOperation is the operation that writes a record.
	logKeyOperation = "operation"
	// logKeyError is the error of a record.
	logKeyError = "error"
)

// failure is an error that a command reports, with what it was trying to
// do, which is the message of its log record.
//
// This type was written by an AI agent (Claude).
type failure struct {
	// message describes what failed, as a static log message.
	message string
	// err is the error.
	err error
}

// report is what a command reports: its result, its warnings and its
// errors (decision 0008).
//
// This type was written by an AI agent (Claude).
type report struct {
	// result is the result, as it goes in the JSON document, or nil when
	// there is none.
	result any
	// text writes the result as text, or is nil when there is none.
	text func(w *textWriter)
	// warnings are the warnings that the user has to see (settled by the
	// developer for the command line milestone).
	warnings []string
	// failures are the errors of the command.
	failures []failure
}

// warn adds a warning to the report.
//
// This function was written by an AI agent (Claude).
func (r *report) warn(format string, args ...any) {
	r.warnings = append(r.warnings, fmt.Sprintf(format, args...))
}

// fail adds an error to the report. An invalid configuration adds each of
// its problems, as config check reports them.
//
// This function was written by an AI agent (Claude).
func (r *report) fail(message string, err error) {
	var invalid *app.InvalidConfigurationError
	if errors.As(err, &invalid) {
		for _, problem := range invalid.Problems {
			r.failures = append(r.failures, failure{message: messageInvalidConfiguration, err: problem})
		}
		return
	}
	r.failures = append(r.failures, failure{message: message, err: err})
}

// messageInvalidConfiguration is the message of each problem of an invalid
// configuration.
const messageInvalidConfiguration = "configuration is not valid"

// document is the JSON document of --output json: the result, the warnings
// and the errors, each in a field of its own (decision 0008).
//
// This type was written by an AI agent (Claude).
type document struct {
	// Result is the result. It is left out when the level of the logs hides
	// the info level, or when the command failed before having one.
	Result any `json:"result,omitzero"`
	// Warnings are the warnings, empty when the level hides them.
	Warnings []string `json:"warnings"`
	// Errors are the errors, each as "<what failed>: <error>".
	Errors []string `json:"errors"`
}

// printer writes the reports of the commands to the standard output.
//
// This type was written by an AI agent (Claude).
type printer struct {
	// output is the standard output.
	output io.Writer
	// format is text or json.
	format string
	// level is the level of the logs: the result is written when it lets
	// the info level through, and the warnings when it lets the warn level
	// through, as if they were log records (decision 0008).
	level slog.Level
}

// print writes a report. In text, the result and the warnings go to the
// standard output and the errors are logged at the error level, as every
// layer does with the errors it receives. In JSON, the three go inside a
// single document, the errors whatever the level.
//
// This function was written by an AI agent (Claude).
func (p printer) print(ctx context.Context, r report) error {
	if p.format == outputJSON {
		return p.printJSON(r)
	}
	writer := &textWriter{output: p.output}
	if r.text != nil && p.level <= slog.LevelInfo {
		r.text(writer)
	}
	if p.level <= slog.LevelWarn {
		for _, warning := range r.warnings {
			writer.line("warning: %s", warning)
		}
	}
	log := logger.FromContext(ctx).With(logKeyOperation, "printer.print")
	for _, failure := range r.failures {
		log.ErrorContext(ctx, failure.message, logKeyError, failure.err)
	}
	return writer.err
}

// printJSON writes a report as a JSON document.
//
// This function was written by an AI agent (Claude).
func (p printer) printJSON(r report) error {
	doc := document{Warnings: []string{}, Errors: []string{}}
	if p.level <= slog.LevelInfo {
		doc.Result = r.result
	}
	if p.level <= slog.LevelWarn {
		doc.Warnings = append(doc.Warnings, r.warnings...)
	}
	for _, failure := range r.failures {
		doc.Errors = append(doc.Errors, failure.message+": "+failure.err.Error())
	}
	if err := json.MarshalWrite(p.output, doc, json.Deterministic(true), jsontext.WithIndent("  ")); err != nil {
		return err
	}
	_, err := io.WriteString(p.output, "\n")
	return err
}

// silenceLogs stops the logger of the context writing to the standard
// output, for --output json. The loggers derived from it with With share
// its level, so the use cases are silenced too.
//
// This function was written by an AI agent (Claude).
func silenceLogs(ctx context.Context) {
	if leveled, ok := logger.FromContext(ctx).(interface{ SetLevel(slog.Level) }); ok {
		leveled.SetLevel(silentLevel)
	}
}

// textWriter writes the lines of a result as text and keeps the first
// error, so that the code that writes a result does not check each line.
//
// This type was written by an AI agent (Claude).
type textWriter struct {
	// output is where the lines are written.
	output io.Writer
	// err is the first error, or nil.
	err error
}

// line writes a line.
//
// This function was written by an AI agent (Claude).
func (w *textWriter) line(format string, args ...any) {
	if w.err != nil {
		return
	}
	_, w.err = fmt.Fprintf(w.output, format+"\n", args...)
}

// text writes a text as it is, adding a line end when it has none.
//
// This function was written by an AI agent (Claude).
func (w *textWriter) text(text string) {
	if w.err != nil || text == "" {
		return
	}
	if text[len(text)-1] != '\n' {
		text += "\n"
	}
	_, w.err = io.WriteString(w.output, text)
}
