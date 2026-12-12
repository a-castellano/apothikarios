//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// scenario is a run of state maintain over testConfiguration and
// steadyAptly, changed by the scenario.
//
// This type was written by an AI agent (Claude).
type scenario struct {
	// name names the scenario.
	name string
	// configure changes the configuration.
	configure func(*domain.Configuration)
	// state is the state file, or nil for steadyState with every action
	// succeeded an hour ago, so that every schedule is due.
	state func(domain.Configuration) domain.State
	// aptly changes what aptly has.
	aptly func(*fakeAptly)
	// before sets expectations that take precedence over the defaults.
	before func(*harness, *fakeAptly)
	// after sets the expectations of the changes.
	after func(*harness, *fakeAptly)
	// check checks the result.
	check func(*testing.T, *harness, ExecutionResult, error)
}

// run runs the scenario.
//
// This function was written by an AI agent (Claude).
func (s scenario) run(t *testing.T) {
	configuration := testConfiguration()
	if s.configure != nil {
		s.configure(&configuration)
	}
	h := newHarness(t, configuration)
	f := steadyAptly()
	if s.aptly != nil {
		s.aptly(f)
	}
	if s.before != nil {
		s.before(h, f)
	}
	state := steadyState(configuration, hours(1))
	if s.state != nil {
		state = s.state(configuration)
	}
	h.maintaining(state)
	h.serve(f)
	if s.after != nil {
		s.after(h, f)
	}
	result, err := h.app().MaintainState(t.Context(), false)
	s.check(t, h, result, err)
}

// notDue returns steadyState with every action succeeded at testNow, so
// that no schedule is due.
//
// This function was written by an AI agent (Claude).
func notDue(configuration domain.Configuration) domain.State {
	return steadyState(configuration, testNow)
}

// expectFailed checks that the execution ended without error but failed,
// with the given changes.
//
// This function was written by an AI agent (Claude).
func expectFailed(changes ...string) func(*testing.T, *harness, ExecutionResult, error) {
	return func(t *testing.T, _ *harness, result ExecutionResult, err error) {
		t.Helper()
		if err != nil || !result.Failed() {
			t.Fatalf("got %v, failed %v", err, result.Failed())
		}
		checkChanges(t, result.Changes, changes...)
	}
}

// expectAborted checks that the execution was aborted because aptly was not
// available.
//
// This function was written by an AI agent (Claude).
func expectAborted(t *testing.T, _ *harness, result ExecutionResult, err error) {
	t.Helper()
	if !errors.Is(err, domain.ErrAptlyUnavailable) || !result.Aborted {
		t.Fatalf("got %v, aborted %v", err, result.Aborted)
	}
}

// newPackage makes the local repo receive a new package from its directory,
// which aptly accepts, so that the repo gets a new snapshot.
//
// This function was written by an AI agent (Claude).
func newPackage(h *harness, f *fakeAptly) {
	newer := domain.PackageFile{Path: "/srv/internal/hello_2.0_amd64.deb", Name: "hello", Version: "2.0", Architecture: "amd64", SHA256: "9999"}
	f.directories["/srv/internal"] = []domain.PackageFile{helloFile, newer}
	h.localRepos.EXPECT().AddPackageFiles(gomock.Any(), "internal", gomock.Any()).DoAndReturn(func(context.Context, string, []domain.PackageFile) error {
		f.repoPackages["internal"] = append(f.repoPackages["internal"], domain.Package{Key: "Pamd64 hello 2.0 3333"})
		return nil
	})
	h.localRepos.EXPECT().RemoveUploadDirectory(gomock.Any()).Return(nil).AnyTimes()
}

