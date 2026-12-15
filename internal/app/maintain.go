package app

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// The configuration fields of the schedules of the scheduled actions, which
// name them in the state file (decision 0007).
const (
	// fieldUpdateSchedule is the update schedule of a mirror or a
	// publication.
	fieldUpdateSchedule = "update_schedule"
	// fieldSnapshotSchedule is the snapshot schedule of a mirror or a local
	// repo.
	fieldSnapshotSchedule = "snapshot_schedule"
	// fieldCleanSchedule is the cleaning schedule of a resource.
	fieldCleanSchedule = "snapshot_clean_schedule"
)

const (
	// errorStateNotMaintained describes a state maintain that cannot run.
	errorStateNotMaintained = "state cannot be maintained"
	// errorStateNotSaved describes a state file that cannot be saved.
	errorStateNotSaved = "state file cannot be saved"
)

// MaintainState is state maintain (REQ-084 to REQ-088): it brings aptly to
// the state that the configuration defines. After the configuration check
// it takes the lock, loads the state file, keeps the timer up to date and
// checks the version of aptly; then it compares aptly with the
// configuration, adds the verification keys, asks whether to remove the
// resources missing from the configuration, works on every resource in the
// order of their dependencies, cleans their snapshots and runs the database
// cleanup.
//
// The errors it returns stop the command: an invalid configuration, the
// lock held by another execution (a warning for a scheduled execution), a
// state file that cannot be read, an aptly that is not available or too
// old, or one whose resources cannot be listed. A step that fails on a
// resource is not one: it is in the result, and the execution goes on with
// the other resources (REQ-098).
//
// A dry run reports what the current state of aptly decides, as the
// developer settled: it takes no lock, writes no state file, does not touch
// the timer, asks nothing, and calls only the ports that read (REQ-103).
//
// This function was written by an AI agent (Claude).
func (a *App) MaintainState(ctx context.Context, dryRun bool) (ExecutionResult, error) {
	ctx, span, log := startSpan(ctx, "App.MaintainState", attribute.Bool(attributeDryRun, dryRun))
	defer span.End()
	log = log.With(logKeyDryRun, dryRun)

	configuration, services, err := a.connect(ctx)
	if err != nil {
		markSpanFailed(ctx, span, log, errorStateNotMaintained, err)
		return ExecutionResult{DryRun: dryRun}, err
	}
	e := a.newExecution(services, configuration, dryRun)
	e.schedules = true
	if !dryRun {
		if err := a.acquireLock(ctx, services.Lock); err != nil {
			if !a.quietlyRejected(err) {
				markSpanFailed(ctx, span, log, errorStateNotMaintained, err)
			}
			return e.result, err
		}
		defer a.releaseLock(ctx, services.Lock)
	}
	if err := e.prepareState(ctx); err != nil {
		markSpanFailed(ctx, span, log, errorStateNotMaintained, err)
		return e.result, err
	}
	e.updateTimer(ctx)

	err = e.maintain(ctx)
	if unavailable(err) {
		err = e.abort(ctx, err)
	}
	e.finish(ctx)
	if err == nil {
		e.saveLastExecution(ctx)
	}

	span.SetAttributes(attribute.Int(attributeChangesCount, len(e.result.Changes)), attribute.Bool(attributeExecutionFailed, e.result.Failed()))
	switch {
	case err != nil:
		markSpanFailed(ctx, span, log, errorStateNotMaintained, err)
	case e.result.Failed():
		log.ErrorContext(ctx, "state is maintained with failures")
		span.SetStatus(codes.Error, "state is maintained with failures")
	default:
		log.DebugContext(ctx, "state is maintained", logKeyCount, len(e.result.Changes))
	}
	return e.result, err
}

