package domain

import (
	"errors"
	"fmt"
	"time"
)

// ActionKey names a scheduled action in the state file (decision 0007): the
// resource and the configuration field of its schedule, such as
// update_schedule, snapshot_schedule or snapshot_clean_schedule.
//
// This type was written by an AI agent (Claude).
type ActionKey struct {
	// Resource is the resource the action belongs to.
	Resource ResourceRef
	// Field is the configuration field of the schedule of the action.
	Field string
}

// String returns the key as "<kind> <name> <field>", for messages and logs.
//
// This function was written by an AI agent (Claude).
func (k ActionKey) String() string {
	return fmt.Sprintf("%s %s", k.Resource, k.Field)
}

// ActionRecord is what the state file records about a scheduled action
// (decision 0007).
//
// This type was written by an AI agent (Claude).
type ActionRecord struct {
	// FirstSeen is when an execution found the action in the configuration
	// for the first time.
	FirstSeen time.Time
	// LastSuccess is when the action last succeeded, or the zero time until
	// it succeeds for the first time.
	LastSuccess time.Time
}

// ExecutionResult is the result of an execution of Apothikarios, as the
// state file records it.
//
// This type was written by an AI agent (Claude).
type ExecutionResult string

// The two results of an execution (decision 0007).
//
// These constants were written by an AI agent (Claude).
const (
	// ExecutionSuccess is an execution where nothing failed.
	ExecutionSuccess ExecutionResult = "success"
	// ExecutionFailure is an execution where something failed.
	ExecutionFailure ExecutionResult = "failure"
)

// ExecutionRecord is the last execution of Apothikarios, which the state
// file keeps only as information: no scheduled action depends on it
// (decision 0007).
//
// This type was written by an AI agent (Claude).
type ExecutionRecord struct {
	// StartedAt is when the execution started.
	StartedAt time.Time
	// FinishedAt is when the execution finished.
	FinishedAt time.Time
	// Result is the result of the execution.
	Result ExecutionResult
}

// State is the content of the state file (decision 0007): the last
// execution and a record per scheduled action. Its zero value is the empty
// state of a first execution, with no state file yet.
//
// This type was written by an AI agent (Claude).
type State struct {
	// LastExecution is the last execution, or nil before the first one
	// finishes.
	LastExecution *ExecutionRecord
	// Actions holds the record of each scheduled action.
	Actions map[ActionKey]ActionRecord
}

// ConfiguredActions returns the key of every scheduled action of the
// configuration: each schedule that a resource sets, in the order of the
// file. The execution schedule is not an action of a resource: the timer
// runs it.
//
// This function was written by an AI agent (Claude).
func ConfiguredActions(configuration Configuration) []ActionKey {
	var keys []ActionKey
	for _, at := range configurationSchedules(configuration) {
		if at.resource != nil && at.schedule != nil {
			keys = append(keys, ActionKey{Resource: *at.resource, Field: at.property})
		}
	}
	return keys
}

// Prune removes from the state the records of the actions that are no
// longer in the configuration: those of resources removed from it
// (REQ-036), and those of schedules removed from a resource that is still in
// it, so that adding the schedule again starts from a new first_seen
// (decision 0007). It returns the keys it removed.
//
// This function was written by an AI agent (Claude).
func (s *State) Prune(configuration Configuration) []ActionKey {
	configured := make(map[ActionKey]bool)
	for _, key := range ConfiguredActions(configuration) {
		configured[key] = true
	}
	var removed []ActionKey
	for key := range s.Actions {
		if !configured[key] {
			removed = append(removed, key)
			delete(s.Actions, key)
		}
	}
	return removed
}

// LockHolder is the execution that holds the lock, as the lock file says
// (decision 0007). Its fields are zero when the lock is held but the file
// does not say by whom yet, which happens in the instant between taking the
// lock and writing it.
//
// This type was written by an AI agent (Claude).
type LockHolder struct {
	// PID is the process ID of the execution.
	PID int
	// Machine is the name of the machine where it runs.
	Machine string
	// StartedAt is when it took the lock.
	StartedAt time.Time
}

// ErrLockHeld is the error, wrapped in a *LockHeldError, of a lock request
// that fails because another execution holds the lock (REQ-093).
var ErrLockHeld = errors.New("another execution holds the lock")

// LockHeldError reports that another execution holds the lock, and which
// one (REQ-093, REQ-096).
//
// This type was written by an AI agent (Claude).
type LockHeldError struct {
	// Holder is the execution that holds the lock.
	Holder LockHolder
}

// Error returns the message of the error, with the holder when it is known.
//
// This function was written by an AI agent (Claude).
func (e *LockHeldError) Error() string {
	if e.Holder.PID == 0 {
		return ErrLockHeld.Error()
	}
	return fmt.Sprintf("%s: process %d on %s, since %s", ErrLockHeld, e.Holder.PID, e.Holder.Machine, e.Holder.StartedAt.UTC().Format(time.RFC3339))
}

// Unwrap returns ErrLockHeld, so that errors.Is finds it.
//
// This function was written by an AI agent (Claude).
func (e *LockHeldError) Unwrap() error {
	return ErrLockHeld
}
