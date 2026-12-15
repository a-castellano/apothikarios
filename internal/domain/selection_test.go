//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"context"
	"errors"
	"testing"
)

// TestSelectSnapshots checks the three selection modes of REQ-049 to REQ-051,
// always oldest first.
//
// This test was written by an AI agent (Claude).
func TestSelectSnapshots(t *testing.T) {
	owner := OwnerOf(mirrorRef)
	s1, s2, s3 := snap(owner, OriginScheduled, 1), snap(owner, OriginScheduled, 2), snap(owner, OriginScheduled, 3)
	index := NewSnapshotIndex([]Snapshot{s3, s1, s2})
	ctx := context.Background()

	cases := map[string]struct {
		selection SnapshotSelection
		want      []string
	}{
		"default is latest":        {SnapshotSelection{}, []string{s3.Name}},
		"latest":                   {SnapshotSelection{Mode: SelectLatest}, []string{s3.Name}},
		"last two":                 {SnapshotSelection{Mode: SelectLast, Last: 2}, []string{s2.Name, s3.Name}},
		"last more than available": {SnapshotSelection{Mode: SelectLast, Last: 10}, []string{s1.Name, s2.Name, s3.Name}},
		"list in any order":        {SnapshotSelection{Mode: SelectList, List: []string{s3.Name, s1.Name}}, []string{s1.Name, s3.Name}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := SelectSnapshots(ctx, owner, tc.selection, index)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertNames(t, names(got), tc.want...)
		})
	}
}

// TestSelectSnapshotsWithoutSnapshots checks that a resource without
// snapshots selects nothing, without an error.
//
// This test was written by an AI agent (Claude).
func TestSelectSnapshotsWithoutSnapshots(t *testing.T) {
	for _, selection := range []SnapshotSelection{{}, {Mode: SelectLast, Last: 3}} {
		got, err := SelectSnapshots(context.Background(), OwnerOf(mirrorRef), selection, NewSnapshotIndex(nil))
		if err != nil || len(got) != 0 {
			t.Fatalf("got %v, %v", got, err)
		}
	}
}

// TestSelectSnapshotsMissingFromList checks that every listed snapshot that
// the resource does not have is reported (REQ-051), including one of
// another resource.
//
// This test was written by an AI agent (Claude).
func TestSelectSnapshotsMissingFromList(t *testing.T) {
	owner := OwnerOf(mirrorRef)
	s1 := snap(owner, OriginScheduled, 1)
	foreign := snap(OwnerOf(repoRef), OriginScheduled, 1)
	index := NewSnapshotIndex([]Snapshot{s1, foreign})

	_, err := SelectSnapshots(context.Background(), owner, SnapshotSelection{Mode: SelectList, List: []string{s1.Name, "missing", foreign.Name}}, index)
	var notFound *SnapshotsNotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("got %v, want a SnapshotsNotFoundError", err)
	}
	assertNames(t, notFound.Names, "missing", foreign.Name)
	if notFound.Error() != "mirror nodejs has no snapshots named missing, "+foreign.Name {
		t.Fatalf("unexpected message %q", notFound.Error())
	}
}
