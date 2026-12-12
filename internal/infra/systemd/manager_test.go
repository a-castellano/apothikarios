//go:build integration_tests || unit_tests || systemd_tests || systemd_unit_tests

package systemd

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
)

// environment returns an environment for a user, with the given
// XDG_CONFIG_HOME when it is not empty.
//
// This function was written by an AI agent (Claude).
func environment(root bool, configHome string) userdirs.Environment {
	return userdirs.Environment{
		LookupEnv: func(key string) (string, bool) {
			if key == "XDG_CONFIG_HOME" && configHome != "" {
				return configHome, true
			}
			return "", false
		},
		Root:    root,
		HomeDir: func() (string, error) { return "/home/builder", nil },
	}
}

// TestUnitDirectory checks where the units are written: in
// /etc/systemd/system for root, and in $XDG_CONFIG_HOME/systemd/user for
// any other user, with ~/.config when XDG_CONFIG_HOME is not set or not
// absolute; and that a user without a home directory has none.
//
// This test was written by an AI agent (Claude).
func TestUnitDirectory(t *testing.T) {
	cases := []struct {
		name        string
		environment userdirs.Environment
		directory   string
		user        bool
	}{
		{"root", environment(true, "/root/.xdg"), "/etc/systemd/system", false},
		{"user with XDG_CONFIG_HOME", environment(false, "/srv/builder/config"), "/srv/builder/config/systemd/user", true},
		{"user without XDG_CONFIG_HOME", environment(false, ""), "/home/builder/.config/systemd/user", true},
		{"user with a relative XDG_CONFIG_HOME", environment(false, "config"), "/home/builder/.config/systemd/user", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			manager, err := NewManager(c.environment)
			if err != nil || manager.directory != c.directory || manager.user != c.user {
				t.Fatalf("got %+v, %v", manager, err)
			}
			units, err := manager.Units(settings("/etc/apothikarios/config.yaml", &domain.Schedule{Weekday: "*", Hour: "3", Minute: "0"}))
			if err != nil || units.Service.Path != c.directory+"/apothikarios.service" || units.Timer.Path != c.directory+"/apothikarios.timer" {
				t.Fatalf("got %+v, %v", units, err)
			}
		})
	}
	homeless := environment(false, "")
	homeless.HomeDir = func() (string, error) { return "", errors.New("no home") }
	if _, err := NewManager(homeless); !errors.Is(err, userdirs.ErrNoHomeDirectory) {
		t.Fatalf("got %v", err)
	}
}

// TestInstall checks that installing writes both units, readable by
// everyone, reloads systemd, and enables and starts the timer, with
// systemctl for root and systemctl --user for any other user.
//
// This test was written by an AI agent (Claude).
func TestInstall(t *testing.T) {
	for name, root := range map[string]bool{"root": true, "user": false} {
		t.Run(name, func(t *testing.T) {
			manager, runner := testManager(t, root)
			timerSettings := settings("/etc/apothikarios/config.yaml", &domain.Schedule{Weekday: "1-5", Hour: "2", Minute: "30"})
			if err := manager.Install(t.Context(), timerSettings); err != nil {
				t.Fatal(err)
			}
			units, _ := manager.Units(timerSettings)
			for _, unit := range []domain.TimerUnit{units.Service, units.Timer} {
				content, err := os.ReadFile(unit.Path)
				info, statErr := os.Stat(unit.Path)
				if err != nil || statErr != nil || string(content) != unit.Content || info.Mode().Perm() != 0o644 {
					t.Fatalf("%s: %v, %v, %q", unit.Path, err, statErr, content)
				}
			}
			want := []string{"systemctl daemon-reload", "systemctl enable --now apothikarios.timer"}
			if !root {
				want = []string{"systemctl --user daemon-reload", "systemctl --user enable --now apothikarios.timer"}
			}
			if !slices.Equal(runner.calls, want) {
				t.Fatalf("commands %v", runner.calls)
			}
			if entries, _ := os.ReadDir(manager.directory); len(entries) != 2 {
				t.Fatalf("files left: %v", entries)
			}
		})
	}
}

