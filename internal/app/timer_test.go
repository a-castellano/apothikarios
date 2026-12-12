//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestTimer checks timer show and timer install (REQ-090, decision 0009):
// show returns both units as they would be written, for the absolute path
// of the configuration, the execution schedule and the state file in its
// default location; install also installs them; both log at the Debug
// level when lingering is not enabled or cannot be checked; a configuration without
// execution_schedule has no timer, and an installation that fails is an
// error.
//
// This test was written by an AI agent (Claude).
func TestTimer(t *testing.T) {
	configuration := testConfiguration()
	configuration.ExecutionSchedule = every()
	settings := domain.TimerSettings{ConfigPath: testConfigPath, Schedule: configuration.ExecutionSchedule, StateInDefaultLocation: true}
	units := domain.TimerUnits{Timer: domain.TimerUnit{Path: "/etc/systemd/system/apothikarios.timer", Content: "[Timer]\n"}}

	t.Run("show", func(t *testing.T) {
		ctx, logs := captureLogs(t)
		h := newHarness(t, configuration)
		h.timer.EXPECT().Units(settings).Return(units, nil)
		h.timer.EXPECT().LingeringEnabled(gomock.Any()).Return(false, nil)
		result, err := h.app().ShowTimer(ctx)
		if err != nil || result.Units != units || result.Installed || result.Lingering {
			t.Fatalf("showing the timer: %v, %+v", err, result)
		}
		if !containsAll(logs.String(), `"level":"DEBUG","msg":"user timer does not run without a session unless lingering is enabled"`) {
			t.Errorf("no warning in %s", logs)
		}
	})

	t.Run("install", func(t *testing.T) {
		ctx, logs := captureLogs(t)
		h := newHarness(t, configuration)
		h.timer.EXPECT().Units(settings).Return(units, nil)
		h.timer.EXPECT().Install(gomock.Any(), settings).Return(nil)
		h.timer.EXPECT().LingeringEnabled(gomock.Any()).Return(false, errors.New("loginctl not found"))
		result, err := h.app().InstallTimer(ctx, false)
		if err != nil || !result.Installed || result.LingeringError == nil {
			t.Fatalf("installing the timer: %v, %+v", err, result)
		}
		if !containsAll(logs.String(), `"msg":"lingering of the user cannot be checked"`) {
			t.Errorf("no warning in %s", logs)
		}
	})

	t.Run("install fails", func(t *testing.T) {
		failure := errors.New("systemctl daemon-reload failed")
		h := newHarness(t, configuration)
		h.timer.EXPECT().Units(settings).Return(units, nil)
		h.timer.EXPECT().Install(gomock.Any(), settings).Return(failure)
		if _, err := h.app().InstallTimer(t.Context(), false); !errors.Is(err, failure) {
			t.Fatalf("got %v, want %v", err, failure)
		}
	})

	t.Run("no execution schedule", func(t *testing.T) {
		configuration := testConfiguration()
		configuration.StateFile = "/srv/state.json"
		h := newHarness(t, configuration)
		h.timer.EXPECT().Units(domain.TimerSettings{ConfigPath: testConfigPath}).Return(domain.TimerUnits{}, domain.ErrNoExecutionSchedule).Times(2)
		if _, err := h.app().ShowTimer(t.Context()); !errors.Is(err, domain.ErrNoExecutionSchedule) {
			t.Fatalf("timer show: got %v", err)
		}
		if _, err := h.app().InstallTimer(t.Context(), false); !errors.Is(err, domain.ErrNoExecutionSchedule) {
			t.Fatalf("timer install: got %v", err)
		}
	})
}

// TestTimerSettingsRelativePath checks that the path of the configuration
// that the units name is made absolute (decision 0009).
//
// This test was written by an AI agent (Claude).
func TestTimerSettingsRelativePath(t *testing.T) {
	app := New(Dependencies{ConfigPath: "config.yaml"})
	settings := app.timerSettings(domain.Configuration{})
	if settings.ConfigPath == "config.yaml" || settings.ConfigPath[0] != '/' {
		t.Errorf("path: %s", settings.ConfigPath)
	}
}
