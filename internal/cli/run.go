package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"

	logger "github.com/a-castellano/go-services/infra/logger"
	"github.com/spf13/cobra"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/config"
)

// Environment is what the command line needs from the process.
//
// This type was written by an AI agent (Claude).
type Environment struct {
	// Stdout is the standard output: results, help and the version.
	Stdout io.Writer
	// Stderr is the standard error, where the hint after a usage error
	// goes. The questions of the terminal go there too, through Terminal.
	Stderr io.Writer
	// Terminal is where the user is asked, or nil when there is none. An
	// execution without an interactive terminal counts as scheduled
	// (decision 0008).
	Terminal domain.Terminal
	// Level is the level of the logs (SLOG_LEVEL), which decides whether
	// the result and the warnings are written (decision 0008).
	Level slog.Level
	// Version is the version of the executable, injected at build time.
	Version string
	// Factory builds the use cases of each command.
	Factory Factory
}

// Run runs the command line with the given arguments, without the name of
// the executable, and returns the exit code of decision 0008.
//
// This function was written by an AI agent (Claude).
func Run(ctx context.Context, environment Environment, args []string) int {
	line := &commandLine{environment: environment}
	root := line.rootCommand()
	root.SetArgs(args)
	root.SetOut(environment.Stdout)
	root.SetErr(environment.Stderr)
	if err := root.ExecuteContext(ctx); err != nil {
		log := logger.FromContext(ctx).With(logKeyOperation, "Run")
		log.ErrorContext(ctx, "command line is not valid", logKeyError, err)
		_, _ = fmt.Fprintln(environment.Stderr, "Run 'apothikarios --help' for usage.")
		return ExitNotStarted
	}
	return line.code
}

// commandLine holds what the commands share while one of them runs.
//
// This type was written by an AI agent (Claude).
type commandLine struct {
	// environment is the environment of the process.
	environment Environment
	// configFlag is the value of --config.
	configFlag string
	// dryRun is the value of --dry-run.
	dryRun bool
	// output is the value of --output.
	output string
	// code is the exit code of the command that ran.
	code int
}

// outcome is what a command returns to runCommand.
//
// This type was written by an AI agent (Claude).
type outcome struct {
	// report is what the command reports.
	report report
	// failed says that something failed although the use case returned no
	// error: failed resources, or a state that needs attention, which exit
	// with 2.
	failed bool
	// err is the error of the use case, or nil.
	err error
	// reported says that err is already among the failures of the report.
	reported bool
}

// commandSpec is what a command does, for runCommand.
//
// This type was written by an AI agent (Claude).
type commandSpec struct {
	// errorString describes the failure of the command, as a static log
	// message.
	errorString string
	// readsConfiguration says that the command needs the configuration
	// file, so a missing one is offered to be created first.
	readsConfiguration bool
	// run runs the use case and builds the outcome.
	run func(ctx context.Context, backend Backend) outcome
}

// scheduled reports whether the execution is a scheduled one: one without
// an interactive terminal (decision 0008).
//
// This function was written by an AI agent (Claude).
func (c *commandLine) scheduled() bool {
	return c.environment.Terminal == nil || !c.environment.Terminal.Interactive()
}

// printer returns the printer of the command that runs. --output is text
// for the commands that do not have it: cobra sets every flag to its
// default value when it is defined.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) printer() printer {
	return printer{output: c.environment.Stdout, format: c.output, level: c.environment.Level}
}

// runCommand runs a command: it silences the logs for --output json,
// builds the use cases, offers to create a missing configuration file,
// runs the use case, prints the report and sets the exit code.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) runCommand(ctx context.Context, spec commandSpec) {
	if c.output == outputJSON {
		silenceLogs(ctx)
	}
	backend, err := c.environment.Factory(Settings{ConfigFlag: c.configFlag, Terminal: c.environment.Terminal})
	if err != nil {
		c.finish(ctx, outcome{err: err}, "configuration file cannot be located", ExitNotStarted)
		return
	}
	if spec.readsConfiguration {
		created, err := c.offerConfiguration(ctx, backend)
		if err != nil || created {
			c.finish(ctx, createdOutcome(backend.ConfigPath, created, err), "configuration file has not been created", exitCode(err, c.scheduled()))
			return
		}
	}
	result := spec.run(ctx, backend)
	code := exitCode(result.err, c.scheduled())
	if code == ExitOK && result.failed {
		code = ExitFailed
	}
	c.finish(ctx, result, spec.errorString, code)
}

