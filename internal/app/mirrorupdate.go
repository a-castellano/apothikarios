package app

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// UpdateMirror is mirror update: it updates a mirror of the configuration
// outside its schedule (REQ-105), creating it first, with the verification
// keys it needs, when aptly does not have it, and then does what follows
// from the update as the configuration says (REQ-106, decision 0008): the
// snapshot of the mirror, when it takes one on new packages, and the merges
// and publications that depend on it, created when aptly does not have
// them. The scheduled actions are left for state maintain, those of the
// chain included.
//
// It takes the lock and sends its webhooks like state maintain. The update
// is recorded in the state file as a successful update of the mirror, and
// nothing else is written there (decision 0007). A dry run reports what it
// would do (REQ-103).
//
// This function was written by an AI agent (Claude).
func (a *App) UpdateMirror(ctx context.Context, name string, dryRun bool) (ExecutionResult, error) {
	ref := domain.ResourceRef{Kind: domain.KindMirror, Name: name}
	ctx, span, log := startSpan(ctx, "App.UpdateMirror", append(resourceAttributes(ref), attribute.Bool(attributeDryRun, dryRun))...)
	defer span.End()

	var mirror domain.Mirror
	find := func(configuration domain.Configuration) error {
		var found bool
		if mirror, found = findByName(configuration.Resources.Mirrors, name, func(m domain.Mirror) string { return m.Name }); !found {
			return fmt.Errorf("%w: mirror %s is not in the configuration", ErrResourceNotFound, name)
		}
		return nil
	}
	return a.runOnResource(ctx, span, log, ref, dryRun, find, func(ctx context.Context, e *execution) error {
		return e.updateMirrorChain(ctx, mirror)
	})
}

// updateMirrorChain does the work of mirror update on aptly: it loads the
// state file, compares the chain of the mirror with aptly, adds the
// verification keys when the mirror has to be created, updates the mirror,
// and works on the rest of its chain in the order of the dependencies. Its
// error stops the command: a state file that cannot be read, or an aptly
// that is not available or whose resources cannot be listed.
//
// This function was written by an AI agent (Claude).
func (e *execution) updateMirrorChain(ctx context.Context, mirror domain.Mirror) error {
	ref := mirror.Ref()
	ctx, span, log := startSpan(ctx, "execution.updateMirrorChain", resourceAttributes(ref)...)
	defer span.End()

	if err := e.loadState(ctx); err != nil {
		// The state store already recorded the error event.
		markSpanFailed(ctx, span, log, "state file cannot be loaded", err)
		return err
	}
	actual, err := e.readAptly(ctx, true)
	if err != nil {
		markSpanFailed(ctx, span, log, "resources of aptly cannot be listed", err)
		return err
	}

	e.dependencies = domain.NewDependencies(e.configuration.Resources)
	chain := e.dependencies.Chain(ref)
	inChain := map[domain.ResourceRef]bool{}
	for _, resource := range chain {
		inChain[resource] = true
	}
	comparison := domain.CompareWithAptly(ctx, e.configuration.Resources, actual.resources)
	e.applyComparison(ctx, comparison, func(resource domain.ResourceRef) bool { return inChain[resource] })

	if e.toCreate[ref] && mirror.VerifySignatures {
		keys := domain.CompareVerificationKeys(ctx, e.configuration.GPG.Verification, actual.keys)
		if err := e.addVerificationKeys(ctx, keys.ToAdd); err != nil {
			return err
		}
	}
	if err := e.updateMirrorOnRequest(ctx, mirror); err != nil {
		return err
	}
	if err := e.maintainResources(ctx, chain[1:]); err != nil {
		return err
	}
	e.result.Blocked = e.dependencies.Blocked(ctx, e.failures)
	span.SetAttributes(attribute.Int(attributeChangesCount, len(e.result.Changes)))
	return nil
}

// updateMirrorOnRequest creates a mirror when aptly does not have it,
// updates it whether its update schedule is due or not (REQ-105), records
// the update in the state file, and creates its snapshot when it takes one
// on new packages (REQ-106). A mirror that differs from aptly is a failed
// resource, so nothing is done on it.
//
// This function was written by an AI agent (Claude).
func (e *execution) updateMirrorOnRequest(ctx context.Context, mirror domain.Mirror) error {
	ref := mirror.Ref()
	if !e.usable(ref) {
		return nil
	}
	ok, err := e.createResource(ctx, ref, domain.EventMirrorCreated, func(ctx context.Context) error {
		return e.services.Mirrors.CreateMirror(ctx, mirror)
	})
	if !ok || err != nil {
		return err
	}
	if ok, err = e.updateMirror(ctx, mirror); !ok || err != nil {
		return err
	}
	e.recordUpdateOnRequest(ctx, mirror)
	// A snapshot on a schedule waits for it: only state maintain runs
	// scheduled actions.
	return e.snapshotByPolicy(ctx, ref, mirror.Snapshots, false)
}

// recordUpdateOnRequest records a mirror updated by mirror update as a
// successful execution of its update schedule, when it has one (REQ-105,
// decision 0007): its last success, and its first sighting when the state
// file has no entry for it yet, take the moment of the update, so that its
// schedule goes on from its next occurrence.
//
// This function was written by an AI agent (Claude).
func (e *execution) recordUpdateOnRequest(ctx context.Context, mirror domain.Mirror) {
	if mirror.UpdateSchedule == nil {
		return
	}
	key := domain.ActionKey{Resource: mirror.Ref(), Field: fieldUpdateSchedule}
	now := e.app.now()
	record := e.state.Actions[key]
	if record.FirstSeen.IsZero() {
		record.FirstSeen = now
	}
	record.LastSuccess = now
	e.saveRecord(ctx, key, record)
}

// loadState loads the state file as it is: unlike state maintain, mirror
// update neither removes entries nor records new actions (decision 0007).
// A missing state file is an empty state.
//
// This function was written by an AI agent (Claude).
func (e *execution) loadState(ctx context.Context) error {
	state, err := e.services.State.LoadState(ctx)
	if err != nil {
		return err
	}
	if state.Actions == nil {
		state.Actions = map[domain.ActionKey]domain.ActionRecord{}
	}
	e.state = &state
	return nil
}
