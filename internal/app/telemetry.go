package app

import (
	"context"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// tracerName is the name of the tracer of this package: its import path.
const tracerName = "github.com/a-castellano/apothikarios/internal/app"

// Span attribute keys of this package. They are dotted and lowercase, and are
// never used as log keys.
const (
	// attributeOperation is the attribute that every span carries, equal to
	// the span name, so that spans and log records pair up.
	attributeOperation = "operation"
	// attributeResourceKind is the kind of the resource a span works on.
	attributeResourceKind = "resource.kind"
	// attributeResourceName is the name of the resource a span works on.
	attributeResourceName = "resource.name"
	// attributeDryRun says whether the use case is a dry run.
	attributeDryRun = "execution.dry_run"
	// attributeExecutionFailed says whether some resources failed.
	attributeExecutionFailed = "execution.failed"
	// attributeChangesCount is how many changes an execution made, or would
	// make in a dry run.
	attributeChangesCount = "changes.count"
	// attributeSnapshotsRemoved is how many snapshots a cleaning, or the
	// removal of a resource missing from the configuration, removed.
	attributeSnapshotsRemoved = "snapshots.removed"
	// attributeSnapshotsCount is how many snapshots a resource missing from
	// the configuration has.
	attributeSnapshotsCount = "snapshots.count"
	// attributeProblemsCount is how many problems a check found.
	attributeProblemsCount = "problems.count"
	// attributeNeedsAttention says whether state check found something
	// that differs from the configuration or is missing from it.
	attributeNeedsAttention = "state.needs_attention"
	// attributeCreate says whether a publication is created or switched.
	attributeCreate = "publication.create"
)

// Log keys of this package. They are camelCase and are never used as span
// attributes.
const (
	// logKeyOperation is the key of the operation of a log record.
	logKeyOperation = "operation"
	// logKeyError is the key of an error.
	logKeyError = "error"
	// logKeyResource is the key of the resource a record is about.
	logKeyResource = "resource"
	// logKeySnapshot is the key of a snapshot name.
	logKeySnapshot = "snapshot"
	// logKeyEvent is the key of the event of a change.
	logKeyEvent = "event"
	// logKeyCount is the key of a number of items.
	logKeyCount = "count"
	// logKeyAction is the key of a scheduled action.
	logKeyAction = "action"
	// logKeyPackage is the key of a package.
	logKeyPackage = "package"
	// logKeyDiscrepancy is the key of a setting that differs from aptly.
	logKeyDiscrepancy = "discrepancy"
	// logKeyComponents is the key of the components of a publication.
	logKeyComponents = "components"
	// logKeyHolder is the key of the execution that holds the lock.
	logKeyHolder = "holder"
	// logKeyTimerUpdate is the key of what keeping the timer up to date did.
	logKeyTimerUpdate = "timerUpdate"
	// logKeyDryRun is the key that says whether a use case is a dry run.
	logKeyDryRun = "dryRun"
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

// loggerFor returns the logger of a function that has no span of its own,
// with the operation its span would have.
//
// This function was written by an AI agent (Claude).
func loggerFor(ctx context.Context, operation string) logger.Client {
	return logger.FromContext(ctx).With(logKeyOperation, operation)
}

// resourceAttributes returns the span attributes of a resource.
//
// This function was written by an AI agent (Claude).
func resourceAttributes(ref domain.ResourceRef) []attribute.KeyValue {
	return []attribute.KeyValue{
		attribute.String(attributeResourceKind, string(ref.Kind)),
		attribute.String(attributeResourceName, ref.Name),
	}
}

// failSpan records an error that happens in the span itself: the error
// event, the error status with the given description, and an error log
// record with the same description.
//
// This function was written by an AI agent (Claude).
func failSpan(ctx context.Context, span trace.Span, log logger.Client, errorString string, err error) {
	log.ErrorContext(ctx, errorString, logKeyError, err)
	span.RecordError(err)
	span.SetStatus(codes.Error, errorString)
}

// markSpanFailed handles an error that an instrumented callee already
// recorded as an event, such as a port of internal/infra or a function of
// the domain: it only sets the error status with the given description and
// logs an error record with the same description, so that the error event
// is never duplicated.
//
// This function was written by an AI agent (Claude).
func markSpanFailed(ctx context.Context, span trace.Span, log logger.Client, errorString string, err error) {
	log.ErrorContext(ctx, errorString, logKeyError, err)
	span.SetStatus(codes.Error, errorString)
}
