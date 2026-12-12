package domain

import "errors"

// The errors that tell the use cases what happened to an operation on
// aptly (REQ-099, decision 0012). The aptly client wraps every error it
// returns in one of them, with what exactly went wrong, so that a use case
// tells them apart with errors.Is without knowing the client.
var (
	// ErrAptlyRefused is an operation that aptly refused or failed: an
	// answer with an error from aptly, or a task that ended in FAILED. The
	// step fails, and the execution goes on with the other resources
	// (REQ-098).
	ErrAptlyRefused = errors.New("aptly refused or failed the operation")
	// ErrAptlyUnavailable is an aptly that cannot be relied on: it does not
	// answer, it answers too late, or a proxy in front of it says that it is
	// not available. The execution is aborted, with exit code 3.
	ErrAptlyUnavailable = errors.New("aptly is not available")
	// ErrUnsupportedAptlyVersion is an aptly older than 1.6.3 (REQ-003), or
	// one whose version cannot be read. The command stops without doing
	// anything else, with exit code 3.
	ErrUnsupportedAptlyVersion = errors.New("the version of aptly is not supported")
)
