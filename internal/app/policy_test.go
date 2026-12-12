//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// toolsRepo and toolsPub are a second local repo and its publication, which
// depend on nothing of testConfiguration.
var (
	toolsRepo = domain.ResourceRef{Kind: domain.KindLocalRepo, Name: "tools"}
	toolsPub  = domain.ResourceRef{Kind: domain.KindPublication, Name: "tools"}
	toolFile  = domain.PackageFile{Path: "/srv/tools/tool_1.0_amd64.deb", Name: "tool", Version: "1.0", Architecture: "amd64", SHA256: "ef01"}
)

// withTools returns testConfiguration with a second local repo, tools, and
// an unsigned publication of it.
//
// This function was written by an AI agent (Claude).
func withTools() domain.Configuration {
	configuration := testConfiguration()
	resources := &configuration.Resources
	resources.LocalRepos = append(resources.LocalRepos, domain.LocalRepo{Name: "tools", PackagesFolder: "/srv/tools",
		Snapshots: domain.SnapshotPolicy{Trigger: domain.SnapshotOnNewPackages}})
	origin := toolsRepo
	resources.Publications = append(resources.Publications, domain.Publication{Name: "tools", Prefix: "tools", Distribution: "stable",
		Update: domain.UpdatePolicy{Trigger: domain.UpdateOnNewSnapshot}, Components: []domain.Component{{Name: "main", Origin: &origin}},
		Signing: domain.PublicationSigning{Unsigned: true}})
	return configuration
}

// TestFailedResourceBlocksDependents checks the execution policy (REQ-098):
// aptly refuses the packages of the local repo internal, so the merge that
// uses it is not generated, even though the mirror got a new snapshot, and
// the publication of the merge is not switched; the mirror, the local repo
// tools and its publication are worked on as usual. The execution fails and
// is recorded as a failure.
//
// This test was written by an AI agent (Claude).
func TestFailedResourceBlocksDependents(t *testing.T) {
	configuration := withTools()
	h := newHarness(t, configuration)
	h.maintaining(steadyState(configuration, hours(1)))
	f := steadyAptly()
	newer := domain.PackageFile{Path: "/srv/internal/hello_2.0_amd64.deb", Name: "hello", Version: "2.0", Architecture: "amd64", SHA256: "9999"}
	f.directories["/srv/internal"] = []domain.PackageFile{helloFile, newer}
	f.localRepos = append(f.localRepos, domain.AptlyLocalRepo{Name: "tools"})
	f.directories["/srv/tools"] = []domain.PackageFile{toolFile}
	h.serve(f)
	mirrorSnapshot := snapshotName(debianMirror, domain.OriginManaged, testNow)
	toolsSnapshot := snapshotName(toolsRepo, domain.OriginManaged, testNow)

	h.localRepos.EXPECT().AddPackageFiles(gomock.Any(), "internal", []domain.PackageFile{newer}).Return(errRefused)
	h.localRepos.EXPECT().AddPackageFiles(gomock.Any(), "tools", []domain.PackageFile{toolFile}).DoAndReturn(func(context.Context, string, []domain.PackageFile) error {
		f.repoPackages["tools"] = []domain.Package{{Key: "Pamd64 tool 1.0 2222", Name: "tool", Version: "1.0", Architecture: "amd64", SHA256: "ef01"}}
		return nil
	})
	h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), toolsRepo, toolsSnapshot).Return(nil)
	h.mirrors.EXPECT().UpdateMirror(gomock.Any(), gomock.Any()).DoAndReturn(func(context.Context, domain.Mirror) error {
		f.mirrorKeys["debian"] = []string{"Pamd64 base 2.0 bbbb"}
		return nil
	})
	h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), debianMirror, mirrorSnapshot).Return(nil)
	h.publications.EXPECT().CreatePublication(gomock.Any(), configuration.Resources.Publications[1], nil, map[string]string{"main": toolsSnapshot}).Return(nil)
	h.localRepos.EXPECT().RemoveUploadDirectory(gomock.Any()).Return(nil)

	result, err := h.app().MaintainState(t.Context(), false)
	if err != nil || !result.Failed() {
		t.Fatalf("maintaining the state: %v, failed %v", err, result.Failed())
	}
	checkChanges(t, result.Changes,
		"local_repo.updated local_repo internal failed",
		"local_repo.updated local_repo tools",
		"snapshot.created local_repo tools "+toolsSnapshot,
		"mirror.updated mirror debian",
		"snapshot.created mirror debian "+mirrorSnapshot,
		"publication.created publication tools")
	want := []domain.BlockedResource{
		{Resource: trixieMerge, By: []domain.ResourceRef{internalRepo}},
		{Resource: trixiePub, By: []domain.ResourceRef{internalRepo}, Components: []string{"main"}},
	}
	if len(result.Blocked) != 2 || result.Blocked[0].Resource != want[0].Resource || !slices.Equal(result.Blocked[0].By, want[0].By) ||
		result.Blocked[1].Resource != want[1].Resource || !slices.Equal(result.Blocked[1].Components, want[1].Components) {
		t.Errorf("blocked: %+v", result.Blocked)
	}
	if last := h.lastSaved(); last.LastExecution == nil || last.LastExecution.Result != domain.ExecutionFailure {
		t.Errorf("last execution: %+v", last.LastExecution)
	}
}

