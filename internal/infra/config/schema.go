package config

import (
	"bytes"
	_ "embed"
	"fmt"
	"slices"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// embeddedSchema is the JSON Schema of the configuration file
// (config.schema.json, decision 0004), embedded in the executable so that the
// schema that Apothikarios applies is always the one of its own version. The
// package installs the same file at /usr/share/apothikarios/config.schema.json
// (decision 0006).
//
//go:embed config.schema.json
var embeddedSchema []byte

// SchemaURL is the URL under which the embedded schema is compiled: the path
// where the package installs it (decision 0006). Validation never reads that
// file: the embedded copy is used. Errors of the schema refer to it.
const SchemaURL = "file:///usr/share/apothikarios/config.schema.json"

// Schema returns a copy of the JSON Schema of the configuration file
// embedded in the executable.
//
// This function was written by an AI agent (Claude).
func Schema() []byte {
	return slices.Clone(embeddedSchema)
}

// CompileSchema compiles the embedded schema, ready to validate a
// configuration file once it is decoded into maps, lists and scalars. The
// compiler checks the schema against the JSON Schema 2020-12 metaschema that
// it declares, so an error here means the embedded schema itself is broken.
//
// This function was written by an AI agent (Claude).
func CompileSchema() (*jsonschema.Schema, error) {
	return compileSchemaText(embeddedSchema)
}

// compileSchemaText compiles the text of a schema under SchemaURL. It is
// apart from CompileSchema so that the tests can give it schemas that do not
// compile.
//
// This function was written by an AI agent (Claude).
func compileSchemaText(text []byte) (*jsonschema.Schema, error) {
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(text))
	if err != nil {
		return nil, fmt.Errorf("decoding the schema: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(SchemaURL, document); err != nil {
		return nil, fmt.Errorf("adding the schema: %w", err)
	}
	schema, err := compiler.Compile(SchemaURL)
	if err != nil {
		return nil, fmt.Errorf("compiling the schema: %w", err)
	}
	return schema, nil
}
