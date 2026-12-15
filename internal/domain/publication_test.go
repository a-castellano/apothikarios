//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"context"
	"errors"
	"maps"
	"testing"
)

// assertTargets fails the test when the targets differ from the expected
// ones.
//
// This function was written by an AI agent (Claude).
func assertTargets(t *testing.T, got, want map[string]string) {
	t.Helper()
	if !maps.Equal(got, want) {
		t.Fatalf("targets are %v, want %v", got, want)
	}
}

// staged returns a publication with the latest, pre and main stages chained
// by promotion, latest coming from the merge.
//
// This function was written by an AI agent (Claude).
func staged() Publication {
	origin := mergeRef
	return Publication{
		Name: "ubuntu-resolute", Prefix: "ubuntu", Distribution: "resolute",
		Components: []Component{
			{Name: "main", PromotedFrom: "pre"},
			{Name: "pre", PromotedFrom: "latest"},
			{Name: "latest", Origin: &origin},
		},
	}
}

// TestPlanPublicationOrigins checks what each kind of component publishes
// (REQ-064, REQ-066, REQ-049): pinned, local repo, merge, a single mirror
// snapshot, and several mirror snapshots through their generated merge.
//
// This test was written by an AI agent (Claude).
func TestPlanPublicationOrigins(t *testing.T) {
	mirror, repo, merge := mirrorRef, repoRef, mergeRef
	m1, m2 := snap(OwnerOf(mirrorRef), OriginScheduled, 1), snap(OwnerOf(mirrorRef), OriginScheduled, 2)
	r1 := snap(OwnerOf(repoRef), OriginManaged, 1)
	g1 := snap(OwnerOf(mergeRef), OriginManaged, 3)
	generated := snap(ComponentOwner("all", "history"), OriginManaged, 4)
	index := NewSnapshotIndex([]Snapshot{m1, m2, r1, g1, generated})

	publication := Publication{
		Name: "all", Prefix: ".", Distribution: "stable",
		Components: []Component{
			{Name: "repo", Origin: &repo},
			{Name: "merge", Origin: &merge},
			{Name: "mirror", Origin: &mirror},
			{Name: "history", Origin: &mirror, Selection: SnapshotSelection{Mode: SelectLast, Last: 2}},
			{Name: "pinned", Origin: &mirror, PinnedSnapshot: m1.Name},
		},
	}
	plan, err := PlanPublication(context.Background(), publication, index, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !plan.Create || !plan.Changed || !plan.Ready {
		t.Fatalf("unexpected plan %+v", plan)
	}
	assertTargets(t, plan.Targets, map[string]string{
		"repo": r1.Name, "merge": g1.Name, "mirror": m2.Name, "history": generated.Name, "pinned": m1.Name,
	})
}

// TestPlanPublicationWaiting checks that a new publication whose origins have
// nothing to publish is not ready, and that an existing one keeps what it
// publishes for those components.
//
// This test was written by an AI agent (Claude).
func TestPlanPublicationWaiting(t *testing.T) {
	mirror, repo := mirrorRef, repoRef
	m1, m2 := snap(OwnerOf(mirrorRef), OriginScheduled, 1), snap(OwnerOf(mirrorRef), OriginScheduled, 2)
	publication := Publication{
		Name: "p", Prefix: "p", Distribution: "d",
		Components: []Component{
			{Name: "repo", Origin: &repo},
			{Name: "history", Origin: &mirror, Selection: SnapshotSelection{Mode: SelectLast, Last: 2}},
			{Name: "promoted", PromotedFrom: "repo"},
		},
	}
	index := NewSnapshotIndex([]Snapshot{m1, m2})

	plan, err := PlanPublication(context.Background(), publication, index, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.Ready {
		t.Fatalf("a publication with nothing to publish is ready: %+v", plan)
	}
	assertNames(t, plan.Waiting, "history", "promoted", "repo")

	current := &AptlyPublication{Prefix: "p", Distribution: "d", SourceKind: "snapshot", Sources: map[string]string{
		"repo": "local_repo~windmaker~snapshot~managed~20261001000000", "history": "old", "promoted": "older",
	}}
	plan, err = PlanPublication(context.Background(), publication, index, current)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.Create || plan.Changed || !plan.Ready {
		t.Fatalf("unexpected plan %+v", plan)
	}
	assertTargets(t, plan.Targets, current.Sources)
}

// TestPlanPublicationPromotionOnCreation checks that, when a publication is
// created, promoted components start with what their source starts with.
//
// This test was written by an AI agent (Claude).
func TestPlanPublicationPromotionOnCreation(t *testing.T) {
	g1 := snap(OwnerOf(mergeRef), OriginManaged, 1)
	plan, err := PlanPublication(context.Background(), staged(), NewSnapshotIndex([]Snapshot{g1}), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertTargets(t, plan.Targets, map[string]string{"latest": g1.Name, "pre": g1.Name, "main": g1.Name})
}

// TestPlanPublicationPromotionChain checks REQ-067: when latest gets a new
// merge, pre takes what latest had and main what pre had, all in the same
// update; when latest does not change, nothing moves.
//
// This test was written by an AI agent (Claude).
func TestPlanPublicationPromotionChain(t *testing.T) {
	g1, g2, g3 := snap(OwnerOf(mergeRef), OriginManaged, 1), snap(OwnerOf(mergeRef), OriginManaged, 2), snap(OwnerOf(mergeRef), OriginManaged, 3)
	current := &AptlyPublication{Prefix: "ubuntu", Distribution: "resolute", SourceKind: "snapshot", Sources: map[string]string{
		"latest": g3.Name, "pre": g2.Name, "main": g1.Name,
	}}

	plan, err := PlanPublication(context.Background(), staged(), NewSnapshotIndex([]Snapshot{g1, g2, g3}), current)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.Changed {
		t.Fatalf("nothing changed, but the plan changes: %+v", plan)
	}
	assertTargets(t, plan.Targets, current.Sources)

	g4 := snap(OwnerOf(mergeRef), OriginManaged, 4)
	plan, err = PlanPublication(context.Background(), staged(), NewSnapshotIndex([]Snapshot{g1, g2, g3, g4}), current)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !plan.Changed || plan.Create {
		t.Fatalf("unexpected plan %+v", plan)
	}
	assertTargets(t, plan.Targets, map[string]string{"latest": g4.Name, "pre": g3.Name, "main": g2.Name})
}

// TestPlanPublicationPinnedSourceOfPromotion checks that pinning the source
// of a promotion moves it like any other change, and that a pinned
// component ignores new snapshots of its origin (REQ-066).
//
// This test was written by an AI agent (Claude).
func TestPlanPublicationPinnedSourceOfPromotion(t *testing.T) {
	g1, g2, g3 := snap(OwnerOf(mergeRef), OriginManaged, 1), snap(OwnerOf(mergeRef), OriginManaged, 2), snap(OwnerOf(mergeRef), OriginManaged, 3)
	origin := mergeRef
	publication := Publication{Name: "p", Prefix: "p", Distribution: "d", Components: []Component{
		{Name: "latest", Origin: &origin, PinnedSnapshot: g1.Name},
		{Name: "main", PromotedFrom: "latest"},
	}}
	current := &AptlyPublication{Prefix: "p", Distribution: "d", SourceKind: "snapshot", Sources: map[string]string{"latest": g2.Name, "main": g1.Name}}

	plan, err := PlanPublication(context.Background(), publication, NewSnapshotIndex([]Snapshot{g1, g2, g3}), current)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertTargets(t, plan.Targets, map[string]string{"latest": g1.Name, "main": g2.Name})
}

// TestPlanPublicationPromotionErrors checks that a loop of promotions and a
// promotion from a missing component are errors.
//
// This test was written by an AI agent (Claude).
func TestPlanPublicationPromotionErrors(t *testing.T) {
	cases := map[string][]Component{
		"loop":    {{Name: "a", PromotedFrom: "b"}, {Name: "b", PromotedFrom: "a"}},
		"missing": {{Name: "a", PromotedFrom: "nowhere"}},
	}
	for name, components := range cases {
		t.Run(name, func(t *testing.T) {
			publication := Publication{Name: "p", Components: components}
			_, err := PlanPublication(context.Background(), publication, NewSnapshotIndex(nil), nil)
			var promotion *PromotionError
			if !errors.As(err, &promotion) || promotion.Error() == "" {
				t.Fatalf("got %v, want a PromotionError", err)
			}
		})
	}
}

// TestPlanPublicationSelectionError checks that a listed snapshot that does
// not exist stops the plan of a publication and of its component merges.
//
// This test was written by an AI agent (Claude).
func TestPlanPublicationSelectionError(t *testing.T) {
	mirror := mirrorRef
	publication := Publication{Name: "p", Components: []Component{
		{Name: "main", Origin: &mirror, Selection: SnapshotSelection{Mode: SelectList, List: []string{"missing"}}},
	}}
	var notFound *SnapshotsNotFoundError
	if _, err := PlanPublication(context.Background(), publication, NewSnapshotIndex(nil), nil); !errors.As(err, &notFound) {
		t.Fatalf("got %v", err)
	}
	if _, err := PlanComponentMerges(context.Background(), publication, NewSnapshotIndex(nil)); !errors.As(err, &notFound) {
		t.Fatalf("got %v", err)
	}
}

// TestPlanComponentMerges checks REQ-052: only components that publish
// several snapshots of a mirror get a merge, which follows the rule of
// decision 0011 and the merge rule of the component (REQ-050).
//
// This test was written by an AI agent (Claude).
func TestPlanComponentMerges(t *testing.T) {
	mirror, repo := mirrorRef, repoRef
	m1, m2, m3 := snap(OwnerOf(mirrorRef), OriginScheduled, 1), snap(OwnerOf(mirrorRef), OriginScheduled, 2), snap(OwnerOf(mirrorRef), OriginScheduled, 3)
	owner := ComponentOwner("nodejs", "history")
	generated := snap(owner, OriginManaged, 2)
	publication := Publication{Name: "nodejs", Components: []Component{
		{Name: "history", Origin: &mirror, Selection: SnapshotSelection{Mode: SelectLast, Last: 3}, Rule: MergeRuleNoRemove},
		{Name: "latest", Origin: &mirror},
		{Name: "pinned", Origin: &mirror, Selection: SnapshotSelection{Mode: SelectLast, Last: 3}, PinnedSnapshot: m1.Name},
		{Name: "repo", Origin: &repo},
		{Name: "main", PromotedFrom: "latest"},
	}}

	plans, err := PlanComponentMerges(context.Background(), publication, NewSnapshotIndex([]Snapshot{m1, m2, m3, generated}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plans) != 1 {
		t.Fatalf("got %d plans, want 1: %+v", len(plans), plans)
	}
	plan := plans[0]
	if plan.Owner != owner || plan.Rule != MergeRuleNoRemove || !plan.Generate {
		t.Fatalf("unexpected plan %+v", plan)
	}
	assertNames(t, plan.Sources, m1.Name, m2.Name, m3.Name)

	plans, err = PlanComponentMerges(context.Background(), publication, NewSnapshotIndex([]Snapshot{m1, m2, generated}))
	if err != nil || len(plans) != 1 || plans[0].Generate {
		t.Fatalf("an up-to-date merge is generated again: %+v, %v", plans, err)
	}
	plans, err = PlanComponentMerges(context.Background(), publication, NewSnapshotIndex([]Snapshot{m1}))
	if err != nil || len(plans) != 0 {
		t.Fatalf("a single snapshot needs no merge: %+v, %v", plans, err)
	}
}

// TestPublicationKeys checks how publications are identified in aptly
// (REQ-061).
//
// This test was written by an AI agent (Claude).
func TestPublicationKeys(t *testing.T) {
	publication := Publication{Prefix: ".", Distribution: "stable"}
	existing := AptlyPublication{Prefix: ".", Distribution: "stable"}
	if publication.Key() != existing.Key() || publication.Key().String() != "./stable" {
		t.Fatalf("keys %v and %v", publication.Key(), existing.Key())
	}
}
