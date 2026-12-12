//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/domain/mocks"
)

// multiError is an error that wraps several, as the errors of the schema
// do.
//
// This type was written by an AI agent (Claude).
type multiError []error

// Error returns the message of the error.
//
// This function was written by an AI agent (Claude).
func (m multiError) Error() string { return errors.Join(m...).Error() }

// Unwrap returns the errors it wraps.
//
// This function was written by an AI agent (Claude).
func (m multiError) Unwrap() []error { return m }

// TestCheckConfiguration checks config check: a valid configuration has no
// problems; a file that cannot be read is one problem, the errors of the
// schema are one problem each, and so are the errors of the semantic
// checks, which only run on a file that passed the schema (REQ-013,
// REQ-014). An invalid configuration is also an *InvalidConfigurationError
// that still says what it wraps.
//
// This function was written by an AI agent (Claude).
func TestCheckConfiguration(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		h := newHarness(t, testConfiguration())
		result, err := h.app().CheckConfiguration(t.Context())
		if err != nil || !result.Valid() || len(result.Configuration.Resources.Mirrors) != 1 {
			t.Fatalf("got %v, %+v", err, result)
		}
	})

	missing := errors.New("configuration file not found")
	schema := multiError{errors.New("mirrors.debian: missing original_repo"), errors.New("api: missing url")}
	for name, test := range map[string]struct {
		err  error
		want int
	}{
		"missing file":  {missing, 1},
		"schema errors": {schema, 2},
	} {
		t.Run(name, func(t *testing.T) {
			reader := mocks.NewMockConfigurationReader(gomock.NewController(t))
			reader.EXPECT().ReadConfiguration(gomock.Any()).Return(domain.Configuration{}, test.err)
			result, err := New(Dependencies{Configuration: reader}).CheckConfiguration(t.Context())
			var invalid *InvalidConfigurationError
			if !errors.As(err, &invalid) || !errors.Is(err, ErrInvalidConfiguration) || invalid.Err.Error() != test.err.Error() || result.Valid() || len(result.Problems) != test.want {
				t.Fatalf("got %v, problems %v", err, result.Problems)
			}
			if invalid.Error() != "the configuration is not valid: "+test.err.Error() {
				t.Errorf("message: %s", invalid.Error())
			}
		})
	}

	t.Run("wrapped error", func(t *testing.T) {
		reader := mocks.NewMockConfigurationReader(gomock.NewController(t))
		reader.EXPECT().ReadConfiguration(gomock.Any()).Return(domain.Configuration{}, missing)
		if _, err := New(Dependencies{Configuration: reader}).CheckConfiguration(t.Context()); !errors.Is(err, missing) {
			t.Fatalf("got %v, want it to wrap %v", err, missing)
		}
	})

	t.Run("semantic errors", func(t *testing.T) {
		configuration := testConfiguration()
		configuration.Resources.Merges[0].Sources = append(configuration.Resources.Merges[0].Sources,
			domain.MergeSource{Origin: domain.ResourceRef{Kind: domain.KindMirror, Name: "missing"}},
			domain.MergeSource{Origin: domain.ResourceRef{Kind: domain.KindLocalRepo, Name: "absent"}})
		h := newHarness(t, configuration)
		result, err := h.app().CheckConfiguration(t.Context())
		if !errors.Is(err, ErrInvalidConfiguration) || len(result.Problems) != 2 {
			t.Fatalf("got %v, problems %v", err, result.Problems)
		}
	})
}

