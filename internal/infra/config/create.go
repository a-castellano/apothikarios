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
	"slices"
	"strings"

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

// describedVersion matches a version that git describe gives for a commit
// after a tag, such as v1.2.0-3-gabc1234, and dirtyVersion one built from a
// working tree with changes. Neither is a tag.
var (
	describedVersion = regexp.MustCompile(`-[0-9]+-g[0-9a-f]+(?:-dirty)?$`)
	dirtyVersion     = regexp.MustCompile(`-dirty$`)
)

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
// version of the binary: the version itself when it is a Git tag, such as
// v1.2.0, and DevelopmentVersion for any other binary, built without a
// version, from a commit after a tag or from a working tree with changes.
// The version is injected at build time (command line and packaging
// milestones).
//
// This function was written by an AI agent (Claude).
func SchemaVersion(version string) string {
	if version == "" || describedVersion.MatchString(version) || dirtyVersion.MatchString(version) {
		return DevelopmentVersion
	}
	return version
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

	if err := createDirectories(filepath.Dir(path)); err != nil {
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
	log.InfoContext(ctx, "configuration file has been created", logKeySchemaURL, SchemaLineURL(version))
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

// createDirectories creates the directory and every missing parent with mode
// 0700, from the top down, and leaves the existing ones as they are. Each
// new directory gets its mode explicitly, since the umask could narrow it.
//
// This function was written by an AI agent (Claude).
func createDirectories(directory string) error {
	var missing []string
	for current := directory; ; current = filepath.Dir(current) {
		if _, err := os.Stat(current); err == nil {
			break
		} else if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("checking the directory %s: %w", current, err)
		}
		missing = append(missing, current)
		if filepath.Dir(current) == current {
			break
		}
	}
	slices.Reverse(missing)
	for _, current := range missing {
		err := os.Mkdir(current, directoryMode)
		if errors.Is(err, fs.ErrExist) {
			continue // created meanwhile by someone else: left as it is
		}
		if err != nil {
			return fmt.Errorf("creating the directory %s: %w", current, err)
		}
		if err := os.Chmod(current, directoryMode); err != nil {
			return fmt.Errorf("setting the mode of the directory %s: %w", current, err)
		}
	}
	return nil
}
