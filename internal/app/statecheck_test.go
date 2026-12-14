//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"errors"
	"slices"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestCheckState checks state check: it reports the execution that holds
// the lock (REQ-096), the resources to create, those that differ from the
// configuration or are missing from it (REQ-033, REQ-034), the verification
// keys to add and those missing from the configuration (REQ-024), and the
// listed snapshots that do not exist (REQ-051) and the pinned ones, each
// one once (decision 0005); it removes nothing and changes nothing through
// any port. Without differences it needs no attention, and verification
// keys missing from the configuration are not reported when the
// configuration says so (REQ-025).
//
// This test was written by an AI agent (Claude).
func TestCheckState(t *testing.T) {
	t.Run("differences", func(t *testing.T) {
		configuration := testConfiguration()
		configuration.GPG.Verification.Keys = append(configuration.GPG.Verification.Keys,
			domain.VerificationKey{Name: "ubuntu", KeyIDs: []string{"FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF"}, Keyserver: "hkps://keyserver.ubuntu.com"})
		configuration.Resources.Merges[0].Sources[0].Selection = domain.SnapshotSelection{Mode: domain.SelectList, List: []string{"mirror~debian~snapshot~custom~20200101000000"}}
		h := newHarness(t, configuration)
		holder := &domain.LockHolder{PID: 42, Machine: "builder", StartedAt: hours(1)}
		h.lock.EXPECT().Holder(gomock.Any()).Return(holder, nil)
		h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
		f := unmanagedAptly()
		f.mirrors[0].Distribution = "bookworm"
		f.localRepos = f.localRepos[1:]
		f.keys = append(f.keys, domain.AptlyVerificationKey{KeyID: "1234123412341234", UserIDs: []string{"Someone"}})
		h.serve(f)

		result, err := h.app().CheckState(t.Context())
		if err != nil || !result.NeedsAttention() {
			t.Fatalf("checking the state: %v, %+v", err, result)
		}
		if result.LockHolder != holder || !slices.Equal(result.ToCreate, []domain.ResourceRef{internalRepo}) {
			t.Errorf("holder %v, to create %v", result.LockHolder, result.ToCreate)
		}
		if len(result.Discrepancies) != 1 || result.Discrepancies[0].Field != "original_repo.distribution" || len(result.Unmanaged) != 3 {
			t.Errorf("discrepancies %+v, unmanaged %+v", result.Discrepancies, result.Unmanaged)
		}
		if !slices.Equal(result.VerificationKeysToAdd, []string{"ubuntu"}) || len(result.UnmanagedVerificationKeys) != 1 {
			t.Errorf("keys to add %v, unmanaged keys %v", result.VerificationKeysToAdd, result.UnmanagedVerificationKeys)
		}
		if len(result.MissingSnapshots) != 1 || result.MissingSnapshots[0].Owner.Name != "debian" {
			t.Errorf("missing snapshots: %+v", result.MissingSnapshots)
		}
	})

	t.Run("clean", func(t *testing.T) {
		configuration := testConfiguration()
		configuration.GPG.Verification.ReportUnmanaged = false
		origin := debianMirror
		configuration.Resources.Publications[0].Components = append(configuration.Resources.Publications[0].Components,
			domain.Component{Name: "pinned", Origin: &origin, Selection: domain.SnapshotSelection{Mode: domain.SelectList,
				List: []string{snapshotName(debianMirror, domain.OriginManaged, hours(5))}}})
		h := newHarness(t, configuration)
		h.lock.EXPECT().Holder(gomock.Any()).Return(nil, nil)
		h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
		f := steadyAptly()
		f.publications[0].Sources["pinned"] = snapshotName(debianMirror, domain.OriginManaged, hours(5))
		f.keys = append(f.keys, domain.AptlyVerificationKey{KeyID: "1234123412341234"})
		h.serve(f)

		result, err := h.app().CheckState(t.Context())
		if err != nil || result.NeedsAttention() || result.LockHolder != nil || len(result.UnmanagedVerificationKeys) != 0 {
			t.Fatalf("checking the state: %v, %+v", err, result)
		}
	})

	t.Run("missing pinned snapshot", func(t *testing.T) {
		configuration := testConfiguration()
		origin := debianMirror
		missing := snapshotName(debianMirror, domain.OriginCustom, hours(100))
		configuration.Resources.Publications[0].Components = append(configuration.Resources.Publications[0].Components,
			domain.Component{Name: "safepoint", Origin: &origin, PinnedSnapshot: missing},
			domain.Component{Name: "rollback", Origin: &origin, PinnedSnapshot: missing},
			domain.Component{Name: "current", Origin: &origin, PinnedSnapshot: snapshotName(debianMirror, domain.OriginManaged, hours(5))})
		h := newHarness(t, configuration)
		h.lock.EXPECT().Holder(gomock.Any()).Return(nil, nil)
		h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
		f := steadyAptly()
		for _, name := range []string{"safepoint", "rollback", "current"} {
			f.publications[0].Sources[name] = snapshotName(debianMirror, domain.OriginManaged, hours(5))
		}
		h.serve(f)

		result, err := h.app().CheckState(t.Context())
		if err != nil || !result.NeedsAttention() {
			t.Fatalf("checking the state: %v, %+v", err, result)
		}
		if len(result.MissingSnapshots) != 1 || result.MissingSnapshots[0].Owner != domain.OwnerOf(debianMirror) ||
			!slices.Equal(result.MissingSnapshots[0].Names, []string{missing}) {
			t.Errorf("missing snapshots: %+v", result.MissingSnapshots)
		}
		if len(result.Discrepancies) != 0 {
			t.Errorf("discrepancies: %+v", result.Discrepancies)
		}
	})

	for name, setup := range map[string]func(*harness) error{
		"lock": func(h *harness) error {
			err := errors.New("permission denied")
			h.lock.EXPECT().Holder(gomock.Any()).Return(nil, err)
			return err
		},
		"aptly": func(h *harness) error {
			h.lock.EXPECT().Holder(gomock.Any()).Return(nil, nil)
			h.version.EXPECT().CheckVersion(gomock.Any()).Return(errUnavailable)
			return errUnavailable
		},
		"listing": func(h *harness) error {
			h.lock.EXPECT().Holder(gomock.Any()).Return(nil, nil)
			h.version.EXPECT().CheckVersion(gomock.Any()).Return(nil)
			h.mirrors.EXPECT().ListMirrors(gomock.Any()).Return(nil, errRefused)
			return errRefused
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, testConfiguration())
			want := setup(h)
			if _, err := h.app().CheckState(t.Context()); !errors.Is(err, want) {
				t.Fatalf("got %v, want %v", err, want)
			}
		})
	}
}
