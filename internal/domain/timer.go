package domain

import "errors"

// ErrNoExecutionSchedule is a timer that cannot be shown or installed
// because the configuration has no execution_schedule: there is no
// frequency to give it (decision 0009).
var ErrNoExecutionSchedule = errors.New("the configuration has no execution_schedule")

// TimerSettings is what the systemd units of the timer are built from
// (decision 0009).
//
// This type was written by an AI agent (Claude).
type TimerSettings struct {
	// ConfigPath is the absolute path of the configuration file of the
	// execution, which the service passes to Apothikarios in
	// APOTHIKARIOS_CONFIG.
	ConfigPath string
	// Schedule is the execution_schedule of the configuration, or nil when
	// it has none.
	Schedule *Schedule
	// StateInDefaultLocation says whether the state file is in its default
	// location, where the service sets StateDirectory.
	StateInDefaultLocation bool
}

// TimerUnit is a systemd unit as Apothikarios writes it.
//
// This type was written by an AI agent (Claude).
type TimerUnit struct {
	// Path is where the unit is written.
	Path string
	// Content is the text of the unit.
	Content string
}

// TimerUnits are the two units of the timer: the service that runs state
// maintain and the timer that starts it.
//
// This type was written by an AI agent (Claude).
type TimerUnits struct {
	// Service is apothikarios.service.
	Service TimerUnit
	// Timer is apothikarios.timer.
	Timer TimerUnit
}

// TimerUpdate is what keeping the timer up to date did (REQ-091).
//
// This type was written by an AI agent (Claude).
type TimerUpdate string

// The outcomes of keeping the timer up to date.
//
// These constants were written by an AI agent (Claude).
const (
	// TimerNotInstalled is a timer that is not installed: there is nothing
	// to keep up to date.
	TimerNotInstalled TimerUpdate = "not_installed"
	// TimerOtherConfiguration is a timer installed for another
	// configuration file, which is left as it is (settled by the developer
	// for the systemd units milestone).
	TimerOtherConfiguration TimerUpdate = "other_configuration"
	// TimerUnchanged is a timer that already follows execution_schedule.
	TimerUnchanged TimerUpdate = "unchanged"
	// TimerRewritten is a timer rewritten because execution_schedule
	// changed.
	TimerRewritten TimerUpdate = "rewritten"
	// TimerRemoved is a timer removed, with its service, because
	// execution_schedule was removed from the configuration.
	TimerRemoved TimerUpdate = "removed"
)
