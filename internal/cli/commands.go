package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/webhook"
)

// argumentName is how the help names the resource argument.
const argumentName = "<name>"

// The nouns that are also the kinds of resource of snapshot create.
const (
	// nounMirror groups the commands of the mirrors.
	nounMirror = "mirror"
	// nounLocalRepo groups the commands of the local repos.
	nounLocalRepo = "local-repo"
)

// The verbs that several nouns share.
const (
	// verbList lists the resources of a kind.
	verbList = "list"
	// verbInspect shows one resource, named by its argument.
	verbInspect = "inspect " + argumentName
)

// nounCommand returns a command for a noun, which only groups its verbs:
// alone, it prints its help, and an unknown verb is a usage error.
//
// This function was written by an AI agent (Claude).
func nounCommand(use, short string, verbs ...*cobra.Command) *cobra.Command {
	command := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: printHelp}
	command.AddCommand(verbs...)
	return command
}

// printHelp prints the help of a command that only groups others. cobra
// checks the arguments only of the commands that run something, so this is
// also what makes an unknown command a usage error.
//
// This function was written by an AI agent (Claude).
func printHelp(command *cobra.Command, _ []string) error {
	return command.Help()
}

// verbCommand returns a command for a verb that runs a commandSpec. The
// spec is built from the arguments, once cobra has checked them.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) verbCommand(use, short string, args cobra.PositionalArgs, spec func(args []string) commandSpec) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  args,
		RunE: func(command *cobra.Command, arguments []string) error {
			c.runCommand(command.Context(), spec(arguments))
			return nil
		},
	}
}

// withDryRun adds --dry-run to a command that can change something
// (REQ-103, decision 0008).
//
// This function was written by an AI agent (Claude).
func (c *commandLine) withDryRun(command *cobra.Command) *cobra.Command {
	command.Flags().BoolVar(&c.dryRun, "dry-run", false, "report what the command would do, without changing aptly or the configuration")
	return command
}

// withOutput adds --output to a command that reports information
// (decision 0008); any value but text and json is a usage error.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) withOutput(command *cobra.Command) *cobra.Command {
	command.Flags().StringVar(&c.output, "output", outputText, "output format: text or json")
	command.PreRunE = func(*cobra.Command, []string) error {
		if c.output != outputText && c.output != outputJSON {
			return fmt.Errorf("--output must be text or json, not %q", c.output)
		}
		return nil
	}
	return command
}

// configCommand returns config init and config check.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) configCommand() *cobra.Command {
	initCommand := c.verbCommand("init", "Create the configuration file", cobra.NoArgs, func([]string) commandSpec {
		return commandSpec{errorString: "configuration file cannot be created", run: func(ctx context.Context, backend Backend) outcome {
			err := backend.UseCases.InitConfiguration(ctx)
			return createdOutcome(backend.ConfigPath, err == nil, err)
		}}
	})
	checkCommand := c.withOutput(c.verbCommand("check", "Check the configuration and report every issue", cobra.NoArgs, func([]string) commandSpec {
		return commandSpec{errorString: "configuration cannot be checked", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			result, err := backend.UseCases.CheckConfiguration(ctx)
			return outcome{report: configCheckReport(backend.ConfigPath, result), err: err, reported: len(result.Problems) > 0}
		}}
	}))
	return nounCommand("config", "Create and check the configuration file", initCommand, checkCommand)
}

// stateCommand returns state check and state maintain.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) stateCommand() *cobra.Command {
	checkCommand := c.withOutput(c.verbCommand("check", "Check aptly and compare it with the configuration", cobra.NoArgs, func([]string) commandSpec {
		return commandSpec{errorString: "state cannot be checked", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			result, err := backend.UseCases.CheckState(ctx)
			if err != nil {
				return outcome{err: err}
			}
			return outcome{report: stateCheckReport(result), failed: result.NeedsAttention()}
		}}
	}))
	maintainCommand := c.withDryRun(c.verbCommand("maintain", "Bring aptly to the state that the configuration defines", cobra.NoArgs, func([]string) commandSpec {
		return commandSpec{errorString: "state cannot be maintained", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			result, err := backend.UseCases.MaintainState(ctx, c.dryRun)
			return executionOutcome(ctx, backend, result, err)
		}}
	}))
	return nounCommand("state", "Check and maintain the state of aptly", checkCommand, maintainCommand)
}

