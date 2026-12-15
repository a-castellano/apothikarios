package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// execution holds the work in progress of a use case that changes aptly:
// state maintain, mirror update, local-repo sync or snapshot create. In a
// dry run it calls only the ports that read, and keeps in memory what the
// changes it would make leave behind, such as the snapshots it would create,
// so that the steps after them are decided as they would be (REQ-103).
//
// This type was written by an AI agent (Claude).
type execution struct {
	// app holds the dependencies of the use cases.
	app *App
	// services are the ports that work on aptly and on the machine.
	services Services
	// configuration is the configuration, which passed the check.
	configuration domain.Configuration
	// dryRun says that the execution changes nothing.
	dryRun bool
	// started is when the execution started. Scheduled actions are due at
	// that moment.
	started time.Time
	// result is the result of the execution.
	result ExecutionResult
	// snapshots are the snapshots of aptly, with those created and without
	// those removed by the execution so far.
	snapshots []domain.Snapshot
	// index groups snapshots by owner.
	index domain.SnapshotIndex
	// published holds, for each publication of aptly, the snapshot that
	// each component publishes, as the execution leaves it.
	published map[domain.PublicationKey]map[string]string
	// dependencies are the dependencies between the resources.
	dependencies domain.Dependencies
	// failures are the steps that failed, which block what depends on
	// their resources (REQ-098).
	failures []domain.FailedStep
	// unusable holds the resources that failed a step or are blocked: the
	// execution does no more work on them nor on what depends on them.
	unusable map[domain.ResourceRef]bool
	// toCreate holds the resources that aptly does not have yet.
	toCreate map[domain.ResourceRef]bool
	// state is the state file. state maintain and mirror update load it.
	state *domain.State
	// schedules says that the execution runs the scheduled actions that are
	// due. Only state maintain does: the other use cases leave them for it.
	schedules bool
	// uploaded says that files were uploaded to aptly, so that its upload
	// directory is removed when the execution finishes.
	uploaded bool
	// removed says that a snapshot or a resource was removed, so that the
	// database cleanup runs (REQ-078).
	removed bool
}

// newExecution returns an execution of the configuration with the given
// services.
//
// This function was written by an AI agent (Claude).
func (a *App) newExecution(services Services, configuration domain.Configuration, dryRun bool) *execution {
	return &execution{
		app:           a,
		services:      services,
		configuration: configuration,
		dryRun:        dryRun,
		started:       a.now(),
		result:        ExecutionResult{DryRun: dryRun},
		published:     map[domain.PublicationKey]map[string]string{},
		unusable:      map[domain.ResourceRef]bool{},
		toCreate:      map[domain.ResourceRef]bool{},
	}
}

// record adds a change to the result and, unless the execution is a dry
// run, queues its webhook (decision 0010). A dry run sends nothing: the
// command reports the webhooks it would send from the result.
//
// This function was written by an AI agent (Claude).
func (e *execution) record(ctx context.Context, change domain.Change) {
	if change.At.IsZero() {
		change.At = e.app.now()
	}
	e.result.Changes = append(e.result.Changes, change)
	if !e.dryRun {
		e.services.Notifier.Notify(ctx, change)
	}
}

// failResource records that a step failed on a resource: the execution does
// no more work on it, and blocks what depends on it when the step blocks
// dependents (REQ-098).
//
// This function was written by an AI agent (Claude).
func (e *execution) failResource(ref domain.ResourceRef, step domain.Step) {
	e.failures = append(e.failures, domain.FailedStep{Resource: ref, Step: step})
	if step.BlocksDependents() {
		e.unusable[ref] = true
	}
}

// stepFailed handles the error of a step on a resource. When aptly is not
// available it returns the error, so that the execution aborts (REQ-099).
// Any other error is a failed step: the change is recorded with the error,
// and so is the failure of the resource (REQ-098).
//
// This function was written by an AI agent (Claude).
func (e *execution) stepFailed(ctx context.Context, ref domain.ResourceRef, step domain.Step, change domain.Change, err error) error {
	if unavailable(err) {
		return err
	}
	change.Err = err
	e.record(ctx, change)
	e.failResource(ref, step)
	return nil
}