// prepareState loads the state file, removes the entries of the actions
// that are no longer in the configuration (REQ-036), records the first time
// each new action is seen, and saves it when anything changed (decision
// 0007). A dry run changes it only in memory.
//
// This function was written by an AI agent (Claude).
func (e *execution) prepareState(ctx context.Context) error {
	ctx, span, log := startSpan(ctx, "execution.prepareState")
	defer span.End()

	state, err := e.services.State.LoadState(ctx)
	if err != nil {
		// The state store already recorded the error event.
		markSpanFailed(ctx, span, log, "state file cannot be loaded", err)
		return err
	}
	if state.Actions == nil {
		state.Actions = map[domain.ActionKey]domain.ActionRecord{}
	}
	changed := len(state.Prune(e.configuration)) > 0
	for _, key := range domain.ConfiguredActions(e.configuration) {
		if _, found := state.Actions[key]; !found {
			state.Actions[key] = domain.ActionRecord{FirstSeen: e.started}
			changed = true
		}
	}
	e.state = &state
	if changed && !e.dryRun {
		if err := e.services.State.SaveState(ctx, state); err != nil {
			markSpanFailed(ctx, span, log, errorStateNotSaved, err)
			return err
		}
	}
	return nil
}

// due reports whether a scheduled action of a resource is due at the start
// of the execution (REQ-088, decision 0007). Only state maintain runs
// scheduled actions: for the other use cases, none is due (REQ-106).
//
// This function was written by an AI agent (Claude).
func (e *execution) due(ref domain.ResourceRef, field string, schedule *domain.Schedule) bool {
	if schedule == nil || !e.schedules {
		return false
	}
	parsed, err := schedule.Parse()
	if err != nil {
		// The configuration check parsed every schedule already.
		return false
	}
	record := e.state.Actions[domain.ActionKey{Resource: ref, Field: field}]
	action := domain.ScheduledAction{Resource: ref, Field: field, Schedule: parsed, FirstSeen: record.FirstSeen, LastSuccess: record.LastSuccess}
	return action.Due(e.started, e.app.dependencies.Location)
}

// recordSuccess records in the state file that a scheduled action
// succeeded, right away, so that it is not repeated if the execution stops
// halfway (REQ-100, decision 0007).
//
// This function was written by an AI agent (Claude).
func (e *execution) recordSuccess(ctx context.Context, ref domain.ResourceRef, field string) {
	key := domain.ActionKey{Resource: ref, Field: field}
	record := e.state.Actions[key]
	record.LastSuccess = e.app.now()
	e.saveRecord(ctx, key, record)
}

// saveRecord sets the record of a scheduled action and saves the state
// file, unless the execution is a dry run. A state file that cannot be saved
// is an error of the result, which does not stop the execution.
//
// This function was written by an AI agent (Claude).
func (e *execution) saveRecord(ctx context.Context, key domain.ActionKey, record domain.ActionRecord) {
	e.state.Actions[key] = record
	if e.dryRun {
		return
	}
	if err := e.services.State.SaveState(ctx, *e.state); err != nil {
		log := loggerFor(ctx, "execution.saveRecord")
		log.ErrorContext(ctx, errorStateNotSaved, logKeyAction, key.String(), logKeyError, err)
		e.result.Errors = append(e.result.Errors, err)
	}
}

// saveLastExecution records the execution in the state file once it ends
// (decision 0007). An execution that stops before it can finish, such as an
// aborted one, leaves the last execution of the previous one.
//
// This function was written by an AI agent (Claude).
func (e *execution) saveLastExecution(ctx context.Context) {
	if e.dryRun {
		return
	}
	result := domain.ExecutionSuccess
	if e.result.Failed() {
		result = domain.ExecutionFailure
	}
	e.state.LastExecution = &domain.ExecutionRecord{StartedAt: e.started, FinishedAt: e.app.now(), Result: result}
	if err := e.services.State.SaveState(ctx, *e.state); err != nil {
		log := loggerFor(ctx, "execution.saveLastExecution")
		log.ErrorContext(ctx, errorStateNotSaved, logKeyError, err)
		e.result.Errors = append(e.result.Errors, err)
	}
}

// updateTimer keeps the systemd units of the timer up to date with the
// configuration (REQ-091, decision 0009). A failure does not stop the
// execution. A dry run does not touch the timer.
//
// This function was written by an AI agent (Claude).
func (e *execution) updateTimer(ctx context.Context) {
	if e.dryRun {
		return
	}
	ctx, span, log := startSpan(ctx, "execution.updateTimer")
	defer span.End()

	update, err := e.services.Timer.Update(ctx, e.app.timerSettings(e.configuration))
	if err != nil {
		// The timer manager already recorded the error event.
		markSpanFailed(ctx, span, log, "timer cannot be kept up to date", err)
		e.result.Errors = append(e.result.Errors, err)
		return
	}
	e.result.Timer = update
	log.DebugContext(ctx, "timer is kept up to date", logKeyTimerUpdate, string(update))
}

