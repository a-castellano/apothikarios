package state

import (
	"io/fs"
	"path/filepath"

	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
)

// FileName is the name of the state file in its default directory
// (decision 0007).
const FileName = "state.json"

// LockFileName is the name of the lock file, in the directory of the state
// file (REQ-094, decision 0007).
const LockFileName = "state.lock"

// rootDirectory is the default directory of the state file for root
// (REQ-036).
const rootDirectory = "/var/lib/apothikarios"

// applicationDirectory is the directory of Apothikarios inside the state
// directory of a user other than root.
const applicationDirectory = "apothikarios"

// directoryMode and fileMode are the modes of the directories, the state
// file and the lock file that this package creates: only the user can reach
// them (decided by the developer for the state file and lock milestone).
const (
	directoryMode fs.FileMode = 0o700
	fileMode      fs.FileMode = 0o600
)

// Locate returns the path of the state file (REQ-036, decision 0007): the
// state_file of the configuration, when it gives one; else state.json in
// /var/lib/apothikarios for root and in $XDG_STATE_HOME/apothikarios for any
// other user, with ~/.local/state when XDG_STATE_HOME is not set, empty or
// relative.
//
// This function was written by an AI agent (Claude).
func Locate(stateFile string, environment userdirs.Environment) (string, error) {
	if stateFile != "" {
		return stateFile, nil
	}
	directory, err := userdirs.Directory(environment, userdirs.StateHome, rootDirectory, applicationDirectory)
	if err != nil {
		return "", err
	}
	return filepath.Join(directory, FileName), nil
}

// LockPath returns the path of the lock file: state.lock in the directory of
// the state file (REQ-094).
//
// This function was written by an AI agent (Claude).
func LockPath(statePath string) string {
	return filepath.Join(filepath.Dir(statePath), LockFileName)
}
