package webhook

import (
	"context"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// tracerName is the name of the tracer of this package: its import path.
const tracerName = "github.com/a-castellano/apothikarios/internal/infra/webhook"

// Span attribute keys of this package. They are dotted and lowercase and are
// never used as log keys.
const (
	// attributeOperation is the attribute that every span carries, equal to
	// the span name, so that spans and log records pair up.
	attributeOperation = "operation"
	// attributeEndpoint is the key of an endpoint in the configuration.
	attributeEndpoint = "webhook.endpoint"
	// attributeEvent is the event of a webhook.
	attributeEvent = "webhook.event"
	// attributeID is the identifier of a webhook.
	attributeID = "webhook.id"
	// attributeAttempts is how many attempts a delivery made.
	attributeAttempts = "webhook.attempts"
	// attributeEndpoints is how many endpoints there are.
	attributeEndpoints = "webhook.endpoints"
)

// Log keys of this package. They are camelCase and are never used as span
// attributes.
const (
	// logKeyOperation is the key of the operation of a log record.
	logKeyOperation = "operation"
	// logKeyError is the key of an error.
	logKeyError = "error"
	// logKeyEndpoint is the key of the name of an endpoint in the
	// configuration; its URL is never logged.
	logKeyEndpoint = "endpoint"
	// logKeyEvent is the key of the event of a webhook.
	logKeyEvent = "event"
	// logKeyWebhookID is the key of the identifier of a webhook.
	logKeyWebhookID = "webhookID"
	// logKeyAttempt is the key of the number of a failed attempt.
	logKeyAttempt = "attempt"
	// logKeyWait is the key of how long a retry waits.
	logKeyWait = "wait"
	// logKeyEndpoints is the key of how many endpoints receive a webhook.
	logKeyEndpoints = "endpoints"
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
// HTTP spans of otelhttp under the span of a delivery only mark their
// status, so the span of the delivery records the error event, once.
//
// This function was written by an AI agent (Claude).
func failSpan(ctx context.Context, span trace.Span, log logger.Client, errorString string, err error) {
	log.ErrorContext(ctx, errorString, logKeyError, err)
	span.RecordError(err)
	span.SetStatus(codes.Error, errorString)
}
