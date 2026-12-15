//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"context"
	"slices"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestMaintainStateFirstRun checks a first state maintain against an empty
// aptly: it reports what it creates before the run (REQ-032), adds the
// verification key, creates the local repo, uploads the package of its
// directory and snapshots it, creates the mirror without updating it, since
// its update waits for the first occurrence of its schedule (REQ-088), and
// leaves the merge and the publication waiting for snapshots. It records
// when each scheduled action was first seen and the execution, sends every
// change as a webhook, and removes the upload directory.
//
// This test was written by an AI agent (Claude).
func TestMaintainStateFirstRun(t *testing.T) {
	configuration := testConfiguration()
	h := newHarness(t, configuration)
	h.maintaining(domain.State{})
	f := newFakeAptly()
	f.directories["/srv/internal"] = []domain.PackageFile{helloFile}
	h.serve(f)
	repoSnapshot := snapshotName(internalRepo, domain.OriginManaged, testNow)

	h.keys.EXPECT().AddVerificationKey(gomock.Any(), configuration.GPG.Verification.Keys[0]).Return(nil)
	h.localRepos.EXPECT().CreateLocalRepo(gomock.Any(), configuration.Resources.LocalRepos[0]).DoAndReturn(func(context.Context, domain.LocalRepo) error {
		f.localRepos = append(f.localRepos, domain.AptlyLocalRepo{Name: "internal"})
		return nil
	})
	h.localRepos.EXPECT().AddPackageFiles(gomock.Any(), "internal", []domain.PackageFile{helloFile}).DoAndReturn(func(context.Context, string, []domain.PackageFile) error {
		f.repoPackages["internal"] = []domain.Package{helloPackage}
		return nil
	})
	h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), internalRepo, repoSnapshot).DoAndReturn(func(context.Context, domain.ResourceRef, string) error {
		f.snapshotKeys[repoSnapshot] = []string{helloPackage.Key}
		return nil
	})
	h.mirrors.EXPECT().CreateMirror(gomock.Any(), configuration.Resources.Mirrors[0]).Return(nil)
	h.localRepos.EXPECT().RemoveUploadDirectory(gomock.Any()).Return(nil)

	result, err := h.app().MaintainState(t.Context(), false)
	if err != nil || result.Failed() {
		t.Fatalf("maintaining the state: %v, %+v", err, result)
	}
	if !slices.Equal(result.ToCreate, []domain.ResourceRef{debianMirror, internalRepo, trixiePub}) {
		t.Errorf("resources to create: %v", result.ToCreate)
	}
	checkChanges(t, result.Changes,
		"verification_key.added verification_key debian",
		"local_repo.created local_repo internal",
		"local_repo.updated local_repo internal",
		"snapshot.created local_repo internal "+repoSnapshot,
		"mirror.created mirror debian")
	checkChanges(t, h.notified, changeLines(result.Changes)...)
	if diff := result.Changes[2].Packages; diff == nil || len(diff.Added) != 1 || diff.Added[0].Name != "hello" {
		t.Errorf("packages of the local repo update: %+v", diff)
	}
	if diff := result.Changes[3].Packages; diff == nil || len(diff.Added) != 1 || diff.Added[0].Key != helloPackage.Key {
		t.Errorf("packages of the snapshot: %+v", diff)
	}
	if len(result.Waiting) != 2 || result.Waiting[0].Resource != trixieMerge || !slices.Equal(result.Waiting[0].For, []string{"mirror debian"}) ||
		result.Waiting[1].Resource != trixiePub || !slices.Equal(result.Waiting[1].For, []string{"main"}) {
		t.Errorf("waiting: %+v", result.Waiting)
	}
	if result.Timer != domain.TimerNotInstalled || result.DatabaseCleaned {
		t.Errorf("timer %q, database cleaned %v", result.Timer, result.DatabaseCleaned)
	}

	first := h.saved[0]
	update := domain.ActionKey{Resource: debianMirror, Field: "update_schedule"}
	if record := first.Actions[update]; !record.FirstSeen.Equal(testNow) || !record.LastSuccess.IsZero() {
		t.Errorf("first state saved: %+v", first.Actions)
	}
	last := h.lastSaved()
	if last.LastExecution == nil || last.LastExecution.Result != domain.ExecutionSuccess || !last.LastExecution.StartedAt.Equal(testNow) {
		t.Errorf("last execution: %+v", last.LastExecution)
	}
}

