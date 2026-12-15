//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// mergeOf returns a merge of the mirror (its two latest snapshots) and the
// local repo (its latest one), in that order.
//
// This function was written by an AI agent (Claude).
func mergeOf(regenerate bool, rule MergeRule) Merge {
	return Merge{
		Name: mergeRef.Name,
		Sources: []MergeSource{
			{Origin: mirrorRef, Selection: SnapshotSelection{Mode: SelectLast, Last: 2}},
			{Origin: repoRef},
		},
		Rule:                    rule,
		RegenerateOnNewSnapshot: regenerate,
	}
}

// TestPlanMergeFirstGeneration checks that a merge without snapshots is
// generated, with the snapshots of each source in its place, oldest first,
// and the default rule (REQ-054, REQ-055, REQ-050).
//
// This test was written by an AI agent (Claude).
func TestPlanMergeFirstGeneration(t *testing.T) {
	m1, m2, m3 := snap(OwnerOf(mirrorRef), OriginScheduled, 1), snap(OwnerOf(mirrorRef), OriginScheduled, 2), snap(OwnerOf(mirrorRef), OriginScheduled, 3)
	r1 := snap(OwnerOf(repoRef), OriginManaged, 1)
	index := NewSnapshotIndex([]Snapshot{m3, r1, m1, m2})

	plan, err := PlanMerge(context.Background(), mergeOf(false, ""), index)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !plan.Generate || plan.Rule != MergeRuleSourceOrder || plan.Owner != OwnerOf(mergeRef) {
		t.Fatalf("unexpected plan %+v", plan)
	}
	assertNames(t, plan.Sources, m2.Name, m3.Name, r1.Name)
}

// TestPlanMergeRegeneration checks REQ-057 and decision 0011: a merge that
// does not regenerate is generated once; one that regenerates is generated
// again only when a snapshot it uses is newer than its latest merge.
//
// This test was written by an AI agent (Claude).
func TestPlanMergeRegeneration(t *testing.T) {
	m1 := snap(OwnerOf(mirrorRef), OriginScheduled, 1)
	r1 := snap(OwnerOf(repoRef), OriginManaged, 1)
	merged := snap(OwnerOf(mergeRef), OriginManaged, 2)
	newer := snap(OwnerOf(repoRef), OriginManaged, 3)
	ctx := context.Background()

	cases := map[string]struct {
		snapshots  []Snapshot
		regenerate bool
		want       bool
	}{
		"once, already generated":        {[]Snapshot{m1, r1, merged, newer}, false, false},
		"regenerates, nothing newer":     {[]Snapshot{m1, r1, merged}, true, false},
		"regenerates, a source is newer": {[]Snapshot{m1, r1, merged, newer}, true, true},
		"regenerates, never generated":   {[]Snapshot{m1, r1}, true, true},
		"once, never generated":          {[]Snapshot{m1, r1}, false, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			plan, err := PlanMerge(ctx, mergeOf(tc.regenerate, MergeRuleLatest), NewSnapshotIndex(tc.snapshots))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if plan.Generate != tc.want {
				t.Fatalf("generate is %v, want %v", plan.Generate, tc.want)
			}
			if plan.Rule != MergeRuleLatest {
				t.Fatalf("rule is %q", plan.Rule)
			}
		})
	}
}

// TestPlanMergeWaiting checks that a merge with a source without snapshots
// is not generated, and names that source.
//
// This test was written by an AI agent (Claude).
func TestPlanMergeWaiting(t *testing.T) {
	m1 := snap(OwnerOf(mirrorRef), OriginScheduled, 1)
	plan, err := PlanMerge(context.Background(), mergeOf(true, ""), NewSnapshotIndex([]Snapshot{m1}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.Generate || !slices.Equal(plan.Waiting, []ResourceRef{repoRef}) {
		t.Fatalf("unexpected plan %+v", plan)
	}
}

// TestPlanMergeExtraordinary checks an extraordinary merge, whose sources
// all fix their snapshots (REQ-059), and that a listed snapshot that does
// not exist is an error (REQ-051).
//
// This test was written by an AI agent (Claude).
func TestPlanMergeExtraordinary(t *testing.T) {
	m1, m2 := snap(OwnerOf(mirrorRef), OriginScheduled, 1), snap(OwnerOf(mirrorRef), OriginScheduled, 2)
	r1 := snap(OwnerOf(repoRef), OriginManaged, 1)
	index := NewSnapshotIndex([]Snapshot{m1, m2, r1})
	merge := Merge{
		Name: "hotfix",
		Sources: []MergeSource{
			{Origin: mirrorRef, Selection: SnapshotSelection{Mode: SelectList, List: []string{m1.Name}}},
			{Origin: repoRef, Selection: SnapshotSelection{Mode: SelectList, List: []string{r1.Name}}},
		},
	}
	plan, err := PlanMerge(context.Background(), merge, index)
	if err != nil || !plan.Generate {
		t.Fatalf("got %+v, %v", plan, err)
	}
	assertNames(t, plan.Sources, m1.Name, r1.Name)

	merge.Sources[1].Selection.List = []string{"local_repo~windmaker~snapshot~managed~20200101000000"}
	_, err = PlanMerge(context.Background(), merge, index)
	var notFound *SnapshotsNotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("got %v, want a SnapshotsNotFoundError", err)
	}
}