// executionOutcome is the outcome of an execution, with the webhooks that
// a dry run would send. An execution that ends with an error before doing
// anything, such as an invalid configuration or a held lock, has no result
// to report; the error of an aborted execution is already its
// execution.aborted change, after what was done before it.
//
// This function was written by an AI agent (Claude).
func executionOutcome(ctx context.Context, backend Backend, result app.ExecutionResult, err error) outcome {
	if err != nil && !result.Aborted {
		return outcome{err: err}
	}
	var webhooks []webhook.Webhook
	if result.DryRun {
		webhooks = backend.DryRun.Webhooks(ctx, result.Changes)
	}
	return outcome{report: executionReport(result, webhooks), failed: result.Failed(), err: err, reported: result.Aborted}
}

// mirrorCommand returns mirror list, inspect and update.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) mirrorCommand() *cobra.Command {
	listCommand := c.withOutput(c.verbCommand(verbList, "List the mirrors of aptly", cobra.NoArgs, func([]string) commandSpec {
		return commandSpec{errorString: "mirrors cannot be listed", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			mirrors, err := backend.UseCases.ListMirrors(ctx)
			if err != nil {
				return outcome{err: err}
			}
			return outcome{report: mirrorsReport(mirrors)}
		}}
	}))
	inspectCommand := c.withName(domain.KindMirror, c.withOutput(c.verbCommand(verbInspect, "Show a mirror of aptly", cobra.ExactArgs(1), func(args []string) commandSpec {
		return commandSpec{errorString: "mirror cannot be inspected", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			mirror, err := backend.UseCases.InspectMirror(ctx, args[0])
			if err != nil {
				return outcome{err: err}
			}
			return outcome{report: mirrorReport(mirror)}
		}}
	})))
	updateCommand := c.withName(domain.KindMirror, c.withDryRun(c.verbCommand("update "+argumentName, "Update a mirror outside its schedule, and what depends on it", cobra.ExactArgs(1), func(args []string) commandSpec {
		return commandSpec{errorString: "mirror cannot be updated", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			result, err := backend.UseCases.UpdateMirror(ctx, args[0], c.dryRun)
			return executionOutcome(ctx, backend, result, err)
		}}
	})))
	return nounCommand(nounMirror, "List, inspect and update mirrors", listCommand, inspectCommand, updateCommand)
}

// localRepoCommand returns local-repo list, inspect, packages and sync.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) localRepoCommand() *cobra.Command {
	listCommand := c.withOutput(c.verbCommand(verbList, "List the local repos of aptly", cobra.NoArgs, func([]string) commandSpec {
		return commandSpec{errorString: "local repos cannot be listed", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			repos, err := backend.UseCases.ListLocalRepos(ctx)
			if err != nil {
				return outcome{err: err}
			}
			return outcome{report: localReposReport(repos)}
		}}
	}))
	inspectCommand := c.withName(domain.KindLocalRepo, c.withOutput(c.verbCommand(verbInspect, "Show a local repo of aptly", cobra.ExactArgs(1), func(args []string) commandSpec {
		return commandSpec{errorString: "local repo cannot be inspected", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			repo, err := backend.UseCases.InspectLocalRepo(ctx, args[0])
			if err != nil {
				return outcome{err: err}
			}
			return outcome{report: localRepoReport(repo)}
		}}
	})))
	packagesCommand := c.withName(domain.KindLocalRepo, c.withOutput(c.verbCommand("packages "+argumentName, "List the packages of a local repo", cobra.ExactArgs(1), func(args []string) commandSpec {
		return commandSpec{errorString: "packages of the local repo cannot be listed", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			packages, err := backend.UseCases.ListLocalRepoPackages(ctx, args[0])
			if err != nil {
				return outcome{err: err}
			}
			return outcome{report: packagesReport(packages)}
		}}
	})))
	syncCommand := c.withName(domain.KindLocalRepo, c.withDryRun(c.verbCommand("sync "+argumentName, "Synchronize a local repo one to one with its directory", cobra.ExactArgs(1), func(args []string) commandSpec {
		return commandSpec{errorString: "local repo cannot be synchronized", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			result, err := backend.UseCases.SyncLocalRepo(ctx, args[0], c.dryRun)
			return executionOutcome(ctx, backend, result, err)
		}}
	})))
	return nounCommand(nounLocalRepo, "List, inspect and synchronize local repos", listCommand, inspectCommand, packagesCommand, syncCommand)
}

