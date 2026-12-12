// Package userdirs finds the directories where Apothikarios keeps the files
// of a user, following the XDG Base Directory specification for users other
// than root (decisions 0006 and 0007), and creates them with a mode that
// only lets the user reach them.
//
// This package was written by an AI agent (Claude).
package userdirs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// Environment is what the default directories depend on: the environment
// variables, whether the user is root, and the home directory.
// SystemEnvironment returns the one of the running process; tests build
// their own.
//
// This type was written by an AI agent (Claude).
type Environment struct {
	// LookupEnv returns the value of an environment variable and whether it
	// is set, as os.LookupEnv does.
	LookupEnv func(key string) (string, bool)
	// Root says whether the user is root (effective user ID 0).
	Root bool
	// HomeDir returns the home directory of the user, as os.UserHomeDir
	// does.
	HomeDir func() (string, error)
}

// SystemEnvironment returns the environment of the running process.
//
// This function was written by an AI agent (Claude).
func SystemEnvironment() Environment {
	return Environment{
		LookupEnv: os.LookupEnv,
		Root:      os.Geteuid() == 0,
		HomeDir:   os.UserHomeDir,
	}
}

// ErrNoHomeDirectory is returned when the directory of a user other than
// root is needed and the home directory cannot be found.
var ErrNoHomeDirectory = errors.New("the home directory of the user cannot be found")

// Base is a kind of base directory of the XDG Base Directory specification:
// its environment variable and its default inside the home directory.
//
// This type was written by an AI agent (Claude).
type Base struct {
	// Variable is the environment variable, such as XDG_CONFIG_HOME.
	Variable string
	// Default is the directory inside the home directory used when the
	// variable is not set, such as .config.
	Default string
}

// The base directories that Apothikarios uses.
//
// These variables were written by an AI agent (Claude).
var (
	// ConfigHome is where configuration files go (decision 0006).
	ConfigHome = Base{Variable: "XDG_CONFIG_HOME", Default: ".config"}
	// StateHome is where state files go (REQ-036).
	StateHome = Base{Variable: "XDG_STATE_HOME", Default: filepath.Join(".local", "state")}
)

// Directory returns the directory of Apothikarios for the user: the given
// root directory for root, and the application directory inside the base
// directory for any other user. Following the XDG Base Directory
// specification, a variable that is not set, empty or relative is replaced
// by the default inside the home directory.
//
// This function was written by an AI agent (Claude).
func Directory(environment Environment, base Base, rootDirectory, application string) (string, error) {
	if environment.Root {
		return rootDirectory, nil
	}
	directory, found := environment.LookupEnv(base.Variable)
	if !found || !filepath.IsAbs(directory) {
		home, err := environment.HomeDir()
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrNoHomeDirectory, err)
		}
		directory = filepath.Join(home, base.Default)
	}
	return filepath.Join(directory, application), nil
}

// CreateDirectories creates the directory and every missing parent with the
// given mode, from the top down, and leaves the existing ones as they are.
// Each new directory gets its mode explicitly, since the umask could narrow
// it.
//
// This function was written by an AI agent (Claude).
func CreateDirectories(directory string, mode fs.FileMode) error {
	var missing []string
	for current := directory; ; current = filepath.Dir(current) {
		if _, err := os.Stat(current); err == nil {
			break
		} else if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("checking the directory %s: %w", current, err)
		}
		missing = append(missing, current)
		if filepath.Dir(current) == current {
			break
		}
	}
	slices.Reverse(missing)
	for _, current := range missing {
		err := os.Mkdir(current, mode)
		if errors.Is(err, fs.ErrExist) {
			continue // created meanwhile by someone else: left as it is
		}
		if err != nil {
			return fmt.Errorf("creating the directory %s: %w", current, err)
		}
		if err := os.Chmod(current, mode); err != nil {
			return fmt.Errorf("setting the mode of the directory %s: %w", current, err)
		}
	}
	return nil
}
