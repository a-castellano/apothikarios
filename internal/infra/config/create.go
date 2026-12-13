package config

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
	"go.opentelemetry.io/otel/attribute"
)

// SchemaBaseURL is where the schema of each version is published (schema
// publication milestone): <SchemaBaseURL><version>.schema.json.
const SchemaBaseURL = "https://apothikarios.windmaker.net/"

// DevelopmentVersion is the version written in the schema line by a binary
// that was not built from a Git tag: develop publishes its schema as
// dev.schema.json.
const DevelopmentVersion = "dev"

// schemaLinePrefix starts the schema line, which editors with
// yaml-language-server read to validate the file (decision 0004).
const schemaLinePrefix = "# yaml-language-server: $schema="

// directoryMode and fileMode are the modes of the directories and the file
// that Create makes: only the user can reach them (decision 0006).
const (
	directoryMode fs.FileMode = 0o700
	fileMode      fs.FileMode = 0o600
)

// developmentBuild matches the version of a binary that was not built from a
// Git tag (packaging/version.sh): one built after a tag, such as
// 0.1.0+git3.abc1234, without tags, such as 0.0.0~git20261213120000.abc1234,
// or from a working tree with changes, which ends in .dirty.
var developmentBuild = regexp.MustCompile(`[~+]git[0-9]+\.[0-9a-f]+(?:\.dirty)?$`)

// example is the example configuration that config init writes, commented
// out (example.yaml). Its tests check that, uncommented, it passes the schema
// and the semantic checks.
//
//go:embed example.yaml
var example string

// ErrExists is returned, wrapped, when Create finds a file already at the
// path: an existing configuration file is never written (decision 0004).
var ErrExists = errors.New("the configuration file already exists")

// SchemaVersion returns the version that the schema line names for the
// version of the binary. The version is injected at build time, and it is the
// version of the package, which drops the v of the Git tag (packaging
// milestone), while the schema of a version is published under the name of
// its tag (schema publication milestone). So a binary built from a tag, such
// as 0.1.0, names its tag, v0.1.0, and any other binary, built without a
// version, from a commit after a tag, from a repository without tags or from
// a working tree with changes, names DevelopmentVersion.
//
// This function was written by an AI agent (Claude).
func SchemaVersion(version string) string {
	if version == "" || version == DevelopmentVersion || developmentBuild.MatchString(version) {
		return DevelopmentVersion
	}
	return "v" + strings.TrimPrefix(version, "v")
}

// SchemaLineURL returns the URL of the schema that the schema line of a new
// file points to, for the version of the binary.
//
// This function was written by an AI agent (Claude).
func SchemaLineURL(version string) string {
	return SchemaBaseURL + SchemaVersion(version) + ".schema.json"
}

// commentOut comments out every line of a YAML text that is not already a
// comment, so that a file made of it creates nothing. Empty lines stay
// empty.
//
// This function was written by an AI agent (Claude).
func commentOut(text string) string {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	for i, line := range lines {
		if line != "" && !strings.HasPrefix(line, "#") {
			lines[i] = "# " + line
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// initialContent returns the content of a new configuration file: the
// schema line, then the example configuration, commented out.
//
// This function was written by an AI agent (Claude).
func initialContent(version string) string {
	return schemaLinePrefix + SchemaLineURL(version) + "\n\n" + commentOut(example)
}

// Create creates the configuration file at the given path (config init, or
// the offer of decision 0006), for the version of the binary. It creates the
// missing directories with mode 0700 and the file with mode 0600, owned by
// the user, whatever the umask, and writes the schema line followed by the
// example configuration, commented out, so that nothing is created in aptly
// until the user edits it. It never changes a directory that already exists,
// and it never writes a file that already exists (ErrExists).
//
// This function was written by an AI agent (Claude).
func Create(ctx context.Context, path, version string) error {
	ctx, span, log := startSpan(ctx, "Create",
		attribute.String(attributeFilePath, path),
		attribute.String(attributeSchemaVersion, SchemaVersion(version)))
	defer span.End()
	log = log.With(logKeyPath, path)

	if err := userdirs.CreateDirectories(filepath.Dir(path), directoryMode); err != nil {
		failSpan(ctx, span, log, "configuration directory cannot be created", err)
		return err
	}
	log.DebugContext(ctx, "configuration directory is ready", logKeyDirectory, filepath.Dir(path))

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if errors.Is(err, fs.ErrExist) {
		err = fmt.Errorf("%w: %s", ErrExists, path)
		failSpan(ctx, span, log, "configuration file already exists", err)
		return err
	}
	if err != nil {
		err = fmt.Errorf("creating the configuration file %s: %w", path, err)
		failSpan(ctx, span, log, "configuration file cannot be created", err)
		return err
	}
	if err := writeNewFile(file, initialContent(version)); err != nil {
		err = fmt.Errorf("writing the configuration file %s: %w", path, err)
		failSpan(ctx, span, log, "configuration file cannot be written", err)
		return err
	}
	log.DebugContext(ctx, "configuration file has been created", logKeySchemaURL, SchemaLineURL(version))
	return nil
}

// writeNewFile gives a file just created by Create its mode, which the umask
// may have narrowed, writes its content and closes it.
//
// This function was written by an AI agent (Claude).
func writeNewFile(file *os.File, content string) error {
	chmodErr := file.Chmod(fileMode)
	_, writeErr := file.WriteString(content)
	closeErr := file.Close()
	return errors.Join(chmodErr, writeErr, closeErr)
}

// Creator creates the configuration file at a path, for a version of the
// binary: it is the configuration creator of the domain, for config init.
//
// This type was written by an AI agent (Claude).
type Creator struct {
	// path is the path of the configuration file, as Locate returns it.
	path string
	// version is the version of the binary, which the schema line carries.
	version string
}

// The creator is the configuration creator of the domain.
var _ domain.ConfigurationCreator = (*Creator)(nil)

// NewCreator returns a creator of the configuration file at the given path,
// for the given version of the binary.
//
// This function was written by an AI agent (Claude).
func NewCreator(path, version string) *Creator {
	return &Creator{path: path, version: version}
}

// CreateConfiguration creates the configuration file, as Create does.
//
// This function was written by an AI agent (Claude).
func (c *Creator) CreateConfiguration(ctx context.Context) error {
	return Create(ctx, c.path, c.version)
}
