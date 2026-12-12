package app

import (
	"context"

	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TimerResult is the result of timer show and timer install.
//
// This type was written by an AI agent (Claude).
type TimerResult struct {
	// Units are both units, as they are written or would be written, and
	// where.
	Units domain.TimerUnits
	// Installed says that timer install wrote and enabled them. It is false
	// for timer show and for a dry run.
	Installed bool
	// DryRun says that timer install was a dry run.
	DryRun bool
	// Lingering says whether the user timer runs without a session of the
	// user (decision 0009). It is always true for root.
	Lingering bool
	// LingeringError is why lingering could not be checked, or nil. The
	// command then cannot say whether the timer runs without a session.
	LingeringError error
}

// ShowTimer is timer show: both units of the timer, as Apothikarios would
// write them, and where, so that the user sets up the timer by hand
// (REQ-090, decision 0009). A configuration without execution_schedule has
// no timer (domain.ErrNoExecutionSchedule). It warns when the user timer
// would not run without a session.
//
// This function was written by an AI agent (Claude).
func (a *App) ShowTimer(ctx context.Context) (TimerResult, error) {
	ctx, span, log := startSpan(ctx, "App.ShowTimer")
	defer span.End()

	result, err := a.timer(ctx, false, false)
	if err != nil {
		readFailed(ctx, span, log, "timer cannot be shown", err)
	}
	return result, err
}

// InstallTimer is timer install: it writes both units of the timer, reloads
// systemd and enables and starts the timer (REQ-090, decision 0009). A dry
// run only reports the units it would write (REQ-103). It does not take the
// lock, since it does not change aptly, and it warns when the user timer
// would not run without a session.
//
// This function was written by an AI agent (Claude).
func (a *App) InstallTimer(ctx context.Context, dryRun bool) (TimerResult, error) {
	ctx, span, log := startSpan(ctx, "App.InstallTimer", attribute.Bool(attributeDryRun, dryRun))
	defer span.End()

	result, err := a.timer(ctx, true, dryRun)
	if err != nil {
		readFailed(ctx, span, log, "timer cannot be installed", err)
	}
	return result, err
}

// timer shows the units of the timer and, when install is true and it is
// not a dry run, installs them, then checks lingering.
//
// This function was written by an AI agent (Claude).
func (a *App) timer(ctx context.Context, install, dryRun bool) (TimerResult, error) {
	log := loggerFor(ctx, "App.timer")
	result := TimerResult{DryRun: install && dryRun}
	configuration, services, err := a.connect(ctx)
	if err != nil {
		return result, err
	}
	settings := a.timerSettings(configuration)
	if result.Units, err = services.Timer.Units(settings); err != nil {
		return result, err
	}
	if install && !dryRun {
		if err := services.Timer.Install(ctx, settings); err != nil {
			return result, err
		}
		result.Installed = true
	}
	result.Lingering, result.LingeringError = services.Timer.LingeringEnabled(ctx)
	switch {
	case result.LingeringError != nil:
		log.DebugContext(ctx, "lingering of the user cannot be checked", logKeyError, result.LingeringError)
	case !result.Lingering:
		log.DebugContext(ctx, "user timer does not run without a session unless lingering is enabled")
	}
	return result, nil
}
