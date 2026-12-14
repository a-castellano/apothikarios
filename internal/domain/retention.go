package domain

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
)

// day is the length of a day of retention: keep_days counts whole days of
// 24 hours from the creation date that aptly records.
const day = 24 * time.Hour

// CleaningPlan says which snapshots of a resource a cleaning keeps and which
// it removes.
//
// This type was written by an AI agent (Claude).
type CleaningPlan struct {
	// Keep are the snapshots that stay, oldest first.
	Keep []Snapshot
	// Remove are the snapshots that the cleaning removes, oldest first.
	Remove []Snapshot
}

// PlanCleaning works out which snapshots of a resource a cleaning removes
// (REQ-071 to REQ-077), given its snapshots, its retention, the snapshots
// that cannot be removed, and the current time of the machine that runs
// Apothikarios.
//
// Without retention every snapshot is kept (REQ-077). Otherwise snapshots
// are walked from the newest to the oldest, by creation date (REQ-075):
//
//   - A protected snapshot, because it is published or because aptly does
//     not allow removing it, for example since a merge was made from it, is
//     always kept, and it takes one of the places that KeepLast gives
//     (REQ-076).
//   - Any other snapshot is kept while places of KeepLast are left, or when
//     it is younger than KeepDays days (REQ-074).
//
// Every snapshot that is not kept is removed, since it is not protected
// (REQ-071).
//
// This function was written by an AI agent (Claude).
func PlanCleaning(ctx context.Context, owner SnapshotOwner, snapshots []Snapshot, retention *Retention, protected func(string) bool, now time.Time) CleaningPlan {
	ctx, span, log := startSpan(ctx, "PlanCleaning",
		attribute.String(attributeResourceKind, string(owner.Kind)),
		attribute.String(attributeResourceName, owner.Name),
		attribute.Int(attributeSnapshotsCount, len(snapshots)))
	defer span.End()

	ordered := append([]Snapshot(nil), snapshots...)
	sortByCreation(ordered)

	var plan CleaningPlan
	if retention == nil {
		plan.Keep = ordered
		log.DebugContext(ctx, "resource without retention keeps every snapshot", logKeyResource, owner.Name)
		return plan
	}

	// Protected snapshots take their places first, whatever their age.
	places := retention.KeepLast
	for _, snapshot := range ordered {
		if protected(snapshot.Name) {
			places--
		}
	}

	keep := make(map[string]bool, len(ordered))
	for i := len(ordered) - 1; i >= 0; i-- {
		snapshot := ordered[i]
		switch {
		case protected(snapshot.Name):
			keep[snapshot.Name] = true
		case places > 0:
			keep[snapshot.Name] = true
			places--
		case retention.KeepDays > 0 && now.Sub(snapshot.CreatedAt) < time.Duration(retention.KeepDays)*day:
			keep[snapshot.Name] = true
		}
	}
	for _, snapshot := range ordered {
		if keep[snapshot.Name] {
			plan.Keep = append(plan.Keep, snapshot)
		} else {
			plan.Remove = append(plan.Remove, snapshot)
		}
	}
	span.SetAttributes(attribute.Int(attributeSnapshotsRemoved, len(plan.Remove)))
	log.DebugContext(ctx, "cleaning planned", logKeyResource, owner.Name, logKeyCount, len(plan.Remove))
	return plan
}

// Protected returns a function that reports whether a snapshot is in the
// given list of names, to pass to PlanCleaning.
//
// This function was written by an AI agent (Claude).
func Protected(names ...string) func(string) bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return func(name string) bool { return set[name] }
}
