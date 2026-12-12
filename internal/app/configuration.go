package app

import (
	"context"

	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// ConfigCheckResult is the result of config check.
//
// This type was written by an AI agent (Claude).
type ConfigCheckResult struct {
	// Configuration is the configuration, valid only when Problems is
	// empty.
	Configuration domain.Configuration
	// Problems are the problems found, in the order of the checks: the
	// YAML, then the schema, then the semantic checks (decision 0004).
	Problems []error
}

// Valid reports whether the configuration passed every check.
//
// This function was written by an AI agent (Claude).
func (r ConfigCheckResult) Valid() bool {
	return len(r.Problems) == 0
}

// CheckConfiguration is config check: it reads the configuration, which
// reports a file that cannot be read, is not valid YAML or does not follow
// the schema, and then runs the semantic checks, reporting every problem of
// the step that found them (REQ-026 to REQ-029, decision 0004). An invalid
// configuration is also returned as an *InvalidConfigurationError, which
// every other use case returns too, since they all run it first.
//
// This function was written by an AI agent (Claude).
func (a *App) CheckConfiguration(ctx context.Context) (ConfigCheckResult, error) {
	ctx, span, log := startSpan(ctx, "App.CheckConfiguration")
	defer span.End()

	configuration, err := a.dependencies.Configuration.ReadConfiguration(ctx)
	if err == nil {
		err = domain.CheckConfiguration(ctx, configuration)
	}
	if err != nil {
		// The reader and the domain check already recorded the error event.
		invalid := &InvalidConfigurationError{Problems: problems(err), Err: err}
		span.SetAttributes(attribute.Int(attributeProblemsCount, len(invalid.Problems)))
		markSpanFailed(ctx, span, log, "configuration is not valid", invalid)
		return ConfigCheckResult{Problems: invalid.Problems}, invalid
	}
	span.SetAttributes(attribute.Int(attributeProblemsCount, 0))
	log.DebugContext(ctx, "configuration is valid")
	return ConfigCheckResult{Configuration: configuration}, nil
}

// problems splits an error into the problems it joins: the errors of
// errors.Join, and those of any error that wraps several, such as the
// errors of the schema. Any other error is a single problem.
//
// This function was written by an AI agent (Claude).
func problems(err error) []error {
	multiple, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return []error{err}
	}
	var found []error
	for _, wrapped := range multiple.Unwrap() {
		found = append(found, problems(wrapped)...)
	}
	return found
}

// connect runs the configuration check and builds the services from the
// configuration, as every use case that works on aptly or on the machine
// does before anything else (REQ-029).
//
// This function was written by an AI agent (Claude).
func (a *App) connect(ctx context.Context) (domain.Configuration, Services, error) {
	ctx, span, log := startSpan(ctx, "App.connect")
	defer span.End()

	checked, err := a.CheckConfiguration(ctx)
	if err != nil {
		markSpanFailed(ctx, span, log, "configuration is not valid", err)
		return domain.Configuration{}, Services{}, err
	}
	services, err := a.dependencies.Connect(ctx, checked.Configuration)
	if err != nil {
		failSpan(ctx, span, log, "services cannot be built from the configuration", err)
		return domain.Configuration{}, Services{}, err
	}
	return checked.Configuration, services, nil
}

// InitConfiguration is config init: it creates the configuration file
// (decision 0006). It runs no configuration check, since there is no
// configuration yet.
//
// This function was written by an AI agent (Claude).
func (a *App) InitConfiguration(ctx context.Context) error {
	ctx, span, log := startSpan(ctx, "App.InitConfiguration")
	defer span.End()

	if err := a.dependencies.Creator.CreateConfiguration(ctx); err != nil {
		// The creator already recorded the error event.
		markSpanFailed(ctx, span, log, "configuration file cannot be created", err)
		return err
	}
	log.DebugContext(ctx, "configuration file has been created")
	return nil
}
