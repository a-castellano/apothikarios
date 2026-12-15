//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import "testing"

// TestResourceKindValid checks the four kinds of resource.
//
// This test was written by an AI agent (Claude).
func TestResourceKindValid(t *testing.T) {
	for _, kind := range []ResourceKind{KindMirror, KindLocalRepo, KindMerge, KindPublication} {
		if !kind.Valid() {
			t.Fatalf("%q should be valid", kind)
		}
	}
	if ResourceKind("snapshot").Valid() {
		t.Fatal("snapshots are not resources (REQ-069)")
	}
}

// TestResourceRefs checks the references of each kind of resource and how
// they are written.
//
// This test was written by an AI agent (Claude).
func TestResourceRefs(t *testing.T) {
	refs := map[ResourceRef]ResourceRef{
		Mirror{Name: "nodejs"}.Ref():               {Kind: KindMirror, Name: "nodejs"},
		LocalRepo{Name: "windmaker"}.Ref():         {Kind: KindLocalRepo, Name: "windmaker"},
		Merge{Name: "ubuntu_resolute"}.Ref():       {Kind: KindMerge, Name: "ubuntu_resolute"},
		Publication{Name: "ubuntu-resolute"}.Ref(): {Kind: KindPublication, Name: "ubuntu-resolute"},
	}
	for got, want := range refs {
		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
	if got := mirrorRef.String(); got != "mirror nodejs" {
		t.Fatalf("got %q", got)
	}
}

// TestPublicationComponent checks how a component is found by name.
//
// This test was written by an AI agent (Claude).
func TestPublicationComponent(t *testing.T) {
	publication := Publication{Components: []Component{{Name: "latest"}, {Name: "main", PromotedFrom: "latest"}}}
	component, ok := publication.Component("main")
	if !ok || component.PromotedFrom != "latest" {
		t.Fatalf("got %+v (%v)", component, ok)
	}
	if _, ok := publication.Component("contrib"); ok {
		t.Fatal("a missing component was found")
	}
}
