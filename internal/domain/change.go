package domain

import (
	"strings"
	"time"
)

// ChangeEvent is a kind of change that Apothikarios makes in aptly, written
// as "<kind>.<action>" (decision 0010).
//
// This type was written by an AI agent (Claude).
type ChangeEvent string

// The changes of decision 0010. A failed action uses Failed.
//
// These constants were written by an AI agent (Claude).
const (
	// EventMirrorCreated is a mirror of the configuration created in aptly.
	EventMirrorCreated ChangeEvent = "mirror.created"
	// EventLocalRepoCreated is a local repo created in aptly.
	EventLocalRepoCreated ChangeEvent = "local_repo.created"
	// EventPublicationCreated is a publication created in aptly.
	EventPublicationCreated ChangeEvent = "publication.created"
	// EventMirrorRemoved is a mirror missing from the configuration removed
	// from aptly.
	EventMirrorRemoved ChangeEvent = "mirror.removed"
	// EventLocalRepoRemoved is a local repo missing from the configuration
	// removed from aptly.
	EventLocalRepoRemoved ChangeEvent = "local_repo.removed"
	// EventPublicationRemoved is a publication missing from the
	// configuration removed from aptly.
	EventPublicationRemoved ChangeEvent = "publication.removed"
	// EventMirrorUpdated is a mirror update.
	EventMirrorUpdated ChangeEvent = "mirror.updated"
	// EventLocalRepoUpdated is a local repo whose packages changed.
	EventLocalRepoUpdated ChangeEvent = "local_repo.updated"
	// EventSnapshotCreated is a snapshot of a resource created.
	EventSnapshotCreated ChangeEvent = "snapshot.created"
	// EventSnapshotRemoved is a snapshot removed by a cleaning, or with a
	// resource missing from the configuration (REQ-107).
	EventSnapshotRemoved ChangeEvent = "snapshot.removed"
	// EventMergeCreated is a merge generated.
	EventMergeCreated ChangeEvent = "merge.created"
	// EventPublicationUpdated is a publication that switched the snapshot
	// of one or more components.
	EventPublicationUpdated ChangeEvent = "publication.updated"
	// EventVerificationKeyAdded is a GPG verification key added to aptly.
	EventVerificationKeyAdded ChangeEvent = "verification_key.added"
	// EventExecutionAborted is an execution aborted because aptly was not
	// available (REQ-099).
	EventExecutionAborted ChangeEvent = "execution.aborted"
)

// KindVerificationKey is the kind of the changes of a GPG verification key
// (decision 0010). A verification key is not one of the four kinds of
// resource of the configuration, so ResourceKind.Valid rejects it; only a
// Change uses it, with the name the key has in the configuration.
//
// This constant was written by an AI agent (Claude).
const KindVerificationKey ResourceKind = "verification_key"

// failedActions maps the past tense of each event to its action.
var failedActions = map[string]string{
	"created": "create",
	"removed": "remove",
	"updated": "update",
	"added":   "add",
}

// Failed returns the event of the failure of the same action, such as
// mirror.update_failed for mirror.updated (decision 0010). An event that
// already is a failure, or has no action, is returned as it is.
//
// This function was written by an AI agent (Claude).
func (e ChangeEvent) Failed() ChangeEvent {
	kind, past, found := strings.Cut(string(e), ".")
	action, known := failedActions[past]
	if !found || !known {
		return e
	}
	return ChangeEvent(kind + "." + action + "_failed")
}

// Change is a change that Apothikarios made in aptly, or tried to make, with
// everything Apothikarios knows about it (REQ-080). internal/infra/webhook
// turns it into a webhook.
//
// This type was written by an AI agent (Claude).
type Change struct {
	// Event is the kind of change.
	Event ChangeEvent
	// At is when the change happened.
	At time.Time
	// Resource is the resource the change is about. An execution.aborted
	// change is about no resource and leaves it empty.
	Resource ResourceRef
	// Snapshot is the snapshot created or removed, or the merge generated,
	// when there is one.
	Snapshot string
	// Origin is why the snapshot was created, when there is one.
	Origin SnapshotOrigin
	// Packages are the packages added and removed, when they are known.
	Packages *PackageDiff
	// Components holds, for a publication, the snapshot each component
	// publishes after the change.
	Components map[string]string
	// KeyIDs are the key IDs of a verification key added, or that could not
	// be added.
	KeyIDs []string
	// Err is the error of a failed change, or nil.
	Err error
}
