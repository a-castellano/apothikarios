// Command apothikarios manages an aptly server from a configuration file
// (decision 0008). main builds the logger and the telemetry and runs the
// command line of internal/cli (decision 0013).
//
// Written by an AI agent (Claude).
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	logger "github.com/a-castellano/go-services/infra/logger"
	opentelemetry "github.com/a-castellano/go-services/infra/opentelemetry"
	opentelemetryconfig "github.com/a-castellano/go-types/types/opentelemetry"
	slogconfig "github.com/a-castellano/go-types/types/slog"

	"github.com/a-castellano/apothikarios/internal/cli"
	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
)

// version is the version of Apothikarios, injected at build time with
// -ldflags "-X main.version=<version>" (command line milestone). It is the
// version of the package, which packaging/version.sh takes from the Git tags
// (packaging milestone). It is empty in a build without it.
var version string

// defaultAppName is the value of APP_NAME when it is not set, so that the
// executable starts from a terminal and from the systemd service (settled
// by the developer for the command line milestone).
const defaultAppName = "apothikarios"

// appNameVariable is the variable that go-types reads the name of the
// application from.
const appNameVariable = "APP_NAME"

// shutdownTimeout bounds how long the telemetry may take to flush when the
// command ends.
const shutdownTimeout = 5 * time.Second

// operationRun is the operation of the records of run.
const operationRun = "run"

// Log keys of this package.
const (
	// logKeyOperation is the operation that writes a record.
	logKeyOperation = "operation"
	// logKeyError is the error of a record.
	logKeyError = "error"
)

// main runs the command line and exits with its exit code.
//
// This function was written by an AI agent (Claude).
func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdin, os.Stderr))
}

// run builds the logger and the telemetry as the conventions of the
// project say, runs the command line with the given arguments and returns
// its exit code. Logs go to the standard output; a log configuration that
// is not valid is reported on the standard error, since there is no logger
// yet, and stops the command. A telemetry that cannot be set up or shut
// down is logged and never stops it. The requests of the completion scripts
// are answered before all that, without logs or telemetry, whatever their
// environment variables say (decision 0014).
//
// This function was written by an AI agent (Claude).
func run(ctx context.Context, args []string, stdin *os.File, stderr io.Writer) int {
	environment := cli.Environment{
		Stdout:  os.Stdout,
		Stderr:  stderr,
		Version: version,
		Factory: cli.NewFactory(version, userdirs.SystemEnvironment()),
	}
	if cli.IsCompletion(args) {
		return cli.Complete(ctx, environment, args)
	}

	if os.Getenv(appNameVariable) == "" {
		_ = os.Setenv(appNameVariable, defaultAppName)
	}
	slogConfig, err := slogconfig.NewConfig()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "the log configuration is not valid: %v\n", err)
		return cli.ExitNotStarted
	}
	ctx = logger.WithLogger(ctx, logger.NewLogger(slogConfig, opentelemetry.NewSlogHandler(slogConfig.AppName)))
	shutdown := setupTelemetry(ctx)
	defer shutdown()

	environment.Terminal = cli.NewTerminal(stdin, stderr)
	environment.Level = slogConfig.DefaultLevel
	return cli.Run(ctx, environment, args)
}

// setupTelemetry sets up the telemetry from its environment variables and
// returns the function that shuts it down, with a bounded context that the
// end of the command does not cancel. Failures are logged and ignored.
//
// This function was written by an AI agent (Claude).
func setupTelemetry(ctx context.Context) func() {
	log := logger.FromContext(ctx).With(logKeyOperation, operationRun)
	telemetryConfig, err := opentelemetryconfig.NewConfig()
	if err != nil {
		log.ErrorContext(ctx, "telemetry configuration is not valid", logKeyError, err)
		return func() {
			// Without a valid configuration nothing was set up, so there is
			// nothing to shut down.
		}
	}
	shutdown, err := opentelemetry.SetupOpenTelemetry(ctx, telemetryConfig)
	if err != nil {
		log.ErrorContext(ctx, "telemetry cannot be set up", logKeyError, err)
	}
	return func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		if err := shutdown(shutdownCtx); err != nil {
			log.ErrorContext(ctx, "telemetry cannot be shut down", logKeyError, err)
		}
	}
}