// TestMaintainStateScenarios checks the steps of state maintain one by one:
// the merges of publication components and their cleaning (REQ-052), the
// snapshots that aptly does not allow removing (REQ-073), publications
// updated on a schedule, cleaning schedules, snapshot schedules, and how
// each step handles aptly refusing it, which fails the resource, or not
// being available, which aborts the execution (REQ-098, REQ-099), as well
// as the state file, the timer and the end of the execution.
//
// This test was written by an AI agent (Claude).
func TestMaintainStateScenarios(t *testing.T) {
	componentMerge := func(at int) string {
		return domain.NewSnapshotName(domain.ComponentOwner("trixie", "backports"), domain.OriginManaged, hours(at)).String()
	}
	olderMirror := snapshotName(debianMirror, domain.OriginManaged, hours(10))
	scenarios := []scenario{
		{
			name: "component merges",
			configure: func(c *domain.Configuration) {
				origin := debianMirror
				c.Resources.Publications[0].Components = append(c.Resources.Publications[0].Components,
					domain.Component{Name: "backports", Origin: &origin, Selection: domain.SnapshotSelection{Mode: domain.SelectLast, Last: 2}})
			},
			state: notDue,
			aptly: func(f *fakeAptly) {
				f.snapshots = append(f.snapshots, domain.Snapshot{Name: olderMirror, CreatedAt: hours(10)},
					domain.Snapshot{Name: componentMerge(9), CreatedAt: hours(9)}, domain.Snapshot{Name: componentMerge(8), CreatedAt: hours(8)})
				f.publications[0].Sources["backports"] = componentMerge(8)
			},
			after: func(h *harness, f *fakeAptly) {
				merge := domain.NewSnapshotName(domain.ComponentOwner("trixie", "backports"), domain.OriginManaged, testNow).String()
				h.snapshots.EXPECT().MergeSnapshots(gomock.Any(), merge, []string{olderMirror, snapshotName(debianMirror, domain.OriginManaged, hours(5))}, domain.MergeRuleSourceOrder).Return(nil)
				h.publications.EXPECT().SwitchPublication(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
				h.snapshots.EXPECT().DeleteSnapshot(gomock.Any(), componentMerge(9)).Return(errRefused)
				h.snapshots.EXPECT().DeleteSnapshot(gomock.Any(), componentMerge(8)).Return(nil)
				h.database.EXPECT().CleanupDatabase(gomock.Any()).Return(errRefused)
			},
			check: func(t *testing.T, _ *harness, result ExecutionResult, err error) {
				merge := domain.NewSnapshotName(domain.ComponentOwner("trixie", "backports"), domain.OriginManaged, testNow).String()
				checkChanges(t, result.Changes, "merge.created publication trixie "+merge, "publication.updated publication trixie",
					"snapshot.removed publication trixie "+componentMerge(8))
				if err != nil || len(result.Kept) != 1 || result.Kept[0].Snapshot != componentMerge(9) || len(result.Errors) != 1 || result.DatabaseCleaned {
					t.Fatalf("got %v, kept %+v, errors %v, cleaned %v", err, result.Kept, result.Errors, result.DatabaseCleaned)
				}
			},
		},
		{
			name:  "database cleanup unavailable",
			state: notDue,
			aptly: func(f *fakeAptly) {
				f.snapshots = append(f.snapshots, domain.Snapshot{Name: olderMirror, CreatedAt: hours(10)}, domain.Snapshot{Name: "mirror~debian~snapshot~managed~20200101000000"})
			},
			after: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().DeleteSnapshot(gomock.Any(), "mirror~debian~snapshot~managed~20200101000000").Return(nil)
				h.database.EXPECT().CleanupDatabase(gomock.Any()).Return(errUnavailable)
			},
			check: expectAborted,
		},
		{
			name:  "snapshot removal unavailable",
			state: notDue,
			aptly: func(f *fakeAptly) {
				f.snapshots = append(f.snapshots, domain.Snapshot{Name: olderMirror, CreatedAt: hours(10)}, domain.Snapshot{Name: "mirror~debian~snapshot~managed~20200101000000"})
			},
			after: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().DeleteSnapshot(gomock.Any(), gomock.Any()).Return(errUnavailable)
			},
			check: expectAborted,
		},
		{
			name: "cleaning schedule",
			configure: func(c *domain.Configuration) {
				c.Resources.Mirrors[0].CleanSchedule = every()
				c.Resources.Merges[0].CleanSchedule = every()
			},
			state: func(c domain.Configuration) domain.State {
				state := notDue(c)
				state.Actions[domain.ActionKey{Resource: debianMirror, Field: "snapshot_clean_schedule"}] = domain.ActionRecord{FirstSeen: hours(100), LastSuccess: hours(1)}
				return state
			},
			aptly: func(f *fakeAptly) {
				f.snapshots = append(f.snapshots, domain.Snapshot{Name: olderMirror, CreatedAt: hours(10)}, domain.Snapshot{Name: "mirror~debian~snapshot~managed~20200101000000"},
					domain.Snapshot{Name: "merge~trixie~snapshot~managed~20200101000000"}, domain.Snapshot{Name: "merge~trixie~snapshot~managed~20200102000000"})
			},
			after: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().DeleteSnapshot(gomock.Any(), "mirror~debian~snapshot~managed~20200101000000").Return(nil)
				h.database.EXPECT().CleanupDatabase(gomock.Any()).Return(nil)
			},
			check: func(t *testing.T, h *harness, result ExecutionResult, err error) {
				if err != nil || result.Failed() || len(result.Changes) != 1 {
					t.Fatalf("got %v, %+v", err, result)
				}
				record := h.lastSaved().Actions[domain.ActionKey{Resource: debianMirror, Field: "snapshot_clean_schedule"}]
				if !record.LastSuccess.Equal(testNow) {
					t.Errorf("the cleaning is not recorded: %+v", record)
				}
			},
		},
		{
			name: "snapshot schedule not due",
			configure: func(c *domain.Configuration) {
				c.Resources.Mirrors[0].Snapshots = domain.SnapshotPolicy{Trigger: domain.SnapshotOnSchedule, Schedule: every()}
			},
			state: notDue,
			aptly: func(f *fakeAptly) { f.mirrorKeys["debian"] = []string{"Pamd64 base 2.0 bbbb"} },
			check: expectFailedOrNot(false),
		},
		{
			name:  "local repo snapshot removal unavailable",
			state: notDue,
			aptly: func(f *fakeAptly) {
				f.snapshots = append(f.snapshots, domain.Snapshot{Name: "local_repo~internal~snapshot~managed~20200101000000"},
					domain.Snapshot{Name: "local_repo~internal~snapshot~managed~20200102000000"})
			},
			after: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().DeleteSnapshot(gomock.Any(), gomock.Any()).Return(errUnavailable)
			},
			check: expectAborted,
		},
		{
			name:  "merge snapshot removal unavailable",
			state: notDue,
			aptly: func(f *fakeAptly) {
				f.snapshots = append(f.snapshots, domain.Snapshot{Name: "merge~trixie~snapshot~managed~20200101000000"},
					domain.Snapshot{Name: "merge~trixie~snapshot~managed~20200102000000"})
			},
			after: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().DeleteSnapshot(gomock.Any(), gomock.Any()).Return(errUnavailable)
			},
			check: expectAborted,
		},
		{
			name: "component merge removal unavailable",
			configure: func(c *domain.Configuration) {
				origin := debianMirror
				c.Resources.Publications[0].Components = append(c.Resources.Publications[0].Components,
					domain.Component{Name: "backports", Origin: &origin, Selection: domain.SnapshotSelection{Mode: domain.SelectLast, Last: 2}})
			},
			state: notDue,
			aptly: func(f *fakeAptly) {
				f.snapshots = append(f.snapshots, domain.Snapshot{Name: olderMirror, CreatedAt: hours(10)},
					domain.Snapshot{Name: componentMerge(9), CreatedAt: hours(9)}, domain.Snapshot{Name: componentMerge(3), CreatedAt: hours(3)})
				f.publications[0].Sources["backports"] = componentMerge(3)
			},
			after: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().DeleteSnapshot(gomock.Any(), componentMerge(9)).Return(errUnavailable)
			},
			check: expectAborted,
		},
		{
			name: "component merge refused",
			configure: func(c *domain.Configuration) {
				origin := debianMirror
				c.Resources.Publications[0].Components = append(c.Resources.Publications[0].Components,
					domain.Component{Name: "backports", Origin: &origin, Selection: domain.SnapshotSelection{Mode: domain.SelectLast, Last: 2}})
			},
			state: notDue,
			aptly: func(f *fakeAptly) {
				f.snapshots = append(f.snapshots, domain.Snapshot{Name: olderMirror, CreatedAt: hours(10)})
				f.publications[0].Sources["backports"] = olderMirror
			},
			after: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().MergeSnapshots(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(errRefused)
			},
			check: expectFailed("merge.created publication trixie " + domain.NewSnapshotName(domain.ComponentOwner("trixie", "backports"), domain.OriginManaged, testNow).String() + " failed"),
		},
		{
			name: "publication on schedule",
			configure: func(c *domain.Configuration) {
				c.Resources.Publications[0].Update = domain.UpdatePolicy{Trigger: domain.UpdateOnSchedule, Schedule: every()}
			},
			state: func(c domain.Configuration) domain.State {
				state := notDue(c)
				state.Actions[domain.ActionKey{Resource: trixiePub, Field: "update_schedule"}] = domain.ActionRecord{FirstSeen: hours(100), LastSuccess: hours(1)}
				return state
			},
			aptly: func(f *fakeAptly) {
				f.snapshots = append(f.snapshots, domain.Snapshot{Name: snapshotName(trixieMerge, domain.OriginManaged, hours(2)), CreatedAt: hours(2)})
			},
			after: func(h *harness, _ *fakeAptly) {
				h.publications.EXPECT().SwitchPublication(gomock.Any(), gomock.Any(), gomock.Any(),
					map[string]string{"main": snapshotName(trixieMerge, domain.OriginManaged, hours(2))}).Return(nil)
			},
			check: func(t *testing.T, h *harness, result ExecutionResult, err error) {
				checkChanges(t, result.Changes, "publication.updated publication trixie")
				if record := h.lastSaved().Actions[domain.ActionKey{Resource: trixiePub, Field: "update_schedule"}]; err != nil || !record.LastSuccess.Equal(testNow) {
					t.Fatalf("got %v, record %+v", err, record)
				}
			},
		},
		{
			name: "publication on schedule not due",
			configure: func(c *domain.Configuration) {
				c.Resources.Publications[0].Update = domain.UpdatePolicy{Trigger: domain.UpdateOnSchedule, Schedule: every()}
			},
			state: notDue,
			aptly: func(f *fakeAptly) {
				f.snapshots = append(f.snapshots, domain.Snapshot{Name: snapshotName(trixieMerge, domain.OriginManaged, hours(2)), CreatedAt: hours(2)})
			},
			check: expectFailedOrNot(false),
		},
		{
			name: "publication switch refused",
			aptly: func(f *fakeAptly) {
				f.snapshots = append(f.snapshots, domain.Snapshot{Name: snapshotName(trixieMerge, domain.OriginManaged, hours(2)), CreatedAt: hours(2)})
			},
			state: notDue,
			after: func(h *harness, _ *fakeAptly) {
				h.publications.EXPECT().SwitchPublication(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(errRefused)
			},
			check: expectFailed("publication.updated publication trixie failed"),
		},
		{
			name:  "publication creation refused",
			state: notDue,
			aptly: func(f *fakeAptly) { f.publications = nil },
			after: func(h *harness, _ *fakeAptly) {
				h.publications.EXPECT().CreatePublication(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(errRefused)
			},
			check: expectFailed("publication.created publication trixie failed"),
		},
		{
			name: "merge with a missing listed snapshot",
			configure: func(c *domain.Configuration) {
				c.Resources.Merges[0].Sources[0].Selection = domain.SnapshotSelection{Mode: domain.SelectList, List: []string{"mirror~debian~snapshot~custom~20200101000000"}}
			},
			state: notDue,
			check: expectFailed("merge.created merge trixie failed"),
		},
		{
			name: "component with a missing listed snapshot",
			configure: func(c *domain.Configuration) {
				origin := debianMirror
				c.Resources.Publications[0].Components = append(c.Resources.Publications[0].Components,
					domain.Component{Name: "fixed", Origin: &origin, Selection: domain.SnapshotSelection{Mode: domain.SelectList, List: []string{"mirror~debian~snapshot~custom~20200101000000"}}})
			},
			state: notDue,
			aptly: func(f *fakeAptly) { f.publications[0].Sources["fixed"] = "x" },
			check: expectFailed("publication.updated publication trixie failed"),
		},
		{
			name:  "merge refused",
			state: notDue,
			after: func(h *harness, f *fakeAptly) {
				newPackage(h, f)
				h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), internalRepo, gomock.Any()).Return(nil)
				h.snapshots.EXPECT().MergeSnapshots(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(errRefused)
			},
			check: expectFailed("local_repo.updated local_repo internal", "snapshot.created local_repo internal "+snapshotName(internalRepo, domain.OriginManaged, testNow),
				"merge.created merge trixie "+snapshotName(trixieMerge, domain.OriginManaged, testNow)+" failed"),
		},
		{
			name:  "merge diff unavailable",
			state: notDue,
			before: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().DiffSnapshots(gomock.Any(), snapshotName(trixieMerge, domain.OriginManaged, hours(4)), gomock.Any()).Return(nil, errUnavailable)
			},
			after: func(h *harness, f *fakeAptly) {
				newPackage(h, f)
				h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), internalRepo, gomock.Any()).Return(nil)
				h.snapshots.EXPECT().MergeSnapshots(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
			},
			check: expectAborted,
		},
		{
			name:  "snapshot diff unavailable",
			state: notDue,
			before: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().DiffSnapshots(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errUnavailable)
			},
			after: func(h *harness, f *fakeAptly) {
				newPackage(h, f)
				h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), internalRepo, gomock.Any()).Return(nil)
			},
			check: expectAborted,
		},
		{
			name:  "snapshot diff unreadable",
			state: notDue,
			before: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().DiffSnapshots(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errRefused)
				h.snapshots.EXPECT().DiffSnapshots(gomock.Any(), gomock.Any(), gomock.Any()).Return([]domain.PackageKeyPair{{Right: "not a key"}}, nil)
			},
			after: func(h *harness, f *fakeAptly) {
				newPackage(h, f)
				h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), internalRepo, gomock.Any()).Return(nil)
				h.snapshots.EXPECT().MergeSnapshots(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
				h.publications.EXPECT().SwitchPublication(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
			},
			check: func(t *testing.T, _ *harness, result ExecutionResult, err error) {
				if err != nil || result.Failed() || len(result.Changes) != 4 || result.Changes[1].Packages != nil || result.Changes[2].Packages != nil {
					t.Fatalf("got %v, %+v", err, result)
				}
			},
		},
		{
			name:  "first snapshot keys unavailable",
			state: notDue,
			aptly: func(f *fakeAptly) {
				f.snapshots = f.snapshots[1:]
				f.publications = nil
			},
			before: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().SnapshotPackageKeys(gomock.Any(), snapshotName(debianMirror, domain.OriginManaged, testNow)).Return(nil, errUnavailable)
			},
			after: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), debianMirror, gomock.Any()).Return(nil)
			},
			check: expectAborted,
		},
		{
			name:  "snapshot refused",
			state: notDue,
			after: func(h *harness, f *fakeAptly) {
				newPackage(h, f)
				h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), internalRepo, gomock.Any()).Return(errRefused)
			},
			check: expectFailed("local_repo.updated local_repo internal", "snapshot.created local_repo internal "+snapshotName(internalRepo, domain.OriginManaged, testNow)+" failed"),
		},
		{
			name:  "packages of a resource unreadable",
			state: notDue,
			before: func(h *harness, _ *fakeAptly) {
				h.mirrors.EXPECT().MirrorPackageKeys(gomock.Any(), "debian").Return(nil, errRefused)
			},
			check: expectFailed("snapshot.created mirror debian failed"),
		},
		{
			name:  "packages of the latest snapshot unreadable",
			state: notDue,
			before: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().SnapshotPackageKeys(gomock.Any(), snapshotName(debianMirror, domain.OriginManaged, hours(5))).Return(nil, errRefused)
			},
			check: expectFailed("snapshot.created mirror debian failed"),
		},
		{
			name: "snapshot schedule fails",
			configure: func(c *domain.Configuration) {
				c.Resources.Mirrors[0].Snapshots = domain.SnapshotPolicy{Trigger: domain.SnapshotOnSchedule, Schedule: every()}
			},
			state: func(c domain.Configuration) domain.State {
				state := notDue(c)
				state.Actions[domain.ActionKey{Resource: debianMirror, Field: "snapshot_schedule"}] = domain.ActionRecord{FirstSeen: hours(100), LastSuccess: hours(1)}
				return state
			},
			aptly: func(f *fakeAptly) { f.mirrorKeys["debian"] = []string{"Pamd64 base 2.0 bbbb"} },
			after: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), debianMirror, snapshotName(debianMirror, domain.OriginScheduled, testNow)).Return(errRefused)
			},
			check: func(t *testing.T, h *harness, result ExecutionResult, err error) {
				expectFailed("snapshot.created mirror debian "+snapshotName(debianMirror, domain.OriginScheduled, testNow)+" failed")(t, h, result, err)
				if record := h.lastSaved().Actions[domain.ActionKey{Resource: debianMirror, Field: "snapshot_schedule"}]; !record.LastSuccess.Equal(hours(1)) {
					t.Errorf("a failed snapshot schedule is recorded: %+v", record)
				}
			},
		},
		{
			name: "mirror packages unreadable before the update",
			before: func(h *harness, _ *fakeAptly) {
				h.mirrors.EXPECT().MirrorPackageKeys(gomock.Any(), "debian").Return(nil, errRefused)
			},
			check: expectFailed("mirror.updated mirror debian failed"),
		},
		{
			name: "mirror packages unreadable after the update",
			before: func(h *harness, _ *fakeAptly) {
				h.mirrors.EXPECT().MirrorPackageKeys(gomock.Any(), "debian").Return([]string{"Pamd64 base 1.0 aaaa"}, nil)
				h.mirrors.EXPECT().MirrorPackageKeys(gomock.Any(), "debian").Return(nil, errRefused)
			},
			after: func(h *harness, _ *fakeAptly) {
				h.mirrors.EXPECT().UpdateMirror(gomock.Any(), gomock.Any()).Return(nil)
			},
			check: func(t *testing.T, _ *harness, result ExecutionResult, err error) {
				checkChanges(t, result.Changes, "mirror.updated mirror debian")
				if err != nil || result.Changes[0].Packages != nil {
					t.Fatalf("got %v, %+v", err, result.Changes[0])
				}
			},
		},
		{
			name: "mirror packages unavailable after the update",
			before: func(h *harness, _ *fakeAptly) {
				h.mirrors.EXPECT().MirrorPackageKeys(gomock.Any(), "debian").Return([]string{"Pamd64 base 1.0 aaaa"}, nil)
				h.mirrors.EXPECT().MirrorPackageKeys(gomock.Any(), "debian").Return(nil, errUnavailable)
			},
			after: func(h *harness, _ *fakeAptly) {
				h.mirrors.EXPECT().UpdateMirror(gomock.Any(), gomock.Any()).Return(nil)
			},
			check: expectAborted,
		},
		{
			name:  "mirror creation refused",
			state: notDue,
			aptly: func(f *fakeAptly) { f.mirrors = nil },
			after: func(h *harness, _ *fakeAptly) {
				h.mirrors.EXPECT().CreateMirror(gomock.Any(), gomock.Any()).Return(errRefused)
			},
			check: func(t *testing.T, h *harness, result ExecutionResult, err error) {
				expectFailed("mirror.created mirror debian failed")(t, h, result, err)
				if len(result.Blocked) != 2 {
					t.Errorf("blocked: %+v", result.Blocked)
				}
			},
		},
		{
			name:  "local repo creation refused",
			state: notDue,
			aptly: func(f *fakeAptly) { f.localRepos = nil },
			after: func(h *harness, _ *fakeAptly) {
				h.localRepos.EXPECT().CreateLocalRepo(gomock.Any(), gomock.Any()).Return(errRefused)
			},
			check: expectFailed("local_repo.created local_repo internal failed"),
		},
		{
			name:      "package removal refused",
			configure: func(c *domain.Configuration) { c.Resources.LocalRepos[0].MaintainSyncWithFolder = true },
			state:     notDue,
			aptly:     func(f *fakeAptly) { f.directories["/srv/internal"] = nil },
			after: func(h *harness, _ *fakeAptly) {
				h.localRepos.EXPECT().RemovePackages(gomock.Any(), "internal", []string{helloPackage.Key}).Return(errRefused)
			},
			check: expectFailed("local_repo.updated local_repo internal failed"),
		},
		{
			name:  "local repo packages unreadable",
			state: notDue,
			before: func(h *harness, _ *fakeAptly) {
				h.localRepos.EXPECT().LocalRepoPackages(gomock.Any(), "internal").Return(nil, errRefused)
			},
			check: expectFailed("local_repo.updated local_repo internal failed"),
		},
		{
			name:  "missing packages warned",
			state: notDue,
			aptly: func(f *fakeAptly) { f.directories["/srv/internal"] = nil },
			check: func(t *testing.T, _ *harness, result ExecutionResult, err error) {
				if err != nil || len(result.MissingPackages) != 1 || result.MissingPackages[0].Packages[0].Key != helloPackage.Key {
					t.Fatalf("got %v, missing %+v", err, result.MissingPackages)
				}
			},
		},
		{
			name:  "verification key refused",
			state: notDue,
			aptly: func(f *fakeAptly) { f.keys = nil },
			after: func(h *harness, _ *fakeAptly) {
				h.keys.EXPECT().AddVerificationKey(gomock.Any(), gomock.Any()).Return(errRefused)
			},
			check: expectFailed("verification_key.added verification_key debian failed"),
		},
		{
			name:  "verification key unavailable",
			state: notDue,
			aptly: func(f *fakeAptly) { f.keys = nil },
			after: func(h *harness, _ *fakeAptly) {
				h.keys.EXPECT().AddVerificationKey(gomock.Any(), gomock.Any()).Return(errUnavailable)
			},
			check: expectAborted,
		},
		{
			name: "aptly resources refused",
			before: func(h *harness, _ *fakeAptly) {
				h.localRepos.EXPECT().ListLocalRepos(gomock.Any()).Return(nil, errRefused)
			},
			check: func(t *testing.T, _ *harness, result ExecutionResult, err error) {
				if !errors.Is(err, errRefused) || result.Aborted {
					t.Fatalf("got %v, aborted %v", err, result.Aborted)
				}
			},
		},
		{
			name: "publications unavailable",
			before: func(h *harness, _ *fakeAptly) {
				h.publications.EXPECT().ListPublications(gomock.Any()).Return(nil, errUnavailable)
			},
			check: expectAborted,
		},
		{
			name: "verification keys unavailable",
			before: func(h *harness, _ *fakeAptly) {
				h.keys.EXPECT().ListVerificationKeys(gomock.Any()).Return(nil, errUnavailable)
			},
			check: expectAborted,
		},
		{
			name: "snapshots unavailable",
			before: func(h *harness, _ *fakeAptly) {
				h.snapshots.EXPECT().ListSnapshots(gomock.Any()).Return(nil, errUnavailable)
			},
			check: expectAborted,
		},
		{
			name: "state saves fail",
			before: func(h *harness, _ *fakeAptly) {
				h.state.EXPECT().LoadState(gomock.Any()).Return(steadyState(h.configuration, hours(1)), nil)
				h.state.EXPECT().SaveState(gomock.Any(), gomock.Any()).Return(errors.New("disk full")).Times(2)
			},
			after: func(h *harness, _ *fakeAptly) {
				h.mirrors.EXPECT().UpdateMirror(gomock.Any(), gomock.Any()).Return(nil)
			},
			check: func(t *testing.T, _ *harness, result ExecutionResult, err error) {
				if err != nil || len(result.Errors) != 2 {
					t.Fatalf("got %v, errors %v", err, result.Errors)
				}
			},
		},
		{
			name: "timer cannot be updated",
			before: func(h *harness, _ *fakeAptly) {
				h.timer.EXPECT().Update(gomock.Any(), gomock.Any()).Return(domain.TimerUpdate(""), errors.New("permission denied"))
			},
			state: notDue,
			check: func(t *testing.T, _ *harness, result ExecutionResult, err error) {
				if err != nil || len(result.Errors) != 1 || !result.Failed() {
					t.Fatalf("got %v, errors %v", err, result.Errors)
				}
			},
		},
		{
			name:  "end of the execution fails",
			state: notDue,
			before: func(h *harness, _ *fakeAptly) {
				h.notifier.EXPECT().Wait(gomock.Any()).Return(context.DeadlineExceeded)
			},
			after: func(h *harness, f *fakeAptly) {
				newer := domain.PackageFile{Path: "/srv/internal/hello_2.0_amd64.deb", Name: "hello", Version: "2.0", Architecture: "amd64", SHA256: "9999"}
				f.directories["/srv/internal"] = []domain.PackageFile{helloFile, newer}
				h.localRepos.EXPECT().AddPackageFiles(gomock.Any(), "internal", gomock.Any()).Return(errRefused)
				h.localRepos.EXPECT().RemoveUploadDirectory(gomock.Any()).Return(errRefused)
			},
			check: func(t *testing.T, _ *harness, result ExecutionResult, err error) {
				if err != nil || len(result.Errors) != 1 {
					t.Fatalf("got %v, errors %v", err, result.Errors)
				}
			},
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, s.run)
	}
}

