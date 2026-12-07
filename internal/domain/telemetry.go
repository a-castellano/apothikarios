package domain

import (
	"context"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// tracerName is the name of the tracer of this package: its import path.
const tracerName = "github.com/a-castellano/apothikarios/internal/domain"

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
	// attributeSnapshotsCount is how many snapshots a span works on.
	attributeSnapshotsCount = "snapshots.count"
	// attributeNameAttempts is how many taken names were skipped before a
	// free snapshot name was found.
	attributeNameAttempts = "snapshot.name_attempts"
	// attributeSnapshotsRemoved is how many snapshots a cleaning removes.
	attributeSnapshotsRemoved = "snapshots.removed"
	// attributeMergeGenerate says whether a merge has to be generated.
	attributeMergeGenerate = "merge.generate"
	// attributePublicationChanged says whether a publication has to change.
	attributePublicationChanged = "publication.changed"
	// attributePackagesToAdd is how many packages are added to a local repo.
	attributePackagesToAdd = "packages.to_add"
	// attributePackagesConflicts is how many packages conflict.
	attributePackagesConflicts = "packages.conflicts"
	// attributeDiscrepancies is how many discrepancies a comparison found.
	attributeDiscrepancies = "comparison.discrepancies"
	// attributeActionsCount is how many scheduled actions a span looks at.
	attributeActionsCount = "actions.count"
	// attributeActionsDue is how many scheduled actions are due.
	attributeActionsDue = "actions.due"
	// attributeConfigurationErrors is how many errors a configuration check
	// found.
	attributeConfigurationErrors = "configuration.errors"
	// attributeFailuresCount is how many failed steps a span looks at.
	attributeFailuresCount = "failures.count"
	// attributeBlockedCount is how many resources are blocked by failures.
	attributeBlockedCount = "resources.blocked"
	// attributeVerificationKeysCount is how many verification keys the
	// configuration has.
	attributeVerificationKeysCount = "verification_keys.count"
	// attributeVerificationKeysToAdd is how many verification keys have to
	// be added to aptly.
	attributeVerificationKeysToAdd = "verification_keys.to_add"
	// attributeVerificationKeysUnmanaged is how many verification keys in
	// aptly are missing from the configuration.
	attributeVerificationKeysUnmanaged = "verification_keys.unmanaged"
)

// Log keys of this package. They are camelCase and are never used as span
// attributes.
const (
	// logKeyOperation is the key of the operation of a log record.
	logKeyOperation = "operation"
	// logKeyResource is the key of the resource a record is about.
	logKeyResource = "resource"
	// logKeySnapshot is the key of a snapshot name.
	logKeySnapshot = "snapshot"
	// logKeyCount is the key of a number of items.
	logKeyCount = "count"
	// logKeyError is the key of an error.
	logKeyError = "error"
	// logKeyAction is the key of a scheduled action, named by the
	// configuration field of its schedule.
	logKeyAction = "action"
	// logKeyVerificationKey is the key of the name of a verification key of
	// the configuration.
	logKeyVerificationKey = "verificationKey"
	// logKeyKeyID is the key of a GPG key ID.
	logKeyKeyID = "keyID"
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

// resourceAttributes returns the span attributes of a resource.
//
// This function was written by an AI agent (Claude).
func resourceAttributes(ref ResourceRef) []attribute.KeyValue {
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
// recorded as an event: it only sets the error status with the given
// description and logs an error record with the same description, so that
// the error event is never duplicated.
//
// This function was written by an AI agent (Claude).
func markSpanFailed(ctx context.Context, span trace.Span, log logger.Client, errorString string, err error) {
	log.ErrorContext(ctx, errorString, logKeyError, err)
	span.SetStatus(codes.Error, errorString)
}