// TestInstallWithoutSchedule checks that a configuration without
// execution_schedule, or with one that does not parse, cannot be installed
// or shown, and that nothing is written or run.
//
// This test was written by an AI agent (Claude).
func TestInstallWithoutSchedule(t *testing.T) {
	manager, runner := testManager(t, false)
	if err := manager.Install(t.Context(), settings("/etc/apothikarios/config.yaml", nil)); !errors.Is(err, domain.ErrNoExecutionSchedule) {
		t.Fatalf("got %v", err)
	}
	if _, err := manager.Units(settings("/etc/apothikarios/config.yaml", nil)); !errors.Is(err, domain.ErrNoExecutionSchedule) {
		t.Fatalf("got %v", err)
	}
	invalid := &domain.Schedule{Weekday: "9", Hour: "3", Minute: "0"}
	var scheduleError *domain.InvalidScheduleError
	if err := manager.Install(t.Context(), settings("/etc/apothikarios/config.yaml", invalid)); !errors.As(err, &scheduleError) {
		t.Fatalf("got %v", err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("commands %v", runner.calls)
	}
	if _, err := os.Stat(manager.directory); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the directory was created: %v", err)
	}
}

// TestInstallFails checks that a directory that cannot be created, a unit
// that cannot be written and a command that fails make the installation
// fail.
//
// This test was written by an AI agent (Claude).
func TestInstallFails(t *testing.T) {
	timerSettings := settings("/etc/apothikarios/config.yaml", &domain.Schedule{Weekday: "*", Hour: "3", Minute: "0"})
	t.Run("directory", func(t *testing.T) {
		manager, _ := testManager(t, false)
		blocker := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(blocker, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		manager.directory = filepath.Join(blocker, "systemd", "user")
		if err := manager.Install(t.Context(), timerSettings); err == nil || !strings.Contains(err.Error(), "creating") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("unit", func(t *testing.T) {
		manager, runner := testManager(t, false)
		if err := os.MkdirAll(filepath.Join(manager.directory, ServiceName), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := manager.Install(t.Context(), timerSettings); err == nil || !strings.Contains(err.Error(), "writing") || len(runner.calls) != 0 {
			t.Fatalf("got %v, commands %v", err, runner.calls)
		}
	})
	for _, failing := range []string{"systemctl --user daemon-reload", "systemctl --user enable --now apothikarios.timer"} {
		t.Run(failing, func(t *testing.T) {
			manager, runner := testManager(t, false)
			runner.failures[failing] = errCommand
			if err := manager.Install(t.Context(), timerSettings); !errors.Is(err, errCommand) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

// installed returns a manager of user units with both units installed for
// the configuration file and the schedule, and its runner with no command
// recorded.
//
// This function was written by an AI agent (Claude).
func installed(t *testing.T, configPath string, schedule domain.Schedule) (*Manager, *fakeRunner) {
	t.Helper()
	manager, runner := testManager(t, false)
	if err := manager.Install(t.Context(), settings(configPath, &schedule)); err != nil {
		t.Fatal(err)
	}
	runner.calls = nil
	return manager, runner
}

// TestUpdate checks how the units are kept up to date: a changed
// execution_schedule rewrites the timer and reloads systemd, leaving the
// service as it is; an unchanged one leaves both as they are and runs
// nothing; a removed one disables the timer and removes both units; units
// that are not installed are not installed; and units installed for another
// configuration file are left as they are.
//
// This test was written by an AI agent (Claude).
func TestUpdate(t *testing.T) {
	const configPath = "/etc/apothikarios/config.yaml"
	daily := domain.Schedule{Weekday: "*", Hour: "3", Minute: "0"}
	twice := domain.Schedule{Weekday: "*", Hour: "3,15", Minute: "0"}

	t.Run("changed", func(t *testing.T) {
		manager, runner := installed(t, configPath, daily)
		service, _ := os.ReadFile(manager.path(ServiceName))
		changed := settings(configPath, &twice)
		changed.StateInDefaultLocation = false
		update, err := manager.Update(t.Context(), changed)
		if err != nil || update != domain.TimerRewritten || !slices.Equal(runner.calls, []string{"systemctl --user daemon-reload"}) {
			t.Fatalf("got %v, %v, commands %v", update, err, runner.calls)
		}
		units, _ := manager.Units(changed)
		timer, _ := os.ReadFile(manager.path(TimerName))
		after, _ := os.ReadFile(manager.path(ServiceName))
		if string(timer) != units.Timer.Content || string(after) != string(service) {
			t.Fatalf("timer %q, service %q", timer, after)
		}
	})
	t.Run("unchanged", func(t *testing.T) {
		manager, runner := installed(t, configPath, daily)
		update, err := manager.Update(t.Context(), settings(configPath, &domain.Schedule{Weekday: "0-6", Hour: "3", Minute: "0"}))
		if err != nil || update != domain.TimerUnchanged || len(runner.calls) != 0 {
			t.Fatalf("got %v, %v, commands %v", update, err, runner.calls)
		}
	})
	t.Run("removed", func(t *testing.T) {
		manager, runner := installed(t, configPath, daily)
		update, err := manager.Update(t.Context(), settings(configPath, nil))
		want := []string{"systemctl --user disable --now apothikarios.timer", "systemctl --user daemon-reload"}
		if err != nil || update != domain.TimerRemoved || !slices.Equal(runner.calls, want) {
			t.Fatalf("got %v, %v, commands %v", update, err, runner.calls)
		}
		if entries, _ := os.ReadDir(manager.directory); len(entries) != 0 {
			t.Fatalf("files left: %v", entries)
		}
	})
	t.Run("timer missing", func(t *testing.T) {
		manager, runner := installed(t, configPath, daily)
		if err := os.Remove(manager.path(TimerName)); err != nil {
			t.Fatal(err)
		}
		update, err := manager.Update(t.Context(), settings(configPath, &daily))
		if err != nil || update != domain.TimerRewritten || len(runner.calls) != 1 {
			t.Fatalf("got %v, %v, commands %v", update, err, runner.calls)
		}
	})
	t.Run("not installed", func(t *testing.T) {
		manager, runner := testManager(t, false)
		update, err := manager.Update(t.Context(), settings(configPath, &daily))
		if err != nil || update != domain.TimerNotInstalled || len(runner.calls) != 0 {
			t.Fatalf("got %v, %v, commands %v", update, err, runner.calls)
		}
	})
	for name, other := range map[string]domain.TimerSettings{
		"other configuration and another schedule": settings("/home/builder/test.yaml", &twice),
		"other configuration without schedule":     settings("/home/builder/test.yaml", nil),
	} {
		t.Run(name, func(t *testing.T) {
			ctx, logs := captureLogs(t)
			manager, runner := installed(t, configPath, daily)
			timer, _ := os.ReadFile(manager.path(TimerName))
			update, err := manager.Update(ctx, other)
			after, _ := os.ReadFile(manager.path(TimerName))
			if err != nil || update != domain.TimerOtherConfiguration || len(runner.calls) != 0 || string(after) != string(timer) {
				t.Fatalf("got %v, %v, commands %v", update, err, runner.calls)
			}
			if !strings.Contains(logs.String(), `"installedConfigPath":"/etc/apothikarios/config.yaml"`) {
				t.Fatalf("logs %s", logs)
			}
		})
	}
	t.Run("same configuration written differently", func(t *testing.T) {
		manager, _ := installed(t, configPath, daily)
		if update, err := manager.Update(t.Context(), settings("/etc/apothikarios/../apothikarios/config.yaml", &daily)); err != nil || update != domain.TimerUnchanged {
			t.Fatalf("got %v, %v", update, err)
		}
	})
	t.Run("service without configuration", func(t *testing.T) {
		manager, runner := installed(t, configPath, daily)
		if err := os.WriteFile(manager.path(ServiceName), []byte("[Service]\nExecStart=/usr/bin/apothikarios state maintain\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if update, err := manager.Update(t.Context(), settings(configPath, nil)); err != nil || update != domain.TimerOtherConfiguration || len(runner.calls) != 0 {
			t.Fatalf("got %v, %v", update, err)
		}
	})
}

// TestUpdateFails checks that a unit that cannot be read, a schedule that does not parse and a command that fails make the update
// fail.
//
// This test was written by an AI agent (Claude).
func TestUpdateFails(t *testing.T) {
	const configPath = "/etc/apothikarios/config.yaml"
	daily := domain.Schedule{Weekday: "*", Hour: "3", Minute: "0"}
	for _, name := range []string{ServiceName, TimerName} {
		t.Run("unreadable "+name, func(t *testing.T) {
			manager, _ := testManager(t, false)
			if err := os.MkdirAll(filepath.Join(manager.directory, name, "x"), 0o755); err != nil {
				t.Fatal(err)
			}
			if _, err := manager.Update(t.Context(), settings(configPath, &daily)); err == nil || !strings.Contains(err.Error(), "reading") {
				t.Fatalf("got %v", err)
			}
		})
	}
	t.Run("invalid schedule", func(t *testing.T) {
		manager, _ := installed(t, configPath, daily)
		if _, err := manager.Update(t.Context(), settings(configPath, &domain.Schedule{Weekday: "*", Hour: "25", Minute: "0"})); err == nil {
			t.Fatal("expected an error")
		}
	})
	for _, failing := range []string{"systemctl --user disable --now apothikarios.timer", "systemctl --user daemon-reload"} {
		t.Run(failing, func(t *testing.T) {
			ctx, logs := captureLogs(t)
			manager, runner := installed(t, configPath, daily)
			runner.failures[failing] = errCommand
			if _, err := manager.Update(ctx, settings(configPath, nil)); !errors.Is(err, errCommand) {
				t.Fatalf("got %v", err)
			}
			if !strings.Contains(logs.String(), "timer cannot be kept up to date") {
				t.Fatalf("logs %s", logs)
			}
		})
	}
}

// TestLingering checks that lingering is asked to loginctl for a user
// other than root, and is always enabled for root.
//
// This test was written by an AI agent (Claude).
func TestLingering(t *testing.T) {
	const command = "loginctl show-user builder --property=Linger --value"
	for output, want := range map[string]bool{"yes\n": true, "no\n": false} {
		manager, runner := testManager(t, false)
		runner.outputs[command] = output
		if enabled, err := manager.LingeringEnabled(t.Context()); err != nil || enabled != want || !slices.Equal(runner.calls, []string{command}) {
			t.Fatalf("%q: got %v, %v, commands %v", output, enabled, err, runner.calls)
		}
	}
	manager, runner := testManager(t, false)
	runner.failures[command] = errCommand
	if _, err := manager.LingeringEnabled(t.Context()); !errors.Is(err, errCommand) {
		t.Fatalf("got %v", err)
	}
	manager.username = func() (string, error) { return "", errors.New("unknown user") }
	if _, err := manager.LingeringEnabled(t.Context()); err == nil || !strings.Contains(err.Error(), "finding the user") {
		t.Fatalf("got %v", err)
	}
	root, rootRunner := testManager(t, true)
	if enabled, err := root.LingeringEnabled(t.Context()); err != nil || !enabled || len(rootRunner.calls) != 0 {
		t.Fatalf("root: got %v, %v", enabled, err)
	}
	if name, err := currentUsername(); err != nil || name == "" {
		t.Fatalf("current user: %q, %v", name, err)
	}
}

// TestExecRunner checks the runner that runs commands: it returns the
// standard output, and an error with the standard error output when the
// command fails.
//
// This test was written by an AI agent (Claude).
func TestExecRunner(t *testing.T) {
	output, err := execRunner{}.Run(t.Context(), "sh", "-c", "echo out")
	if err != nil || output != "out\n" {
		t.Fatalf("got %q, %v", output, err)
	}
	_, err = execRunner{}.Run(t.Context(), "sh", "-c", "echo broken >&2; exit 3")
	if err == nil || !strings.Contains(err.Error(), "broken") || !strings.Contains(err.Error(), "exit status 3") {
		t.Fatalf("got %v", err)
	}
}