// aptlyState is what aptly has when the execution starts.
//
// This type was written by an AI agent (Claude).
type aptlyState struct {
	// resources are the mirrors, local repos and publications of aptly.
	resources domain.AptlyResources
	// keys are the verification keys of aptly.
	keys []domain.AptlyVerificationKey
}

// readAptly lists what aptly has: mirrors, local repos, publications,
// snapshots and verification keys. Without them nothing can be compared, so
// any error stops the execution.
//
// This function was written by an AI agent (Claude).
func (e *execution) readAptly(ctx context.Context, withKeys bool) (aptlyState, error) {
	var state aptlyState
	var err error
	if state.resources.Mirrors, err = e.services.Mirrors.ListMirrors(ctx); err != nil {
		return state, err
	}
	if state.resources.LocalRepos, err = e.services.LocalRepos.ListLocalRepos(ctx); err != nil {
		return state, err
	}
	if state.resources.Publications, err = e.services.Publications.ListPublications(ctx); err != nil {
		return state, err
	}
	if withKeys {
		if state.keys, err = e.services.VerificationKeys.ListVerificationKeys(ctx); err != nil {
			return state, err
		}
	}
	if err := e.readSnapshots(ctx); err != nil {
		return state, err
	}
	state.resources.Snapshots = e.snapshots
	for _, publication := range state.resources.Publications {
		e.published[publication.Key()] = publication.Sources
	}
	return state, nil
}

// maintain does the work of state maintain on aptly. Its error stops the
// execution: an aptly that is not available, too old, or whose resources
// cannot be listed.
//
// This function was written by an AI agent (Claude).
func (e *execution) maintain(ctx context.Context) error {
	ctx, span, log := startSpan(ctx, "execution.maintain")
	defer span.End()

	if err := e.checkVersion(ctx); err != nil {
		// The aptly client already recorded the error event.
		markSpanFailed(ctx, span, log, "version of aptly cannot be checked", err)
		return err
	}
	actual, err := e.readAptly(ctx, true)
	if err != nil {
		markSpanFailed(ctx, span, log, "resources of aptly cannot be listed", err)
		return err
	}

	comparison := domain.CompareWithAptly(ctx, e.configuration.Resources, actual.resources)
	e.applyComparison(ctx, comparison, func(domain.ResourceRef) bool { return true })

	keys := domain.CompareVerificationKeys(ctx, e.configuration.GPG.Verification, actual.keys)
	if err := e.addVerificationKeys(ctx, keys.ToAdd); err != nil {
		return err
	}
	if err := e.removeUnmanaged(ctx, comparison.Unmanaged, actual.resources.Publications); err != nil {
		return err
	}

	e.dependencies = domain.NewDependencies(e.configuration.Resources)
	if err := e.maintainResources(ctx, e.dependencies.Order()); err != nil {
		return err
	}
	if err := e.clean(ctx); err != nil {
		return err
	}
	e.result.Blocked = e.dependencies.Blocked(ctx, e.failures)
	return nil
}

// applyComparison takes from the comparison of the configuration with aptly
// the resources that the execution works on, those for which include is
// true: the resources that aptly does not have, which are created, and the
// resources that differ from aptly, which the developer settled are failed
// resources.
//
// This function was written by an AI agent (Claude).
func (e *execution) applyComparison(ctx context.Context, comparison domain.Comparison, include func(domain.ResourceRef) bool) {
	log := loggerFor(ctx, "execution.applyComparison")
	for _, ref := range comparison.ToCreate {
		if !include(ref) {
			continue
		}
		e.result.ToCreate = append(e.result.ToCreate, ref)
		e.toCreate[ref] = true
		log.DebugContext(ctx, "resource will be created", logKeyResource, ref.String())
	}
	for _, discrepancy := range comparison.Discrepancies {
		if !include(discrepancy.Resource) {
			continue
		}
		e.result.Discrepancies = append(e.result.Discrepancies, discrepancy)
		log.ErrorContext(ctx, "resource differs from aptly", logKeyResource, discrepancy.Resource.String(), logKeyDiscrepancy, discrepancy.Field)
		e.failResource(discrepancy.Resource, domain.StepUpdate)
	}
}