// TestUseCasesCheckConfigurationFirst checks that every use case but config
// init runs the configuration check before anything else, and stops when it
// fails, without building the services that reach aptly or the machine
// (REQ-027, REQ-029).
//
// This test was written by an AI agent (Claude).
func TestUseCasesCheckConfigurationFirst(t *testing.T) {
	useCases := map[string]func(context.Context, *App) error{
		"config check":       func(ctx context.Context, a *App) error { _, err := a.CheckConfiguration(ctx); return err },
		"state check":        func(ctx context.Context, a *App) error { _, err := a.CheckState(ctx); return err },
		"state maintain":     func(ctx context.Context, a *App) error { _, err := a.MaintainState(ctx, false); return err },
		"state maintain dry": func(ctx context.Context, a *App) error { _, err := a.MaintainState(ctx, true); return err },
		"mirror list":        func(ctx context.Context, a *App) error { _, err := a.ListMirrors(ctx); return err },
		"mirror inspect":     func(ctx context.Context, a *App) error { _, err := a.InspectMirror(ctx, "debian"); return err },
		"local-repo list":    func(ctx context.Context, a *App) error { _, err := a.ListLocalRepos(ctx); return err },
		"local-repo inspect": func(ctx context.Context, a *App) error { _, err := a.InspectLocalRepo(ctx, "internal"); return err },
		"local-repo packages": func(ctx context.Context, a *App) error {
			_, err := a.ListLocalRepoPackages(ctx, "internal")
			return err
		},
		"local-repo sync":     func(ctx context.Context, a *App) error { _, err := a.SyncLocalRepo(ctx, "internal", false); return err },
		"merge list":          func(ctx context.Context, a *App) error { _, err := a.ListMerges(ctx); return err },
		"merge inspect":       func(ctx context.Context, a *App) error { _, err := a.InspectMerge(ctx, "trixie"); return err },
		"publication list":    func(ctx context.Context, a *App) error { _, err := a.ListPublications(ctx); return err },
		"publication inspect": func(ctx context.Context, a *App) error { _, err := a.InspectPublication(ctx, "trixie"); return err },
		"snapshot create": func(ctx context.Context, a *App) error {
			_, err := a.CreateSnapshot(ctx, domain.KindMirror, "debian", false)
			return err
		},
		"timer show":    func(ctx context.Context, a *App) error { _, err := a.ShowTimer(ctx); return err },
		"timer install": func(ctx context.Context, a *App) error { _, err := a.InstallTimer(ctx, false); return err },
	}
	invalid := testConfiguration()
	invalid.Resources.Publications[0].Signing = domain.PublicationSigning{Key: "unknown"}
	for name, run := range useCases {
		t.Run(name, func(t *testing.T) {
			for _, reader := range []func(*mocks.MockConfigurationReader){
				func(r *mocks.MockConfigurationReader) {
					r.EXPECT().ReadConfiguration(gomock.Any()).Return(domain.Configuration{}, errors.New("line 3: mapping values are not allowed"))
				},
				func(r *mocks.MockConfigurationReader) {
					r.EXPECT().ReadConfiguration(gomock.Any()).Return(invalid, nil)
				},
			} {
				mock := mocks.NewMockConfigurationReader(gomock.NewController(t))
				reader(mock)
				connected := false
				app := New(Dependencies{Configuration: mock, Connect: func(context.Context, domain.Configuration) (Services, error) {
					connected = true
					return Services{}, nil
				}})
				if err := run(t.Context(), app); !errors.Is(err, ErrInvalidConfiguration) || connected {
					t.Fatalf("got %v, connected %v", err, connected)
				}
			}
		})
	}
}

// TestConnectFails checks that a use case stops when the services cannot be
// built from the configuration.
//
// This test was written by an AI agent (Claude).
func TestConnectFails(t *testing.T) {
	broken := errors.New("the socket path is not absolute")
	reader := mocks.NewMockConfigurationReader(gomock.NewController(t))
	reader.EXPECT().ReadConfiguration(gomock.Any()).Return(testConfiguration(), nil).AnyTimes()
	app := New(Dependencies{Configuration: reader, Connect: func(context.Context, domain.Configuration) (Services, error) {
		return Services{}, broken
	}})
	if _, err := app.MaintainState(t.Context(), false); !errors.Is(err, broken) {
		t.Errorf("state maintain: got %v", err)
	}
	if _, err := app.CheckState(t.Context()); !errors.Is(err, broken) {
		t.Errorf("state check: got %v", err)
	}
	if _, err := app.SyncLocalRepo(t.Context(), "internal", false); !errors.Is(err, broken) {
		t.Errorf("local-repo sync: got %v", err)
	}
}

// TestInitConfiguration checks config init: it creates the configuration
// file, without any configuration check, and reports when it cannot.
//
// This test was written by an AI agent (Claude).
func TestInitConfiguration(t *testing.T) {
	ctrl := gomock.NewController(t)
	creator := mocks.NewMockConfigurationCreator(ctrl)
	exists := errors.New("the configuration file already exists")
	gomock.InOrder(
		creator.EXPECT().CreateConfiguration(gomock.Any()).Return(nil),
		creator.EXPECT().CreateConfiguration(gomock.Any()).Return(exists),
	)
	app := New(Dependencies{Creator: creator})
	if err := app.InitConfiguration(t.Context()); err != nil {
		t.Fatalf("creating the configuration: %v", err)
	}
	if err := app.InitConfiguration(t.Context()); !errors.Is(err, exists) {
		t.Fatalf("got %v, want %v", err, exists)
	}
}
