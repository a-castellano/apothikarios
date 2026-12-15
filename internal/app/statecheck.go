package app

import (
	"context"
	"errors"

	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// StateCheckResult is the result of state check.
//
// This type was written by an AI agent (Claude).
type StateCheckResult struct {
	// LockHolder is the execution that holds the lock, or nil when none
	// holds it (REQ-096).
	LockHolder *domain.LockHolder
	// ToCreate are the resources of the configuration that aptly does not
	// have yet, which the next state maintain creates (REQ-031).
	ToCreate []domain.ResourceRef
	// Discrepancies are the settings that differ between the configuration
	// and aptly (REQ-033).
	Discrepancies []domain.Discrepancy
	// Unmanaged are the resources of aptly missing from the configuration,
	// which state check only reports (REQ-034).
	Unmanaged []domain.UnmanagedResource
	// VerificationKeysToAdd are the names of the verification keys of the
	// configuration that aptly does not have yet (REQ-023).
	VerificationKeysToAdd []string
	// UnmanagedVerificationKeys are the verification keys in aptly missing
	// from the configuration, unless the configuration says they are not
	// reported (REQ-024, REQ-025).
	UnmanagedVerificationKeys []domain.AptlyVerificationKey
	// MissingSnapshots are the snapshots listed or pinned in the
	// configuration that do not exist (REQ-051, decision 0005).
	MissingSnapshots []*domain.SnapshotsNotFoundError
}

// NeedsAttention reports whether state check found something that differs
// from the configuration or is missing from it, which makes it exit with 2
// (decision 0008): discrepancies, resources or verification keys missing
// from the configuration, and listed or pinned snapshots that do not exist.
// Resources still to create are not counted: the next state maintain
// creates them.
//
// This function was written by an AI agent (Claude).
func (r StateCheckResult) NeedsAttention() bool {
	return len(r.Discrepancies) > 0 || len(r.Unmanaged) > 0 || len(r.UnmanagedVerificationKeys) > 0 || len(r.MissingSnapshots) > 0
}

// errorStateNotChecked describes a state check that cannot be done.
const errorStateNotChecked = "state cannot be checked"

// CheckState is state check: after the configuration check, it reports
// whether the lock is held and by which execution (REQ-096), checks the
// communication with aptly and its version (REQ-030, REQ-003), and compares
// aptly with the configuration: the resources to create, those that differ
// or are missing from the configuration (REQ-033, REQ-034), the listed or
// pinned snapshots that do not exist, and the verification keys to add or
// missing from the configuration (REQ-024, REQ-025). It changes nothing.
//
// This function was written by an AI agent (Claude).
func (a *App) CheckState(ctx context.Context) (StateCheckResult, error) {
	ctx, span, log := startSpan(ctx, "App.CheckState")
	defer span.End()

	var result StateCheckResult
	configuration, services, err := a.connect(ctx)
	if err != nil {
		markSpanFailed(ctx, span, log, errorStateNotChecked, err)
		return result, err
	}
	if result.LockHolder, err = services.Lock.Holder(ctx); err != nil {
		// The lock already recorded the error event.
		markSpanFailed(ctx, span, log, errorStateNotChecked, err)
		return result, err
	}
	e := a.newExecution(services, configuration, true)
	err = e.checkVersion(ctx)
	var actual aptlyState
	if err == nil {
		actual, err = e.readAptly(ctx, true)
	}
	if err != nil {
		// The aptly client already recorded the error event.
		markSpanFailed(ctx, span, log, errorStateNotChecked, err)
		return result, err
	}

	comparison := domain.CompareWithAptly(ctx, configuration.Resources, actual.resources)
	result.ToCreate, result.Discrepancies, result.Unmanaged = comparison.ToCreate, comparison.Discrepancies, comparison.Unmanaged
	keys := domain.CompareVerificationKeys(ctx, configuration.GPG.Verification, actual.keys)
	for _, key := range keys.ToAdd {
		result.VerificationKeysToAdd = append(result.VerificationKeysToAdd, key.Name)
	}
	result.UnmanagedVerificationKeys = keys.Unmanaged
	result.MissingSnapshots = missingSnapshots(ctx, configuration.Resources, e.index)

	span.SetAttributes(attribute.Bool(attributeNeedsAttention, result.NeedsAttention()))
	log.DebugContext(ctx, "state has been checked", logKeyCount, len(result.Discrepancies)+len(result.Unmanaged))
	return result, nil
}

// missingSnapshots returns, for each merge source and publication component
// that lists the snapshots it uses, the listed snapshots that its mirror or
// local repo does not have (REQ-051), and the pinned snapshots that aptly
// does not have (decision 0005).
//
// This function was written by an AI agent (Claude). The pinned snapshots
// were added later by an AI agent (Claude).
func missingSnapshots(ctx context.Context, resources domain.Resources, index domain.SnapshotIndex) []*domain.SnapshotsNotFoundError {
	var missing []*domain.SnapshotsNotFoundError
	check := func(origin domain.ResourceRef, selection domain.SnapshotSelection) {
		if selection.Mode != domain.SelectList {
			return
		}
		_, err := domain.SelectSnapshots(ctx, domain.OwnerOf(origin), selection, index)
		var notFound *domain.SnapshotsNotFoundError
		if errors.As(err, &notFound) {
			missing = append(missing, notFound)
		}
	}
	for _, merge := range resources.Merges {
		for _, source := range merge.Sources {
			check(source.Origin, source.Selection)
		}
	}
	for _, publication := range resources.Publications {
		for _, component := range publication.Components {
			if component.Origin != nil {
				check(*component.Origin, component.Selection)
			}
		}
	}
	return append(missing, missingPins(resources.Publications, index)...)
}

// missingPins returns the pinned snapshots that aptly does not have, each
// one once, with the resource its name says it belongs to, which config
// check has already verified (decision 0005). Several components may be
// pinned to the same snapshot, such as a stage and its safepoint.
//
// This function was written by an AI agent (Claude).
func missingPins(publications []domain.Publication, index domain.SnapshotIndex) []*domain.SnapshotsNotFoundError {
	var missing []*domain.SnapshotsNotFoundError
	reported := map[string]bool{}
	for _, publication := range publications {
		for _, component := range publication.Components {
			name := component.PinnedSnapshot
			if name == "" || reported[name] {
				continue
			}
			if _, exists := index.Find(name); exists {
				continue
			}
			reported[name] = true
			owner := domain.SnapshotOwner{Kind: domain.KindPublication, Name: publication.Name}
			if parsed, ok := domain.ParseSnapshotName(name); ok {
				owner = parsed.Owner
			}
			missing = append(missing, &domain.SnapshotsNotFoundError{Owner: owner, Names: []string{name}})
		}
	}
	return missing
}
