package app

import (
	"context"

	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// createResource creates in aptly a mirror or a local repo that it does not
// have yet (REQ-031), and records its change. It returns whether the
// creation did not fail; its error is only for an aptly that is not
// available. A resource that aptly already has is left as it is.
//
// This function was written by an AI agent (Claude).
func (e *execution) createResource(ctx context.Context, ref domain.ResourceRef, event domain.ChangeEvent, create func(context.Context) error) (bool, error) {
	if !e.toCreate[ref] {
		return true, nil
	}
	ctx, span, log := startSpan(ctx, "execution.createResource", resourceAttributes(ref)...)
	defer span.End()

	change := domain.Change{Event: event, Resource: ref}
	if !e.dryRun {
		if err := create(ctx); err != nil {
			// The aptly client already recorded the error event.
			markSpanFailed(ctx, span, log, "resource cannot be created", err)
			return false, e.stepFailed(ctx, ref, domain.StepCreate, change, err)
		}
	}
	e.record(ctx, change)
	log.DebugContext(ctx, "resource has been created", logKeyResource, ref.String())
	return true, nil
}

// maintainLocalRepo works on a local repo: it creates it when aptly does not
// have it, synchronizes it with its directory (REQ-038), one to one when it
// is configured so (REQ-040), and creates its snapshot as its snapshot
// policy says (REQ-043, REQ-070). Each step runs only when the step before
// did not fail (REQ-098).
//
// This function was written by an AI agent (Claude).
func (e *execution) maintainLocalRepo(ctx context.Context, repo domain.LocalRepo) error {
	ref := repo.Ref()
	ctx, span, _ := startSpan(ctx, "execution.maintainLocalRepo", resourceAttributes(ref)...)
	defer span.End()

	ok, err := e.createResource(ctx, ref, domain.EventLocalRepoCreated, func(ctx context.Context) error {
		return e.services.LocalRepos.CreateLocalRepo(ctx, repo)
	})
	if !ok || err != nil {
		return err
	}
	ok, changed, err := e.syncLocalRepo(ctx, repo, false)
	if !ok || err != nil {
		return err
	}
	return e.snapshotByPolicy(ctx, ref, repo.Snapshots, e.dryRun && changed)
}

// maintainMirror works on a mirror: it creates it when aptly does not have
// it, updates it when its update schedule is due (REQ-044, REQ-088), and
// creates its snapshot as its snapshot policy says (REQ-045, REQ-070). A
// mirror just created has no successful update yet, so it waits for the
// first occurrence of its schedule (REQ-088).
//
// This function was written by an AI agent (Claude).
func (e *execution) maintainMirror(ctx context.Context, mirror domain.Mirror) error {
	ref := mirror.Ref()
	ctx, span, _ := startSpan(ctx, "execution.maintainMirror", resourceAttributes(ref)...)
	defer span.End()

	ok, err := e.createResource(ctx, ref, domain.EventMirrorCreated, func(ctx context.Context) error {
		return e.services.Mirrors.CreateMirror(ctx, mirror)
	})
	if !ok || err != nil {
		return err
	}
	if e.due(ref, fieldUpdateSchedule, mirror.UpdateSchedule) {
		ok, err := e.updateMirror(ctx, mirror)
		if !ok || err != nil {
			return err
		}
		e.recordSuccess(ctx, ref, fieldUpdateSchedule)
	}
	return e.snapshotByPolicy(ctx, ref, mirror.Snapshots, false)
}

// snapshotByPolicy creates the snapshot of a mirror or a local repo as its
// snapshot policy says: after any change of its packages with
// snapshot_on_new_packages (REQ-043, REQ-045), and when its snapshot
// schedule is due and its packages changed with snapshot_on_schedule
// (REQ-070). A due snapshot schedule succeeds also when no snapshot is
// needed, and only then is it recorded (REQ-100).
//
// This function was written by an AI agent (Claude).
func (e *execution) snapshotByPolicy(ctx context.Context, ref domain.ResourceRef, policy domain.SnapshotPolicy, pending bool) error {
	switch policy.Trigger {
	case domain.SnapshotOnNewPackages:
		_, err := e.snapshotIfChanged(ctx, ref, domain.OriginManaged, pending)
		return err
	case domain.SnapshotOnSchedule:
		if !e.due(ref, fieldSnapshotSchedule, policy.Schedule) {
			return nil
		}
		ok, err := e.snapshotIfChanged(ctx, ref, domain.OriginScheduled, pending)
		if ok && err == nil {
			e.recordSuccess(ctx, ref, fieldSnapshotSchedule)
		}
		return err
	}
	return nil
}

// maintainMerge generates a merge when it has none yet or, when it
// regenerates, when any snapshot it uses is newer than its latest one
// (REQ-054 to REQ-057, decision 0011). A merge whose sources have no
// snapshot yet waits.
//
// This function was written by an AI agent (Claude).
func (e *execution) maintainMerge(ctx context.Context, merge domain.Merge) error {
	ref := merge.Ref()
	ctx, span, log := startSpan(ctx, "execution.maintainMerge", resourceAttributes(ref)...)
	defer span.End()

	plan, err := domain.PlanMerge(ctx, merge, e.index)
	if err != nil {
		// The domain already recorded the error event.
		markSpanFailed(ctx, span, log, "merge cannot be planned", err)
		return e.stepFailed(ctx, ref, domain.StepGenerate, domain.Change{Event: domain.EventMergeCreated, Resource: ref}, err)
	}
	if len(plan.Waiting) > 0 {
		names := make([]string, 0, len(plan.Waiting))
		for _, source := range plan.Waiting {
			names = append(names, source.String())
		}
		e.result.Waiting = append(e.result.Waiting, Waiting{Resource: ref, For: names})
		log.DebugContext(ctx, "merge waits for snapshots of its sources", logKeyResource, merge.Name, logKeyCount, len(names))
		return nil
	}
	if !plan.Generate {
		return nil
	}
	_, err = e.generateMerge(ctx, ref, plan)
	return err
}

// generateMerge generates the merge of a plan, named as decision 0005 says,
// with the packages it adds and removes compared with the previous merge of
// the same owner. ref is the resource of the change: the merge, or the
// publication of a component merge. It returns whether the step did not
// fail; its error is only for an aptly that is not available.
//
// This function was written by an AI agent (Claude).
func (e *execution) generateMerge(ctx context.Context, ref domain.ResourceRef, plan domain.MergePlan) (bool, error) {
	ctx, span, log := startSpan(ctx, "execution.generateMerge", resourceAttributes(ref)...)
	defer span.End()

	previous, hasPrevious := e.index.Latest(plan.Owner)
	name := domain.FreeSnapshotName(ctx, domain.NewSnapshotName(plan.Owner, domain.OriginManaged, e.app.now()), e.index.Taken).String()
	change := domain.Change{Event: domain.EventMergeCreated, Resource: ref, Snapshot: name, Origin: domain.OriginManaged}
	if !e.dryRun {
		if err := e.services.Snapshots.MergeSnapshots(ctx, name, plan.Sources, plan.Rule); err != nil {
			// The aptly client already recorded the error event.
			markSpanFailed(ctx, span, log, "merge cannot be generated", err)
			return false, e.stepFailed(ctx, ref, domain.StepGenerate, change, err)
		}
		var err error
		if change.Packages, err = e.snapshotDiff(ctx, previous.Name, hasPrevious, name); err != nil {
			e.addSnapshot(name)
			e.record(ctx, change)
			return false, err
		}
	}
	e.addSnapshot(name)
	e.record(ctx, change)
	log.DebugContext(ctx, "merge has been generated", logKeySnapshot, name)
	return true, nil
}

// maintainPublication works on a publication (REQ-060 to REQ-067): it
// generates the merges of its components that publish several snapshots of
// a mirror (REQ-052), works out what each component publishes, and creates
// the publication once every component has something to publish, or
// switches its components in a single operation when its update trigger
// says so: at once with update_on_new_snapshot, or when its update schedule
// is due with update_on_schedule.
//
// This function was written by an AI agent (Claude).
func (e *execution) maintainPublication(ctx context.Context, publication domain.Publication) error {
	ref := publication.Ref()
	ctx, span, log := startSpan(ctx, "execution.maintainPublication", resourceAttributes(ref)...)
	defer span.End()

	current := e.currentPublication(publication.Key())
	event := domain.EventPublicationUpdated
	if current == nil {
		event = domain.EventPublicationCreated
	}
	merges, err := domain.PlanComponentMerges(ctx, publication, e.index)
	if err != nil {
		// The domain already recorded the error event.
		markSpanFailed(ctx, span, log, "merges of the publication components cannot be planned", err)
		return e.stepFailed(ctx, ref, domain.StepGenerate, domain.Change{Event: event, Resource: ref}, err)
	}
	if ok, err := e.generateComponentMerges(ctx, ref, merges); !ok || err != nil {
		return err
	}
	plan, err := domain.PlanPublication(ctx, publication, e.index, current)
	if err != nil {
		markSpanFailed(ctx, span, log, "publication cannot be planned", err)
		return e.stepFailed(ctx, ref, domain.StepUpdate, domain.Change{Event: event, Resource: ref}, err)
	}

	if plan.Create {
		if !plan.Ready {
			e.result.Waiting = append(e.result.Waiting, Waiting{Resource: ref, For: plan.Waiting})
			log.DebugContext(ctx, "publication waits for snapshots of its components", logKeyResource, publication.Name, logKeyComponents, plan.Waiting)
			return nil
		}
		return e.publish(ctx, publication, plan.Targets, true)
	}
	return e.updatePublication(ctx, publication, plan)
}

// generateComponentMerges generates the merges of the components of a
// publication that its plan says to generate. It returns false when one
// of them failed, which fails the publication, and an error only for an
// aptly that is not available.
//
// This function was written by an AI agent (Claude).
func (e *execution) generateComponentMerges(ctx context.Context, ref domain.ResourceRef, merges []domain.MergePlan) (bool, error) {
	for _, plan := range merges {
		if !plan.Generate {
			continue
		}
		if ok, err := e.generateMerge(ctx, ref, plan); !ok || err != nil {
			return false, err
		}
	}
	return true, nil
}

// updatePublication switches the components of a publication that aptly
// already has when its update trigger says so: at once with
// update_on_new_snapshot, or when its update schedule is due with
// update_on_schedule, whose success is then recorded even when nothing
// changed (REQ-100).
//
// This function was written by an AI agent (Claude).
func (e *execution) updatePublication(ctx context.Context, publication domain.Publication, plan domain.PublicationPlan) error {
	ref := publication.Ref()
	update := publication.Update.Trigger == domain.UpdateOnNewSnapshot ||
		e.due(ref, fieldUpdateSchedule, publication.Update.Schedule)
	if !update {
		return nil
	}
	if plan.Changed {
		if err := e.publish(ctx, publication, plan.Targets, false); err != nil || e.unusable[ref] {
			return err
		}
	}
	if publication.Update.Trigger == domain.UpdateOnSchedule {
		e.recordSuccess(ctx, ref, fieldUpdateSchedule)
	}
	return nil
}

// currentPublication returns what a publication of aptly publishes now, or
// nil when aptly does not have it.
//
// This function was written by an AI agent (Claude).
func (e *execution) currentPublication(key domain.PublicationKey) *domain.AptlyPublication {
	sources, found := e.published[key]
	if !found {
		return nil
	}
	return &domain.AptlyPublication{Prefix: key.Prefix, Distribution: key.Distribution, SourceKind: domain.PublicationSourceKindSnapshot, Sources: sources}
}

// publish creates a publication with the snapshot of each component, or
// switches its components to them in a single operation (REQ-067), signed
// as the publication says (REQ-063), and records its change.
//
// This function was written by an AI agent (Claude).
func (e *execution) publish(ctx context.Context, publication domain.Publication, targets map[string]string, create bool) error {
	ref := publication.Ref()
	ctx, span, log := startSpan(ctx, "execution.publish", append(resourceAttributes(ref), attribute.Bool(attributeCreate, create))...)
	defer span.End()

	event, step := domain.EventPublicationUpdated, domain.StepUpdate
	if create {
		event, step = domain.EventPublicationCreated, domain.StepCreate
	}
	change := domain.Change{Event: event, Resource: ref, Components: targets}
	if !e.dryRun {
		signing := e.configuration.GPG.SigningKeyOf(publication)
		var err error
		if create {
			err = e.services.Publications.CreatePublication(ctx, publication, signing, targets)
		} else {
			err = e.services.Publications.SwitchPublication(ctx, publication, signing, targets)
		}
		if err != nil {
			// The aptly client already recorded the error event.
			markSpanFailed(ctx, span, log, "publication cannot be published", err)
			return e.stepFailed(ctx, ref, step, change, err)
		}
	}
	e.published[publication.Key()] = targets
	e.record(ctx, change)
	log.DebugContext(ctx, "publication has been published", logKeyResource, publication.Name, logKeyComponents, targets)
	return nil
}