// expectFailedOrNot checks that the execution ended without error and
// without changes, failed or not as given.
//
// This function was written by an AI agent (Claude).
func expectFailedOrNot(failed bool) func(*testing.T, *harness, ExecutionResult, error) {
	return func(t *testing.T, _ *harness, result ExecutionResult, err error) {
		t.Helper()
		if err != nil || result.Failed() != failed || len(result.Changes) != 0 {
			t.Fatalf("got %v, %+v", err, result)
		}
	}
}

// TestMaintainStateStateFile checks that state maintain stops, without
// touching aptly, when the state file cannot be loaded or when the first
// actions seen cannot be recorded in it (decision 0007).
//
// This test was written by an AI agent (Claude).
func TestMaintainStateStateFile(t *testing.T) {
	broken := errors.New("invalid character in the state file")
	for name, setup := range map[string]func(*harness){
		"load": func(h *harness) { h.state.EXPECT().LoadState(gomock.Any()).Return(domain.State{}, broken) },
		"save": func(h *harness) {
			h.state.EXPECT().LoadState(gomock.Any()).Return(domain.State{}, nil)
			h.state.EXPECT().SaveState(gomock.Any(), gomock.Any()).Return(broken)
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, testConfiguration())
			h.allowLock()
			setup(h)
			if _, err := h.app().MaintainState(t.Context(), false); !errors.Is(err, broken) {
				t.Fatalf("got %v, want %v", err, broken)
			}
		})
	}
}

