//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// The resources of aptly missing from the configuration of the removal
// tests, and their snapshots.
var (
	// oldMirror is a mirror missing from the configuration.
	oldMirror = domain.ResourceRef{Kind: domain.KindMirror, Name: "old"}
	// oldRepo is a local repo missing from the configuration.
	oldRepo = domain.ResourceRef{Kind: domain.KindLocalRepo, Name: "old-repo"}
	// oldMerge is a merge missing from the configuration.
	oldMerge = domain.ResourceRef{Kind: domain.KindMerge, Name: "old-merge"}
	// oldPublication is a publication of aptly missing from the
	// configuration, which had the name oldpub in it.
	oldPublication = domain.PublicationKey{Prefix: "old", Distribution: "stable"}
	// oldMirrorFirst and oldMirrorSecond are the snapshots of oldMirror;
	// the second is published by oldPublication.
	oldMirrorFirst  = snapshotName(oldMirror, domain.OriginManaged, hours(30))
	oldMirrorSecond = snapshotName(oldMirror, domain.OriginManaged, hours(20))
	// oldRepoSnapshot is the snapshot of oldRepo.
	oldRepoSnapshot = snapshotName(oldRepo, domain.OriginScheduled, hours(25))
	// oldMergeSnapshot is the snapshot of oldMerge.
	oldMergeSnapshot = snapshotName(oldMerge, domain.OriginManaged, hours(15))
	// oldComponentUnpublished and oldComponentPublished are the merges
	// generated for the component main of oldPublication; the second is
	// published.
	oldComponentUnpublished = domain.NewSnapshotName(domain.ComponentOwner("oldpub", "main"), domain.OriginManaged, hours(40)).String()
	oldComponentPublished   = domain.NewSnapshotName(domain.ComponentOwner("oldpub", "main"), domain.OriginManaged, hours(10)).String()
)

// missingResourcesAptly returns the steady aptly of the tests with a mirror, a
// local repo, a merge and a publication missing from the configuration,
// each with its snapshots. The publication publishes the merge of its
// component and the second snapshot of the mirror.
//
// This function was written by an AI agent (Claude).
func missingResourcesAptly() *fakeAptly {
	f := steadyAptly()
	f.mirrors = append(f.mirrors, domain.AptlyMirror{Name: oldMirror.Name})
	f.localRepos = append(f.localRepos, domain.AptlyLocalRepo{Name: oldRepo.Name})
	f.publications = append(f.publications, domain.AptlyPublication{Prefix: oldPublication.Prefix, Distribution: oldPublication.Distribution,
		SourceKind: "snapshot", Sources: map[string]string{"main": oldComponentPublished, "extra": oldMirrorSecond}})
	f.snapshots = append(f.snapshots,
		domain.Snapshot{Name: oldMirrorFirst, CreatedAt: hours(30)},
		domain.Snapshot{Name: oldMirrorSecond, CreatedAt: hours(20)},
		domain.Snapshot{Name: oldRepoSnapshot, CreatedAt: hours(25)},
		domain.Snapshot{Name: oldMergeSnapshot, CreatedAt: hours(15)},
		domain.Snapshot{Name: oldComponentUnpublished, CreatedAt: hours(40)},
		domain.Snapshot{Name: oldComponentPublished, CreatedAt: hours(10)},
	)
	return f
}

// removing sets an execution of state maintain in a terminal, whose user
// answers each question with the answer given for the resource named in
// it, and records the questions asked.
//
// This function was written by an AI agent (Claude).
func (h *harness) removing(configuration domain.Configuration, answers map[string]bool, questions *[]string) {
	h.interactive()
	h.allowLock()
	h.allowState(notDue(configuration))
	h.allowTimer()
	h.allowNotify()
	h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil).AnyTimes()
	h.terminal.EXPECT().Confirm(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, question string) (bool, error) {
		*questions = append(*questions, question)
		resource, _, _ := strings.Cut(question, " is in aptly")
		return answers[resource], nil
	}).AnyTimes()
}

