//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"errors"
	"slices"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// inspecting sets the version check and the reads of aptly of a use case
// that only reads.
//
// This function was written by an AI agent (Claude).
func (h *harness) inspecting(f *fakeAptly) {
	h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil).AnyTimes()
	h.serve(f)
}

// TestListAndInspect checks the list and inspect commands (REQ-101): each
// lists the resources of its kind read from aptly, by name, saying which
// ones the configuration defines, and inspect shows the snapshots of a
// mirror, a local repo or a merge, and how many packages a local repo has.
// A resource that aptly does not have is ErrResourceNotFound.
//
// This test was written by an AI agent (Claude).
func TestListAndInspect(t *testing.T) {
	h := newHarness(t, testConfiguration())
	f := unmanagedAptly()
	f.snapshots = append(f.snapshots, domain.Snapshot{Name: "merge~old~snapshot~custom~20200101000000"}, domain.Snapshot{Name: "unrelated"})
	h.inspecting(f)
	app := h.app()
	ctx := t.Context()

	mirrors, err := app.ListMirrors(ctx)
	if err != nil || len(mirrors) != 2 || mirrors[0].Mirror.Name != "debian" || !mirrors[0].Managed || mirrors[1].Managed {
		t.Errorf("mirrors: %v, %+v", err, mirrors)
	}
	mirror, err := app.InspectMirror(ctx, "debian")
	if err != nil || !mirror.Managed || len(mirror.Snapshots) != 1 {
		t.Errorf("mirror: %v, %+v", err, mirror)
	}
	repos, err := app.ListLocalRepos(ctx)
	if err != nil || len(repos) != 2 || repos[0].Name != "internal" || repos[1].Name != "legacy" || repos[1].Managed {
		t.Errorf("local repos: %v, %+v", err, repos)
	}
	repo, err := app.InspectLocalRepo(ctx, "internal")
	if err != nil || repo.Packages != 1 || len(repo.Snapshots) != 1 || !repo.Managed {
		t.Errorf("local repo: %v, %+v", err, repo)
	}
	merges, err := app.ListMerges(ctx)
	if err != nil || len(merges) != 2 || merges[0].Name != "old" || merges[0].Managed || merges[1].Name != "trixie" || !merges[1].Managed {
		t.Errorf("merges: %v, %+v", err, merges)
	}
	merge, err := app.InspectMerge(ctx, "trixie")
	if err != nil || len(merge.Snapshots) != 1 {
		t.Errorf("merge: %v, %+v", err, merge)
	}
	publications, err := app.ListPublications(ctx)
	if err != nil || len(publications) != 2 || publications[0].Name != "" || publications[1].Name != "trixie" {
		t.Errorf("publications: %v, %+v", err, publications)
	}

	for name, inspect := range map[string]func() error{
		"mirror":      func() error { _, err := app.InspectMirror(ctx, "absent"); return err },
		"local repo":  func() error { _, err := app.InspectLocalRepo(ctx, "absent"); return err },
		"merge":       func() error { _, err := app.InspectMerge(ctx, "absent"); return err },
		"publication": func() error { _, err := app.InspectPublication(ctx, "absent"); return err },
	} {
		if err := inspect(); !errors.Is(err, ErrResourceNotFound) {
			t.Errorf("%s: got %v, want ErrResourceNotFound", name, err)
		}
	}
}

// TestListLocalRepoPackages checks local-repo packages: the packages of a
// local repo, read from aptly, by name, version and architecture (REQ-042).
//
// This test was written by an AI agent (Claude).
func TestListLocalRepoPackages(t *testing.T) {
	h := newHarness(t, testConfiguration())
	f := steadyAptly()
	f.repoPackages["internal"] = []domain.Package{
		{Name: "hello", Version: "2.0", Architecture: "amd64"}, {Name: "base", Version: "1.0", Architecture: "all"},
		{Name: "hello", Version: "1.0", Architecture: "arm64"}, {Name: "hello", Version: "1.0", Architecture: "amd64"},
	}
	h.inspecting(f)

	packages, err := h.app().ListLocalRepoPackages(t.Context(), "internal")
	if err != nil {
		t.Fatalf("listing the packages: %v", err)
	}
	var order []string
	for _, pkg := range packages {
		order = append(order, pkg.Name+" "+pkg.Version+" "+pkg.Architecture)
	}
	if !slices.Equal(order, []string{"base 1.0 all", "hello 1.0 amd64", "hello 1.0 arm64", "hello 2.0 amd64"}) {
		t.Errorf("order: %v", order)
	}
}

