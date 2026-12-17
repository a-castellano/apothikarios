package cli

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	logger "github.com/a-castellano/go-services/infra/logger"
	"github.com/spf13/cobra"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// Shell is a shell that Apothikarios has a completion script for (REQ-108).
//
// This type was written by an AI agent (Claude).
type Shell string

// The shells with a completion script (decision 0014).
const (
	// Bash is the GNU Bourne-Again shell.
	Bash Shell = "bash"
	// Zsh is the Z shell.
	Zsh Shell = "zsh"
	// Fish is the fish shell.
	Fish Shell = "fish"
)

// WriteCompletionScript writes the completion script of a shell, which
// cobra generates from the command line. The script holds no command: it
// runs the hidden __complete command of the executable each time the user
// presses the tab key. The executable never calls this function: the
// program of packaging/completion does, when the package is built
// (REQ-108, decision 0014).
//
// This function was written by an AI agent (Claude).
func WriteCompletionScript(shell Shell, output io.Writer) error {
	root := (&commandLine{}).rootCommand()
	switch shell {
	case Bash:
		return root.GenBashCompletionV2(output, true)
	case Zsh:
		return root.GenZshCompletion(output)
	case Fish:
		return root.GenFishCompletion(output, true)
	default:
		return fmt.Errorf("there is no completion script for the shell %q", shell)
	}
}

// IsCompletion reports whether the arguments, without the name of the
// executable, are a request for suggestions made by a completion script:
// the hidden command of cobra, always in the first place. main asks it
// before it builds the logger and the telemetry, which the completion does
// not use (decision 0014).
//
// This function was written by an AI agent (Claude).
func IsCompletion(args []string) bool {
	return len(args) > 0 && (args[0] == cobra.ShellCompRequestCmd || args[0] == cobra.ShellCompNoDescRequestCmd)
}

// Complete answers a request for suggestions and returns the exit code. It
// runs the command line with a logger that discards every record, since the
// shell reads the suggestions from the standard output, where logs go
// (decision 0014).
//
// This function was written by an AI agent (Claude).
func Complete(ctx context.Context, environment Environment, args []string) int {
	silent := discardLogger{Logger: slog.New(slog.DiscardHandler)}
	return Run(logger.WithLogger(ctx, silent), environment, args)
}

// discardLogger is a logger whose records are never written.
//
// This type was written by an AI agent (Claude).
type discardLogger struct {
	// Logger is a slog logger on a handler that discards everything.
	*slog.Logger
}

// With returns the same logger: the attributes would be discarded too.
//
// This function was written by an AI agent (Claude).
func (d discardLogger) With(...any) logger.Client {
	return d
}

// withName makes a command suggest the names of the resources of a kind as
// its only argument (REQ-109).
//
// This function was written by an AI agent (Claude).
func (c *commandLine) withName(kind domain.ResourceKind, command *cobra.Command) *cobra.Command {
	command.ValidArgsFunction = func(command *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return c.resourceNames(command.Context(), kind), cobra.ShellCompDirectiveNoFileComp
	}
	return command
}

// completeSnapshot suggests the arguments of snapshot create: first the
// kind of the resource, mirror or local-repo, and then the names of the
// resources of that kind (REQ-109, decision 0014). It suggests nothing
// after a kind that is not valid, nor once both arguments are there.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) completeSnapshot(command *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
	switch len(args) {
	case 0:
		return []cobra.Completion{nounMirror, nounLocalRepo}, cobra.ShellCompDirectiveNoFileComp
	case 1:
		// A noun that is not in the map gives an empty kind, which has no
		// names.
		return c.resourceNames(command.Context(), snapshotKinds[args[0]]), cobra.ShellCompDirectiveNoFileComp
	default:
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
}

// resourceNames returns the names of the resources of a kind, in the order
// of the configuration, from the file that the command itself would read:
// --config, else APOTHIKARIOS_CONFIG, else the default location. When the
// file cannot be located or read, or does not pass config check, it returns
// none and says nothing (REQ-109). The use cases are built without a
// terminal, so nothing is ever asked, and only the check runs: aptly, the
// state file and the lock are not touched (decision 0014).
//
// All the names are returned, whatever has been typed: the scripts keep
// those that match, since only they know how each shell quotes a name.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) resourceNames(ctx context.Context, kind domain.ResourceKind) []cobra.Completion {
	backend, err := c.environment.Factory(Settings{ConfigFlag: c.configFlag})
	if err != nil {
		return nil
	}
	result, err := backend.UseCases.CheckConfiguration(ctx)
	if err != nil {
		return nil
	}
	var names []cobra.Completion
	for _, name := range namesOf(result.Configuration.Resources, kind) {
		if completable(name) {
			names = append(names, name)
		}
	}
	return names
}

// namesOf returns the names of the resources of a kind, or none when the
// kind is not valid.
//
// This function was written by an AI agent (Claude).
func namesOf(resources domain.Resources, kind domain.ResourceKind) []string {
	var names []string
	switch kind {
	case domain.KindMirror:
		for _, mirror := range resources.Mirrors {
			names = append(names, mirror.Name)
		}
	case domain.KindLocalRepo:
		for _, repo := range resources.LocalRepos {
			names = append(names, repo.Name)
		}
	case domain.KindMerge:
		for _, merge := range resources.Merges {
			names = append(names, merge.Name)
		}
	case domain.KindPublication:
		for _, publication := range resources.Publications {
			names = append(names, publication.Name)
		}
	}
	return names
}

// completable reports whether a name reaches the shell as it is. cobra
// prints one suggestion per line, with a tab before its description, and
// trims the spaces around it, so a name with line breaks, tabs or spaces at
// its ends would be suggested as a different name.
//
// This function was written by an AI agent (Claude).
func completable(name string) bool {
	return !strings.ContainsAny(name, "\t\r\n") && strings.TrimSpace(name) == name
}