// TestRemoveUnmanagedWithSnapshots checks REQ-107 and decision 0008: when
// the user accepts removing every resource missing from the configuration,
// the questions come for the publication, then the merge, then the local
// repo and the mirror. The publication is removed and then the merges of its
// components; the snapshots of the merge; the snapshots of the local repo
// and the mirror, by force, and then the resource. The second snapshot of
// the mirror was published by the removed publication, so it can be
// removed. Each removal has its webhook, and the database is cleaned up
// once.
//
// This test was written by an AI agent (Claude).
func TestRemoveUnmanagedWithSnapshots(t *testing.T) {
	configuration := testConfiguration()
	h := newHarness(t, configuration)
	var questions []string
	h.removing(configuration, map[string]bool{
		"publication old/stable": true, "merge old-merge": true, "local repo old-repo": true, "mirror old": true,
	}, &questions)
	h.serve(missingResourcesAptly())
	gomock.InOrder(
		h.publications.EXPECT().DeletePublication(gomock.Any(), oldPublication).Return(nil),
		h.snapshots.EXPECT().ForceDeleteSnapshot(gomock.Any(), oldComponentUnpublished).Return(nil),
		h.snapshots.EXPECT().ForceDeleteSnapshot(gomock.Any(), oldComponentPublished).Return(nil),
		h.snapshots.EXPECT().ForceDeleteSnapshot(gomock.Any(), oldMergeSnapshot).Return(nil),
		h.snapshots.EXPECT().ForceDeleteSnapshot(gomock.Any(), oldRepoSnapshot).Return(nil),
		h.localRepos.EXPECT().DeleteLocalRepo(gomock.Any(), oldRepo.Name).Return(nil),
		h.snapshots.EXPECT().ForceDeleteSnapshot(gomock.Any(), oldMirrorFirst).Return(nil),
		h.snapshots.EXPECT().ForceDeleteSnapshot(gomock.Any(), oldMirrorSecond).Return(nil),
		h.mirrors.EXPECT().DeleteMirror(gomock.Any(), oldMirror.Name).Return(nil),
		h.database.EXPECT().CleanupDatabase(gomock.Any()).Return(nil),
	)

	result, err := h.app().MaintainState(t.Context(), false)
	if err != nil || result.Failed() {
		t.Fatalf("maintaining: %v, %+v", err, result)
	}
	wantQuestions := []string{"publication old/stable", "merge old-merge", "local repo old-repo", "mirror old"}
	if len(questions) != len(wantQuestions) {
		t.Fatalf("questions %q, want them about %q", questions, wantQuestions)
	}
	for i, question := range questions {
		if !strings.HasPrefix(question, wantQuestions[i]+" is in aptly but not in the configuration") {
			t.Fatalf("questions %q, want them about %q", questions, wantQuestions)
		}
	}
	if questions[3] != "mirror old is in aptly but not in the configuration, with 2 snapshots. Remove it?" ||
		questions[1] != "merge old-merge is in aptly but not in the configuration, with 1 snapshot. Remove it?" {
		t.Errorf("questions: %q", questions)
	}
	want := []string{
		"publication.removed publication old/stable",
		"snapshot.removed publication old/stable " + oldComponentUnpublished,
		"snapshot.removed publication old/stable " + oldComponentPublished,
		"snapshot.removed merge old-merge " + oldMergeSnapshot,
		"snapshot.removed local_repo old-repo " + oldRepoSnapshot,
		"local_repo.removed local_repo old-repo",
		"snapshot.removed mirror old " + oldMirrorFirst,
		"snapshot.removed mirror old " + oldMirrorSecond,
		"mirror.removed mirror old",
	}
	checkChanges(t, result.Changes, want...)
	checkChanges(t, h.notified, want...)
	if len(result.Unmanaged) != 0 || !result.DatabaseCleaned {
		t.Errorf("unmanaged %+v, database cleaned %v", result.Unmanaged, result.DatabaseCleaned)
	}
}

