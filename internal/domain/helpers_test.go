//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"slices"
	"testing"
	"time"
)

// base is the reference time of the tests, in UTC.
var base = time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)

// snap returns a snapshot of the owner whose creation date and name date are
// base plus the given hours.
//
// This function was written by an AI agent (Claude).
func snap(owner SnapshotOwner, origin SnapshotOrigin, hours int) Snapshot {
	at := base.Add(time.Duration(hours) * time.Hour)
	return Snapshot{Name: NewSnapshotName(owner, origin, at).String(), CreatedAt: at}
}

// names returns the names of the snapshots.
//
// This function was written by an AI agent (Claude).
func names(snapshots []Snapshot) []string {
	return snapshotNames(snapshots)
}

// assertNames fails the test when the names differ from the expected ones.
//
// This function was written by an AI agent (Claude).
func assertNames(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(want) == 0 && len(got) == 0 {
		return
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// mirrorRef and repoRef are the resources used across the tests.
var (
	mirrorRef = ResourceRef{Kind: KindMirror, Name: "nodejs"}
	repoRef   = ResourceRef{Kind: KindLocalRepo, Name: "windmaker"}
	mergeRef  = ResourceRef{Kind: KindMerge, Name: "ubuntu_resolute"}
)