// finish adds the error of the use case to the report, as a warning when it
// is a scheduled execution rejected by the lock (REQ-097), prints the
// report and sets the exit code. A report that cannot be written makes a
// successful command fail.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) finish(ctx context.Context, result outcome, errorString string, code int) {
	var held *domain.LockHeldError
	switch {
	case result.err == nil || result.reported:
	case errors.As(result.err, &held) && c.scheduled():
		result.report.warn("scheduled execution is rejected because another execution is running: %v", result.err)
	default:
		result.report.fail(errorString, result.err)
	}
	if err := c.printer().print(ctx, result.report); err != nil {
		log := logger.FromContext(ctx).With(logKeyOperation, "commandLine.finish")
		log.ErrorContext(ctx, "result cannot be written", logKeyError, err)
		if code == ExitOK {
			code = ExitFailed
		}
	}
	c.code = code
}

// offerConfiguration offers to create the configuration file when it does
// not exist and there is a terminal to ask in (decision 0006). Without a
// terminal it does nothing, and the use case reports the missing file. It
// returns whether the file was created; a declined offer is errNotCreated.
//
// This function was written by an AI agent (Claude).
func (c *commandLine) offerConfiguration(ctx context.Context, backend Backend) (bool, error) {
	if c.scheduled() {
		return false, nil
	}
	if _, err := os.Stat(backend.ConfigPath); !errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	question := fmt.Sprintf("The configuration file %s does not exist. Do you want to create it?", backend.ConfigPath)
	accepted, err := c.environment.Terminal.Confirm(ctx, question)
	if err != nil {
		return false, fmt.Errorf("%w: %w", errNotCreated, err)
	}
	if !accepted {
		return false, fmt.Errorf("%w: %s", errNotCreated, backend.ConfigPath)
	}
	if err := backend.UseCases.InitConfiguration(ctx); err != nil {
		return false, fmt.Errorf("%w: %w", errNotCreated, err)
	}
	return true, nil
}

// createdView is the result of creating the configuration file in the
// JSON document.
//
// This type was written by an AI agent (Claude).
type createdView struct {
	// Path is the path of the configuration file.
	Path string `json:"path"`
	// Created says that the file was created.
	Created bool `json:"created"`
}

// createdOutcome is the outcome of creating the configuration file, from
// config init or from the offer of a command: the file only holds the
// example, commented out, which the user has to edit (settled by the
// developer for the command line milestone).
//
// This function was written by an AI agent (Claude).
func createdOutcome(path string, created bool, err error) outcome {
	r := report{}
	if created {
		r.result = createdView{Path: path, Created: true}
		r.text = func(w *textWriter) {
			w.line("configuration file %s has been created: edit it and run the command again", path)
		}
	}
	return outcome{report: r, err: err}
}

// rootCommand returns the apothikarios command, with the global option
// --config, --version and every command of decision 0008. The command of
// cobra that prints the completion scripts is disabled: only the package
// installs them (REQ-108).
//
// This function was written by an AI agent (Claude).
func (c *commandLine) rootCommand() *cobra.Command {
	version := c.environment.Version
	if version == "" {
		version = config.DevelopmentVersion
	}
	root := &cobra.Command{
		Use:           "apothikarios",
		Short:         "Manage an aptly server from a configuration file",
		Version:       version,
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.NoArgs,
		RunE:          printHelp,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	// Where a command suggests nothing, such as after --config or --output,
	// the shell does not suggest files either (decision 0014).
	root.CompletionOptions.SetDefaultShellCompDirective(cobra.ShellCompDirectiveNoFileComp)
	root.SetVersionTemplate("apothikarios {{.Version}}\n")
	root.PersistentFlags().StringVar(&c.configFlag, "config", "", "path of the configuration file; it takes precedence over APOTHIKARIOS_CONFIG")
	root.AddCommand(c.configCommand(), c.stateCommand(), c.mirrorCommand(), c.localRepoCommand(),
		c.mergeCommand(), c.publicationCommand(), c.snapshotCommand(), c.timerCommand())
	return root
}
