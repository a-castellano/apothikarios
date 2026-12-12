package cli

import (
	"errors"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/config"
)

// The exit codes of decision 0008.
//
// These constants were written by an AI agent (Claude).
const (
	// ExitOK is an execution that went well, or a scheduled execution
	// rejected because another one was running (REQ-097).
	ExitOK = 0
	// ExitNotStarted is a command that did not start: the configuration
	// has errors, or, as the developer settled for the command line
	// milestone, the command line is not valid, the configuration file is
	// missing, or config init finds the file already there.
	ExitNotStarted = 1
	// ExitFailed is an execution in which something failed once it was
	// running: some resources failed and it went on with the others
	// (REQ-098), state check found resources that differ or are missing,
	// or, as the developer settled, any other error of a running command.
	ExitFailed = 2
	// ExitAptlyUnavailable is an execution aborted because aptly was not
	// available or its version is older than 1.6.3 (REQ-099, REQ-003).
	ExitAptlyUnavailable = 3
	// ExitLockHeld is a manual execution rejected because another one was
	// running (REQ-093).
	ExitLockHeld = 4
)

// exitCode returns the exit code of a command that ended with an error. A
// scheduled execution is one without a terminal, which tells 0 from 4 when
// the lock rejects it (decision 0008).
//
// This function was written by an AI agent (Claude).
func exitCode(err error, scheduled bool) int {
	var held *domain.LockHeldError
	switch {
	case err == nil:
		return ExitOK
	case errors.As(err, &held):
		if scheduled {
			return ExitOK
		}
		return ExitLockHeld
	case errors.Is(err, domain.ErrAptlyUnavailable), errors.Is(err, domain.ErrUnsupportedAptlyVersion):
		return ExitAptlyUnavailable
	case errors.Is(err, app.ErrInvalidConfiguration), errors.Is(err, config.ErrExists), errors.Is(err, errNotCreated):
		return ExitNotStarted
	default:
		return ExitFailed
	}
}

// errNotCreated is a missing configuration file that the user did not
// create when the command offered it, or that could not be offered because
// there is no terminal (decision 0006).
var errNotCreated = errors.New("the configuration file does not exist and was not created")
