package systemd

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Runner runs a command and waits for it to end. The Manager runs systemctl
// and loginctl through it; tests replace it, so that they never run systemd
// (decision 0013).
//
// This interface was written by an AI agent (Claude).
type Runner interface {
	// Run runs the command with its arguments and returns what it wrote to
	// its standard output. A command that fails returns an error with what
	// it wrote.
	Run(ctx context.Context, name string, args ...string) (string, error)
}

// execRunner runs commands with os/exec.
//
// This type was written by an AI agent (Claude).
type execRunner struct{}

// Run runs the command and returns its standard output, or an error with
// its standard error output when it fails.
//
// This function was written by an AI agent (Claude).
func (execRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	command := exec.CommandContext(ctx, name, args...)
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		return stdout.String(), fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