// TestMaintainStateChainsUpdates checks that a due mirror update chains
// (REQ-065): the update brings new packages, which create a snapshot of
// the mirror, which regenerates the merge, which switches the publication.
// Then the cleaning removes the snapshot of the mirror that the retention
// does not keep, and the database cleanup runs (REQ-078). The update is
// recorded in the state file (REQ-100), and the changes carry their
// packages (decision 0011).
//
// This test was written by an AI agent (Claude).
func TestMaintainStateChainsUpdates(t *testing.T) {
	configuration := testConfiguration()
	h := newHarness(t, configuration)
	h.maintaining(steadyState(configuration, hours(1)))
	f := steadyAptly()
	oldest := snapshotName(debianMirror, domain.OriginManaged, hours(10))
	f.snapshots = append(f.snapshots, domain.Snapshot{Name: oldest, CreatedAt: hours(10)})
	h.serve(f)
	mirrorSnapshot := snapshotName(debianMirror, domain.OriginManaged, testNow)
	mergeSnapshot := snapshotName(trixieMerge, domain.OriginManaged, testNow)
	repoSnapshot := snapshotName(internalRepo, domain.OriginManaged, hours(5))

	h.mirrors.EXPECT().UpdateMirror(gomock.Any(), configuration.Resources.Mirrors[0]).DoAndReturn(func(context.Context, domain.Mirror) error {
		f.mirrorKeys["debian"] = []string{"Pamd64 base 2.0 bbbb"}
		return nil
	})
	h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), debianMirror, mirrorSnapshot).DoAndReturn(func(context.Context, domain.ResourceRef, string) error {
		f.snapshotKeys[mirrorSnapshot] = []string{"Pamd64 base 2.0 bbbb"}
		return nil
	})
	h.snapshots.EXPECT().MergeSnapshots(gomock.Any(), mergeSnapshot, []string{mirrorSnapshot, repoSnapshot}, domain.MergeRuleSourceOrder).Return(nil)
	h.publications.EXPECT().SwitchPublication(gomock.Any(), configuration.Resources.Publications[0], &configuration.GPG.SigningKeys[0],
		map[string]string{"main": mergeSnapshot}).Return(nil)
	h.snapshots.EXPECT().DeleteSnapshot(gomock.Any(), oldest).Return(nil)
	h.database.EXPECT().CleanupDatabase(gomock.Any()).Return(nil)

	result, err := h.app().MaintainState(t.Context(), false)
	if err != nil || result.Failed() {
		t.Fatalf("maintaining the state: %v, %+v", err, result)
	}
	checkChanges(t, result.Changes,
		"mirror.updated mirror debian",
		"snapshot.created mirror debian "+mirrorSnapshot,
		"merge.created merge trixie "+mergeSnapshot,
		"publication.updated publication trixie",
		"snapshot.removed mirror debian "+oldest)
	update := result.Changes[0].Packages
	if update == nil || len(update.Added) != 1 || update.Added[0].Version != "2.0" || len(update.Removed) != 1 || update.Removed[0].Version != "1.0" {
		t.Errorf("packages of the mirror update: %+v", update)
	}
	snapshot := result.Changes[1]
	if snapshot.Origin != domain.OriginManaged || snapshot.Packages == nil || len(snapshot.Packages.Added) != 1 || len(snapshot.Packages.Removed) != 1 {
		t.Errorf("snapshot change: %+v", snapshot)
	}
	if components := result.Changes[3].Components; components["main"] != mergeSnapshot {
		t.Errorf("components of the publication: %v", components)
	}
	if !result.DatabaseCleaned {
		t.Error("the database cleanup did not run")
	}
	last := h.lastSaved()
	if record := last.Actions[domain.ActionKey{Resource: debianMirror, Field: "update_schedule"}]; !record.LastSuccess.Equal(testNow) {
		t.Errorf("the update is not recorded: %+v", record)
	}
}

// TestMaintainStateUpToDate checks that state maintain changes nothing when
// aptly is up to date and no scheduled action is due: no change, no
// cleanup, and a successful execution recorded.
//
// This test was written by an AI agent (Claude).
func TestMaintainStateUpToDate(t *testing.T) {
	configuration := testConfiguration()
	h := newHarness(t, configuration)
	h.maintaining(steadyState(configuration, testNow))
	h.serve(steadyAptly())

	result, err := h.app().MaintainState(t.Context(), false)
	if err != nil || result.Failed() || len(result.Changes) != 0 || result.DatabaseCleaned || len(result.Waiting) != 0 {
		t.Fatalf("maintaining an up-to-date aptly: %v, %+v", err, result)
	}
	if last := h.lastSaved(); last.LastExecution == nil || last.LastExecution.Result != domain.ExecutionSuccess {
		t.Errorf("last execution: %+v", last.LastExecution)
	}
}