// maintainResources works on the given resources, which come in the order
// of their dependencies: local repos and mirrors, then merges, then
// publications (REQ-065), skipping those that a failure blocks (REQ-098).
//
// This function was written by an AI agent (Claude).
func (e *execution) maintainResources(ctx context.Context, refs []domain.ResourceRef) error {
	resources := e.configuration.Resources
	localRepos := byName(resources.LocalRepos, func(r domain.LocalRepo) string { return r.Name })
	mirrors := byName(resources.Mirrors, func(m domain.Mirror) string { return m.Name })
	merges := byName(resources.Merges, func(m domain.Merge) string { return m.Name })
	publications := byName(resources.Publications, func(p domain.Publication) string { return p.Name })

	for _, ref := range refs {
		if !e.usable(ref) {
			continue
		}
		var err error
		switch ref.Kind {
		case domain.KindLocalRepo:
			err = e.maintainLocalRepo(ctx, localRepos[ref.Name])
		case domain.KindMirror:
			err = e.maintainMirror(ctx, mirrors[ref.Name])
		case domain.KindMerge:
			err = e.maintainMerge(ctx, merges[ref.Name])
		case domain.KindPublication:
			err = e.maintainPublication(ctx, publications[ref.Name])
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// byName returns the given values keyed by their names.
//
// This function was written by an AI agent (Claude).
func byName[T any](values []T, name func(T) string) map[string]T {
	keyed := make(map[string]T, len(values))
	for _, value := range values {
		keyed[name(value)] = value
	}
	return keyed
}

// addVerificationKeys adds to aptly the verification keys that it does not
// have yet (REQ-023). A key that cannot be added fails its change, but
// blocks no resource: a mirror that needs it fails its own update.
//
// This function was written by an AI agent (Claude).
func (e *execution) addVerificationKeys(ctx context.Context, keys []domain.VerificationKey) error {
	ctx, span, log := startSpan(ctx, "execution.addVerificationKeys")
	defer span.End()

	for _, key := range keys {
		change := domain.Change{Event: domain.EventVerificationKeyAdded,
			Resource: domain.ResourceRef{Kind: domain.KindVerificationKey, Name: key.Name}, KeyIDs: key.KeyIDs}
		if !e.dryRun {
			if err := e.services.VerificationKeys.AddVerificationKey(ctx, key); err != nil {
				// The aptly client already recorded the error event.
				markSpanFailed(ctx, span, log, "verification key cannot be added", err)
				if unavailable(err) {
					return err
				}
				change.Err = err
			}
		}
		e.record(ctx, change)
	}
	return nil
}

// removeUnmanaged handles the resources of aptly missing from the
// configuration (REQ-034, REQ-107, decision 0008): in a terminal it asks
// whether to remove each one, publications first, since they publish the
// snapshots of the others, then merges, whose snapshots were made from
// those of mirrors and local repos, and then mirrors and local repos; it
// removes those that the user accepts, with their snapshots. Without a
// terminal, or in a dry run, it only warns about them and goes on.
//
// This function was written by an AI agent (Claude).
func (e *execution) removeUnmanaged(ctx context.Context, unmanaged []domain.UnmanagedResource, publications []domain.AptlyPublication) error {
	ctx, span, log := startSpan(ctx, "execution.removeUnmanaged", attribute.Int(attributeChangesCount, len(unmanaged)))
	defer span.End()

	if e.dryRun || e.app.scheduled() {
		for _, resource := range unmanaged {
			log.DebugContext(ctx, "resource of aptly is not in the configuration", logKeyResource, resourceName(resource))
		}
		e.result.Unmanaged = unmanaged
		return nil
	}
	keys := map[string]domain.PublicationKey{}
	for _, publication := range publications {
		keys[publication.Key().String()] = publication.Key()
	}
	for _, resource := range removalOrder(unmanaged) {
		question := fmt.Sprintf("%s is in aptly but not in the configuration%s. Remove it?", resourceName(resource), WithSnapshots(len(resource.Snapshots)))
		accepted, err := e.app.dependencies.Terminal.Confirm(ctx, question)
		if err != nil {
			failSpan(ctx, span, log, "user cannot be asked whether to remove a resource", err)
			e.result.Errors = append(e.result.Errors, err)
			e.result.Unmanaged = append(e.result.Unmanaged, resource)
			continue
		}
		if !accepted {
			log.DebugContext(ctx, "resource of aptly is not in the configuration", logKeyResource, resourceName(resource))
			e.result.Unmanaged = append(e.result.Unmanaged, resource)
			continue
		}
		if err := e.removeResource(ctx, resource, keys); err != nil {
			return err
		}
	}
	return nil
}

// removalOrder returns the resources in the order of their removal
// (decision 0008): publications, then merges, then mirrors and local repos.
// Within each group they keep their order.
//
// This function was written by an AI agent (Claude).
func removalOrder(resources []domain.UnmanagedResource) []domain.UnmanagedResource {
	rank := func(kind domain.ResourceKind) int {
		switch kind {
		case domain.KindPublication:
			return 0
		case domain.KindMerge:
			return 1
		default:
			return 2
		}
	}
	ordered := slices.Clone(resources)
	slices.SortStableFunc(ordered, func(a, b domain.UnmanagedResource) int { return rank(a.Kind) - rank(b.Kind) })
	return ordered
}

// removeResource removes from aptly a resource missing from the
// configuration that the user accepted to remove, with the snapshots that
// Apothikarios made for it (REQ-107), and records each change (decision
// 0010). A publication is removed first, so that its snapshots are no
// longer published; a mirror or a local repo is removed last, since aptly
// refuses to remove one that still has snapshots. Mirrors and local repos
// are never removed by force. When a step fails, nothing more of the
// resource is removed, and it stays reported. Its error is only for an
// aptly that is not available.
//
// This function was written by an AI agent (Claude).
func (e *execution) removeResource(ctx context.Context, resource domain.UnmanagedResource, keys map[string]domain.PublicationKey) error {
	ctx, span, log := startSpan(ctx, "execution.removeResource",
		attribute.String(attributeResourceKind, string(resource.Kind)), attribute.String(attributeResourceName, resource.Name),
		attribute.Int(attributeSnapshotsCount, len(resource.Snapshots)))
	defer span.End()

	resourceFirst := resource.Kind == domain.KindPublication && !resource.OnlySnapshots
	removed := true
	var err error
	if resourceFirst {
		removed, err = e.removeAptlyResource(ctx, resource, keys)
	}
	if err == nil && removed {
		removed, err = e.removeResourceSnapshots(ctx, resource)
	}
	if err == nil && removed && !resourceFirst && !resource.OnlySnapshots {
		removed, err = e.removeAptlyResource(ctx, resource, keys)
	}
	if err != nil {
		markSpanFailed(ctx, span, log, "resource missing from the configuration cannot be removed", err)
		return err
	}
	if removed {
		log.DebugContext(ctx, "resource missing from the configuration has been removed", logKeyResource, resourceName(resource))
	}
	return nil
}

// removeAptlyResource removes from aptly the resource itself: a mirror, a
// local repo or a publication, and records its change. It reports whether
// the resource was removed; its error is only for an aptly that is not
// available.
//
// This function was written by an AI agent (Claude).
func (e *execution) removeAptlyResource(ctx context.Context, resource domain.UnmanagedResource, keys map[string]domain.PublicationKey) (bool, error) {
	ctx, span, log := startSpan(ctx, "execution.removeAptlyResource",
		attribute.String(attributeResourceKind, string(resource.Kind)), attribute.String(attributeResourceName, resource.Name))
	defer span.End()

	var err error
	change := domain.Change{Resource: domain.ResourceRef{Kind: resource.Kind, Name: resource.Name}}
	switch resource.Kind {
	case domain.KindPublication:
		change.Event = domain.EventPublicationRemoved
		err = e.services.Publications.DeletePublication(ctx, keys[resource.Name])
	case domain.KindMirror:
		change.Event = domain.EventMirrorRemoved
		err = e.services.Mirrors.DeleteMirror(ctx, resource.Name)
	default:
		change.Event = domain.EventLocalRepoRemoved
		err = e.services.LocalRepos.DeleteLocalRepo(ctx, resource.Name)
	}
	if err != nil {
		// The aptly client already recorded the error event.
		markSpanFailed(ctx, span, log, "resource missing from the configuration cannot be removed", err)
		if unavailable(err) {
			return false, err
		}
		change.Err = err
		e.result.Unmanaged = append(e.result.Unmanaged, resource)
		e.record(ctx, change)
		return false, nil
	}
	e.removed = true
	if resource.Kind == domain.KindPublication {
		delete(e.published, keys[resource.Name])
	}
	e.record(ctx, change)
	return true, nil
}

// removeResourceSnapshots removes, by force, the snapshots that Apothikarios
// made for a resource missing from the configuration (REQ-107, decision
// 0008): force lets aptly remove the snapshots that the snapshots of a merge
// were made from, which keep their packages. Before removing any, it checks
// that none of them is published: a published snapshot cannot be removed,
// so then nothing is removed, and the failure names the publication. It
// reports whether every snapshot was removed; its error is only for an
// aptly that is not available.
//
// This function was written by an AI agent (Claude).
func (e *execution) removeResourceSnapshots(ctx context.Context, resource domain.UnmanagedResource) (bool, error) {
	ctx, span, log := startSpan(ctx, "execution.removeResourceSnapshots",
		attribute.String(attributeResourceKind, string(resource.Kind)), attribute.String(attributeResourceName, resource.Name))
	defer span.End()

	ref := domain.ResourceRef{Kind: resource.Kind, Name: resource.Name}
	for _, name := range resource.Snapshots {
		if publication, published := e.publisherOf(name); published {
			err := fmt.Errorf("%w by publication %s", ErrSnapshotPublished, publication)
			failSpan(ctx, span, log, "snapshot of a resource missing from the configuration cannot be removed", err)
			e.result.Unmanaged = append(e.result.Unmanaged, resource)
			e.record(ctx, domain.Change{Event: domain.EventSnapshotRemoved, Resource: ref, Snapshot: name, Err: err})
			return false, nil
		}
	}
	removed := 0
	for _, name := range resource.Snapshots {
		if err := e.services.Snapshots.ForceDeleteSnapshot(ctx, name); err != nil {
			// The aptly client already recorded the error event.
			markSpanFailed(ctx, span, log, "snapshot of a resource missing from the configuration cannot be removed", err)
			if unavailable(err) {
				return false, err
			}
			e.result.Unmanaged = append(e.result.Unmanaged, resource)
			e.record(ctx, domain.Change{Event: domain.EventSnapshotRemoved, Resource: ref, Snapshot: name, Err: err})
			return false, nil
		}
		e.dropSnapshot(name)
		e.removed = true
		removed++
		e.record(ctx, domain.Change{Event: domain.EventSnapshotRemoved, Resource: ref, Snapshot: name})
	}
	span.SetAttributes(attribute.Int(attributeSnapshotsRemoved, removed))
	return true, nil
}

// WithSnapshots returns how many snapshots a resource missing from the
// configuration has, as the end of a message about it, or nothing when it
// has none. The question to remove it and the reports of the commands use
// it, since the snapshots are removed with the resource (REQ-107).
//
// This function was written by an AI agent (Claude).
func WithSnapshots(count int) string {
	switch count {
	case 0:
		return ""
	case 1:
		return ", with 1 snapshot"
	default:
		return fmt.Sprintf(", with %d snapshots", count)
	}
}

// resourceName returns how a resource of aptly is named in messages: its
// kind and its name, written as the configuration writes the kind.
//
// This function was written by an AI agent (Claude).
func resourceName(resource domain.UnmanagedResource) string {
	return strings.ReplaceAll(string(resource.Kind), "_", " ") + " " + resource.Name
}