// TestUnavailableAptlyAborts checks that an aptly that stops answering in
// the middle of the execution aborts it (REQ-099): nothing after the step
// that found it runs, the execution.aborted change is sent, the error says
// that aptly is not available, and the state file keeps the last execution
// of the previous one (decision 0007). An aptly that is not available when
// its version is checked aborts too, and one that is too old stops the
// command without the aborted change.
//
// This test was written by an AI agent (Claude).
func TestUnavailableAptlyAborts(t *testing.T) {
	configuration := testConfiguration()

	t.Run("during the execution", func(t *testing.T) {
		h := newHarness(t, configuration)
		h.maintaining(steadyState(configuration, hours(1)))
		h.serve(steadyAptly())
		h.mirrors.EXPECT().UpdateMirror(gomock.Any(), gomock.Any()).Return(errUnavailable)

		result, err := h.app().MaintainState(t.Context(), false)
		if !errors.Is(err, domain.ErrAptlyUnavailable) || !result.Aborted || !result.Failed() {
			t.Fatalf("got %v, aborted %v", err, result.Aborted)
		}
		checkChanges(t, result.Changes, "execution.aborted failed")
		checkChanges(t, h.notified, "execution.aborted failed")
		if len(h.saved) != 0 {
			t.Errorf("the state file was saved: %+v", h.saved)
		}
	})

	for name, versionErr := range map[string]error{"version unavailable": errUnavailable, "version too old": domain.ErrUnsupportedAptlyVersion} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, configuration)
			h.scheduled()
			h.allowLock()
			h.allowState(steadyState(configuration, hours(1)))
			h.allowTimer()
			h.allowNotify()
			h.version.EXPECT().CheckVersion(gomock.Any()).Return(versionErr)

			result, err := h.app().MaintainState(t.Context(), false)
			if !errors.Is(err, versionErr) {
				t.Fatalf("got %v, want %v", err, versionErr)
			}
			aborted := errors.Is(versionErr, domain.ErrAptlyUnavailable)
			if result.Aborted != aborted || len(h.notified) != map[bool]int{true: 1, false: 0}[aborted] {
				t.Errorf("aborted %v, notified %v", result.Aborted, changeLines(h.notified))
			}
		})
	}
}

