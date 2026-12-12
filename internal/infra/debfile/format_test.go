//go:build integration_tests || unit_tests || debfile_tests || debfile_unit_tests

package debfile

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// member is a member of an ar archive built by a test.
//
// This type was written by an AI agent (Claude).
type member struct {
	// name is the name of the member.
	name string
	// content is the content of the member.
	content []byte
}

// arArchive builds an ar archive with the given members, in the common
// format: a 60-byte header per member, and a byte of padding after a
// content of odd size.
//
// This function was written by an AI agent (Claude).
func arArchive(members ...member) []byte {
	var archive bytes.Buffer
	archive.WriteString(arMagic)
	for _, m := range members {
		fmt.Fprintf(&archive, "%-16s%-12d%-6d%-6d%-8s%-10d%s", m.name+"/", 0, 0, 0, "100644", len(m.content), arHeaderEnd)
		archive.Write(m.content)
		if len(m.content)%2 == 1 {
			archive.WriteByte('\n')
		}
	}
	return archive.Bytes()
}

// entry is a file of a tar archive built by a test.
//
// This type was written by an AI agent (Claude).
type entry struct {
	// name is the name of the file.
	name string
	// kind is its tar type flag.
	kind byte
	// content is its content.
	content []byte
}

// tarArchive builds a tar archive with the given files.
//
// This function was written by an AI agent (Claude).
func tarArchive(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var archive bytes.Buffer
	writer := tar.NewWriter(&archive)
	for _, e := range entries {
		header := &tar.Header{Name: e.name, Typeflag: e.kind, Mode: 0o644, Size: int64(len(e.content))}
		if e.kind == tar.TypeDir {
			header.Size = 0
		}
		if err := writer.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write(e.content); e.kind != tar.TypeDir && err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

// gzipped compresses with gzip.
//
// This function was written by an AI agent (Claude).
func gzipped(t *testing.T, content []byte) []byte {
	t.Helper()
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return compressed.Bytes()
}

// validControl is a control file with the three fields.
const validControl = "Package: tool\nVersion: 1.2-3\nArchitecture: amd64\n"

// debianBinary is the member debian-binary of the current format.
var debianBinary = member{debianBinaryMember, []byte("2.0\n")}

// controlTar is a plain control archive with the given control file.
//
// This function was written by an AI agent (Claude).
func controlTar(t *testing.T, control string) member {
	t.Helper()
	return member{controlArchiveMember, tarArchive(t, entry{"./control", tar.TypeReg, []byte(control)})}
}

// TestReadControlFormats checks the variants of the .deb format that are
// accepted: a plain control archive, members with names that start with an
// underscore before it, a longer debian-binary of odd size, a control
// directory before the control file, and a control file named without ./.
//
// This test was written by an AI agent (Claude).
func TestReadControlFormats(t *testing.T) {
	cases := map[string][]byte{
		"plain control archive": arArchive(debianBinary, controlTar(t, validControl)),
		"underscore members":    arArchive(debianBinary, member{"_gpgorigin", []byte("signature")}, member{"_other", nil}, controlTar(t, validControl)),
		"long debian-binary":    arArchive(member{debianBinaryMember, []byte("2.0\nsome more text\n.")}, controlTar(t, validControl)),
		"control directory": arArchive(debianBinary, member{controlArchiveMember + ".gz", gzipped(t, tarArchive(t,
			entry{"./", tar.TypeDir, nil},
			entry{"./control", tar.TypeDir, nil},
			entry{"./md5sums", tar.TypeReg, []byte("x")},
			entry{"control", tar.TypeReg, []byte(validControl)}))}),
	}
	for name, archive := range cases {
		t.Run(name, func(t *testing.T) {
			text, err := readControl(bytes.NewReader(archive))
			if err != nil || string(text) != validControl {
				t.Fatalf("got %q, %v", text, err)
			}
		})
	}
}

// TestReadControlErrors checks the .deb files that cannot be read as
// packages, and the error that each gives.
//
// This test was written by an AI agent (Claude).
func TestReadControlErrors(t *testing.T) {
	valid := arArchive(debianBinary, controlTar(t, validControl))
	badEnd := bytes.Clone(valid)
	badEnd[len(arMagic)+58] = 'x'
	badSize := bytes.Clone(valid)
	copy(badSize[len(arMagic)+48:], "four      ")
	cases := map[string]struct {
		archive []byte
		want    error
	}{
		"not an ar archive":        {[]byte("Package: tool\n"), ErrNotPackage},
		"empty ar archive":         {[]byte(arMagic), ErrNotPackage},
		"control first":            {arArchive(controlTar(t, validControl)), ErrNotPackage},
		"format version 3":         {arArchive(member{debianBinaryMember, []byte("3.0\n")}, controlTar(t, validControl)), ErrNotPackage},
		"header end not valid":     {badEnd, ErrNotPackage},
		"size not valid":           {badSize, ErrNotPackage},
		"cut inside a header":      {valid[:len(arMagic)+30], ErrNotPackage},
		"cut inside debian-binary": {valid[:len(arMagic)+arHeaderSize+2], ErrNotPackage},
		"cut after debian-binary":  {valid[:len(arMagic)+arHeaderSize+4+20], ErrNotPackage},
		"no control archive":       {arArchive(debianBinary), ErrNoControl},
		"data before control":      {arArchive(debianBinary, member{"data.tar.gz", nil}, controlTar(t, validControl)), ErrNoControl},
		"unknown compression":      {arArchive(debianBinary, member{controlArchiveMember + ".bz2", nil}), ErrNoControl},
		"no control file":          {arArchive(debianBinary, member{controlArchiveMember, tarArchive(t, entry{"./md5sums", tar.TypeReg, []byte("x")})}), ErrNoControl},
		"gzip not valid":           {arArchive(debianBinary, member{controlArchiveMember + ".gz", []byte("not gzip")}), ErrInvalidControl},
		"xz not valid":             {arArchive(debianBinary, member{controlArchiveMember + ".xz", []byte("not xz")}), ErrInvalidControl},
		"zstd not valid":           {arArchive(debianBinary, member{controlArchiveMember + ".zst", []byte("not zstd")}), ErrInvalidControl},
		"tar not valid":            {arArchive(debianBinary, member{controlArchiveMember, bytes.Repeat([]byte("x"), 600)}), ErrInvalidControl},
		"control file too large":   {arArchive(debianBinary, controlTar(t, strings.Repeat("x", maxControlSize+1))), ErrInvalidControl},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := readControl(bytes.NewReader(c.archive)); !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
		})
	}
}

