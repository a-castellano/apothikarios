package debfile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// arMagic is the first line of an ar archive.
const arMagic = "!<arch>\n"

// arHeaderSize is the size of the header of each member of an ar archive.
const arHeaderSize = 60

// arHeaderEnd ends the header of each member of an ar archive.
const arHeaderEnd = "`\n"

// arReader reads the members of an ar archive, the outer format of a .deb
// file, one after the other and without seeking, so that every byte of the
// file passes once through the reader it is given.
//
// The header of a member is 60 bytes of text: the name in bytes 0 to 15,
// padded with spaces and, in the GNU variant, ended with "/"; the size in
// decimal in bytes 48 to 57; and "`\n" in bytes 58 and 59. The content
// follows the header, and a content of odd size is followed by one byte of
// padding.
//
// This type was written by an AI agent (Claude).
type arReader struct {
	// source is the archive, already past its magic line.
	source io.Reader
	// content is the content of the current member, or nil before the
	// first one. What is left of it is skipped when moving to the next.
	content *io.LimitedReader
	// padding says whether the current member is followed by a byte of
	// padding.
	padding bool
}

// newArReader checks the magic line of an ar archive and returns a reader
// of its members. A file that does not start with the magic line is not a
// package.
//
// This function was written by an AI agent (Claude).
func newArReader(source io.Reader) (*arReader, error) {
	magic := make([]byte, len(arMagic))
	if _, err := io.ReadFull(source, magic); err != nil || string(magic) != arMagic {
		return nil, fmt.Errorf("%w: it is not an ar archive", ErrNotPackage)
	}
	return &arReader{source: source}, nil
}

// next skips what is left of the current member and returns the name and
// the content of the next one. It returns io.EOF when the archive has no
// more members, and an error when the archive is cut or a header is not
// valid.
//
// This function was written by an AI agent (Claude).
func (a *arReader) next() (string, io.Reader, error) {
	if a.content != nil {
		skip := a.content.N
		if a.padding {
			skip++
		}
		if _, err := io.CopyN(io.Discard, a.source, skip); err != nil {
			return "", nil, fmt.Errorf("%w: the ar archive is cut", ErrNotPackage)
		}
	}
	header := make([]byte, arHeaderSize)
	if _, err := io.ReadFull(a.source, header); err != nil {
		if errors.Is(err, io.EOF) {
			return "", nil, io.EOF
		}
		return "", nil, fmt.Errorf("%w: the ar archive is cut", ErrNotPackage)
	}
	if string(header[58:60]) != arHeaderEnd {
		return "", nil, fmt.Errorf("%w: a header of the ar archive is not valid", ErrNotPackage)
	}
	name := strings.TrimSuffix(strings.TrimRight(string(header[0:16]), " "), "/")
	size, err := strconv.ParseInt(string(bytes.TrimRight(header[48:58], " ")), 10, 64)
	if err != nil || size < 0 {
		return "", nil, fmt.Errorf("%w: the size of the ar member %q is not valid", ErrNotPackage, name)
	}
	a.content = &io.LimitedReader{R: a.source, N: size}
	a.padding = size%2 == 1
	return name, a.content, nil
}
