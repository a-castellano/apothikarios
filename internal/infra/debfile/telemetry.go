package debfile

import (
	"context"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// tracerName is the name of the tracer of this package: its import path.
const tracerName = "github.com/a-castellano/apothikarios/internal/infra/debfile"

// Span attribute keys of this package. They are dotted and lowercase, follow
// the OpenTelemetry semantic conventions where one exists, and are never used
// as log keys.
const (
	// attributeOperation is the attribute that every span carries, equal to
	// the span name, so that spans and log records pair up.
	attributeOperation = "operation"
	// attributeFileDirectory is the directory that is read (semantic
	// convention file.directory).
	attributeFileDirectory = "file.directory"
	// attributeFilePath is the path of a .deb file (semantic convention
	// file.path).
	attributeFilePath = "file.path"
	// attributeDebFiles is how many .deb files were read as packages.
	attributeDebFiles = "deb.files"
	// attributeDebFailedFiles is how many .deb files could not be read as
	// packages.
	attributeDebFailedFiles = "deb.failed_files"
)

// Log keys of this package. They are camelCase and are never used as span
// attributes.
const (
	// logKeyOperation is the key of the operation of a log record.
	logKeyOperation = "operation"
	// logKeyDirectory is the key of the directory that is read.
	logKeyDirectory = "directory"
	// logKeyPath is the key of the path of a .deb file.
	logKeyPath = "path"
	// logKeyError is the key of an error.
	logKeyError = "error"
	// logKeyCount is the key of how many files were read as packages.
	logKeyCount = "count"
	// logKeyFailedCount is the key of how many files could not be read.
	logKeyFailedCount = "failedCount"
	// logKeyPackage is the key of the name of a package.
	logKeyPackage = "package"
	// logKeyVersion is the key of the version of a package.
	logKeyVersion = "version"
	// logKeyArchitecture is the key of the architecture of a package.
	logKeyArchitecture = "architecture"
)

// startSpan starts an internal span named after the operation, with the
// operation attribute and the given attributes declared at start, and
// returns the context, the span and a logger that carries the operation.
//
// This function was written by an AI agent (Claude).
func startSpan(ctx context.Context, operation string, attributes ...attribute.KeyValue) (context.Context, trace.Span, logger.Client) {
	attributes = append([]attribute.KeyValue{attribute.String(attributeOperation, operation)}, attributes...)
	ctx, span := otel.Tracer(tracerName).Start(ctx, operation, trace.WithAttributes(attributes...))
	return ctx, span, logger.FromContext(ctx).With(logKeyOperation, operation)
}

// failSpan records an error that happens in the span itself: the error
// event, the error status with the given description, and an error log
// record with the same description. The error of a file is recorded in the
// span of that file, and the error of the directory in the span of the
// directory, so each error is recorded once.
//
// This function was written by an AI agent (Claude).
func failSpan(ctx context.Context, span trace.Span, log logger.Client, errorString string, err error) {
	log.ErrorContext(ctx, errorString, logKeyError, err)
	span.RecordError(err)
	span.SetStatus(codes.Error, errorString)
}