// TestRemoveUnmanagedMirror checks that a mirror missing from the
// configuration that the user accepts to remove is removed, and that an
// aptly that is not available while removing a resource aborts the
// execution.
//
// This test was written by an AI agent (Claude).
func TestRemoveUnmanagedMirror(t *testing.T) {
	for name, removal := range map[string]error{"removed": nil, "unavailable": errUnavailable} {
		t.Run(name, func(t *testing.T) {
			configuration := testConfiguration()
			h := newHarness(t, configuration)
			h.interactive()
			h.allowLock()
			h.allowState(notDue(configuration))
			h.allowTimer()
			h.allowNotify()
			h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil).AnyTimes()
			f := steadyAptly()
			f.mirrors = append(f.mirrors, domain.AptlyMirror{Name: "old"})
			h.serve(f)
			h.terminal.EXPECT().Confirm(gomock.Any(), gomock.Any()).Return(true, nil)
			h.mirrors.EXPECT().DeleteMirror(gomock.Any(), "old").Return(removal)
			if removal == nil {
				h.database.EXPECT().CleanupDatabase(gomock.Any()).Return(nil)
			}

			result, err := h.app().MaintainState(t.Context(), false)
			if !errors.Is(err, removal) {
				t.Fatalf("got %v, want %v", err, removal)
			}
			if removal == nil {
				checkChanges(t, result.Changes, "mirror.removed mirror old")
			}
		})
	}
}

