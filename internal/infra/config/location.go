package config

import (
	"path/filepath"

	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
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

// Locate returns the path of the configuration file (REQ-008, decisions 0006
// and 0008): the path given by --config, when it is not empty; else the
// value of APOTHIKARIOS_CONFIG, when it is set and not empty; else the
// default location, /etc/apothikarios/config.yaml for root and
// $XDG_CONFIG_HOME/apothikarios/config.yaml for any other user, with
// ~/.config when XDG_CONFIG_HOME is not set, empty or relative. Locate does
// not check whether the file exists: reading it reports a missing file.
//
// This function was written by an AI agent (Claude).
func Locate(flag string, environment userdirs.Environment) (string, error) {
	if flag != "" {
		return flag, nil
	}
	if path, found := environment.LookupEnv(EnvironmentVariable); found && path != "" {
		return path, nil
	}
	directory, err := userdirs.Directory(environment, userdirs.ConfigHome, rootDirectory, applicationDirectory)
	if err != nil {
		return "", err
	}
	return filepath.Join(directory, FileName), nil
}
