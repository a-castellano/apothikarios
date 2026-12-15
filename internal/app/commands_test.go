//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestSyncLocalRepo checks the developer's answer on local-repo sync: it
// synchronizes the local repo one to one with its directory (REQ-040),
// uploading the new package and removing the one the directory no longer
// has, creates its snapshot (REQ-043), takes and releases the lock, and
// sends its webhooks; it touches nothing else, such as the merge and the
// publication that use the repo.
//
// This test was written by an AI agent (Claude).
func TestSyncLocalRepo(t *testing.T) {
	h := newHarness(t, testConfiguration())
	h.scheduled()
	h.allowLock()
	h.allowNotify()
	h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
	f := steadyAptly()
	gone := domain.Package{Key: "Pamd64 gone 0.1 4444", Name: "gone", Version: "0.1", Architecture: "amd64"}
	f.repoPackages["internal"] = []domain.Package{helloPackage, gone}
	f.directories["/srv/internal"] = []domain.PackageFile{helloFile, toolFile}
	h.serve(f)
	snapshot := snapshotName(internalRepo, domain.OriginManaged, testNow)
	h.localRepos.EXPECT().AddPackageFiles(gomock.Any(), "internal", []domain.PackageFile{toolFile}).Return(nil)
	h.localRepos.EXPECT().RemovePackages(gomock.Any(), "internal", []string{gone.Key}).DoAndReturn(func(context.Context, string, []string) error {
		f.repoPackages["internal"] = []domain.Package{helloPackage, {Key: "Pamd64 tool 1.0 2222"}}
		return nil
	})
	h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), internalRepo, snapshot).Return(nil)
	h.localRepos.EXPECT().RemoveUploadDirectory(gomock.Any()).Return(nil)

	result, err := h.app().SyncLocalRepo(t.Context(), "internal", false)
	if err != nil || result.Failed() {
		t.Fatalf("synchronizing: %v, %+v", err, result)
	}
	checkChanges(t, result.Changes, "local_repo.updated local_repo internal", "snapshot.created local_repo internal "+snapshot)
	checkChanges(t, h.notified, changeLines(result.Changes)...)
	diff := result.Changes[0].Packages
	if diff == nil || len(diff.Added) != 1 || diff.Added[0].Name != "tool" || len(diff.Removed) != 1 || diff.Removed[0].Key != gone.Key {
		t.Errorf("packages: %+v", diff)
	}
}

// TestSyncLocalRepoCases checks the other cases of local-repo sync: a repo
// that snapshots on a schedule gets no snapshot from it, a repo that is
// not in the configuration is an error before the lock is taken, and files
// that cannot be read or that would replace a package fail the
// synchronization without changing the repo (decision 0011).
//
// This test was written by an AI agent (Claude).
func TestSyncLocalRepoCases(t *testing.T) {
	t.Run("scheduled snapshots", func(t *testing.T) {
		configuration := testConfiguration()
		configuration.Resources.LocalRepos[0].Snapshots = domain.SnapshotPolicy{Trigger: domain.SnapshotOnSchedule, Schedule: every()}
		h := newHarness(t, configuration)
		h.scheduled()
		h.allowLock()
		h.allowNotify()
		h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
		f := steadyAptly()
		f.directories["/srv/internal"] = []domain.PackageFile{helloFile, toolFile}
		h.serve(f)
		h.localRepos.EXPECT().AddPackageFiles(gomock.Any(), "internal", []domain.PackageFile{toolFile}).Return(nil)
		h.localRepos.EXPECT().RemoveUploadDirectory(gomock.Any()).Return(nil)

		result, err := h.app().SyncLocalRepo(t.Context(), "internal", false)
		if err != nil {
			t.Fatalf("synchronizing: %v", err)
		}
		checkChanges(t, result.Changes, "local_repo.updated local_repo internal")
	})

	t.Run("not in the configuration", func(t *testing.T) {
		h := newHarness(t, testConfiguration())
		_, err := h.app().SyncLocalRepo(t.Context(), "unknown", false)
		if !errors.Is(err, ErrResourceNotFound) {
			t.Fatalf("got %v, want ErrResourceNotFound", err)
		}
	})

	conflict := domain.PackageFile{Path: "/srv/internal/other/hello.deb", Name: "hello", Version: "1.0.0", Architecture: "amd64", SHA256: "ffff"}
	for name, directory := range map[string]func(*harness){
		"unreadable files": func(h *harness) {
			h.files.EXPECT().ReadPackageFiles(gomock.Any(), "/srv/internal").Return(nil, []domain.PackageFileError{{Path: "/srv/internal/broken.deb", Err: errors.New("truncated")}}, nil)
		},
		"conflicting files": func(h *harness) {
			h.files.EXPECT().ReadPackageFiles(gomock.Any(), "/srv/internal").Return([]domain.PackageFile{helloFile, conflict}, nil, nil)
		},
		"unreadable directory": func(h *harness) {
			h.files.EXPECT().ReadPackageFiles(gomock.Any(), "/srv/internal").Return(nil, nil, errors.New("permission denied"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, testConfiguration())
			h.scheduled()
			h.allowLock()
			h.allowNotify()
			h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
			directory(h)
			h.serve(steadyAptly())

			result, err := h.app().SyncLocalRepo(t.Context(), "internal", false)
			if err != nil || !result.Failed() {
				t.Fatalf("got %v, failed %v", err, result.Failed())
			}
			checkChanges(t, result.Changes, "local_repo.updated local_repo internal failed")
		})
	}
}

