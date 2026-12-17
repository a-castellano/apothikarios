// Command completion writes the completion scripts of bash, zsh and fish
// into a directory. make package runs it to add the scripts to the package;
// the program itself is not packaged, and no command of Apothikarios prints
// them (REQ-108, decision 0014).
//
// Written by an AI agent (Claude).
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/a-castellano/apothikarios/internal/cli"
)

// Modes of what the program creates: the scripts are public files.
const (
	// directoryMode is the mode of the directory of the scripts.
	directoryMode = 0o755
	// scriptMode is the mode of each script.
	scriptMode = 0o644
)

// scriptFiles are the names of the scripts, the ones that each shell looks
// for (decision 0014). packaging/nfpm/nfpm.yaml installs each one in the
// directory of its shell.
var scriptFiles = map[cli.Shell]string{
	cli.Bash: "apothikarios",
	cli.Zsh:  "_apothikarios",
	cli.Fish: "apothikarios.fish",
}

// main writes the scripts into the directory given as the only argument.
//
// This function was written by an AI agent (Claude).
func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

// run writes the scripts into the directory given as the only argument and
// returns the exit code. Errors go to the standard error: this is a tool of
// the build, not part of Apothikarios, so it has no logger.
//
// This function was written by an AI agent (Claude).
func run(args []string, stderr io.Writer) int {
	if len(args) != 1 {
		_, _ = fmt.Fprintln(stderr, "usage: completion <directory>")
		return 2
	}
	if err := writeScripts(args[0]); err != nil {
		_, _ = fmt.Fprintf(stderr, "the completion scripts cannot be written: %v\n", err)
		return 1
	}
	return 0
}

// writeScripts writes every script into a directory, which it creates when
// it does not exist.
//
// This function was written by an AI agent (Claude).
func writeScripts(directory string) error {
	if err := os.MkdirAll(directory, directoryMode); err != nil {
		return err
	}
	for shell, name := range scriptFiles {
		var script bytes.Buffer
		if err := cli.WriteCompletionScript(shell, &script); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(directory, name), script.Bytes(), scriptMode); err != nil {
			return err
		}
	}
	return nil
}
