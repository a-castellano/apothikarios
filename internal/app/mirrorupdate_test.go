//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// newMirrorKey is the package that an update of the mirror debian brings in
// the tests of mirror update.
const newMirrorKey = "Pamd64 base 1.1 bbbb"

// mirrorUpdateKey is the entry of the state file of the update schedule of
// the mirror debian.
var mirrorUpdateKey = domain.ActionKey{Resource: debianMirror, Field: fieldUpdateSchedule}

// updating sets what an execution of mirror update that is not a dry run
// uses: the lock, the state, the webhooks and the version of aptly. It sets
// no expectation on the timer or the database cleanup, so a test fails if
// mirror update touches them.
//
// This function was written by an AI agent (Claude).
func (h *harness) updating(initial domain.State) {
	h.scheduled()
	h.allowLock()
	h.allowState(initial)
	h.allowNotify()
	h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil).AnyTimes()
}

// expectMirrorUpdate expects the mirror debian to be updated once, bringing
// the given package keys.
//
// This function was written by an AI agent (Claude).
func expectMirrorUpdate(h *harness, f *fakeAptly, keys []string) {
	h.mirrors.EXPECT().UpdateMirror(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, mirror domain.Mirror) error {
		f.mirrorKeys[mirror.Name] = keys
		return nil
	})
}

// expectSnapshot expects a snapshot to be created with the given name, and
// gives it the package keys of its resource in the fake aptly.
//
// This function was written by an AI agent (Claude).
func expectSnapshot(h *harness, f *fakeAptly, ref domain.ResourceRef, name string) {
	h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), ref, name).DoAndReturn(func(context.Context, domain.ResourceRef, string) error {
		f.snapshotKeys[name] = f.mirrorKeys[ref.Name]
		f.snapshots = append(f.snapshots, domain.Snapshot{Name: name, CreatedAt: testNow})
		return nil
	})
}

// expectMerge expects the merge trixie to be generated with the given name.
//
// This function was written by an AI agent (Claude).
func expectMerge(h *harness, f *fakeAptly, name string) {
	h.snapshots.EXPECT().MergeSnapshots(gomock.Any(), name, gomock.Any(), gomock.Any()).DoAndReturn(func(context.Context, string, []string, domain.MergeRule) error {
		f.snapshotKeys[name] = append([]string{newMirrorKey}, helloPackage.Key)
		f.snapshots = append(f.snapshots, domain.Snapshot{Name: name, CreatedAt: testNow})
		return nil
	})
}

// TestUpdateMirror checks mirror update on a mirror whose update brings a
// new package (REQ-105, REQ-106, decision 0008): the mirror is updated
// although its schedule is not due, its snapshot is taken, the merge that
// uses it is regenerated and the publication of the merge is switched to
// it, all with their webhooks. Nothing else is done: the new file in the
// directory of the local repo is not uploaded, and neither the timer nor
// the database cleanup is touched. The state file only gets the update of
// the mirror (decision 0007): the entry of a resource that is no longer in
// the configuration stays, and no last execution is written.
//
// This test was written by an AI agent (Claude).
func TestUpdateMirror(t *testing.T) {
	configuration := testConfiguration()
	h := newHarness(t, configuration)
	initial := steadyState(configuration, testNow)
	initial.Actions[mirrorUpdateKey] = domain.ActionRecord{FirstSeen: hours(100), LastSuccess: hours(2)}
	gone := domain.ActionKey{Resource: domain.ResourceRef{Kind: domain.KindMirror, Name: "gone"}, Field: fieldUpdateSchedule}
	initial.Actions[gone] = domain.ActionRecord{FirstSeen: hours(100)}
	h.updating(initial)
	f := steadyAptly()
	f.directories["/srv/internal"] = []domain.PackageFile{helloFile, toolFile}
	h.serve(f)

	mirrorSnapshot := snapshotName(debianMirror, domain.OriginManaged, testNow)
	mergeSnapshot := snapshotName(trixieMerge, domain.OriginManaged, testNow)
	expectMirrorUpdate(h, f, []string{"Pamd64 base 1.0 aaaa", newMirrorKey})
	expectSnapshot(h, f, debianMirror, mirrorSnapshot)
	expectMerge(h, f, mergeSnapshot)
	h.publications.EXPECT().SwitchPublication(gomock.Any(), gomock.Any(), gomock.Any(), map[string]string{"main": mergeSnapshot}).Return(nil)

	result, err := h.app().UpdateMirror(t.Context(), "debian", false)
	if err != nil || result.Failed() {
		t.Fatalf("updating: %v, %+v", err, result)
	}
	want := []string{
		"mirror.updated mirror debian",
		"snapshot.created mirror debian " + mirrorSnapshot,
		"merge.created merge trixie " + mergeSnapshot,
		"publication.updated publication trixie",
	}
	checkChanges(t, result.Changes, want...)
	checkChanges(t, h.notified, want...)
	if diff := result.Changes[0].Packages; diff == nil || len(diff.Added) != 1 || diff.Added[0].Key != newMirrorKey {
		t.Errorf("packages of the update: %+v", diff)
	}
	if result.Changes[1].Origin != domain.OriginManaged {
		t.Errorf("origin of the snapshot: %s", result.Changes[1].Origin)
	}

	saved := h.lastSaved()
	if record := saved.Actions[mirrorUpdateKey]; !record.LastSuccess.Equal(testNow) || !record.FirstSeen.Equal(hours(100)) {
		t.Errorf("update of the mirror: %+v", record)
	}
	if _, found := saved.Actions[gone]; !found {
		t.Error("the entry of a resource missing from the configuration was removed")
	}
	if saved.LastExecution != nil {
		t.Errorf("last execution written: %+v", saved.LastExecution)
	}
	for key, record := range initial.Actions {
		if key != mirrorUpdateKey && saved.Actions[key] != record {
			t.Errorf("%s changed: %+v, was %+v", key, saved.Actions[key], record)
		}
	}
}