// TestParseControl checks the fields read from control files with comments,
// continuation lines, names in any case, empty lines before the paragraph
// and a second paragraph, which is not read.
//
// This test was written by an AI agent (Claude).
func TestParseControl(t *testing.T) {
	text := "\n# a comment\npackage:   tool  \nDescription: a tool\n for tests\n\tand more\nVERSION: 1:1.2-3~bpo1\nArchitecture: arm64\n\nPackage: other\nPackage: again\n"
	fields, err := parseControl([]byte(text))
	if err != nil || fields != (controlFields{"tool", "1:1.2-3~bpo1", "arm64"}) {
		t.Fatalf("got %+v, %v", fields, err)
	}
}

// TestParseControlErrors checks the control files that are not valid or
// lack a field, and the error that each gives.
//
// This test was written by an AI agent (Claude).
func TestParseControlErrors(t *testing.T) {
	cases := map[string]struct {
		text    string
		want    error
		problem string
	}{
		"no Package":         {"Version: 1\nArchitecture: all\n", ErrMissingField, "Package"},
		"no Version":         {"Package: tool\nArchitecture: all\n", ErrMissingField, "Version"},
		"empty Architecture": {"Package: tool\nVersion: 1\nArchitecture:\n", ErrMissingField, "Architecture"},
		"empty file":         {"", ErrMissingField, "Package"},
		"repeated field":     {validControl + "version: 2\n", ErrInvalidControl, "the field version appears twice"},
		"line without colon": {"Package tool\n", ErrInvalidControl, "line 1 is not a field"},
		"field without name": {": tool\n", ErrInvalidControl, "line 1 is not a field"},
		"continuation first": {" tool\n", ErrInvalidControl, "line 1 continues"},
		"line too long":      {"Package: " + strings.Repeat("x", maxControlSize) + "\n", ErrInvalidControl, "too long"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := parseControl([]byte(c.text))
			if !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.problem) {
				t.Fatalf("got %v, want %v with %q", err, c.want, c.problem)
			}
		})
	}
}

// TestReadPackageErrors checks that a file that cannot be opened, and a
// package whose control file is not valid, are errors.
//
// This test was written by an AI agent (Claude).
func TestReadPackageErrors(t *testing.T) {
	if _, err := readPackage(filepath.Join(t.TempDir(), "missing.deb")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing: got %v", err)
	}
	path := filepath.Join(t.TempDir(), "bad.deb")
	if err := os.WriteFile(path, arArchive(debianBinary, controlTar(t, "Package: tool\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readPackage(path); !errors.Is(err, ErrMissingField) {
		t.Fatalf("bad control: got %v", err)
	}
}
