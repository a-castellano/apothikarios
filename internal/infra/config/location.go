package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// EnvironmentVariable is the environment variable that gives the path of the
// configuration file when --config does not (REQ-008, decision 0006).
const EnvironmentVariable = "APOTHIKARIOS_CONFIG"

// FileName is the name of the configuration file in its default directory
// (decision 0006).
const FileName = "config.yaml"

// rootDirectory is the default directory of the configuration file for root
// (decision 0006).
const rootDirectory = "/etc/apothikarios"

// applicationDirectory is the directory of Apothikarios inside the
// configuration directory of a user other than root.
const applicationDirectory = "apothikarios"

// Environment is what the location of the configuration file depends on,
// apart from --config: the environment variables, whether the user is root,
// and the home directory. SystemEnvironment returns the one of the running
// process; tests build their own.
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

// ErrNoHomeDirectory is returned when the default location of a user other
// than root is needed and the home directory cannot be found.
var ErrNoHomeDirectory = errors.New("the home directory of the user cannot be found")

// Locate returns the path of the configuration file (REQ-008, decisions 0006
// and 0008): the path given by --config, when it is not empty; else the
// value of APOTHIKARIOS_CONFIG, when it is set and not empty; else the
// default location, /etc/apothikarios/config.yaml for root and
// $XDG_CONFIG_HOME/apothikarios/config.yaml for any other user. Following the
// XDG Base Directory specification, an XDG_CONFIG_HOME that is not set, empty
// or relative is replaced by ~/.config. Locate does not check whether the
// file exists: reading it reports a missing file.
//
// This function was written by an AI agent (Claude).
func Locate(flag string, environment Environment) (string, error) {
	if flag != "" {
		return flag, nil
	}
	if path, found := environment.LookupEnv(EnvironmentVariable); found && path != "" {
		return path, nil
	}
	if environment.Root {
		return filepath.Join(rootDirectory, FileName), nil
	}
	base, found := environment.LookupEnv("XDG_CONFIG_HOME")
	if !found || !filepath.IsAbs(base) {
		home, err := environment.HomeDir()
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrNoHomeDirectory, err)
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, applicationDirectory, FileName), nil
}
