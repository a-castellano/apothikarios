//go:build integration_tests || unit_tests || state_tests || state_unit_tests

package state

import (
	"errors"
	"testing"

	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
)

// environment returns an environment with the given variables, for root or
// another user, whose home directory is /home/user.
//
// This function was written by an AI agent (Claude).
func environment(root bool, variables map[string]string) userdirs.Environment {
	return userdirs.Environment{
		LookupEnv: func(key string) (string, bool) {
			value, found := variables[key]
			return value, found
		},
		Root:    root,
		HomeDir: func() (string, error) { return "/home/user", nil },
	}
}

// TestLocate checks the default location of the state file for root and
// for another user, with and without XDG_STATE_HOME, and that state_file
// replaces it (REQ-036).
//
// This test was written by an AI agent (Claude).
func TestLocate(t *testing.T) {
	xdg := map[string]string{"XDG_STATE_HOME": "/home/user/xdg"}
	cases := []struct {
		name      string
		stateFile string
		root      bool
		variables map[string]string
		want      string
	}{
		{"root", "", true, nil, "/var/lib/apothikarios/state.json"},
		{"root with XDG_STATE_HOME", "", true, xdg, "/var/lib/apothikarios/state.json"},
		{"user with XDG_STATE_HOME", "", false, xdg, "/home/user/xdg/apothikarios/state.json"},
		{"user without XDG_STATE_HOME", "", false, nil, "/home/user/.local/state/apothikarios/state.json"},
		{"user with an empty XDG_STATE_HOME", "", false, map[string]string{"XDG_STATE_HOME": ""}, "/home/user/.local/state/apothikarios/state.json"},
		{"state_file for root", "/srv/state/apothikarios.json", true, nil, "/srv/state/apothikarios.json"},
		{"state_file for a user", "/srv/state/apothikarios.json", false, xdg, "/srv/state/apothikarios.json"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Locate(c.stateFile, environment(c.root, c.variables))
			if err != nil || got != c.want {
				t.Fatalf("got %q, %v, want %q", got, err, c.want)
			}
		})
	}
}

// TestLocateWithoutHome checks that a user without XDG_STATE_HOME and
// without a home directory gets an error.
//
// This test was written by an AI agent (Claude).
func TestLocateWithoutHome(t *testing.T) {
	env := environment(false, nil)
	env.HomeDir = func() (string, error) { return "", errors.New("no home") }
	if _, err := Locate("", env); !errors.Is(err, userdirs.ErrNoHomeDirectory) {
		t.Fatalf("got %v", err)
	}
}

// TestLockPath checks that the lock file is state.lock in the directory of
// the state file, wherever that is (REQ-094).
//
// This test was written by an AI agent (Claude).
func TestLockPath(t *testing.T) {
	for statePath, want := range map[string]string{
		"/var/lib/apothikarios/state.json": "/var/lib/apothikarios/state.lock",
		"/srv/state/apothikarios.json":     "/srv/state/state.lock",
	} {
		if got := LockPath(statePath); got != want {
			t.Fatalf("%s: got %q, want %q", statePath, got, want)
		}
	}
}
