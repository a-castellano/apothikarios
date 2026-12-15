//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// reading allows only what a dry run may call: the configuration, the
// version of aptly, the state file to load it, and the reads of aptly and
// of the directories. No method that changes anything has an expectation,
// so any call to one fails the test.
//
// This function was written by an AI agent (Claude).
func (h *harness) reading(state domain.State, f *fakeAptly) {
	h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil).AnyTimes()
	h.state.EXPECT().LoadState(gomock.Any()).Return(state, nil).AnyTimes()
	h.serve(f)
}

// TestDryRunOfMaintainState checks the developer's answer on dry runs: a dry
// run of state maintain reports what the current state of aptly decides,
// changes nothing through any port, takes no lock, writes no state file,
// sends no webhook and does not touch the timer (REQ-103). Against an empty
// aptly it reports the resources to create, the key to add, the packages to
// upload and the snapshot that they would bring; against an aptly with a
// due mirror update it reports the update, without guessing what the update
// would bring, and the cleaning that the current snapshots call for.
//
// This test was written by an AI agent (Claude).
func TestDryRunOfMaintainState(t *testing.T) {
	configuration := testConfiguration()

	t.Run("empty aptly", func(t *testing.T) {
		h := newHarness(t, configuration)
		f := newFakeAptly()
		f.directories["/srv/internal"] = []domain.PackageFile{helloFile}
		h.reading(domain.State{}, f)

		result, err := h.app().MaintainState(t.Context(), true)
		if err != nil || !result.DryRun || result.Failed() {
			t.Fatalf("dry run: %v, %+v", err, result)
		}
		checkChanges(t, result.Changes,
			"verification_key.added verification_key debian",
			"local_repo.created local_repo internal",
			"local_repo.updated local_repo internal",
			"snapshot.created local_repo internal "+snapshotName(internalRepo, domain.OriginManaged, testNow),
			"mirror.created mirror debian")
		if len(result.Waiting) != 2 || result.Timer != "" {
			t.Errorf("waiting %+v, timer %q", result.Waiting, result.Timer)
		}
	})

	t.Run("due update", func(t *testing.T) {
		h := newHarness(t, configuration)
		f := steadyAptly()
		older := snapshotName(debianMirror, domain.OriginManaged, hours(10))
		oldest := snapshotName(debianMirror, domain.OriginManaged, hours(20))
		f.snapshots = append(f.snapshots, domain.Snapshot{Name: older, CreatedAt: hours(10)}, domain.Snapshot{Name: oldest, CreatedAt: hours(20)})
		h.reading(steadyState(configuration, hours(1)), f)

		result, err := h.app().MaintainState(t.Context(), true)
		if err != nil || result.Failed() {
			t.Fatalf("dry run: %v, %+v", err, result)
		}
		checkChanges(t, result.Changes, "mirror.updated mirror debian", "snapshot.removed mirror debian "+oldest)
		if !result.DatabaseCleaned || result.Changes[0].Packages != nil {
			t.Errorf("database cleaned %v, packages %+v", result.DatabaseCleaned, result.Changes[0].Packages)
		}
	})

	t.Run("unmanaged resources", func(t *testing.T) {
		h := newHarness(t, configuration)
		h.reading(steadyState(configuration, testNow), unmanagedAptly())

		result, err := h.app().MaintainState(t.Context(), true)
		if err != nil || len(result.Unmanaged) != 3 || len(result.Changes) != 0 {
			t.Fatalf("dry run: %v, %+v", err, result)
		}
	})
}

// TestDryRunsChangeNothing checks that the dry run of every other use case
// that can change something, local-repo sync, snapshot create and timer
// install, makes no change through any port (REQ-103).
//
// This test was written by an AI agent (Claude).
func TestDryRunsChangeNothing(t *testing.T) {
	configuration := testConfiguration()

	t.Run("local-repo sync", func(t *testing.T) {
		h := newHarness(t, configuration)
		f := steadyAptly()
		f.directories["/srv/internal"] = []domain.PackageFile{}
		h.reading(domain.State{}, f)

		result, err := h.app().SyncLocalRepo(t.Context(), "internal", true)
		if err != nil || !result.DryRun {
			t.Fatalf("dry run: %v, %+v", err, result)
		}
		checkChanges(t, result.Changes,
			"local_repo.updated local_repo internal",
			"snapshot.created local_repo internal "+snapshotName(internalRepo, domain.OriginManaged, testNow))
	})

	t.Run("snapshot create", func(t *testing.T) {
		h := newHarness(t, configuration)
		h.reading(domain.State{}, steadyAptly())

		result, err := h.app().CreateSnapshot(t.Context(), domain.KindMirror, "debian", true)
		if err != nil {
			t.Fatalf("dry run: %v", err)
		}
		checkChanges(t, result.Changes, "snapshot.created mirror debian "+snapshotName(debianMirror, domain.OriginCustom, testNow))
	})

	t.Run("timer install", func(t *testing.T) {
		configuration := testConfiguration()
		configuration.ExecutionSchedule = every()
		h := newHarness(t, configuration)
		units := domain.TimerUnits{Service: domain.TimerUnit{Path: "/etc/systemd/system/apothikarios.service"}}
		h.timer.EXPECT().Units(gomock.Any()).Return(units, nil)
		h.timer.EXPECT().LingeringEnabled(gomock.Any()).Return(true, nil)

		result, err := h.app().InstallTimer(t.Context(), true)
		if err != nil || result.Installed || !result.DryRun || result.Units != units {
			t.Fatalf("dry run: %v, %+v", err, result)
		}
	})
}

// TestNoSnapshotOfEmptyResource checks the developer's answer: a mirror or
// a local repo without packages and without snapshots gets no snapshot,
// neither after new packages nor when its snapshot schedule comes due; the
// due schedule is still recorded, since it succeeded.
//
// This test was written by an AI agent (Claude).
func TestNoSnapshotOfEmptyResource(t *testing.T) {
	configuration := testConfiguration()
	configuration.Resources.Mirrors[0].Snapshots = domain.SnapshotPolicy{Trigger: domain.SnapshotOnSchedule, Schedule: every()}
	h := newHarness(t, configuration)
	state := steadyState(configuration, hours(1))
	update := domain.ActionKey{Resource: debianMirror, Field: "update_schedule"}
	state.Actions[update] = domain.ActionRecord{FirstSeen: hours(1), LastSuccess: testNow}
	h.maintaining(state)
	f := steadyAptly()
	f.snapshots = nil
	f.publications = nil
	f.mirrorKeys["debian"] = nil
	f.repoPackages["internal"] = nil
	f.directories["/srv/internal"] = nil
	h.serve(f)

	result, err := h.app().MaintainState(t.Context(), false)
	if err != nil || result.Failed() || len(result.Changes) != 0 {
		t.Fatalf("maintaining empty resources: %v, %+v", err, result)
	}
	record := h.lastSaved().Actions[domain.ActionKey{Resource: debianMirror, Field: "snapshot_schedule"}]
	if !record.LastSuccess.Equal(testNow) {
		t.Errorf("the snapshot schedule is not recorded: %+v", record)
	}
}