// TestRemoveUnmanagedPublishedSnapshot checks decision 0008: the user
// keeps the publication missing from the configuration, which publishes a
// snapshot of the mirror, and accepts removing the mirror. Nothing of the
// mirror is removed: the failure names the publication, both resources stay
// reported, the database is not cleaned up, and the execution fails, which
// is exit code 2.
//
// This test was written by an AI agent (Claude).
func TestRemoveUnmanagedPublishedSnapshot(t *testing.T) {
	configuration := testConfiguration()
	h := newHarness(t, configuration)
	var questions []string
	h.removing(configuration, map[string]bool{"mirror old": true}, &questions)
	h.serve(missingResourcesAptly())

	result, err := h.app().MaintainState(t.Context(), false)
	if err != nil || !result.Failed() {
		t.Fatalf("got %v, failed %v", err, result.Failed())
	}
	checkChanges(t, result.Changes, "snapshot.removed mirror old "+oldMirrorSecond+" failed")
	if failure := result.Changes[0].Err; !errors.Is(failure, ErrSnapshotPublished) || failure.Error() != "snapshot is still published by publication old/stable" {
		t.Errorf("failure: %v", failure)
	}
	if !slices.ContainsFunc(result.Unmanaged, func(r domain.UnmanagedResource) bool { return r.Kind == domain.KindMirror && r.Name == oldMirror.Name }) ||
		!slices.ContainsFunc(result.Unmanaged, func(r domain.UnmanagedResource) bool { return r.Kind == domain.KindPublication }) {
		t.Errorf("unmanaged: %+v", result.Unmanaged)
	}
	if result.DatabaseCleaned {
		t.Error("the database was cleaned up")
	}
}

// TestRemoveUnmanagedFailures checks a removal that fails halfway: a
// snapshot that aptly refuses to remove leaves the mirror and its other
// snapshots in aptly, reported, and fails the execution; the database is
// cleaned up, since a snapshot was removed. An aptly that is not available
// aborts the execution.
//
// This test was written by an AI agent (Claude).
func TestRemoveUnmanagedFailures(t *testing.T) {
	configuration := testConfiguration()
	mirrorOnly := func() *fakeAptly {
		f := steadyAptly()
		f.mirrors = append(f.mirrors, domain.AptlyMirror{Name: oldMirror.Name})
		f.snapshots = append(f.snapshots, domain.Snapshot{Name: oldMirrorFirst, CreatedAt: hours(30)}, domain.Snapshot{Name: oldMirrorSecond, CreatedAt: hours(20)})
		return f
	}

	t.Run("refused", func(t *testing.T) {
		h := newHarness(t, configuration)
		var questions []string
		h.removing(configuration, map[string]bool{"mirror old": true}, &questions)
		h.serve(mirrorOnly())
		gomock.InOrder(
			h.snapshots.EXPECT().ForceDeleteSnapshot(gomock.Any(), oldMirrorFirst).Return(nil),
			h.snapshots.EXPECT().ForceDeleteSnapshot(gomock.Any(), oldMirrorSecond).Return(errRefused),
			h.database.EXPECT().CleanupDatabase(gomock.Any()).Return(nil),
		)

		result, err := h.app().MaintainState(t.Context(), false)
		if err != nil || !result.Failed() {
			t.Fatalf("got %v, failed %v", err, result.Failed())
		}
		checkChanges(t, result.Changes, "snapshot.removed mirror old "+oldMirrorFirst, "snapshot.removed mirror old "+oldMirrorSecond+" failed")
		if len(result.Unmanaged) != 1 || result.Unmanaged[0].Name != oldMirror.Name {
			t.Errorf("unmanaged: %+v", result.Unmanaged)
		}
	})

	t.Run("unavailable", func(t *testing.T) {
		h := newHarness(t, configuration)
		var questions []string
		h.removing(configuration, map[string]bool{"mirror old": true}, &questions)
		h.serve(mirrorOnly())
		h.snapshots.EXPECT().ForceDeleteSnapshot(gomock.Any(), oldMirrorFirst).Return(errUnavailable)

		if _, err := h.app().MaintainState(t.Context(), false); !errors.Is(err, domain.ErrAptlyUnavailable) {
			t.Fatalf("got %v, want an unavailable aptly", err)
		}
	})

	t.Run("publication unavailable", func(t *testing.T) {
		h := newHarness(t, configuration)
		var questions []string
		h.removing(configuration, map[string]bool{"publication old/stable": true}, &questions)
		h.serve(missingResourcesAptly())
		h.publications.EXPECT().DeletePublication(gomock.Any(), oldPublication).Return(errUnavailable)

		if _, err := h.app().MaintainState(t.Context(), false); !errors.Is(err, domain.ErrAptlyUnavailable) {
			t.Fatalf("got %v, want an unavailable aptly", err)
		}
	})

	t.Run("publication refused", func(t *testing.T) {
		h := newHarness(t, configuration)
		var questions []string
		h.removing(configuration, map[string]bool{"publication old/stable": true}, &questions)
		h.serve(missingResourcesAptly())
		h.publications.EXPECT().DeletePublication(gomock.Any(), oldPublication).Return(errRefused)

		result, err := h.app().MaintainState(t.Context(), false)
		if err != nil || !result.Failed() {
			t.Fatalf("got %v, failed %v", err, result.Failed())
		}
		checkChanges(t, result.Changes, "publication.removed publication old/stable failed")
	})
}

