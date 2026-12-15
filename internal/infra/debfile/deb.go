package debfile

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
)

// The errors of a .deb file that cannot be read as a package. Each is
// wrapped with what exactly is wrong.
var (
	// ErrNotPackage is a file that is not a Debian binary package: not an
	// ar archive, cut, or without debian-binary as its first member.
	ErrNotPackage = errors.New("the file is not a Debian package")
	// ErrNoControl is a package without a control archive, or whose control
	// archive has no control file.
	ErrNoControl = errors.New("the package has no control file")
	// ErrInvalidControl is a package whose control archive or control file
	// cannot be read.
	ErrInvalidControl = errors.New("the control file of the package cannot be read")
	// ErrMissingField is a control file without one of the fields that
	// identify a package, or with it empty.
	ErrMissingField = errors.New("the control file lacks a field")
)

// debianBinaryMember is the first member of a .deb file, which holds the
// version of the format.
const debianBinaryMember = "debian-binary"

// controlArchiveMember is the name of the control archive, without the
// extension of its compression.
const controlArchiveMember = "control.tar"

// controlFile is the name of the control file inside the control archive.
const controlFile = "control"

// maxControlSize is the largest control file that is read. Real control
// files take a few kilobytes; the limit keeps a broken or hostile file from
// using a lot of memory.
const maxControlSize = 1 << 20

// readPackage reads a .deb file: the fields of its control file and the
// SHA256 of the whole file. The file is read once, from the start to the
// end: everything read passes through the hash, and what is left after the
// control file is read only to finish the hash.
//
// This function was written by an AI agent (Claude).
func readPackage(filePath string) (domain.PackageFile, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return domain.PackageFile{}, err
	}
	defer file.Close()

	hash := sha256.New()
	source := bufio.NewReader(io.TeeReader(file, hash))
	text, err := readControl(source)
	if err != nil {
		return domain.PackageFile{}, err
	}
	fields, err := parseControl(text)
	if err != nil {
		return domain.PackageFile{}, err
	}
	if _, err := io.Copy(io.Discard, source); err != nil {
		return domain.PackageFile{}, err
	}
	return domain.PackageFile{
		Path:         filePath,
		Name:         fields.name,
		Version:      fields.version,
		Architecture: fields.architecture,
		SHA256:       hex.EncodeToString(hash.Sum(nil)),
	}, nil
}

// readControl returns the control file of a .deb file.
//
// A .deb file is an ar archive whose first member is debian-binary, with
// the version of the format, 2.x. dpkg skips the members whose names start
// with an underscore after it; the next member must be the control archive,
// control.tar, plain or compressed with gzip, xz or zstd.
//
// This function was written by an AI agent (Claude).
func readControl(source io.Reader) ([]byte, error) {
	archive, err := newArReader(source)
	if err != nil {
		return nil, err
	}
	name, content, err := archive.next()
	if err != nil || name != debianBinaryMember {
		return nil, fmt.Errorf("%w: its first member is not %s", ErrNotPackage, debianBinaryMember)
	}
	version, err := io.ReadAll(io.LimitReader(content, 16))
	if err != nil || !strings.HasPrefix(string(version), "2.") {
		return nil, fmt.Errorf("%w: the format version %q is not supported", ErrNotPackage, strings.TrimSpace(string(version)))
	}
	for {
		name, content, err = archive.next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%w: there is no control archive", ErrNoControl)
		}
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(name, "_") {
			break
		}
	}
	return controlFromArchive(name, content)
}

// controlFromArchive decompresses the control archive by the extension of
// its name and returns its control file.
//
// This function was written by an AI agent (Claude).
func controlFromArchive(name string, content io.Reader) ([]byte, error) {
	var archive io.Reader
	var err error
	switch name {
	case controlArchiveMember:
		archive = content
	case controlArchiveMember + ".gz":
		archive, err = gzip.NewReader(content)
	case controlArchiveMember + ".xz":
		archive, err = xz.NewReader(content)
	case controlArchiveMember + ".zst":
		var decoder *zstd.Decoder
		decoder, err = zstd.NewReader(content, zstd.WithDecoderConcurrency(1))
		if err == nil {
			defer decoder.Close()
			archive = decoder
		}
	default:
		return nil, fmt.Errorf("%w: the member after %s is %q, not the control archive", ErrNoControl, debianBinaryMember, name)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrInvalidControl, name, err)
	}
	text, err := controlFromTar(archive)
	if err != nil && !errors.Is(err, ErrNoControl) {
		return nil, fmt.Errorf("%w: %s: %w", ErrInvalidControl, name, err)
	}
	return text, err
}

// controlFromTar returns the control file of the tar archive of the
// control archive: the regular file named control or ./control.
//
// This function was written by an AI agent (Claude).
func controlFromTar(archive io.Reader) ([]byte, error) {
	reader := tar.NewReader(archive)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%w: the control archive has no %s file", ErrNoControl, controlFile)
		}
		if err != nil {
			return nil, err
		}
		if path.Clean(header.Name) != controlFile || header.Typeflag != tar.TypeReg {
			continue
		}
		if header.Size > maxControlSize {
			return nil, fmt.Errorf("the %s file takes %d bytes, more than %d", controlFile, header.Size, maxControlSize)
		}
		return io.ReadAll(reader)
	}
}