// usable reports whether the execution can work on a resource: it has not
// failed, and nothing it depends on has failed or is blocked. A resource
// found blocked is marked unusable, so that what depends on it is blocked
// too; resources are walked in the order of the dependencies, so the
// resources a resource depends on have already been looked at.
//
// This function was written by an AI agent (Claude).
func (e *execution) usable(ref domain.ResourceRef) bool {
	if e.unusable[ref] {
		return false
	}
	for _, dependency := range e.dependencies.DependsOn(ref) {
		if e.unusable[dependency] {
			e.unusable[ref] = true
			return false
		}
	}
	return true
}

// setSnapshots replaces the snapshots of the execution and their index.
//
// This function was written by an AI agent (Claude).
func (e *execution) setSnapshots(snapshots []domain.Snapshot) {
	e.snapshots = snapshots
	e.index = domain.NewSnapshotIndex(snapshots)
}

// addSnapshot adds a snapshot that the execution created, or would create
// in a dry run, with the current time as its creation date.
//
// This function was written by an AI agent (Claude).
func (e *execution) addSnapshot(name string) {
	e.setSnapshots(append(e.snapshots, domain.Snapshot{Name: name, CreatedAt: e.app.now()}))
}

// dropSnapshot removes a snapshot that the execution removed, or would
// remove in a dry run.
//
// This function was written by an AI agent (Claude).
func (e *execution) dropSnapshot(name string) {
	e.setSnapshots(slices.DeleteFunc(slices.Clone(e.snapshots), func(s domain.Snapshot) bool { return s.Name == name }))
}

// isPublished reports whether any publication of aptly publishes the
// snapshot, as the execution leaves them. A published snapshot is never
// removed (REQ-071).
//
// This function was written by an AI agent (Claude).
func (e *execution) isPublished(name string) bool {
	_, published := e.publisherOf(name)
	return published
}

// publisherOf returns a publication of aptly that publishes the snapshot, as
// the execution leaves them, and whether there is one.
//
// This function was written by an AI agent (Claude).
func (e *execution) publisherOf(name string) (domain.PublicationKey, bool) {
	for key, sources := range e.published {
		for _, snapshot := range sources {
			if snapshot == name {
				return key, true
			}
		}
	}
	return domain.PublicationKey{}, false
}

// readSnapshots reads the snapshots of aptly into the execution.
//
// This function was written by an AI agent (Claude).
func (e *execution) readSnapshots(ctx context.Context) error {
	snapshots, err := e.services.Snapshots.ListSnapshots(ctx)
	if err != nil {
		return err
	}
	e.setSnapshots(snapshots)
	return nil
}

// checkVersion checks the version of aptly, before anything else is asked
// of it (REQ-003).
//
// This function was written by an AI agent (Claude).
func (e *execution) checkVersion(ctx context.Context) error {
	return e.services.Version.CheckVersion(ctx)
}

// abort ends an execution that cannot rely on aptly (REQ-099): it records
// the execution.aborted change, whose webhook is sent when the
// configuration asks for failed executions (REQ-081), and returns the
// error.
//
// This function was written by an AI agent (Claude).
func (e *execution) abort(ctx context.Context, err error) error {
	ctx, span, log := startSpan(ctx, "execution.abort")
	defer span.End()

	e.result.Aborted = true
	e.record(ctx, domain.Change{Event: domain.EventExecutionAborted, Err: err})
	// The port that found aptly unavailable already recorded the event.
	markSpanFailed(ctx, span, log, "execution is aborted because aptly is not available", err)
	return err
}

// finish does what an execution does when it ends, whether it succeeded or
// not: it removes the upload directory of aptly when files were uploaded
// (decision 0012), and waits until every webhook has been delivered or has
// used up its retries. A dry run has nothing to finish.
//
// This function was written by an AI agent (Claude).
func (e *execution) finish(ctx context.Context) {
	if e.dryRun {
		return
	}
	ctx, span, log := startSpan(ctx, "execution.finish")
	defer span.End()

	if e.uploaded && !e.result.Aborted {
		if err := e.services.LocalRepos.RemoveUploadDirectory(ctx); err != nil {
			// The aptly client already recorded the error event.
			markSpanFailed(ctx, span, log, "upload directory of aptly cannot be removed", err)
			e.result.Errors = append(e.result.Errors, err)
		}
	}
	if err := e.services.Notifier.Wait(ctx); err != nil {
		log.DebugContext(ctx, "execution ends before every webhook is delivered", logKeyError, err)
	}
}

