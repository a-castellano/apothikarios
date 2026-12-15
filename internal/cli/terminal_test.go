//go:build integration_tests || unit_tests || cli_tests || cli_unit_tests

package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/infra/config"
)

// TestConfirm checks the answers of the terminal: y and yes, in any case,
// are yes; anything else, an empty answer included, is no; an input that
// ends without an answer is an error. The question goes to the output,
// never to the standard output of the command.
//
// This test was written by an AI agent (Claude).
func TestConfirm(t *testing.T) {
	tests := map[string]bool{"y\n": true, "YES\n": true, " Yes \n": true, "yes": true, "n\n": false, "\n": false, "maybe\n": false}
	for input, want := range tests {
		var output bytes.Buffer
		terminal := newTerminal(strings.NewReader(input), &output, true)
		got, err := terminal.Confirm(t.Context(), "Remove mirror old?")
		if err != nil || got != want || output.String() != "Remove mirror old? [y/N] " {
			t.Errorf("%q: answer %t, error %v, output %q", input, got, err, output.String())
		}
	}
	terminal := newTerminal(strings.NewReader(""), &bytes.Buffer{}, true)
	if _, err := terminal.Confirm(t.Context(), "Remove?"); err == nil {
		t.Fatal("no error for an input that ends")
	}
	terminal = newTerminal(strings.NewReader("y\n"), failingWriter{}, true)
	if _, err := terminal.Confirm(t.Context(), "Remove?"); err == nil {
		t.Fatal("no error for a question that cannot be written")
	}
}

// TestInteractive checks that neither /dev/null, the standard input of a
// systemd service, nor a regular file, nor a pipe, is a terminal, so that
// executions from a timer, cron or a script count as scheduled.
//
// This test was written by an AI agent (Claude).
func TestInteractive(t *testing.T) {
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()
	file, err := os.CreateTemp(t.TempDir(), "input")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	for _, input := range []*os.File{devNull, file, reader} {
		if NewTerminal(input, &bytes.Buffer{}).Interactive() {
			t.Errorf("%s is taken for a terminal", input.Name())
		}
	}
	if !newTerminal(strings.NewReader(""), &bytes.Buffer{}, true).Interactive() {
		t.Fatal("an interactive terminal is not interactive")
	}
}

// TestOfferConfiguration checks the offer to create a missing
// configuration file (decision 0006): in a terminal, accepting creates it
// and ends with 0 without running the command; declining, an answer that
// cannot be read, or a file that cannot be created end with 1. Without a
// terminal nothing is asked, and the command reports the missing file.
//
// This test was written by an AI agent (Claude).
func TestOfferConfiguration(t *testing.T) {
	anything := gomock.Any()
	tests := []struct {
		name      string
		terminal  *fakeTerminal
		expect    func(h *harness)
		code      int
		questions int
		output    string
	}{
		{
			name: "accepted", terminal: &fakeTerminal{interactive: true, answer: true}, code: ExitOK, questions: 1,
			expect: func(h *harness) { h.useCases.EXPECT().InitConfiguration(anything).Return(nil) },
			output: "has been created: edit it and run the command again",
		},
		{
			name: "declined", terminal: &fakeTerminal{interactive: true}, code: ExitNotStarted, questions: 1,
			expect: func(*harness) {}, output: `"msg":"configuration file has not been created"`,
		},
		{
			name: "answer not read", terminal: &fakeTerminal{interactive: true, err: errors.New("EOF")}, code: ExitNotStarted, questions: 1,
			expect: func(*harness) {}, output: "was not created: EOF",
		},
		{
			name: "not created", terminal: &fakeTerminal{interactive: true, answer: true}, code: ExitNotStarted, questions: 1,
			expect: func(h *harness) {
				h.useCases.EXPECT().InitConfiguration(anything).Return(errors.New("permission denied"))
			},
			output: "permission denied",
		},
		{
			name: "without a terminal", terminal: &fakeTerminal{}, code: ExitNotStarted,
			expect: func(h *harness) {
				missing := fmt.Errorf("%w: %s", config.ErrNotFound, h.configPath)
				h.useCases.EXPECT().CheckState(anything).Return(app.StateCheckResult{}, &app.InvalidConfigurationError{Problems: []error{missing}, Err: missing})
			},
			output: "the configuration file does not exist",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			if err := os.Remove(h.configPath); err != nil {
				t.Fatal(err)
			}
			h.terminal = tc.terminal
			tc.expect(h)
			if code := h.run(t, "state", "check"); code != tc.code {
				t.Fatalf("exit code %d, output %s", code, h.stdout.String())
			}
			if len(tc.terminal.questions) != tc.questions || !strings.Contains(h.stdout.String(), tc.output) {
				t.Fatalf("questions %q, output %s", tc.terminal.questions, h.stdout.String())
			}
		})
	}
}

// TestQuestionWithoutTerminal checks, on the real use cases and adapters,
// that a command that would ask to create the missing configuration file
// ends with an error when there is no terminal, and changes nothing: the
// file and its directory are not created.
//
// This test was written by an AI agent (Claude).
func TestQuestionWithoutTerminal(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "apothikarios")
	path := filepath.Join(directory, "config.yaml")
	var output bytes.Buffer
	ctx := captureContext(t, &output)
	code := Run(ctx, Environment{
		Stdout:   &output,
		Stderr:   &output,
		Terminal: NewTerminal(devNull(t), &output),
		Factory:  NewFactory("1.2.3", testEnvironment(t)),
	}, []string{"--config", path, "state", "maintain"})
	if code != ExitNotStarted {
		t.Fatalf("exit code %d, output %s", code, output.String())
	}
	if _, err := os.Stat(directory); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the directory of the configuration was created: %v", err)
	}
	if strings.Contains(output.String(), "[y/N]") || !strings.Contains(output.String(), "the configuration file does not exist") {
		t.Fatalf("output %s", output.String())
	}
}
