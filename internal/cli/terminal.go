package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// Terminal is the terminal where a command asks the user (decision 0008).
// It writes each question to its output, which is the standard error, so
// that the standard output only carries the result of the command, and
// reads the answer from its input.
//
// This type was written by an AI agent (Claude).
type Terminal struct {
	// interactive says whether the input is a terminal.
	interactive bool
	// input reads the answers.
	input *bufio.Reader
	// output is where the questions are written.
	output io.Writer
}

// The terminal implements the port of the domain.
var _ domain.Terminal = (*Terminal)(nil)

// NewTerminal returns the terminal of the given input and output. It is
// interactive when the input is a terminal, and not a file, a pipe or
// /dev/null, as it is under a systemd timer, cron or a container without a
// TTY.
//
// This function was written by an AI agent (Claude).
func NewTerminal(input *os.File, output io.Writer) *Terminal {
	return newTerminal(input, output, isTerminal(input))
}

// newTerminal returns a terminal that reads from any reader, for the tests.
//
// This function was written by an AI agent (Claude).
func newTerminal(input io.Reader, output io.Writer, interactive bool) *Terminal {
	return &Terminal{interactive: interactive, input: bufio.NewReader(input), output: output}
}

// isTerminal reports whether a file is a terminal: one that answers the
// request for its terminal settings. Being a character device is not
// enough, since /dev/null, the standard input of systemd services, is one
// too.
//
// This function was written by an AI agent (Claude).
func isTerminal(file *os.File) bool {
	_, err := unix.IoctlGetTermios(int(file.Fd()), unix.TCGETS)
	return err == nil
}

// Interactive reports whether there is a terminal to ask in.
//
// This function was written by an AI agent (Claude).
func (t *Terminal) Interactive() bool {
	return t.interactive
}

// Confirm asks a yes or no question and returns whether the answer is yes:
// "y" or "yes", in any case. Any other answer, an empty one included, is
// no. An input that ends before an answer is an error.
//
// This function was written by an AI agent (Claude).
func (t *Terminal) Confirm(_ context.Context, question string) (bool, error) {
	if _, err := fmt.Fprintf(t.output, "%s [y/N] ", question); err != nil {
		return false, fmt.Errorf("the question cannot be asked: %w", err)
	}
	answer, err := t.input.ReadString('\n')
	if err != nil && (err != io.EOF || answer == "") {
		return false, fmt.Errorf("the answer cannot be read: %w", err)
	}
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return true, nil
	default:
		return false, nil
	}
}
