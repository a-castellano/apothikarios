package state

import (
	"context"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// tracerName is the name of the tracer of this package: its import path.
const tracerName = "github.com/a-castellano/apothikarios/internal/infra/state"

// Span attribute keys of this package. They are dotted and lowercase, follow
// the OpenTelemetry semantic conventions where one exists, and are never used
// as log keys.
const (
	// attributeOperation is the attribute that every span carries, equal to
	// the span name, so that spans and log records pair up.
	attributeOperation = "operation"
	// attributeFilePath is the path of the state file or the lock file
	// (semantic convention file.path).
	attributeFilePath = "file.path"
	// attributeStateActions is how many action records the state holds.
	attributeStateActions = "state.actions"
	// attributeStateFound says whether the state file existed.
	attributeStateFound = "state.found"
	// attributeLockHeld says whether another execution holds the lock.
	attributeLockHeld = "lock.held"
)

// Log keys of this package. They are camelCase and are never used as span
// attributes.
const (
	// logKeyOperation is the key of the operation of a log record.
	logKeyOperation = "operation"
	// logKeyPath is the key of the path of the state file or the lock file.
	logKeyPath = "path"
	// logKeyError is the key of an error.
	logKeyError = "error"
	// logKeyCount is the key of a number of items.
	logKeyCount = "count"
	// logKeyHolderPID is the key of the process ID of the lock holder.
	logKeyHolderPID = "holderPID"
	// logKeyHolderMachine is the key of the machine of the lock holder.
	logKeyHolderMachine = "holderMachine"
	// logKeyHolderStartedAt is the key of when the lock holder took it.
	logKeyHolderStartedAt = "holderStartedAt"
)

// startSpan starts an internal span named after the operation, with the
// operation attribute and the given attributes declared at start, and
// returns the context, the span and a logger that carries the operation.
//
// This function was written by an AI agent (Claude).
func startSpan(ctx context.Context, operation string, attributes ...attribute.KeyValue) (context.Context, trace.Span, logger.Client) {
	attributes = append([]attribute.KeyValue{attribute.String(attributeOperation, operation)}, attributes...)
	ctx, span := otel.Tracer(tracerName).Start(ctx, operation, trace.WithAttributes(attributes...))
	log := logger.FromContext(ctx).With(logKeyOperation, operation)
	return ctx, span, log
}

// failSpan records an error that happens in the span itself: the error
// event, the error status with the given description, and an error log
// record with the same description. No function that this package calls
// opens a span of its own, so every error is recorded here, once.
//
// This function was written by an AI agent (Claude).
func failSpan(ctx context.Context, span trace.Span, log logger.Client, errorString string, err error) {
	log.ErrorContext(ctx, errorString, logKeyError, err)
	span.RecordError(err)
	span.SetStatus(codes.Error, errorString)
}