// TestUpdateMirrorWithoutChanges checks mirror update on a mirror whose
// update brings nothing: the update is recorded, but no snapshot is taken,
// since its packages are those of its latest snapshot (REQ-046), and the
// merge and the publication stay as they are.
//
// This test was written by an AI agent (Claude).
func TestUpdateMirrorWithoutChanges(t *testing.T) {
	configuration := testConfiguration()
	h := newHarness(t, configuration)
	h.updating(steadyState(configuration, hours(2)))
	f := steadyAptly()
	h.serve(f)
	expectMirrorUpdate(h, f, []string{"Pamd64 base 1.0 aaaa"})

	result, err := h.app().UpdateMirror(t.Context(), "debian", false)
	if err != nil || result.Failed() {
		t.Fatalf("updating: %v, %+v", err, result)
	}
	checkChanges(t, result.Changes, "mirror.updated mirror debian")
	if record := h.lastSaved().Actions[mirrorUpdateKey]; !record.LastSuccess.Equal(testNow) {
		t.Errorf("update of the mirror: %+v", record)
	}
}

// TestUpdateMirrorCreates checks that mirror update creates what aptly does
// not have yet (REQ-105, REQ-106): the verification key that the mirror
// needs, the mirror, before it is updated, and the publication of its
// chain, once its merge has a snapshot. A mirror that the state file does
// not know yet gets its first sighting at the moment of the update, so its
// schedule goes on from its next occurrence (decision 0007).
//
// This test was written by an AI agent (Claude).
func TestUpdateMirrorCreates(t *testing.T) {
	configuration := testConfiguration()
	configuration.Resources.Mirrors[0].VerifySignatures = true
	h := newHarness(t, configuration)
	h.updating(domain.State{})
	f := steadyAptly()
	f.mirrors = nil
	f.keys = nil
	f.publications = nil
	f.snapshots = f.snapshots[1:2]
	delete(f.mirrorKeys, "debian")
	h.serve(f)

	mirrorSnapshot := snapshotName(debianMirror, domain.OriginManaged, testNow)
	mergeSnapshot := snapshotName(trixieMerge, domain.OriginManaged, testNow)
	h.keys.EXPECT().AddVerificationKey(gomock.Any(), configuration.GPG.Verification.Keys[0]).Return(nil)
	h.mirrors.EXPECT().CreateMirror(gomock.Any(), configuration.Resources.Mirrors[0]).Return(nil)
	expectMirrorUpdate(h, f, []string{newMirrorKey})
	expectSnapshot(h, f, debianMirror, mirrorSnapshot)
	expectMerge(h, f, mergeSnapshot)
	h.publications.EXPECT().CreatePublication(gomock.Any(), gomock.Any(), gomock.Any(), map[string]string{"main": mergeSnapshot}).Return(nil)

	result, err := h.app().UpdateMirror(t.Context(), "debian", false)
	if err != nil || result.Failed() {
		t.Fatalf("updating: %v, %+v", err, result)
	}
	checkChanges(t, result.Changes,
		"verification_key.added verification_key debian",
		"mirror.created mirror debian",
		"mirror.updated mirror debian",
		"snapshot.created mirror debian "+mirrorSnapshot,
		"merge.created merge trixie "+mergeSnapshot,
		"publication.created publication trixie",
	)
	if got := result.ToCreate; len(got) != 2 || got[0] != debianMirror || got[1] != trixiePub {
		t.Errorf("to create: %v", got)
	}
	record := h.lastSaved().Actions[mirrorUpdateKey]
	if !record.FirstSeen.Equal(testNow) || !record.LastSuccess.Equal(testNow) {
		t.Errorf("update of the mirror: %+v", record)
	}
}