// TestErrorMessages checks the messages of the errors of local repos: every
// file that cannot be read, and every conflict, with the package or the
// other file it conflicts with.
//
// This test was written by an AI agent (Claude).
func TestErrorMessages(t *testing.T) {
	unreadable := &UnreadablePackageFilesError{Files: []domain.PackageFileError{{Path: "a.deb", Err: errors.New("truncated")}, {Path: "b.deb", Err: errors.New("no control")}}}
	if got := unreadable.Error(); got != "files cannot be read as packages: a.deb: truncated; b.deb: no control" {
		t.Errorf("unreadable files: %s", got)
	}
	other := domain.PackageFile{Path: "c.deb"}
	conflicts := &PackageConflictsError{Conflicts: []domain.PackageConflict{
		{File: helloFile, InRepo: &helloPackage}, {File: helloFile, OtherFile: &other},
	}}
	if got := conflicts.Error(); !strings.Contains(got, "conflicts with a package of the local repo") || !strings.Contains(got, "conflicts with c.deb") {
		t.Errorf("conflicts: %s", got)
	}
}

// TestReleaseLockFails checks that a lock that cannot be released is logged
// as an error, since the operating system releases it anyway (REQ-095).
//
// This test was written by an AI agent (Claude).
func TestReleaseLockFails(t *testing.T) {
	ctx, logs := captureLogs(t)
	h := newHarness(t, testConfiguration())
	h.lock.EXPECT().Release(gomock.Any()).Return(errors.New("bad file descriptor"))
	h.app().releaseLock(ctx, h.lock)
	if !containsAll(logs.String(), `"level":"ERROR","msg":"lock cannot be released"`, `"operation":"App.releaseLock"`) {
		t.Errorf("no error in %s", logs)
	}
}