// TestOnlySucceededActionsAreRecorded checks that a scheduled action that
// fails does not update its last success in the state file, so that the
// next execution tries it again, while the actions that succeed are
// recorded as usual (REQ-100).
//
// This test was written by an AI agent (Claude).
func TestOnlySucceededActionsAreRecorded(t *testing.T) {
	configuration := testConfiguration()
	ubuntu := configuration.Resources.Mirrors[0]
	ubuntu.Name = "ubuntu"
	ubuntu.Original.URL = "http://archive.ubuntu.com/ubuntu"
	configuration.Resources.Mirrors = append(configuration.Resources.Mirrors, ubuntu)
	h := newHarness(t, configuration)
	h.maintaining(steadyState(configuration, hours(1)))
	f := steadyAptly()
	f.mirrors = append(f.mirrors, domain.AptlyMirror{Name: "ubuntu", ArchiveURL: ubuntu.Original.URL, Distribution: "trixie", Components: []string{"main"}})
	h.serve(f)

	h.mirrors.EXPECT().UpdateMirror(gomock.Any(), configuration.Resources.Mirrors[0]).Return(nil)
	h.mirrors.EXPECT().UpdateMirror(gomock.Any(), ubuntu).Return(errRefused)

	result, err := h.app().MaintainState(t.Context(), false)
	if err != nil || !result.Failed() {
		t.Fatalf("maintaining the state: %v, failed %v", err, result.Failed())
	}
	checkChanges(t, result.Changes, "mirror.updated mirror debian", "mirror.updated mirror ubuntu failed")
	last := h.lastSaved()
	debian := last.Actions[domain.ActionKey{Resource: debianMirror, Field: "update_schedule"}]
	failed := last.Actions[domain.ActionKey{Resource: ubuntu.Ref(), Field: "update_schedule"}]
	if !debian.LastSuccess.Equal(testNow) || !failed.LastSuccess.Equal(hours(1)) {
		t.Errorf("debian %+v, ubuntu %+v", debian, failed)
	}
}

// TestDiscrepancyFailsResource checks the developer's answer: a resource
// that differs from aptly (REQ-033) is a failed resource. The mirror whose
// URL changed is not updated, although its update is due, the merge and the
// publication that depend on it are blocked, and the local repo is worked
// on as usual.
//
// This test was written by an AI agent (Claude).
func TestDiscrepancyFailsResource(t *testing.T) {
	configuration := testConfiguration()
	h := newHarness(t, configuration)
	h.maintaining(steadyState(configuration, hours(1)))
	f := steadyAptly()
	f.mirrors[0].ArchiveURL = "http://ftp.debian.org/debian"
	newer := domain.PackageFile{Path: "/srv/internal/hello_2.0_amd64.deb", Name: "hello", Version: "2.0", Architecture: "amd64", SHA256: "9999"}
	f.directories["/srv/internal"] = []domain.PackageFile{helloFile, newer}
	h.serve(f)
	h.localRepos.EXPECT().AddPackageFiles(gomock.Any(), "internal", []domain.PackageFile{newer}).DoAndReturn(func(context.Context, string, []domain.PackageFile) error {
		f.repoPackages["internal"] = append(f.repoPackages["internal"], domain.Package{Key: "Pamd64 hello 2.0 3333", Name: "hello", Version: "2.0", Architecture: "amd64"})
		return nil
	})
	repoSnapshot := snapshotName(internalRepo, domain.OriginManaged, testNow)
	h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), internalRepo, repoSnapshot).Return(nil)
	h.localRepos.EXPECT().RemoveUploadDirectory(gomock.Any()).Return(nil)

	result, err := h.app().MaintainState(t.Context(), false)
	if err != nil || !result.Failed() {
		t.Fatalf("maintaining the state: %v, failed %v", err, result.Failed())
	}
	if len(result.Discrepancies) != 1 || result.Discrepancies[0].Resource != debianMirror || result.Discrepancies[0].Field != "original_repo.url" {
		t.Errorf("discrepancies: %+v", result.Discrepancies)
	}
	checkChanges(t, result.Changes, "local_repo.updated local_repo internal", "snapshot.created local_repo internal "+repoSnapshot)
	if len(result.Blocked) != 2 || result.Blocked[0].Resource != trixieMerge || result.Blocked[1].Resource != trixiePub ||
		!slices.Equal(result.Blocked[0].By, []domain.ResourceRef{debianMirror}) {
		t.Errorf("blocked: %+v", result.Blocked)
	}
}

