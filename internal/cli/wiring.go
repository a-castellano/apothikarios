package cli

import (
	"context"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/aptly"
	"github.com/a-castellano/apothikarios/internal/infra/config"
	"github.com/a-castellano/apothikarios/internal/infra/debfile"
	"github.com/a-castellano/apothikarios/internal/infra/state"
	"github.com/a-castellano/apothikarios/internal/infra/systemd"
	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
	"github.com/a-castellano/apothikarios/internal/infra/webhook"
)

// NewFactory returns the factory that builds the use cases on the real
// adapters: the configuration file found from --config, APOTHIKARIOS_CONFIG
// or the default location of the user of the environment (decision 0006),
// and, once the configuration has passed the check, the aptly API client,
// the .deb file reader, the webhooks, the state file and its lock, and the
// systemd units. version is the version of the executable, which the
// schema line of a new configuration file carries (decision 0004).
//
// This function was written by an AI agent (Claude).
func NewFactory(version string, environment userdirs.Environment) Factory {
	return func(settings Settings) (Backend, error) {
		path, err := config.Locate(settings.ConfigFlag, environment)
		if err != nil {
			return Backend{}, err
		}
		wiring := &wiring{environment: environment}
		useCases := app.New(app.Dependencies{
			Configuration: config.NewReader(path),
			Creator:       config.NewCreator(path, version),
			Connect:       wiring.connect,
			Terminal:      settings.Terminal,
			ConfigPath:    path,
		})
		return Backend{UseCases: useCases, DryRun: wiring, ConfigPath: path}, nil
	}
}

// wiring builds the services of the use cases from the configuration, and
// keeps the dry-run notifier of that configuration for the webhooks of a
// dry run.
//
// This type was written by an AI agent (Claude).
type wiring struct {
	// environment is the environment of the user, which locates the state
	// file and the systemd units.
	environment userdirs.Environment
	// dryRun is the dry-run notifier of the configuration, or nil while the
	// configuration has not been read.
	dryRun *webhook.DryRunNotifier
}

// connect builds the services from a configuration that passed the check.
// It is app.Dependencies.Connect, whose span records its errors.
//
// This function was written by an AI agent (Claude).
func (w *wiring) connect(_ context.Context, configuration domain.Configuration) (app.Services, error) {
	client, err := aptly.NewClient(configuration.API)
	if err != nil {
		return app.Services{}, err
	}
	statePath, err := state.Locate(configuration.StateFile, w.environment)
	if err != nil {
		return app.Services{}, err
	}
	timer, err := systemd.NewManager(w.environment)
	if err != nil {
		return app.Services{}, err
	}
	w.dryRun = webhook.NewDryRunNotifier(configuration.Webhooks, configuration.API.Credentials)
	return app.Services{
		Version:          client,
		Mirrors:          client,
		LocalRepos:       client,
		Snapshots:        client,
		Publications:     client,
		VerificationKeys: client,
		Database:         client,
		PackageFiles:     debfile.NewReader(),
		Notifier:         webhook.NewNotifier(configuration.Webhooks, configuration.API.Credentials),
		State:            state.NewStore(statePath),
		Lock:             state.NewLock(state.LockPath(statePath)),
		Timer:            timer,
	}, nil
}

// Webhooks gives the changes of a dry run to the dry-run notifier and
// returns the webhooks it would send. Without a configuration there is no
// notifier, and no webhook.
//
// This function was written by an AI agent (Claude).
func (w *wiring) Webhooks(ctx context.Context, changes []domain.Change) []webhook.Webhook {
	if w.dryRun == nil {
		return nil
	}
	for _, change := range changes {
		w.dryRun.Notify(ctx, change)
	}
	return w.dryRun.Webhooks()
}
