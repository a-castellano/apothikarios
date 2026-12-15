package debfile

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/a-castellano/apothikarios/internal/domain"
	"go.opentelemetry.io/otel/attribute"
)

// packageExtension is the end of the name of a package file: only names that
// end in it, in lowercase, are read (decided by the developer for the .deb
// files milestone).
const packageExtension = ".deb"

// ErrNotDirectory is a package directory that is not a directory.
var ErrNotDirectory = errors.New("the package directory is not a directory")

// Reader reads the .deb files of a directory. It implements
// domain.PackageFileReader.
//
// This type was written by an AI agent (Claude).
type Reader struct{}

// NewReader returns a reader of .deb files.
//
// This function was written by an AI agent (Claude).
func NewReader() *Reader {
	return &Reader{}
}

// The reader is the package file reader of the domain.
var _ domain.PackageFileReader = (*Reader)(nil)

// ReadPackageFiles reads every .deb file of the directory and its
// subdirectories, in the order of their paths (REQ-038, decision 0011). A
// file that cannot be read as a package is returned in failed, and the
// others are still read. err is for the directory: when it, or one of its
// subdirectories, cannot be read, nothing else is returned. The directory
// may be a symbolic link.
//
// This function was written by an AI agent (Claude).
func (r *Reader) ReadPackageFiles(ctx context.Context, directory string) (files []domain.PackageFile, failed []domain.PackageFileError, err error) {
	ctx, span, log := startSpan(ctx, "Reader.ReadPackageFiles", attribute.String(attributeFileDirectory, directory))
	defer span.End()
	log = log.With(logKeyDirectory, directory)

	paths, err := packagePaths(directory)
	if err != nil {
		failSpan(ctx, span, log, "package directory cannot be read", err)
		return nil, nil, err
	}
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			failSpan(ctx, span, log, "reading the package directory was cancelled", err)
			return nil, nil, err
		}
		file, err := readPackageFile(ctx, path)
		if err != nil {
			failed = append(failed, domain.PackageFileError{Path: path, Err: err})
			continue
		}
		files = append(files, file)
	}
	span.SetAttributes(attribute.Int(attributeDebFiles, len(files)), attribute.Int(attributeDebFailedFiles, len(failed)))
	log.DebugContext(ctx, "package directory has been read", logKeyCount, len(files), logKeyFailedCount, len(failed))
	return files, failed, nil
}

// readPackageFile reads a .deb file in a span of its own, since hashing a
// large file takes time. Its error is recorded in that span.
//
// This function was written by an AI agent (Claude).
func readPackageFile(ctx context.Context, path string) (domain.PackageFile, error) {
	ctx, span, log := startSpan(ctx, "readPackageFile", attribute.String(attributeFilePath, path))
	defer span.End()
	log = log.With(logKeyPath, path)

	file, err := readPackage(path)
	if err != nil {
		failSpan(ctx, span, log, "package file cannot be read", err)
		return domain.PackageFile{}, err
	}
	log.DebugContext(ctx, "package file has been read",
		logKeyPackage, file.Name, logKeyVersion, file.Version, logKeyArchitecture, file.Architecture)
	return file, nil
}

// packagePaths returns the paths of the .deb files of the directory and its
// subdirectories, sorted.
//
// This function was written by an AI agent (Claude).
func packagePaths(directory string) ([]string, error) {
	info, err := os.Stat(directory)
	if err != nil {
		return nil, fmt.Errorf("reading the package directory %s: %w", directory, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%w: %s", ErrNotDirectory, directory)
	}
	var paths []string
	if err := collectPaths(directory, &paths); err != nil {
		return nil, err
	}
	return paths, nil
}

// collectPaths adds to paths the .deb files of a directory, recursively, in
// the order of their names. Subdirectories are read; symbolic links to
// directories are not followed. A symbolic link whose name ends in .deb is
// added unless it points to something that is not a regular file: a link
// that points nowhere is added, so that it is reported as a file that
// cannot be read. Anything else that is not a regular file, such as a named
// pipe, is ignored.
//
// This function was written by an AI agent (Claude).
func collectPaths(directory string, paths *[]string) error {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return fmt.Errorf("reading the package directory %s: %w", directory, err)
	}
	for _, entry := range entries {
		path := filepath.Join(directory, entry.Name())
		switch {
		case entry.IsDir():
			if err := collectPaths(path, paths); err != nil {
				return err
			}
		case !strings.HasSuffix(entry.Name(), packageExtension):
			continue
		case entry.Type().IsRegular() || entry.Type()&fs.ModeSymlink != 0 && linksToFile(path):
			*paths = append(*paths, path)
		}
	}
	return nil
}

// linksToFile reports whether a symbolic link points to a regular file, or
// to nothing.
//
// This function was written by an AI agent (Claude).
func linksToFile(path string) bool {
	info, err := os.Stat(path)
	return err != nil || info.Mode().IsRegular()
}