// TestCreateSnapshot checks the developer's answer on snapshot create: it
// creates a custom snapshot of the mirror even though its packages did not
// change (REQ-070), takes the lock and sends its webhook, and touches
// nothing else. A resource that is not a mirror or a local repo of the
// configuration is an error, and a snapshot that aptly refuses fails the
// command.
//
// This test was written by an AI agent (Claude).
func TestCreateSnapshot(t *testing.T) {
	t.Run("created", func(t *testing.T) {
		h := newHarness(t, testConfiguration())
		h.scheduled()
		h.allowLock()
		h.allowNotify()
		h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
		h.serve(steadyAptly())
		snapshot := snapshotName(debianMirror, domain.OriginCustom, testNow)
		h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), debianMirror, snapshot).Return(nil)

		result, err := h.app().CreateSnapshot(t.Context(), domain.KindMirror, "debian", false)
		if err != nil || result.Failed() {
			t.Fatalf("creating the snapshot: %v, %+v", err, result)
		}
		checkChanges(t, result.Changes, "snapshot.created mirror debian "+snapshot)
		checkChanges(t, h.notified, "snapshot.created mirror debian "+snapshot)
		if result.Changes[0].Origin != domain.OriginCustom {
			t.Errorf("origin: %s", result.Changes[0].Origin)
		}
	})

	t.Run("refused", func(t *testing.T) {
		h := newHarness(t, testConfiguration())
		h.scheduled()
		h.allowLock()
		h.allowNotify()
		h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
		h.serve(steadyAptly())
		h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), internalRepo, gomock.Any()).Return(errRefused)

		result, err := h.app().CreateSnapshot(t.Context(), domain.KindLocalRepo, "internal", false)
		if err != nil || !result.Failed() {
			t.Fatalf("got %v, failed %v", err, result.Failed())
		}
	})

	for _, ref := range []domain.ResourceRef{trixieMerge, {Kind: domain.KindMirror, Name: "unknown"}} {
		h := newHarness(t, testConfiguration())
		if _, err := h.app().CreateSnapshot(t.Context(), ref.Kind, ref.Name, false); !errors.Is(err, ErrResourceNotFound) {
			t.Errorf("%s: got %v, want ErrResourceNotFound", ref, err)
		}
	}

	t.Run("unavailable", func(t *testing.T) {
		h := newHarness(t, testConfiguration())
		h.scheduled()
		h.allowLock()
		h.allowNotify()
		h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
		h.serve(steadyAptly())
		h.snapshots.EXPECT().CreateSnapshot(gomock.Any(), internalRepo, gomock.Any()).Return(errUnavailable)

		result, err := h.app().CreateSnapshot(t.Context(), domain.KindLocalRepo, "internal", false)
		if !errors.Is(err, domain.ErrAptlyUnavailable) || !result.Aborted {
			t.Fatalf("got %v, aborted %v", err, result.Aborted)
		}
	})
}

// TestLockRejection checks that an execution that finds the lock held is
// rejected without touching aptly (REQ-093): with a debug record when it is
// a scheduled one (REQ-097), which the command reports as a warning, and
// with an error when it is a manual one; both
// return the error, so that the command tells them apart by the terminal.
// A lock that cannot be taken for another reason is an error too. The same
// holds for local-repo sync and, added for the manual mirror update
// milestone, mirror update.
//
// This test was written by an AI agent (Claude).
func TestLockRejection(t *testing.T) {
	held := &domain.LockHeldError{Holder: domain.LockHolder{PID: 42, Machine: "builder", StartedAt: hours(1)}}
	for _, test := range []struct {
		name        string
		interactive bool
		err         error
		level       string
	}{
		{"scheduled", false, held, `"level":"DEBUG","msg":"scheduled execution is rejected because another execution holds the lock"`},
		{"manual", true, held, `"level":"ERROR","msg":"manual execution is rejected because another execution holds the lock"`},
		{"broken lock", false, errors.New("read-only file system"), `"level":"ERROR","msg":"lock cannot be taken"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, logs := captureLogs(t)
			h := newHarness(t, testConfiguration())
			h.terminal.EXPECT().Interactive().Return(test.interactive).AnyTimes()
			h.lock.EXPECT().Acquire(gomock.Any()).Return(test.err)

			if _, err := h.app().MaintainState(ctx, false); !errors.Is(err, test.err) {
				t.Fatalf("got %v, want %v", err, test.err)
			}
			if !containsAll(logs.String(), test.level) {
				t.Errorf("no %s in %s", test.level, logs)
			}
			h.lock.EXPECT().Acquire(gomock.Any()).Return(test.err)
			if _, err := h.app().SyncLocalRepo(ctx, "internal", false); !errors.Is(err, test.err) {
				t.Fatalf("local-repo sync: got %v, want %v", err, test.err)
			}
			h.lock.EXPECT().Acquire(gomock.Any()).Return(test.err)
			if _, err := h.app().UpdateMirror(ctx, "debian", false); !errors.Is(err, test.err) {
				t.Fatalf("mirror update: got %v, want %v", err, test.err)
			}
		})
	}
}
