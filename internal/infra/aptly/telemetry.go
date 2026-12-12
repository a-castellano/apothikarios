package aptly

import (
	"context"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// tracerName is the name of the tracer of this package: its import path.
const tracerName = "github.com/a-castellano/apothikarios/internal/infra/aptly"

// Span attribute keys of this package. They are dotted and lowercase and are
// never used as log keys.
const (
	// attributeOperation is the attribute that every span carries, equal to
	// the span name, so that spans and log records pair up.
	attributeOperation = "operation"
	// attributeMirror is the name of a mirror.
	attributeMirror = "aptly.mirror"
	// attributeLocalRepo is the name of a local repo.
	attributeLocalRepo = "aptly.local_repo"
	// attributeSnapshot is the name of a snapshot.
	attributeSnapshot = "aptly.snapshot"
	// attributePublicationPrefix is the prefix of a publication.
	attributePublicationPrefix = "aptly.publication.prefix"
	// attributePublicationDistribution is the distribution of a
	// publication.
	attributePublicationDistribution = "aptly.publication.distribution"
	// attributeVerificationKey is the name of a verification key in the
	// configuration.
	attributeVerificationKey = "aptly.verification_key"
	// attributeCount is how many items an operation lists or handles.
	attributeCount = "aptly.count"
	// attributeVersion is the version of aptly.
	attributeVersion = "aptly.version"
)

// Log keys of this package. They are camelCase and are never used as span
// attributes.
const (
	// logKeyOperation is the key of the operation of a log record.
	logKeyOperation = "operation"
	// logKeyError is the key of an error.
	logKeyError = "error"
	// logKeyAttempt is the key of the number of a retry.
	logKeyAttempt = "attempt"
	// logKeyWait is the key of how long a retry waits.
	logKeyWait = "wait"
	// logKeyTaskID is the key of the ID of a task of aptly.
	logKeyTaskID = "taskID"
	// logKeyTaskName is the key of the name of a task of aptly.
	logKeyTaskName = "taskName"
	// logKeyVersion is the key of the version of aptly.
	logKeyVersion = "version"
	// logKeyCount is the key of how many items an operation handles.
	logKeyCount = "count"
)

// startSpan starts an internal span named after the operation, with the
// operation attribute and the given attributes declared at start. It returns
// a context that carries the span and a logger with the operation, so that
// the helpers that the operation calls log with it too, and that logger.
//
// This function was written by an AI agent (Claude).
func startSpan(ctx context.Context, operation string, attributes ...attribute.KeyValue) (context.Context, trace.Span, logger.Client) {
	attributes = append([]attribute.KeyValue{attribute.String(attributeOperation, operation)}, attributes...)
	ctx, span := otel.Tracer(tracerName).Start(ctx, operation, trace.WithAttributes(attributes...))
	log := logger.FromContext(ctx).With(logKeyOperation, operation)
	return logger.WithLogger(ctx, log), span, log
}

// failSpan records the error of an operation: the error event, the error
// status with the given description, and an error log record with the same
// description. The HTTP spans of otelhttp, under the span of the operation,
// only mark their status and never record an error event, so the span of
// the operation is the one that records it, once.
//
// This function was written by an AI agent (Claude).
func failSpan(ctx context.Context, span trace.Span, log logger.Client, errorString string, err error) {
	log.ErrorContext(ctx, errorString, logKeyError, err)
	span.RecordError(err)
	span.SetStatus(codes.Error, errorString)
}

// outcome is what an operation logs when it succeeds.
//
// This type was written by an AI agent (Claude).
type outcome struct {
	// message is the log message.
	message string
	// info says whether the message is logged at Info level, for operations
	// that change aptly, rather than at Debug level, for those that only
	// read it.
	info bool
}

// traced runs an operation of the client in a span of its own. When the
// operation fails, the error is recorded in the span with the given
// description (failSpan); when it succeeds, the outcome is logged.
//
// This function was written by an AI agent (Claude).
func traced(ctx context.Context, operation, errorString string, success outcome, attributes []attribute.KeyValue, run func(context.Context) error) error {
	ctx, span, log := startSpan(ctx, operation, attributes...)
	defer span.End()
	if err := run(ctx); err != nil {
		failSpan(ctx, span, log, errorString, err)
		return err
	}
	if success.info {
		log.InfoContext(ctx, success.message)
	} else {
		log.DebugContext(ctx, success.message)
	}
	return nil
}