// TestUpdateMirrorOutsideChain checks that mirror update leaves alone what
// is not in the chain of the mirror: a local repo that aptly does not have
// is neither created nor reported, and a verification key that aptly does
// not have is not added when the mirror already exists.
//
// This test was written by an AI agent (Claude).
func TestUpdateMirrorOutsideChain(t *testing.T) {
	configuration := testConfiguration()
	configuration.Resources.Mirrors[0].VerifySignatures = true
	configuration.Resources.LocalRepos = append(configuration.Resources.LocalRepos,
		domain.LocalRepo{Name: "extra", PackagesFolder: "/srv/extra"})
	h := newHarness(t, configuration)
	h.updating(steadyState(configuration, testNow))
	f := steadyAptly()
	f.keys = nil
	h.serve(f)
	expectMirrorUpdate(h, f, []string{"Pamd64 base 1.0 aaaa"})

	result, err := h.app().UpdateMirror(t.Context(), "debian", false)
	if err != nil || result.Failed() {
		t.Fatalf("updating: %v, %+v", err, result)
	}
	checkChanges(t, result.Changes, "mirror.updated mirror debian")
	if len(result.ToCreate) != 0 {
		t.Errorf("to create: %v", result.ToCreate)
	}
}

// TestUpdateMirrorScheduled checks that the snapshots and publications of
// the chain that follow a schedule wait for it, even when it is due: only
// state maintain runs scheduled actions (REQ-106, decision 0008).
//
// This test was written by an AI agent (Claude).
func TestUpdateMirrorScheduled(t *testing.T) {
	t.Run("snapshot on a schedule", func(t *testing.T) {
		configuration := testConfiguration()
		configuration.Resources.Mirrors[0].Snapshots = domain.SnapshotPolicy{Trigger: domain.SnapshotOnSchedule, Schedule: every()}
		h := newHarness(t, configuration)
		h.updating(steadyState(configuration, hours(2)))
		f := steadyAptly()
		h.serve(f)
		expectMirrorUpdate(h, f, []string{"Pamd64 base 1.0 aaaa", newMirrorKey})

		result, err := h.app().UpdateMirror(t.Context(), "debian", false)
		if err != nil || result.Failed() {
			t.Fatalf("updating: %v, %+v", err, result)
		}
		checkChanges(t, result.Changes, "mirror.updated mirror debian")
	})

	t.Run("publication on a schedule", func(t *testing.T) {
		configuration := testConfiguration()
		configuration.Resources.Publications[0].Update = domain.UpdatePolicy{Trigger: domain.UpdateOnSchedule, Schedule: every()}
		h := newHarness(t, configuration)
		h.updating(steadyState(configuration, hours(2)))
		f := steadyAptly()
		h.serve(f)
		mirrorSnapshot := snapshotName(debianMirror, domain.OriginManaged, testNow)
		mergeSnapshot := snapshotName(trixieMerge, domain.OriginManaged, testNow)
		expectMirrorUpdate(h, f, []string{"Pamd64 base 1.0 aaaa", newMirrorKey})
		expectSnapshot(h, f, debianMirror, mirrorSnapshot)
		expectMerge(h, f, mergeSnapshot)

		result, err := h.app().UpdateMirror(t.Context(), "debian", false)
		if err != nil || result.Failed() {
			t.Fatalf("updating: %v, %+v", err, result)
		}
		checkChanges(t, result.Changes,
			"mirror.updated mirror debian",
			"snapshot.created mirror debian "+mirrorSnapshot,
			"merge.created merge trixie "+mergeSnapshot,
		)
	})
}

