package cli

//go:generate go tool mockgen -source=backend.go -destination=mocks/backend.go -package=mocks

import (
	"context"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/webhook"
)

// UseCases are the use cases that the commands run. *app.App implements
// them; the tests of the command line use a mock instead.
//
// This interface was written by an AI agent (Claude).
type UseCases interface {
	// InitConfiguration is config init.
	InitConfiguration(ctx context.Context) error
	// CheckConfiguration is config check.
	CheckConfiguration(ctx context.Context) (app.ConfigCheckResult, error)
	// CheckState is state check.
	CheckState(ctx context.Context) (app.StateCheckResult, error)
	// MaintainState is state maintain.
	MaintainState(ctx context.Context, dryRun bool) (app.ExecutionResult, error)
	// ListMirrors is mirror list.
	ListMirrors(ctx context.Context) ([]app.MirrorInfo, error)
	// InspectMirror is mirror inspect.
	InspectMirror(ctx context.Context, name string) (app.MirrorInfo, error)
	// UpdateMirror is mirror update.
	UpdateMirror(ctx context.Context, name string, dryRun bool) (app.ExecutionResult, error)
	// ListLocalRepos is local-repo list.
	ListLocalRepos(ctx context.Context) ([]app.LocalRepoInfo, error)
	// InspectLocalRepo is local-repo inspect.
	InspectLocalRepo(ctx context.Context, name string) (app.LocalRepoInfo, error)
	// ListLocalRepoPackages is local-repo packages.
	ListLocalRepoPackages(ctx context.Context, name string) ([]domain.Package, error)
	// SyncLocalRepo is local-repo sync.
	SyncLocalRepo(ctx context.Context, name string, dryRun bool) (app.ExecutionResult, error)
	// ListMerges is merge list.
	ListMerges(ctx context.Context) ([]app.MergeInfo, error)
	// InspectMerge is merge inspect.
	InspectMerge(ctx context.Context, name string) (app.MergeInfo, error)
	// ListPublications is publication list.
	ListPublications(ctx context.Context) ([]app.PublicationInfo, error)
	// InspectPublication is publication inspect.
	InspectPublication(ctx context.Context, name string) (app.PublicationInfo, error)
	// CreateSnapshot is snapshot create.
	CreateSnapshot(ctx context.Context, kind domain.ResourceKind, name string, dryRun bool) (app.ExecutionResult, error)
	// ShowTimer is timer show.
	ShowTimer(ctx context.Context) (app.TimerResult, error)
	// InstallTimer is timer install.
	InstallTimer(ctx context.Context, dryRun bool) (app.TimerResult, error)
}

// DryRunReporter reports the webhooks that a dry run would send: the
// command line gives it the changes of the result, since the use cases do
// not notify them in a dry run (settled by the developer for the command
// line milestone).
//
// This interface was written by an AI agent (Claude).
type DryRunReporter interface {
	// Webhooks returns the webhooks that the changes would send, in their
	// order. It returns none when the configuration was never read.
	Webhooks(ctx context.Context, changes []domain.Change) []webhook.Webhook
}

// Settings are what a command gives to build its use cases.
//
// This type was written by an AI agent (Claude).
type Settings struct {
	// ConfigFlag is the value of --config, or empty when it is not given.
	ConfigFlag string
	// Terminal is where the user is asked, or nil without a terminal.
	Terminal domain.Terminal
}

// Backend is what a command runs on.
//
// This type was written by an AI agent (Claude).
type Backend struct {
	// UseCases are the use cases.
	UseCases UseCases
	// DryRun reports the webhooks of a dry run.
	DryRun DryRunReporter
	// ConfigPath is the path of the configuration file that the use cases
	// read: --config, else APOTHIKARIOS_CONFIG, else the default location
	// (decision 0006).
	ConfigPath string
}

// Factory builds the backend of a command. It fails when the path of the
// configuration file cannot be found, for example without a home directory.
//
// This type was written by an AI agent (Claude).
type Factory func(settings Settings) (Backend, error)
