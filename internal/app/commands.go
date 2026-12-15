package app

import (
	"context"
	"fmt"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// SyncLocalRepo is local-repo sync: it forces a one-to-one synchronization
// of a local repo of the configuration with its directory (REQ-040), and,
// when the repo uses snapshot_on_new_packages, creates its snapshot
// (REQ-043). The developer settled that it only works on its own resource:
// the merges and publications that use the repo are brought up to date by
// the next state maintain. It takes the lock and sends its webhooks, and a
// dry run reports what it would do (REQ-103).
//
// This function was written by an AI agent (Claude).
func (a *App) SyncLocalRepo(ctx context.Context, name string, dryRun bool) (ExecutionResult, error) {
	ref := domain.ResourceRef{Kind: domain.KindLocalRepo, Name: name}
	ctx, span, log := startSpan(ctx, "App.SyncLocalRepo", append(resourceAttributes(ref), attribute.Bool(attributeDryRun, dryRun))...)
	defer span.End()

	var repo domain.LocalRepo
	find := func(configuration domain.Configuration) error {
		var found bool
		if repo, found = findByName(configuration.Resources.LocalRepos, name, func(r domain.LocalRepo) string { return r.Name }); !found {
			return fmt.Errorf("%w: local repo %s is not in the configuration", ErrResourceNotFound, name)
		}
		return nil
	}
	return a.runOnResource(ctx, span, log, ref, dryRun, find, func(ctx context.Context, e *execution) error {
		ok, changed, err := e.syncLocalRepo(ctx, repo, true)
		if !ok || err != nil || repo.Snapshots.Trigger != domain.SnapshotOnNewPackages {
			return err
		}
		_, err = e.snapshotIfChanged(ctx, ref, domain.OriginManaged, e.dryRun && changed)
		return err
	})
}

// CreateSnapshot is snapshot create: it creates a snapshot of a mirror or a
// local repo of the configuration even when nothing changed (REQ-068,
// REQ-070), with the custom origin (decision 0005). The developer settled
// that it only works on its own resource: the merges and publications that
// use it are brought up to date by the next state maintain. It takes the
// lock and sends its webhook, and a dry run reports the snapshot it would
// create (REQ-103).
//
// This function was written by an AI agent (Claude).
func (a *App) CreateSnapshot(ctx context.Context, kind domain.ResourceKind, name string, dryRun bool) (ExecutionResult, error) {
	ref := domain.ResourceRef{Kind: kind, Name: name}
	ctx, span, log := startSpan(ctx, "App.CreateSnapshot", append(resourceAttributes(ref), attribute.Bool(attributeDryRun, dryRun))...)
	defer span.End()

	find := func(configuration domain.Configuration) error {
		if !hasSnapshotSource(configuration.Resources, ref) {
			return fmt.Errorf("%w: %s is not a mirror or a local repo of the configuration", ErrResourceNotFound, ref)
		}
		return nil
	}
	return a.runOnResource(ctx, span, log, ref, dryRun, find, func(ctx context.Context, e *execution) error {
		_, err := e.createSnapshot(ctx, ref, domain.OriginCustom)
		return err
	})
}

// errorCommandFailed describes a command on a single resource that cannot
// run.
const errorCommandFailed = "command cannot run on the resource"

// runOnResource runs a use case that works on a single resource: the
// configuration check, find, which looks for the resource in the
// configuration, the lock, unless it is a dry run, the version of aptly and
// its snapshots, then the work, and what every execution does when it ends.
// An aptly that is not available aborts it (REQ-099).
//
// This function was written by an AI agent (Claude).
func (a *App) runOnResource(ctx context.Context, span trace.Span, log logger.Client, ref domain.ResourceRef, dryRun bool,
	find func(domain.Configuration) error, work func(context.Context, *execution) error) (ExecutionResult, error) {
	configuration, services, err := a.connect(ctx)
	if err != nil {
		markSpanFailed(ctx, span, log, errorCommandFailed, err)
		return ExecutionResult{DryRun: dryRun}, err
	}
	if err := find(configuration); err != nil {
		failSpan(ctx, span, log, "resource is not in the configuration", err)
		return ExecutionResult{DryRun: dryRun}, err
	}
	e := a.newExecution(services, configuration, dryRun)
	if !dryRun {
		if err := a.acquireLock(ctx, services.Lock); err != nil {
			if !a.quietlyRejected(err) {
				markSpanFailed(ctx, span, log, errorCommandFailed, err)
			}
			return e.result, err
		}
		defer a.releaseLock(ctx, services.Lock)
	}

	err = e.checkVersion(ctx)
	if err == nil {
		err = e.readSnapshots(ctx)
	}
	if err == nil {
		err = work(ctx, e)
	}
	if unavailable(err) {
		err = e.abort(ctx, err)
	}
	e.finish(ctx)

	span.SetAttributes(attribute.Int(attributeChangesCount, len(e.result.Changes)), attribute.Bool(attributeExecutionFailed, e.result.Failed()))
	switch {
	case err != nil:
		markSpanFailed(ctx, span, log, errorCommandFailed, err)
	case e.result.Failed():
		log.ErrorContext(ctx, "command fails on the resource", logKeyResource, ref.String())
		span.SetStatus(codes.Error, "command fails on the resource")
	}
	return e.result, err
}

// findByName returns the value with the given name, and whether there is
// one.
//
// This function was written by an AI agent (Claude).
func findByName[T any](values []T, name string, nameOf func(T) string) (T, bool) {
	for _, value := range values {
		if nameOf(value) == name {
			return value, true
		}
	}
	var zero T
	return zero, false
}

// hasSnapshotSource reports whether the configuration has the resource, and
// whether it is a mirror or a local repo, the only resources whose
// snapshots are created from themselves.
//
// This function was written by an AI agent (Claude).
func hasSnapshotSource(resources domain.Resources, ref domain.ResourceRef) bool {
	switch ref.Kind {
	case domain.KindMirror:
		_, found := findByName(resources.Mirrors, ref.Name, func(m domain.Mirror) string { return m.Name })
		return found
	case domain.KindLocalRepo:
		_, found := findByName(resources.LocalRepos, ref.Name, func(r domain.LocalRepo) string { return r.Name })
		return found
	default:
		return false
	}
}