// unmanagedAptly returns steadyAptly with a publication, a mirror and a
// local repo that the configuration does not define.
//
// This function was written by an AI agent (Claude).
func unmanagedAptly() *fakeAptly {
	f := steadyAptly()
	f.mirrors = append(f.mirrors, domain.AptlyMirror{Name: "old"})
	f.localRepos = append(f.localRepos, domain.AptlyLocalRepo{Name: "legacy"})
	f.publications = append(f.publications, domain.AptlyPublication{Prefix: "a/b", Distribution: "old", SourceKind: "snapshot", Sources: map[string]string{}})
	return f
}

// TestUnmanagedResources checks the resources of aptly missing from the
// configuration (REQ-034, decision 0008): in a terminal, state maintain
// asks about each one, publications first, and removes only those that the
// user accepts, each with its webhook, then runs the database cleanup; a
// removal that aptly refuses is a failed change and the resource stays.
// Without a terminal it only warns and goes on.
//
// This test was written by an AI agent (Claude).
func TestUnmanagedResources(t *testing.T) {
	configuration := testConfiguration()

	t.Run("terminal", func(t *testing.T) {
		h := newHarness(t, configuration)
		h.interactive()
		h.allowLock()
		h.allowState(steadyState(configuration, testNow))
		h.allowTimer()
		h.allowNotify()
		h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil).AnyTimes()
		h.serve(unmanagedAptly())
		gomock.InOrder(
			h.terminal.EXPECT().Confirm(gomock.Any(), "publication a/b/old is in aptly but not in the configuration. Remove it?").Return(true, nil),
			h.terminal.EXPECT().Confirm(gomock.Any(), "local repo legacy is in aptly but not in the configuration. Remove it?").Return(true, nil),
			h.terminal.EXPECT().Confirm(gomock.Any(), "mirror old is in aptly but not in the configuration. Remove it?").Return(false, nil),
		)
		h.publications.EXPECT().DeletePublication(gomock.Any(), domain.PublicationKey{Prefix: "a/b", Distribution: "old"}).Return(nil)
		h.localRepos.EXPECT().DeleteLocalRepo(gomock.Any(), "legacy").Return(errRefused)
		h.database.EXPECT().CleanupDatabase(gomock.Any()).Return(nil)

		result, err := h.app().MaintainState(t.Context(), false)
		if err != nil {
			t.Fatalf("maintaining the state: %v", err)
		}
		checkChanges(t, result.Changes, "publication.removed publication a/b/old", "local_repo.removed local_repo legacy failed")
		if len(result.Unmanaged) != 2 || result.Unmanaged[0].Name != "legacy" || result.Unmanaged[1].Name != "old" || !result.DatabaseCleaned {
			t.Errorf("unmanaged %+v, database cleaned %v", result.Unmanaged, result.DatabaseCleaned)
		}
	})

	t.Run("question fails", func(t *testing.T) {
		h := newHarness(t, testConfiguration())
		h.interactive()
		h.allowLock()
		h.allowState(steadyState(configuration, testNow))
		h.allowTimer()
		h.allowNotify()
		h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil).AnyTimes()
		f := steadyAptly()
		f.mirrors = append(f.mirrors, domain.AptlyMirror{Name: "old"})
		h.serve(f)
		h.terminal.EXPECT().Confirm(gomock.Any(), gomock.Any()).Return(false, errors.New("EOF"))

		result, err := h.app().MaintainState(t.Context(), false)
		if err != nil || len(result.Errors) != 1 || len(result.Unmanaged) != 1 || len(result.Changes) != 0 {
			t.Fatalf("got %v, %+v", err, result)
		}
	})

	t.Run("no terminal", func(t *testing.T) {
		ctx, logs := captureLogs(t)
		h := newHarness(t, configuration)
		h.maintaining(steadyState(configuration, testNow))
		h.serve(unmanagedAptly())

		result, err := h.app().MaintainState(ctx, false)
		if err != nil || result.Failed() || len(result.Changes) != 0 || len(result.Unmanaged) != 3 {
			t.Fatalf("got %v, %+v", err, result)
		}
		if !containsAll(logs.String(), `"msg":"resource of aptly is not in the configuration"`, `"resource":"mirror old"`, `"level":"DEBUG"`) {
			t.Errorf("no warning in %s", logs)
		}
	})
}