// acquireLock takes the lock of the executions (REQ-093). When another
// execution holds it, the execution is rejected: with a debug record when
// it is a scheduled one, which is not a failure (REQ-097) and which the
// command reports as a warning, and with an error when it is a manual one.
//
// This function was written by an AI agent (Claude).
func (a *App) acquireLock(ctx context.Context, lock domain.ExecutionLock) error {
	ctx, span, log := startSpan(ctx, "App.acquireLock")
	defer span.End()

	err := lock.Acquire(ctx)
	var held *domain.LockHeldError
	switch {
	case a.quietlyRejected(err):
		errors.As(err, &held)
		log.DebugContext(ctx, "scheduled execution is rejected because another execution holds the lock", logKeyHolder, held.Holder)
	case errors.As(err, &held):
		// The lock already recorded the error event.
		markSpanFailed(ctx, span, log, "manual execution is rejected because another execution holds the lock", err)
	case err != nil:
		markSpanFailed(ctx, span, log, "lock cannot be taken", err)
	}
	return err
}

// quietlyRejected reports whether an error of acquireLock rejects a
// scheduled execution because another execution holds the lock, which is
// not a failure (REQ-097).
//
// This function was written by an AI agent (Claude).
func (a *App) quietlyRejected(err error) bool {
	var held *domain.LockHeldError
	return errors.As(err, &held) && a.scheduled()
}

// releaseLock releases the lock, logging an error when it cannot: the
// operating system releases it anyway when the process ends (REQ-095).
//
// This function was written by an AI agent (Claude).
func (a *App) releaseLock(ctx context.Context, lock domain.ExecutionLock) {
	if err := lock.Release(ctx); err != nil {
		log := loggerFor(ctx, "App.releaseLock")
		log.ErrorContext(ctx, "lock cannot be released", logKeyError, err)
	}
}

// timerSettings returns the settings of the timer of a configuration: the
// absolute path of the configuration file, the execution schedule, and
// whether the state file is in its default location (decision 0009).
//
// This function was written by an AI agent (Claude).
func (a *App) timerSettings(configuration domain.Configuration) domain.TimerSettings {
	path := a.dependencies.ConfigPath
	if absolute, err := filepath.Abs(path); err == nil {
		path = absolute
	}
	return domain.TimerSettings{
		ConfigPath:             path,
		Schedule:               configuration.ExecutionSchedule,
		StateInDefaultLocation: configuration.StateFile == "",
	}
}

// UnreadablePackageFilesError reports the .deb files of the directory of a
// local repo that cannot be read as packages: the local repo is not updated
// (decision 0011, REQ-098).
//
// This type was written by an AI agent (Claude).
type UnreadablePackageFilesError struct {
	// Files are the files and why each one cannot be read.
	Files []domain.PackageFileError
}

// Error returns the message of the error, naming every file.
//
// This function was written by an AI agent (Claude).
func (e *UnreadablePackageFilesError) Error() string {
	parts := make([]string, 0, len(e.Files))
	for _, file := range e.Files {
		parts = append(parts, fmt.Sprintf("%s: %v", file.Path, file.Err))
	}
	return "files cannot be read as packages: " + strings.Join(parts, "; ")
}

// PackageConflictsError reports the files of the directory of a local repo
// that would replace a package (REQ-041): the local repo is not updated
// (decision 0011, REQ-098).
//
// This type was written by an AI agent (Claude).
type PackageConflictsError struct {
	// Conflicts are the files and what they conflict with.
	Conflicts []domain.PackageConflict
}

// Error returns the message of the error, naming every conflict.
//
// This function was written by an AI agent (Claude).
func (e *PackageConflictsError) Error() string {
	parts := make([]string, 0, len(e.Conflicts))
	for _, conflict := range e.Conflicts {
		with := "a package of the local repo"
		if conflict.OtherFile != nil {
			with = conflict.OtherFile.Path
		}
		parts = append(parts, fmt.Sprintf("%s (%s %s %s) conflicts with %s", conflict.File.Path,
			conflict.File.Name, conflict.File.Version, conflict.File.Architecture, with))
	}
	return "packages would be replaced: " + strings.Join(parts, "; ")
}