// mergeCommand returns merge list and merge inspect.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) mergeCommand() *cobra.Command {
	listCommand := c.withOutput(c.verbCommand(verbList, "List the merges, as the snapshots of aptly show them", cobra.NoArgs, func([]string) commandSpec {
		return commandSpec{errorString: "merges cannot be listed", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			merges, err := backend.UseCases.ListMerges(ctx)
			if err != nil {
				return outcome{err: err}
			}
			return outcome{report: mergesReport(merges)}
		}}
	}))
	inspectCommand := c.withName(domain.KindMerge, c.withOutput(c.verbCommand(verbInspect, "Show a merge and its snapshots", cobra.ExactArgs(1), func(args []string) commandSpec {
		return commandSpec{errorString: "merge cannot be inspected", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			merge, err := backend.UseCases.InspectMerge(ctx, args[0])
			if err != nil {
				return outcome{err: err}
			}
			return outcome{report: mergeReport(merge)}
		}}
	})))
	return nounCommand("merge", "List and inspect merges", listCommand, inspectCommand)
}

// publicationCommand returns publication list and publication inspect.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) publicationCommand() *cobra.Command {
	listCommand := c.withOutput(c.verbCommand(verbList, "List the publications of aptly", cobra.NoArgs, func([]string) commandSpec {
		return commandSpec{errorString: "publications cannot be listed", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			publications, err := backend.UseCases.ListPublications(ctx)
			if err != nil {
				return outcome{err: err}
			}
			return outcome{report: publicationsReport(publications)}
		}}
	}))
	inspectCommand := c.withName(domain.KindPublication, c.withOutput(c.verbCommand(verbInspect, "Show a publication and its state as configuration", cobra.ExactArgs(1), func(args []string) commandSpec {
		return commandSpec{errorString: "publication cannot be inspected", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			publication, err := backend.UseCases.InspectPublication(ctx, args[0])
			if err != nil {
				return outcome{err: err}
			}
			r, err := publicationReport(publication)
			return outcome{report: r, err: err}
		}}
	})))
	return nounCommand("publication", "List and inspect publications", listCommand, inspectCommand)
}

// snapshotKinds are the kinds of resource that snapshot create takes, by
// the noun of their commands (decision 0008).
var snapshotKinds = map[string]domain.ResourceKind{
	nounMirror:    domain.KindMirror,
	nounLocalRepo: domain.KindLocalRepo,
}

// snapshotArgs checks the arguments of snapshot create: the kind, mirror or
// local-repo, and the name.
//
// This function was written by an AI agent (Claude).
func snapshotArgs(command *cobra.Command, args []string) error {
	if err := cobra.ExactArgs(2)(command, args); err != nil {
		return err
	}
	if _, ok := snapshotKinds[args[0]]; !ok {
		return fmt.Errorf("the kind of resource must be mirror or local-repo, not %q", args[0])
	}
	return nil
}

// snapshotCommand returns snapshot create.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) snapshotCommand() *cobra.Command {
	createCommand := c.withDryRun(c.verbCommand("create <mirror|local-repo> "+argumentName, "Create a snapshot of a mirror or a local repo even when nothing changed", snapshotArgs, func(args []string) commandSpec {
		return commandSpec{errorString: "snapshot cannot be created", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			result, err := backend.UseCases.CreateSnapshot(ctx, snapshotKinds[args[0]], args[1], c.dryRun)
			return executionOutcome(ctx, backend, result, err)
		}}
	}))
	createCommand.ValidArgsFunction = c.completeSnapshot
	return nounCommand("snapshot", "Create snapshots", createCommand)
}

// timerCommand returns timer show and timer install.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) timerCommand() *cobra.Command {
	showCommand := c.verbCommand("show", "Show the systemd units of the timer", cobra.NoArgs, func([]string) commandSpec {
		return commandSpec{errorString: "timer cannot be shown", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			result, err := backend.UseCases.ShowTimer(ctx)
			if err != nil {
				return outcome{err: err}
			}
			return outcome{report: timerReport(result)}
		}}
	})
	installCommand := c.withDryRun(c.verbCommand("install", "Install the systemd units of the timer", cobra.NoArgs, func([]string) commandSpec {
		return commandSpec{errorString: "timer cannot be installed", readsConfiguration: true, run: func(ctx context.Context, backend Backend) outcome {
			result, err := backend.UseCases.InstallTimer(ctx, c.dryRun)
			if err != nil {
				return outcome{err: err}
			}
			return outcome{report: timerReport(result)}
		}}
	}))
	return nounCommand("timer", "Show and install the systemd timer", showCommand, installCommand)
}