// TestInspectPublication checks publication inspect (REQ-101, REQ-102): a
// publication of the configuration, named by its name or by its prefix and
// distribution, comes with its current state as a fragment of the
// configuration, with each component pinned to what it publishes, a
// promoted component taking the origin at the start of its chain, and a
// component that only aptly has kept without an origin; a publication that
// the configuration does not define comes without a fragment.
//
// This test was written by an AI agent (Claude).
func TestInspectPublication(t *testing.T) {
	configuration := testConfiguration()
	publication := &configuration.Resources.Publications[0]
	publication.Comment = "the main publication"
	publication.Components = append(publication.Components,
		domain.Component{Name: "stable", PromotedFrom: "main"},
		domain.Component{Name: "lts", PromotedFrom: "stable"},
		domain.Component{Name: "unpublished", PromotedFrom: "main"})
	h := newHarness(t, configuration)
	f := unmanagedAptly()
	f.publications[0].Sources = map[string]string{"main": "merge-new", "stable": "merge-old", "lts": "merge-older", "extra": "other"}
	h.inspecting(f)

	for _, name := range []string{"trixie", "debian/trixie"} {
		info, err := h.app().InspectPublication(t.Context(), name)
		if err != nil || info.Name != "trixie" || info.Fragment == nil {
			t.Fatalf("%s: %v, %+v", name, err, info)
		}
		fragment := info.Fragment
		if fragment.Comment != "" || fragment.Prefix != "debian" || fragment.Signing.Key != "release" || len(fragment.Components) != 4 {
			t.Fatalf("fragment: %+v", fragment)
		}
		for i, want := range []struct {
			name, pinned string
			origin       *domain.ResourceRef
		}{
			{"main", "merge-new", &trixieMerge}, {"stable", "merge-old", &trixieMerge}, {"lts", "merge-older", &trixieMerge}, {"extra", "other", nil},
		} {
			component := fragment.Components[i]
			if component.Name != want.name || component.PinnedSnapshot != want.pinned || component.PromotedFrom != "" ||
				(want.origin == nil) != (component.Origin == nil) || (want.origin != nil && *component.Origin != *want.origin) {
				t.Errorf("component %d: %+v", i, component)
			}
		}
	}
	info, err := h.app().InspectPublication(t.Context(), "a/b/old")
	if err != nil || info.Name != "" || info.Fragment != nil {
		t.Fatalf("unmanaged publication: %v, %+v", err, info)
	}
}

// TestChainOrigin checks that a chain of promotions that does not reach a
// component with an origin gives no origin.
//
// This test was written by an AI agent (Claude).
func TestChainOrigin(t *testing.T) {
	publication := domain.Publication{Components: []domain.Component{
		{Name: "a", PromotedFrom: "b"}, {Name: "b", PromotedFrom: "a"}, {Name: "c", PromotedFrom: "missing"}, {Name: "d"},
	}}
	for _, component := range publication.Components {
		if origin := chainOrigin(publication, component); origin != nil {
			t.Errorf("%s: got %v, want no origin", component.Name, origin)
		}
	}
}

// TestReadUseCasesFail checks that a use case that reads aptly fails with
// the error of aptly when it does not answer or refuses.
//
// This test was written by an AI agent (Claude).
func TestReadUseCasesFail(t *testing.T) {
	for name, setup := range map[string]func(*harness){
		"version": func(h *harness) { h.version.EXPECT().CheckVersion(gomock.Any()).Return(errUnavailable).AnyTimes() },
		"lists": func(h *harness) {
			h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil).AnyTimes()
			h.mirrors.EXPECT().ListMirrors(gomock.Any()).Return(nil, errUnavailable).AnyTimes()
			h.localRepos.EXPECT().ListLocalRepos(gomock.Any()).Return(nil, errUnavailable).AnyTimes()
			h.localRepos.EXPECT().LocalRepoPackages(gomock.Any(), gomock.Any()).Return(nil, errUnavailable).AnyTimes()
			h.snapshots.EXPECT().ListSnapshots(gomock.Any()).Return(nil, errUnavailable).AnyTimes()
			h.publications.EXPECT().ListPublications(gomock.Any()).Return(nil, errUnavailable).AnyTimes()
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, testConfiguration())
			setup(h)
			app := h.app()
			ctx := t.Context()
			for useCase, run := range map[string]func() error{
				"mirror list":         func() error { _, err := app.ListMirrors(ctx); return err },
				"mirror inspect":      func() error { _, err := app.InspectMirror(ctx, "debian"); return err },
				"local-repo list":     func() error { _, err := app.ListLocalRepos(ctx); return err },
				"local-repo inspect":  func() error { _, err := app.InspectLocalRepo(ctx, "internal"); return err },
				"local-repo packages": func() error { _, err := app.ListLocalRepoPackages(ctx, "internal"); return err },
				"merge list":          func() error { _, err := app.ListMerges(ctx); return err },
				"merge inspect":       func() error { _, err := app.InspectMerge(ctx, "trixie"); return err },
				"publication list":    func() error { _, err := app.ListPublications(ctx); return err },
				"publication inspect": func() error { _, err := app.InspectPublication(ctx, "trixie"); return err },
			} {
				if err := run(); !errors.Is(err, domain.ErrAptlyUnavailable) {
					t.Errorf("%s: got %v", useCase, err)
				}
			}
		})
	}

	t.Run("later reads", func(t *testing.T) {
		h := newHarness(t, testConfiguration())
		h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil).AnyTimes()
		f := steadyAptly()
		h.mirrors.EXPECT().ListMirrors(gomock.Any()).Return(f.mirrors, nil).AnyTimes()
		h.localRepos.EXPECT().ListLocalRepos(gomock.Any()).Return(f.localRepos, nil).AnyTimes()
		h.localRepos.EXPECT().LocalRepoPackages(gomock.Any(), "internal").Return(nil, errRefused)
		h.localRepos.EXPECT().LocalRepoPackages(gomock.Any(), "internal").Return(nil, nil)
		h.snapshots.EXPECT().ListSnapshots(gomock.Any()).Return(nil, errRefused).AnyTimes()
		app := h.app()
		if _, err := app.InspectMirror(t.Context(), "debian"); !errors.Is(err, errRefused) {
			t.Errorf("mirror inspect: got %v", err)
		}
		if _, err := app.InspectLocalRepo(t.Context(), "internal"); !errors.Is(err, errRefused) {
			t.Errorf("local-repo inspect, packages: got %v", err)
		}
		if _, err := app.InspectLocalRepo(t.Context(), "internal"); !errors.Is(err, errRefused) {
			t.Errorf("local-repo inspect, snapshots: got %v", err)
		}
	})
}
