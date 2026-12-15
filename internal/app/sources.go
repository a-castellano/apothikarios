package app

import (
	"context"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// syncLocalRepo synchronizes a local repo with its directory (REQ-038 to
// REQ-041, decision 0011): it reads the .deb files of the directory,
// compares them with the packages of the repo, and adds the packages that
// the repo does not have and, in a one-to-one synchronization, removes the
// packages that the directory does not have. A file that cannot be read, or
// that would replace a package, fails the update of the repo, which is not
// changed at all.
//
// It returns whether the update did not fail, and whether it changed, or
// in a dry run would change, the packages of the repo. Its error is only
// for an aptly that is not available.
//
// This function was written by an AI agent (Claude).
func (e *execution) syncLocalRepo(ctx context.Context, repo domain.LocalRepo, force bool) (bool, bool, error) {
	ref := repo.Ref()
	ctx, span, log := startSpan(ctx, "execution.syncLocalRepo", resourceAttributes(ref)...)
	defer span.End()

	change := domain.Change{Event: domain.EventLocalRepoUpdated, Resource: ref}
	files, unreadable, err := e.services.PackageFiles.ReadPackageFiles(ctx, repo.PackagesFolder)
	if err != nil {
		// The reader already recorded the error event.
		markSpanFailed(ctx, span, log, "directory of the local repo cannot be read", err)
		return false, false, e.stepFailed(ctx, ref, domain.StepUpdate, change, err)
	}
	if len(unreadable) > 0 {
		err := &UnreadablePackageFilesError{Files: unreadable}
		failSpan(ctx, span, log, "files of the local repo cannot be read as packages", err)
		return false, false, e.stepFailed(ctx, ref, domain.StepUpdate, change, err)
	}
	packages, err := e.localRepoPackages(ctx, ref)
	if err != nil {
		markSpanFailed(ctx, span, log, "packages of the local repo cannot be listed", err)
		return false, false, e.stepFailed(ctx, ref, domain.StepUpdate, change, err)
	}

	comparison := domain.CompareLocalRepo(ctx, repo, files, packages, force)
	if comparison.Failed() {
		err := &PackageConflictsError{Conflicts: comparison.Conflicts}
		failSpan(ctx, span, log, "files of the local repo would replace packages", err)
		return false, false, e.stepFailed(ctx, ref, domain.StepUpdate, change, err)
	}
	e.reportMissingPackages(ctx, log, repo, comparison)
	if !comparison.Changes() {
		log.DebugContext(ctx, "local repo is up to date with its directory", logKeyResource, repo.Name)
		return true, false, nil
	}

	change.Packages = localRepoDiff(comparison)
	if errorString, err := e.applySync(ctx, repo.Name, comparison); err != nil {
		// The aptly client already recorded the error event.
		markSpanFailed(ctx, span, log, errorString, err)
		return false, false, e.stepFailed(ctx, ref, domain.StepUpdate, change, err)
	}
	e.record(ctx, change)
	log.DebugContext(ctx, "local repo is synchronized with its directory", logKeyResource, repo.Name,
		logKeyCount, len(comparison.ToAdd)+len(comparison.ToRemove))
	return true, true, nil
}

// reportMissingPackages warns about the packages of a local repo that its
// directory does not have and that a synchronization that is not one to
// one keeps, and adds them to the result (REQ-040).
//
// This function was written by an AI agent (Claude).
func (e *execution) reportMissingPackages(ctx context.Context, log logger.Client, repo domain.LocalRepo, comparison domain.LocalRepoComparison) {
	if len(comparison.Missing) == 0 || len(comparison.ToRemove) > 0 {
		return
	}
	e.result.MissingPackages = append(e.result.MissingPackages, MissingPackages{Repo: repo.Name, Packages: comparison.Missing})
	for _, pkg := range comparison.Missing {
		log.DebugContext(ctx, "package of the local repo is not in its directory", logKeyResource, repo.Name, logKeyPackage, pkg.Key)
	}
}

// applySync adds to a local repo the packages that a synchronization adds
// and removes those that it removes; a dry run does nothing. When aptly
// fails, it returns the description of what failed, for the span and the
// log of the caller, with the error.
//
// This function was written by an AI agent (Claude).
func (e *execution) applySync(ctx context.Context, repo string, comparison domain.LocalRepoComparison) (string, error) {
	if e.dryRun {
		return "", nil
	}
	if len(comparison.ToAdd) > 0 {
		e.uploaded = true
		if err := e.services.LocalRepos.AddPackageFiles(ctx, repo, comparison.ToAdd); err != nil {
			return "packages cannot be added to the local repo", err
		}
	}
	if len(comparison.ToRemove) == 0 {
		return "", nil
	}
	keys := make([]string, 0, len(comparison.ToRemove))
	for _, pkg := range comparison.ToRemove {
		keys = append(keys, pkg.Key)
	}
	if err := e.services.LocalRepos.RemovePackages(ctx, repo, keys); err != nil {
		return "packages cannot be removed from the local repo", err
	}
	return "", nil
}

// localRepoDiff returns the packages that a synchronization adds and
// removes, for its webhook. The packages added are not in aptly yet, so they
// carry no key.
//
// This function was written by an AI agent (Claude).
func localRepoDiff(comparison domain.LocalRepoComparison) *domain.PackageDiff {
	diff := &domain.PackageDiff{}
	for _, file := range comparison.ToAdd {
		diff.Added = append(diff.Added, domain.PackageRef{Name: file.Name, Version: file.Version, Architecture: file.Architecture})
	}
	for _, pkg := range comparison.ToRemove {
		diff.Removed = append(diff.Removed, domain.PackageRef{Name: pkg.Name, Version: pkg.Version, Architecture: pkg.Architecture, Key: pkg.Key})
	}
	return diff
}

// localRepoPackages returns the packages of a local repo, or none for a
// local repo that a dry run would create.
//
// This function was written by an AI agent (Claude).
func (e *execution) localRepoPackages(ctx context.Context, ref domain.ResourceRef) ([]domain.Package, error) {
	if e.dryRun && e.toCreate[ref] {
		return nil, nil
	}
	return e.services.LocalRepos.LocalRepoPackages(ctx, ref.Name)
}

// packageKeys returns the keys of the packages of a mirror or a local repo,
// or none for one that a dry run would create.
//
// This function was written by an AI agent (Claude).
func (e *execution) packageKeys(ctx context.Context, ref domain.ResourceRef) ([]string, error) {
	if e.dryRun && e.toCreate[ref] {
		return nil, nil
	}
	if ref.Kind == domain.KindMirror {
		return e.services.Mirrors.MirrorPackageKeys(ctx, ref.Name)
	}
	packages, err := e.services.LocalRepos.LocalRepoPackages(ctx, ref.Name)
	keys := make([]string, 0, len(packages))
	for _, pkg := range packages {
		keys = append(keys, pkg.Key)
	}
	return keys, err
}

// updateMirror updates a mirror from its original repository (REQ-044,
// REQ-047), comparing its package keys before and after the update for the
// webhook (decision 0011). A dry run only reports that the mirror would be
// updated, since what the update brings cannot be known without running it.
// It returns whether the update did not fail; its error is only for an
// aptly that is not available.
//
// This function was written by an AI agent (Claude).
func (e *execution) updateMirror(ctx context.Context, mirror domain.Mirror) (bool, error) {
	ref := mirror.Ref()
	ctx, span, log := startSpan(ctx, "execution.updateMirror", resourceAttributes(ref)...)
	defer span.End()

	change := domain.Change{Event: domain.EventMirrorUpdated, Resource: ref}
	if e.dryRun {
		e.record(ctx, change)
		return true, nil
	}
	before, err := e.services.Mirrors.MirrorPackageKeys(ctx, mirror.Name)
	if err != nil {
		// The aptly client already recorded the error event.
		markSpanFailed(ctx, span, log, "packages of the mirror cannot be listed", err)
		return false, e.stepFailed(ctx, ref, domain.StepUpdate, change, err)
	}
	if err := e.services.Mirrors.UpdateMirror(ctx, mirror); err != nil {
		markSpanFailed(ctx, span, log, "mirror cannot be updated", err)
		return false, e.stepFailed(ctx, ref, domain.StepUpdate, change, err)
	}
	after, err := e.services.Mirrors.MirrorPackageKeys(ctx, mirror.Name)
	if err == nil {
		var diff domain.PackageDiff
		if diff, err = domain.DiffPackageKeys(before, after); err == nil {
			change.Packages = &diff
		}
	}
	if err != nil {
		if unavailable(err) {
			e.record(ctx, change)
			return false, err
		}
		// The update succeeded: only its packages are left out of the
		// webhook.
		log.DebugContext(ctx, "packages brought by the mirror update cannot be compared", logKeyResource, mirror.Name, logKeyError, err)
	}
	e.record(ctx, change)
	log.DebugContext(ctx, "mirror has been updated", logKeyResource, mirror.Name)
	return true, nil
}

// snapshotIfChanged creates a snapshot of a mirror or a local repo, with the
// given origin, when its packages differ from those of its latest snapshot
// (REQ-046, REQ-070, decision 0011). The developer settled that a resource
// with no packages and no snapshot gets none, so that its first snapshot
// comes with its first packages. In a dry run, pending says that the step
// before would change the packages, so the snapshot would be created.
//
// It returns whether the step did not fail; its error is only for an aptly
// that is not available.
//
// This function was written by an AI agent (Claude).
func (e *execution) snapshotIfChanged(ctx context.Context, ref domain.ResourceRef, origin domain.SnapshotOrigin, pending bool) (bool, error) {
	ctx, span, log := startSpan(ctx, "execution.snapshotIfChanged", resourceAttributes(ref)...)
	defer span.End()

	if pending {
		return e.createSnapshot(ctx, ref, origin)
	}
	failed := domain.Change{Event: domain.EventSnapshotCreated, Resource: ref, Origin: origin}
	keys, err := e.packageKeys(ctx, ref)
	if err != nil {
		// The aptly client already recorded the error event.
		markSpanFailed(ctx, span, log, "packages of the resource cannot be listed", err)
		return false, e.stepFailed(ctx, ref, domain.StepSnapshot, failed, err)
	}
	latest, hasSnapshot := e.index.Latest(domain.OwnerOf(ref))
	if !hasSnapshot && len(keys) == 0 {
		log.DebugContext(ctx, "resource without packages and snapshots gets no snapshot", logKeyResource, ref.String())
		return true, nil
	}
	var latestKeys []string
	if hasSnapshot {
		if latestKeys, err = e.services.Snapshots.SnapshotPackageKeys(ctx, latest.Name); err != nil {
			markSpanFailed(ctx, span, log, "packages of the latest snapshot cannot be listed", err)
			return false, e.stepFailed(ctx, ref, domain.StepSnapshot, failed, err)
		}
	}
	if !domain.NeedsSnapshot(keys, latestKeys, hasSnapshot, false) {
		log.DebugContext(ctx, "resource has the packages of its latest snapshot", logKeyResource, ref.String())
		return true, nil
	}
	return e.createSnapshot(ctx, ref, origin)
}

// createSnapshot creates a snapshot of a mirror or a local repo, named as
// decision 0005 says, with the packages it adds and removes compared with
// the previous snapshot of the resource for its webhook (decision 0011). It
// returns whether the step did not fail; its error is only for an aptly
// that is not available.
//
// This function was written by an AI agent (Claude).
func (e *execution) createSnapshot(ctx context.Context, ref domain.ResourceRef, origin domain.SnapshotOrigin) (bool, error) {
	ctx, span, log := startSpan(ctx, "execution.createSnapshot", resourceAttributes(ref)...)
	defer span.End()

	owner := domain.OwnerOf(ref)
	previous, hasPrevious := e.index.Latest(owner)
	name := domain.FreeSnapshotName(ctx, domain.NewSnapshotName(owner, origin, e.app.now()), e.index.Taken).String()
	change := domain.Change{Event: domain.EventSnapshotCreated, Resource: ref, Snapshot: name, Origin: origin}
	if !e.dryRun {
		if err := e.services.Snapshots.CreateSnapshot(ctx, ref, name); err != nil {
			// The aptly client already recorded the error event.
			markSpanFailed(ctx, span, log, "snapshot cannot be created", err)
			return false, e.stepFailed(ctx, ref, domain.StepSnapshot, change, err)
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
	span.SetAttributes(attribute.Int(attributeChangesCount, 1))
	log.DebugContext(ctx, "snapshot has been created", logKeySnapshot, name)
	return true, nil
}

// snapshotDiff returns the packages that a new snapshot adds and removes
// compared with the previous snapshot of the same owner, or every package of
// the new snapshot when there is no previous one (decision 0011). The
// snapshot is already created, so a diff that cannot be read only leaves
// the packages out of the webhook; its error is only for an aptly that is
// not available.
//
// This function was written by an AI agent (Claude).
func (e *execution) snapshotDiff(ctx context.Context, previous string, hasPrevious bool, name string) (*domain.PackageDiff, error) {
	log := loggerFor(ctx, "execution.snapshotDiff")
	var diff domain.PackageDiff
	var err error
	if hasPrevious {
		var pairs []domain.PackageKeyPair
		if pairs, err = e.services.Snapshots.DiffSnapshots(ctx, previous, name); err == nil {
			diff, err = domain.DiffFromPairs(pairs)
		}
	} else {
		var keys []string
		if keys, err = e.services.Snapshots.SnapshotPackageKeys(ctx, name); err == nil {
			diff, err = domain.DiffPackageKeys(nil, keys)
		}
	}
	if err != nil {
		if unavailable(err) {
			return nil, err
		}
		log.DebugContext(ctx, "packages of the new snapshot cannot be compared", logKeySnapshot, name, logKeyError, err)
		return nil, nil
	}
	return &diff, nil
}
