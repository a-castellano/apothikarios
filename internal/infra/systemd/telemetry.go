package systemd

import (
	"context"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// tracerName is the name of the tracer of this package: its import path.
const tracerName = "github.com/a-castellano/apothikarios/internal/infra/systemd"

// Span attribute keys of this package. They are dotted and lowercase and are
// never used as log keys.
const (
	// attributeOperation is the attribute that every span carries, equal to
	// the span name, so that spans and log records pair up.
	attributeOperation = "operation"
	// attributeDirectory is the directory of the units.
	attributeDirectory = "systemd.unit_directory"
	// attributeUserUnits says whether the units are user units.
	attributeUserUnits = "systemd.user_units"
	// attributeUpdate is what keeping the timer up to date did.
	attributeUpdate = "systemd.timer_update"
	// attributeLingering says whether lingering is enabled.
	attributeLingering = "systemd.lingering"
)

// Log keys of this package. They are camelCase and are never used as span
// attributes.
const (
	// logKeyOperation is the key of the operation of a log record.
	logKeyOperation = "operation"
	// logKeyError is the key of an error.
	logKeyError = "error"
	// logKeyDirectory is the key of the directory of the units.
	logKeyDirectory = "directory"
	// logKeyConfigPath is the key of the configuration file of the
	// execution.
	logKeyConfigPath = "configPath"
	// logKeyInstalledConfigPath is the key of the configuration file that
	// the installed service names.
	logKeyInstalledConfigPath = "installedConfigPath"
	// logKeyUpdate is the key of what keeping the timer up to date did.
	logKeyUpdate = "update"
)

// startSpan starts an internal span named after the operation, with the
// operation attribute and the given attributes declared at start, and
// returns it with a logger that carries the operation.
//
// This function was written by an AI agent (Claude).
func startSpan(ctx context.Context, operation string, attributes ...attribute.KeyValue) (context.Context, trace.Span, logger.Client) {
	attributes = append([]attribute.KeyValue{attribute.String(attributeOperation, operation)}, attributes...)
	ctx, span := otel.Tracer(tracerName).Start(ctx, operation, trace.WithAttributes(attributes...))
	return ctx, span, logger.FromContext(ctx).With(logKeyOperation, operation)
}

// failSpan records the error of an operation: an error log record, the
// error event and the error status, both with the same description. The
// commands and the files have no span of their own, so the span of the
// operation records the error event.
//
// This function was written by an AI agent (Claude).
func failSpan(ctx context.Context, span trace.Span, log logger.Client, errorString string, err error) {
	log.ErrorContext(ctx, errorString, logKeyError, err)
	span.RecordError(err)
	span.SetStatus(codes.Error, errorString)
}
