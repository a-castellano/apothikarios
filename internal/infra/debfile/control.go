package debfile

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"
)

// The fields of the control file that identify a package.
const (
	fieldPackage      = "Package"
	fieldVersion      = "Version"
	fieldArchitecture = "Architecture"
)

// controlFields is what the control file says about a package.
//
// This type was written by an AI agent (Claude).
type controlFields struct {
	// name is the value of the Package field.
	name string
	// version is the value of the Version field.
	version string
	// architecture is the value of the Architecture field.
	architecture string
}

// parseControl reads the Package, Version and Architecture fields of a
// control file.
//
// A control file is a paragraph of fields in the deb822 format: each field
// starts a line with its name, a colon and its value; a line that starts
// with a space or a tab continues the value of the field before it. Field
// names are compared without case, as dpkg does. The paragraph ends at the
// first empty line after a field. Every field must appear once at most, and
// the three fields must be present and not empty.
//
// This function was written by an AI agent (Claude).
func parseControl(text []byte) (controlFields, error) {
	values := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(text))
	scanner.Buffer(make([]byte, 0, 4096), maxControlSize)
	for line := 1; scanner.Scan(); line++ {
		content := scanner.Text()
		if strings.TrimSpace(content) == "" {
			if len(values) > 0 {
				break
			}
			continue
		}
		if err := parseLine(values, content, line); err != nil {
			return controlFields{}, err
		}
	}
	if err := scanner.Err(); err != nil {
		return controlFields{}, fmt.Errorf("%w: %w", ErrInvalidControl, err)
	}
	return fieldsOf(values)
}

// parseLine reads a line of the control file that is not empty into the
// fields read so far, keyed by their names in lowercase: a field, a
// continuation of the field before it, which is not needed, or a comment,
// which dpkg also skips.
//
// This function was written by an AI agent (Claude).
func parseLine(values map[string]string, content string, line int) error {
	switch content[0] {
	case ' ', '\t':
		if len(values) == 0 {
			return fmt.Errorf("%w: line %d continues a field that does not exist", ErrInvalidControl, line)
		}
		return nil
	case '#':
		return nil
	}
	name, value, found := strings.Cut(content, ":")
	key := strings.ToLower(strings.TrimSpace(name))
	if !found || key == "" {
		return fmt.Errorf("%w: line %d is not a field", ErrInvalidControl, line)
	}
	if _, repeated := values[key]; repeated {
		return fmt.Errorf("%w: the field %s appears twice", ErrInvalidControl, strings.TrimSpace(name))
	}
	values[key] = strings.TrimSpace(value)
	return nil
}

// fieldsOf takes the three fields that identify a package out of the fields
// of the control file, which are keyed by their names in lowercase.
//
// This function was written by an AI agent (Claude).
func fieldsOf(values map[string]string) (controlFields, error) {
	fields := controlFields{
		name:         values[strings.ToLower(fieldPackage)],
		version:      values[strings.ToLower(fieldVersion)],
		architecture: values[strings.ToLower(fieldArchitecture)],
	}
	for _, field := range []string{fieldPackage, fieldVersion, fieldArchitecture} {
		if values[strings.ToLower(field)] == "" {
			return controlFields{}, fmt.Errorf("%w: %s", ErrMissingField, field)
		}
	}
	return fields, nil
}
