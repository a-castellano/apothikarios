//go:build integration_tests || unit_tests || config_tests || config_unit_tests || state_tests || state_unit_tests

package userdirs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// environment returns an environment with the given variables, for root or
// another user, whose home directory is /home/user.
//
// This function was written by an AI agent (Claude).
func environment(root bool, variables map[string]string) Environment {
	return Environment{
		LookupEnv: func(key string) (string, bool) {
			value, found := variables[key]
			return value, found
		},
		Root:    root,
		HomeDir: func() (string, error) { return "/home/user", nil },
	}
}

// TestDirectory checks the directory of root and of another user, with the
// variable set, unset, empty and relative, for both base directories.
//
// This test was written by an AI agent (Claude).
func TestDirectory(t *testing.T) {
	cases := []struct {
		name      string
		base      Base
		root      bool
		variables map[string]string
		want      string
	}{
		{"root ignores the variable", StateHome, true, map[string]string{"XDG_STATE_HOME": "/xdg"}, "/var/lib/app"},
		{"state with the variable", StateHome, false, map[string]string{"XDG_STATE_HOME": "/xdg"}, "/xdg/app"},
		{"state without the variable", StateHome, false, nil, "/home/user/.local/state/app"},
		{"state with an empty variable", StateHome, false, map[string]string{"XDG_STATE_HOME": ""}, "/home/user/.local/state/app"},
		{"state with a relative variable", StateHome, false, map[string]string{"XDG_STATE_HOME": "xdg"}, "/home/user/.local/state/app"},
		{"config with the variable", ConfigHome, false, map[string]string{"XDG_CONFIG_HOME": "/xdg"}, "/xdg/app"},
		{"config without the variable", ConfigHome, false, nil, "/home/user/.config/app"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Directory(environment(c.root, c.variables), c.base, "/var/lib/app", "app")
			if err != nil || got != c.want {
				t.Fatalf("got %q, %v, want %q", got, err, c.want)
			}
		})
	}
}

// TestDirectoryWithoutHome checks that a user other than root without the
// variable and without a home directory gets an error.
//
// This test was written by an AI agent (Claude).
func TestDirectoryWithoutHome(t *testing.T) {
	env := environment(false, nil)
	cause := errors.New("no home")
	env.HomeDir = func() (string, error) { return "", cause }
	if _, err := Directory(env, StateHome, "/var/lib/app", "app"); !errors.Is(err, ErrNoHomeDirectory) || !errors.Is(err, cause) {
		t.Fatalf("got %v", err)
	}
}

// TestSystemEnvironment checks that the environment of the process reads
// its variables and its user.
//
// This test was written by an AI agent (Claude).
func TestSystemEnvironment(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "/from/the/environment")
	env := SystemEnvironment()
	if value, found := env.LookupEnv("XDG_STATE_HOME"); !found || value != "/from/the/environment" {
		t.Fatalf("got %q, %v", value, found)
	}
	if env.Root != (os.Geteuid() == 0) {
		t.Fatal("wrong user")
	}
}

// mode returns the permission bits of a path.
//
// This function was written by an AI agent (Claude).
func mode(t *testing.T, path string) fs.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

// TestCreateDirectories checks that the missing directories get the mode,
// whatever the umask, and that the existing ones are left as they were.
//
// This test was written by an AI agent (Claude).
func TestCreateDirectories(t *testing.T) {
	for _, umask := range []int{0o022, 0o377} {
		base := t.TempDir()
		if err := os.Chmod(base, 0o751); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(base, "a", "b")
		previous := syscall.Umask(umask)
		err := CreateDirectories(target, 0o700)
		syscall.Umask(previous)
		if err != nil {
			t.Fatalf("umask %o: %v", umask, err)
		}
		for path, want := range map[string]fs.FileMode{base: 0o751, filepath.Join(base, "a"): 0o700, target: 0o700} {
			if got := mode(t, path); got != want {
				t.Fatalf("umask %o: %s has mode %o, want %o", umask, path, got, want)
			}
		}
		if err := CreateDirectories(target, 0o755); err != nil || mode(t, target) != 0o700 {
			t.Fatalf("an existing directory changed: %v", err)
		}
	}
}

// TestCreateDirectoriesErrors checks that a parent that is a file is an
// error, whether it is found while checking or while creating.
//
// This test was written by an AI agent (Claude).
func TestCreateDirectoriesErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(file, "a", "b"), filepath.Join(t.TempDir(), strings.Repeat("a", 300), "b")} {
		if err := CreateDirectories(path, 0o700); err == nil {
			t.Fatalf("%s: expected an error", path)
		}
	}
}