// TestUpdateMirrorFailures checks the failure policy of mirror update
// (REQ-098, REQ-099): a mirror that differs from aptly, or whose update
// aptly refuses, is a failed resource that blocks its merge and its
// publication, and its update is not recorded in the state file (REQ-100);
// an aptly that is not available aborts the command.
//
// This test was written by an AI agent (Claude).
func TestUpdateMirrorFailures(t *testing.T) {
	t.Run("differs from aptly", func(t *testing.T) {
		configuration := testConfiguration()
		h := newHarness(t, configuration)
		h.updating(steadyState(configuration, hours(2)))
		f := steadyAptly()
		f.mirrors[0].ArchiveURL = "http://ftp.debian.org/debian"
		h.serve(f)

		result, err := h.app().UpdateMirror(t.Context(), "debian", false)
		if err != nil || !result.Failed() {
			t.Fatalf("got %v, failed %v", err, result.Failed())
		}
		checkChanges(t, result.Changes)
		if len(result.Discrepancies) != 1 || len(result.Blocked) != 2 {
			t.Errorf("discrepancies %v, blocked %v", result.Discrepancies, result.Blocked)
		}
		if len(h.saved) != 0 {
			t.Errorf("state saved: %+v", h.saved)
		}
	})

	t.Run("refused", func(t *testing.T) {
		configuration := testConfiguration()
		h := newHarness(t, configuration)
		h.updating(steadyState(configuration, hours(2)))
		h.serve(steadyAptly())
		h.mirrors.EXPECT().UpdateMirror(gomock.Any(), gomock.Any()).Return(errRefused)

		result, err := h.app().UpdateMirror(t.Context(), "debian", false)
		if err != nil || !result.Failed() {
			t.Fatalf("got %v, failed %v", err, result.Failed())
		}
		checkChanges(t, result.Changes, "mirror.updated mirror debian failed")
		checkChanges(t, h.notified, "mirror.updated mirror debian failed")
		if len(result.Blocked) != 2 {
			t.Errorf("blocked: %v", result.Blocked)
		}
		if len(h.saved) != 0 {
			t.Errorf("state saved: %+v", h.saved)
		}
	})

	t.Run("unavailable", func(t *testing.T) {
		configuration := testConfiguration()
		h := newHarness(t, configuration)
		h.updating(steadyState(configuration, hours(2)))
		h.serve(steadyAptly())
		h.mirrors.EXPECT().UpdateMirror(gomock.Any(), gomock.Any()).Return(errUnavailable)

		result, err := h.app().UpdateMirror(t.Context(), "debian", false)
		if !errors.Is(err, domain.ErrAptlyUnavailable) || !result.Aborted {
			t.Fatalf("got %v, aborted %v", err, result.Aborted)
		}
		checkChanges(t, h.notified, "execution.aborted failed")
	})
}

// TestUpdateMirrorCases checks the other cases of mirror update: a mirror
// that is not in the configuration, or a local repo, is an error before the
// lock is taken, which the lock mock, without expectations, checks; a
// mirror without an update schedule is updated, but nothing is written in
// the state file (decision 0007); and a state file that cannot be read stops
// the command before aptly is changed.
//
// This test was written by an AI agent (Claude).
func TestUpdateMirrorCases(t *testing.T) {
	t.Run("not in the configuration", func(t *testing.T) {
		h := newHarness(t, testConfiguration())
		for _, name := range []string{"unknown", "internal"} {
			if _, err := h.app().UpdateMirror(t.Context(), name, false); !errors.Is(err, ErrResourceNotFound) {
				t.Errorf("%s: got %v, want ErrResourceNotFound", name, err)
			}
		}
	})

	t.Run("without update schedule", func(t *testing.T) {
		configuration := testConfiguration()
		configuration.Resources.Mirrors[0].UpdateSchedule = nil
		h := newHarness(t, configuration)
		h.updating(steadyState(configuration, hours(2)))
		f := steadyAptly()
		h.serve(f)
		expectMirrorUpdate(h, f, []string{"Pamd64 base 1.0 aaaa"})

		result, err := h.app().UpdateMirror(t.Context(), "debian", false)
		if err != nil || result.Failed() {
			t.Fatalf("updating: %v, %+v", err, result)
		}
		checkChanges(t, result.Changes, "mirror.updated mirror debian")
		if len(h.saved) != 0 {
			t.Errorf("state saved: %+v", h.saved)
		}
	})

	t.Run("unreadable state file", func(t *testing.T) {
		h := newHarness(t, testConfiguration())
		h.scheduled()
		h.allowLock()
		h.allowNotify()
		h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
		h.serve(steadyAptly())
		broken := errors.New("invalid state file")
		h.state.EXPECT().LoadState(gomock.Any()).Return(domain.State{}, broken)

		result, err := h.app().UpdateMirror(t.Context(), "debian", false)
		if !errors.Is(err, broken) {
			t.Fatalf("got %v, want %v", err, broken)
		}
		checkChanges(t, result.Changes)
	})
}

// TestUpdateMirrorDryRun checks a dry run of mirror update (REQ-103): it
// takes no lock, changes nothing in aptly, saves no state file and sends no
// webhook, and reports that the mirror would be created and updated. What
// the update would bring cannot be known without running it, so no
// snapshot is reported.
//
// This test was written by an AI agent (Claude).
func TestUpdateMirrorDryRun(t *testing.T) {
	configuration := testConfiguration()
	h := newHarness(t, configuration)
	h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
	h.state.EXPECT().LoadState(gomock.Any()).Return(steadyState(configuration, hours(2)), nil)
	f := steadyAptly()
	f.mirrors = nil
	f.snapshots = f.snapshots[1:]
	h.serve(f)

	result, err := h.app().UpdateMirror(t.Context(), "debian", true)
	if err != nil || !result.DryRun {
		t.Fatalf("got %v, dry run %v", err, result.DryRun)
	}
	checkChanges(t, result.Changes, "mirror.created mirror debian", "mirror.updated mirror debian")
}
