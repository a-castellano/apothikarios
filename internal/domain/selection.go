package domain

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.opentelemetry.io/otel/attribute"
)

// SnapshotsNotFoundError reports the snapshots of a fixed list that the
// resource does not have (REQ-051).
//
// This type was written by an AI agent (Claude).
type SnapshotsNotFoundError struct {
	// Owner is the resource whose snapshots were listed.
	Owner SnapshotOwner
	// Names are the listed snapshots that do not exist.
	Names []string
}

// Error returns the message of the error, naming every missing snapshot.
//
// This function was written by an AI agent (Claude).
func (e *SnapshotsNotFoundError) Error() string {
	return fmt.Sprintf("%s %s has no snapshots named %s", e.Owner.Kind, e.Owner.Name, strings.Join(e.Names, ", "))
}

// SelectSnapshots returns the snapshots of the owner that a selection uses,
// oldest first, which is the order in which they are combined (REQ-050):
//
//   - SelectLatest, or an empty mode, uses the most recent snapshot.
//   - SelectLast uses the N most recent ones, or all of them when the
//     resource has fewer than N.
//   - SelectList uses the listed ones. A listed snapshot that the resource
//     does not have is an error (REQ-051).
//
// A resource without snapshots gives an empty result and no error: whatever
// uses it has to wait until it has one.
//
// This function was written by an AI agent (Claude).
func SelectSnapshots(ctx context.Context, owner SnapshotOwner, selection SnapshotSelection, index SnapshotIndex) ([]Snapshot, error) {
	ctx, span, log := startSpan(ctx, "SelectSnapshots",
		attribute.String(attributeResourceKind, string(owner.Kind)),
		attribute.String(attributeResourceName, owner.Name))
	defer span.End()

	available := index.Of(owner)
	var selected []Snapshot
	switch selection.Mode {
	case SelectLast:
		start := max(len(available)-selection.Last, 0)
		selected = available[start:]
	case SelectList:
		var missing []string
		for _, name := range selection.List {
			position := slices.IndexFunc(available, func(s Snapshot) bool { return s.Name == name })
			if position < 0 {
				missing = append(missing, name)
				continue
			}
			selected = append(selected, available[position])
		}
		if len(missing) > 0 {
			err := &SnapshotsNotFoundError{Owner: owner, Names: missing}
			failSpan(ctx, span, log, "cannot select listed snapshots", err)
			return nil, err
		}
		// The list may be written in any order; snapshots are always
		// combined from the oldest to the newest.
		sortByCreation(selected)
	default:
		if len(available) > 0 {
			selected = available[len(available)-1:]
		}
	}
	span.SetAttributes(attribute.Int(attributeSnapshotsCount, len(selected)))
	log.DebugContext(ctx, "snapshots selected", logKeyResource, owner.Name, logKeyCount, len(selected))
	return selected, nil
}
