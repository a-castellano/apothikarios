package config

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.opentelemetry.io/otel/attribute"
	"golang.org/x/sys/unix"
)

// ErrNotFound is returned, wrapped, when the configuration file does not
// exist. The caller decides whether to offer creating it (decision 0006).
var ErrNotFound = errors.New("the configuration file does not exist")

// ErrNotWritable is returned, wrapped, when the user cannot write the
// configuration file, which is an error (decision 0004).
var ErrNotWritable = errors.New("the configuration file cannot be written by the user")

// writable reports whether the user can write a file, with access(2), which
// answers for the real user and takes root, groups and read-only file
// systems into account. Tests replace it.
var writable = func(path string) error {
	return unix.Access(path, unix.W_OK)
}

// compiledSchema compiles the embedded schema once, the first time a
// configuration file is read.
var compiledSchema = sync.OnceValues(CompileSchema)

// Reader reads a configuration file and turns it into the Configuration of
// the domain (decision 0004). It implements domain.ConfigurationReader.
//
// This type was written by an AI agent (Claude).
type Reader struct {
	// path is the path of the configuration file, as Locate returns it.
	path string
}

// NewReader returns a reader of the configuration file at the given path.
//
// This function was written by an AI agent (Claude).
func NewReader(path string) *Reader {
	return &Reader{path: path}
}

// The reader is the configuration reader of the domain.
var _ domain.ConfigurationReader = (*Reader)(nil)

// ReadConfiguration reads the configuration file in the order of decision
// 0004 and returns its Configuration. It stops at the first of these
// problems: a file that does not exist (ErrNotFound), one that the user
// cannot write (ErrNotWritable), one that is not valid YAML (*YAMLError,
// with the line), and one that does not follow the schema (*SchemaError,
// with every problem). The file is only read, never written, so whatever
// its schema line says, it stays byte for byte as it was. The semantic
// checks are not done here, but by domain.CheckConfiguration.
//
// This function was written by an AI agent (Claude).
func (r *Reader) ReadConfiguration(ctx context.Context) (domain.Configuration, error) {
	ctx, span, log := startSpan(ctx, "Reader.ReadConfiguration", attribute.String(attributeFilePath, r.path))
	defer span.End()
	log = log.With(logKeyPath, r.path)

	text, err := os.ReadFile(r.path)
	if errors.Is(err, fs.ErrNotExist) {
		err = fmt.Errorf("%w: %s", ErrNotFound, r.path)
		failSpan(ctx, span, log, "configuration file does not exist", err)
		return domain.Configuration{}, err
	}
	if err != nil {
		errorString := "configuration file cannot be read"
		failSpan(ctx, span, log, errorString, err)
		return domain.Configuration{}, fmt.Errorf("reading the configuration file %s: %w", r.path, err)
	}
	if err := writable(r.path); err != nil {
		err = fmt.Errorf("%w: %s: %w", ErrNotWritable, r.path, err)
		failSpan(ctx, span, log, "configuration file cannot be written by the user", err)
		return domain.Configuration{}, err
	}
	log.DebugContext(ctx, "configuration file has been read")

	document, err := decodeDocument(text)
	if err != nil {
		err = &YAMLError{Path: r.path, Err: err}
		failSpan(ctx, span, log, "configuration file is not valid YAML", err)
		return domain.Configuration{}, err
	}
	log.DebugContext(ctx, "configuration file is valid YAML")

	schema, err := compiledSchema()
	if err != nil {
		errorString := "configuration schema cannot be compiled"
		failSpan(ctx, span, log, errorString, err)
		return domain.Configuration{}, err
	}
	if err := schema.Validate(document); err != nil {
		var validation *jsonschema.ValidationError
		if !errors.As(err, &validation) {
			errorString := "configuration file cannot be validated against the schema"
			failSpan(ctx, span, log, errorString, err)
			return domain.Configuration{}, fmt.Errorf("validating the configuration file %s: %w", r.path, err)
		}
		schemaErr := &SchemaError{Path: r.path, Errors: schemaProblems(document, validation)}
		span.SetAttributes(attribute.Int(attributeConfigurationErrors, len(schemaErr.Errors)))
		log = log.With(logKeyCount, len(schemaErr.Errors))
		failSpan(ctx, span, log, "configuration file does not follow the schema", schemaErr)
		return domain.Configuration{}, schemaErr
	}
	log.DebugContext(ctx, "configuration file follows the schema")

	configuration := buildConfiguration(document.(object))
	log.DebugContext(ctx, "configuration has been loaded")
	return configuration, nil
}