// TestRemoveUnmanagedNothingRemoved checks that nothing is removed, and the
// resources missing from the configuration are only reported with their
// snapshots, merges included, when the user declines, without a terminal,
// and in a dry run. No method that removes anything has an expectation, so
// any call to one fails the test.
//
// This test was written by an AI agent (Claude).
func TestRemoveUnmanagedNothingRemoved(t *testing.T) {
	configuration := testConfiguration()
	cases := map[string]struct {
		setup  func(h *harness)
		dryRun bool
	}{
		"declined": {setup: func(h *harness) {
			var questions []string
			h.removing(configuration, map[string]bool{}, &questions)
		}},
		"without a terminal": {setup: func(h *harness) { h.maintaining(notDue(configuration)) }},
		"dry run": {setup: func(h *harness) {
			h.reading(notDue(configuration), missingResourcesAptly())
		}, dryRun: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, configuration)
			tc.setup(h)
			h.serve(missingResourcesAptly())

			result, err := h.app().MaintainState(t.Context(), tc.dryRun)
			if err != nil || result.Failed() {
				t.Fatalf("maintaining: %v, %+v", err, result)
			}
			checkChanges(t, result.Changes)
			merge := slices.IndexFunc(result.Unmanaged, func(r domain.UnmanagedResource) bool { return r.Kind == domain.KindMerge })
			if len(result.Unmanaged) != 4 || merge < 0 || !slices.Equal(result.Unmanaged[merge].Snapshots, []string{oldMergeSnapshot}) {
				t.Errorf("unmanaged: %+v", result.Unmanaged)
			}
		})
	}
}

// TestCheckStateReportsMissingMerge checks that state check reports a merge
// missing from the configuration through its snapshots (REQ-107), and needs
// attention because of it.
//
// This test was written by an AI agent (Claude).
func TestCheckStateReportsMissingMerge(t *testing.T) {
	h := newHarness(t, testConfiguration())
	h.lock.EXPECT().Holder(gomock.Any()).Return(nil, nil)
	h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
	f := steadyAptly()
	f.snapshots = append(f.snapshots, domain.Snapshot{Name: oldMergeSnapshot, CreatedAt: hours(15)})
	h.serve(f)

	result, err := h.app().CheckState(t.Context())
	if err != nil || !result.NeedsAttention() {
		t.Fatalf("got %v, needs attention %v", err, result.NeedsAttention())
	}
	want := domain.UnmanagedResource{Kind: domain.KindMerge, Name: oldMerge.Name, Snapshots: []string{oldMergeSnapshot}, OnlySnapshots: true}
	if len(result.Unmanaged) != 1 || result.Unmanaged[0].Name != want.Name || !result.Unmanaged[0].OnlySnapshots {
		t.Errorf("unmanaged: %+v", result.Unmanaged)
	}
}
