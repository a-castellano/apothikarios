// Package systemd writes, installs and keeps up to date the systemd units
// of the timer (decision 0009): it implements domain.TimerManager.
//
// The units are built as text (units.go): apothikarios.service runs state
// maintain with the configuration file in APOTHIKARIOS_CONFIG, and
// apothikarios.timer starts it at the times of execution_schedule, each
// field written as an explicit list of values. A Manager writes them where
// systemd reads them, /etc/systemd/system for root and
// $XDG_CONFIG_HOME/systemd/user for any other user, and runs systemctl
// through a Runner, which the tests replace: they never run systemd
// (decision 0013).
//
// This package documentation was written by an AI agent (Claude).
package systemd
