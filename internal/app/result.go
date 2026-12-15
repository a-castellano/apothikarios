package app

import (
	"github.com/a-castellano/apothikarios/internal/domain"
)

// MissingPackages are the packages of a local repo that no file of its
// directory holds, which are only warned about while the repo does not
// synchronize one to one (REQ-039).
//
// This type was written by an AI agent (Claude).
type MissingPackages struct {
	// Repo is the name of the local repo.
	Repo string
	// Packages are the packages missing from the directory.
	Packages []domain.Package
}

// Waiting is a resource that cannot be generated or created yet, because
// what it uses has no snapshot yet: a merge whose sources have none, or a
// publication with components that have nothing to publish.
//
// This type was written by an AI agent (Claude).
type Waiting struct {
	// Resource is the resource that waits.
	Resource domain.ResourceRef
	// For names what it waits for: the sources of a merge, or the
	// components of a publication.
	For []string
}

// KeptSnapshot is a snapshot that a cleaning would remove but that aptly
// does not allow removing, for example because another snapshot uses it as
// a source (REQ-073). It is kept, and it is not a failure.
//
// This type was written by an AI agent (Claude).
type KeptSnapshot struct {
	// Resource is the resource the snapshot belongs to.
	Resource domain.ResourceRef
	// Snapshot is the name of the snapshot.
	Snapshot string
	// Reason is what aptly answered.
	Reason error
}

// ExecutionResult is the result of a use case that changes aptly: state
// maintain, mirror update, local-repo sync and snapshot create. In a dry run
// it says what the execution would do, and nothing has changed (REQ-103).
//
// This type was written by an AI agent (Claude).
type ExecutionResult struct {
	// DryRun says that the execution was a dry run.
	DryRun bool
	// ToCreate are the resources of the configuration that aptly did not
	// have when the execution started, reported before the run (REQ-032).
	ToCreate []domain.ResourceRef
	// Discrepancies are the settings that differ between the configuration
	// and aptly (REQ-033). Each resource with one is a failed resource.
	Discrepancies []domain.Discrepancy
	// Unmanaged are the resources of aptly missing from the configuration
	// that stay in aptly: the user did not remove them, or there was no
	// terminal to ask in (REQ-034).
	Unmanaged []domain.UnmanagedResource
	// Changes are the changes made, failed or, in a dry run, that would be
	// made, in the order in which they happened. A change with an error is
	// a failed step. They are also the webhooks sent, or that a dry run
	// would send (decision 0010).
	Changes []domain.Change
	// MissingPackages are the packages of local repos that no file of their
	// directories holds (REQ-039).
	MissingPackages []MissingPackages
	// Waiting are the merges and publications that wait for snapshots.
	Waiting []Waiting
	// Blocked are the resources that were not updated because a resource
	// they depend on failed (REQ-098).
	Blocked []domain.BlockedResource
	// Kept are the snapshots that aptly did not allow removing (REQ-073).
	Kept []KeptSnapshot
	// DatabaseCleaned says that the aptly database cleanup ran (REQ-078).
	DatabaseCleaned bool
	// Timer is what keeping the timer up to date did (REQ-091), or empty
	// when it did not run.
	Timer domain.TimerUpdate
	// Errors are the failures that belong to no change: the state file
	// that cannot be saved, the timer that cannot be updated, the database
	// cleanup that fails, or a question that cannot be asked.
	Errors []error
	// Aborted says that the execution was aborted because aptly was not
	// available (REQ-099).
	Aborted bool
}

// Failed reports whether something failed in the execution: a change, a
// resource that differs from aptly, or any other error (REQ-098). It is
// what makes the execution exit with 2 (decision 0008).
//
// This function was written by an AI agent (Claude).
func (r ExecutionResult) Failed() bool {
	if r.Aborted || len(r.Discrepancies) > 0 || len(r.Errors) > 0 {
		return true
	}
	for _, change := range r.Changes {
		if change.Err != nil {
			return true
		}
	}
	return false
}
