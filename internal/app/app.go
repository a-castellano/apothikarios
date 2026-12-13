package app

import (
	"context"
	"errors"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// ErrInvalidConfiguration is the error, wrapped in an
// *InvalidConfigurationError, of a configuration that does not pass the
// configuration check: the command does not start (REQ-029).
var ErrInvalidConfiguration = errors.New("the configuration is not valid")

// ErrResourceNotFound is a resource that a command names but that does not
// exist where the command looks for it: in the configuration, or in aptly.
var ErrResourceNotFound = errors.New("resource not found")

// ErrSnapshotPublished is a snapshot of a resource missing from the
// configuration that a publication still publishes, so that neither the
// snapshot nor its resource can be removed (REQ-107, decision 0008).
var ErrSnapshotPublished = errors.New("snapshot is still published")

// InvalidConfigurationError reports every problem of a configuration that
// does not pass the configuration check (REQ-013, REQ-014).
//
// This type was written by an AI agent (Claude).
type InvalidConfigurationError struct {
	// Problems are the problems found, one per error: the error of a file
	// that cannot be read or is not valid YAML, every error of the schema,
	// or every error of the semantic checks.
	Problems []error
	// Err is the error as the check returned it, so that errors.Is and
	// errors.As find what it wraps, such as a missing file.
	Err error
}

// Error returns the message of the error, with the problems.
//
// This function was written by an AI agent (Claude).
func (e *InvalidConfigurationError) Error() string {
	return ErrInvalidConfiguration.Error() + ": " + e.Err.Error()
}

// Unwrap returns ErrInvalidConfiguration and the error of the check.
//
// This function was written by an AI agent (Claude).
func (e *InvalidConfigurationError) Unwrap() []error {
	return []error{ErrInvalidConfiguration, e.Err}
}

// Services are the ports that work on aptly and on the machine, built from
// the configuration once it has passed the check: the aptly API client
// needs its api section, the notifier its webhooks and the state store its
// state_file.
//
// This type was written by an AI agent (Claude).
type Services struct {
	// Version checks the version of aptly.
	Version domain.AptlyVersionChecker
	// Mirrors manages the mirrors of aptly.
	Mirrors domain.MirrorRepository
	// LocalRepos manages the local repos of aptly.
	LocalRepos domain.LocalRepoRepository
	// Snapshots manages the snapshots of aptly.
	Snapshots domain.SnapshotRepository
	// Publications manages the publications of aptly.
	Publications domain.PublicationRepository
	// VerificationKeys manages the verification keys of aptly.
	VerificationKeys domain.VerificationKeyRepository
	// Database runs the database cleanup of aptly.
	Database domain.DatabaseCleaner
	// PackageFiles reads the .deb files of the directories of local repos.
	PackageFiles domain.PackageFileReader
	// Notifier sends the webhooks.
	Notifier domain.ChangeNotifier
	// State loads and saves the state file.
	State domain.StateStore
	// Lock is the lock of the executions.
	Lock domain.ExecutionLock
	// Timer manages the systemd units of the timer.
	Timer domain.TimerManager
}

// Dependencies are what the use cases need from the outside.
//
// This type was written by an AI agent (Claude).
type Dependencies struct {
	// Configuration reads the configuration file.
	Configuration domain.ConfigurationReader
	// Creator creates the configuration file.
	Creator domain.ConfigurationCreator
	// Connect builds the services from a configuration that passed the
	// check.
	Connect func(ctx context.Context, configuration domain.Configuration) (Services, error)
	// Terminal is where the user is asked, when there is a terminal.
	Terminal domain.Terminal
	// ConfigPath is the path of the configuration file, which the systemd
	// service names (decision 0009). It is made absolute when it is not.
	ConfigPath string
	// Now returns the current time. It is time.Now outside the tests.
	Now func() time.Time
	// Location is the time zone in which schedules are read: the local time
	// zone of the machine (decision 0003).
	Location *time.Location
}

// App runs the use cases.
//
// This type was written by an AI agent (Claude).
type App struct {
	// dependencies are what the use cases need from the outside.
	dependencies Dependencies
}

// New returns the use cases with their dependencies. A nil Now is time.Now,
// and a nil Location is time.Local.
//
// This function was written by an AI agent (Claude).
func New(dependencies Dependencies) *App {
	if dependencies.Now == nil {
		dependencies.Now = time.Now
	}
	if dependencies.Location == nil {
		dependencies.Location = time.Local
	}
	return &App{dependencies: dependencies}
}

// now returns the current time.
//
// This function was written by an AI agent (Claude).
func (a *App) now() time.Time {
	return a.dependencies.Now()
}

// scheduled reports whether the execution is a scheduled one: one that runs
// without a terminal (decision 0008).
//
// This function was written by an AI agent (Claude).
func (a *App) scheduled() bool {
	return a.dependencies.Terminal == nil || !a.dependencies.Terminal.Interactive()
}

// unavailable reports whether an error says that aptly cannot be relied on,
// which aborts the execution (REQ-099).
//
// This function was written by an AI agent (Claude).
func unavailable(err error) bool {
	return errors.Is(err, domain.ErrAptlyUnavailable)
}
