package app

import (
	"context"

	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// clean removes the snapshots that the retention of each resource does not
// keep (REQ-071 to REQ-079), once every publication is up to date, so that
// what they stop publishing can go and what they publish now is kept, and
// the merges of publication components that are no longer published
// (REQ-052). When anything was removed, it runs the aptly database cleanup
// (REQ-078). Resources that failed or are blocked are not cleaned.
//
// Merges are cleaned first, then the merges of publication components, and
// the local repos and mirrors last: aptly refuses to remove a snapshot that
// other snapshots were merged from, so removing the merges first lets the
// snapshots they were merged from be removed in the same execution.
//
// This function was written by an AI agent (Claude).
func (e *execution) clean(ctx context.Context) error {
	ctx, span, log := startSpan(ctx, "execution.clean")
	defer span.End()

	resources := e.configuration.Resources
	for _, merge := range resources.Merges {
		if err := e.cleanResource(ctx, merge.Ref(), merge.Retention, merge.CleanSchedule); err != nil {
			return err
		}
	}
	for _, publication := range resources.Publications {
		if err := e.cleanComponentMerges(ctx, publication); err != nil {
			return err
		}
	}
	for _, repo := range resources.LocalRepos {
		if err := e.cleanResource(ctx, repo.Ref(), repo.Retention, repo.CleanSchedule); err != nil {
			return err
		}
	}
	for _, mirror := range resources.Mirrors {
		if err := e.cleanResource(ctx, mirror.Ref(), mirror.Retention, mirror.CleanSchedule); err != nil {
			return err
		}
	}
	if !e.removed {
		return nil
	}
	e.result.DatabaseCleaned = true
	if e.dryRun {
		return nil
	}
	if err := e.services.Database.CleanupDatabase(ctx); err != nil {
		// The aptly client already recorded the error event.
		markSpanFailed(ctx, span, log, "database of aptly cannot be cleaned up", err)
		if unavailable(err) {
			return err
		}
		e.result.DatabaseCleaned = false
		e.result.Errors = append(e.result.Errors, err)
	}
	return nil
}

// cleanResource cleans the snapshots of a mirror, a local repo or a merge
// when its cleaning schedule is due or, without a cleaning schedule, on
// every execution (REQ-079). A due cleaning schedule is recorded once the
// cleaning ends (REQ-100).
//
// This function was written by an AI agent (Claude).
func (e *execution) cleanResource(ctx context.Context, ref domain.ResourceRef, retention *domain.Retention, schedule *domain.Schedule) error {
	if e.unusable[ref] || (schedule != nil && !e.due(ref, fieldCleanSchedule, schedule)) {
		return nil
	}
	ctx, span, _ := startSpan(ctx, "execution.cleanResource", resourceAttributes(ref)...)
	defer span.End()

	owner := domain.OwnerOf(ref)
	removed, err := e.removeSnapshots(ctx, ref, func(protected func(string) bool) []domain.Snapshot {
		return domain.PlanCleaning(ctx, owner, e.index.Of(owner), retention, protected, e.app.now()).Remove
	})
	span.SetAttributes(attribute.Int(attributeSnapshotsRemoved, removed))
	if err != nil {
		return err
	}
	if schedule != nil {
		e.recordSuccess(ctx, ref, fieldCleanSchedule)
	}
	return nil
}

// cleanComponentMerges removes the merges generated for the components of a
// publication that are no longer published (REQ-052). The latest merge of
// each component is kept, since the component publishes it at its next
// update.
//
// This function was written by an AI agent (Claude).
func (e *execution) cleanComponentMerges(ctx context.Context, publication domain.Publication) error {
	ref := publication.Ref()
	if e.unusable[ref] {
		return nil
	}
	for _, component := range publication.Components {
		owner := domain.ComponentOwner(publication.Name, component.Name)
		if len(e.index.Of(owner)) < 2 {
			continue
		}
		_, err := e.removeSnapshots(ctx, ref, func(protected func(string) bool) []domain.Snapshot {
			snapshots := e.index.Of(owner)
			var unused []domain.Snapshot
			for _, snapshot := range snapshots[:len(snapshots)-1] {
				if !protected(snapshot.Name) {
					unused = append(unused, snapshot)
				}
			}
			return unused
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// removeSnapshots removes, one at a time, the snapshots that plan returns,
// given which snapshots cannot be removed, and records the change of each
// one (REQ-071). A published snapshot is never removed. A snapshot that
// aptly does not allow removing is kept and is not a failure (REQ-073); it
// is then counted as one that cannot be removed, so the plan is worked out
// again, since such snapshots count within the number that the retention
// keeps (REQ-076). It returns how many snapshots it removed; its error is
// only for an aptly that is not available.
//
// This function was written by an AI agent (Claude).
func (e *execution) removeSnapshots(ctx context.Context, ref domain.ResourceRef, plan func(protected func(string) bool) []domain.Snapshot) (int, error) {
	ctx, span, log := startSpan(ctx, "execution.removeSnapshots", resourceAttributes(ref)...)
	defer span.End()

	refused := map[string]bool{}
	protected := func(name string) bool { return refused[name] || e.isPublished(name) }
	removed := 0
	for {
		candidates := plan(protected)
		if len(candidates) == 0 {
			break
		}
		name := candidates[0].Name
		if !e.dryRun {
			if err := e.services.Snapshots.DeleteSnapshot(ctx, name); err != nil {
				if unavailable(err) {
					// The aptly client already recorded the error event.
					markSpanFailed(ctx, span, log, "snapshot cannot be removed", err)
					return removed, err
				}
				refused[name] = true
				e.result.Kept = append(e.result.Kept, KeptSnapshot{Resource: ref, Snapshot: name, Reason: err})
				log.DebugContext(ctx, "snapshot is kept because aptly does not allow removing it", logKeySnapshot, name, logKeyError, err)
				continue
			}
		}
		e.dropSnapshot(name)
		e.removed = true
		removed++
		e.record(ctx, domain.Change{Event: domain.EventSnapshotRemoved, Resource: ref, Snapshot: name})
	}
	span.SetAttributes(attribute.Int(attributeSnapshotsRemoved, removed))
	return removed, nil
}
