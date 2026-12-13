//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// References to the resources of validConfiguration, which the dependency
// tests use: the merge ubuntu takes mirror resolute, local repo windmaker,
// local repo tools and mirror nodejs; publication nodejs publishes mirror
// nodejs; publication ubuntu publishes merge ubuntu in latest and safepoint,
// promotes latest into pre and pre into main, and publishes local repo tools
// in tools.
var (
	refTools     = ResourceRef{Kind: KindLocalRepo, Name: "tools"}
	refWindmaker = ResourceRef{Kind: KindLocalRepo, Name: "windmaker"}
	refNodejs    = ResourceRef{Kind: KindMirror, Name: "nodejs"}
	refResolute  = ResourceRef{Kind: KindMirror, Name: "resolute"}
	refUbuntu    = ResourceRef{Kind: KindMerge, Name: "ubuntu"}
	refPubNodejs = ResourceRef{Kind: KindPublication, Name: "nodejs"}
	refPubUbuntu = ResourceRef{Kind: KindPublication, Name: "ubuntu"}
)

// describe writes the blocked resources as text, one per line, to compare
// them in the tests and show them when they differ.
//
// This function was written by an AI agent (Claude).
func describe(blocked []BlockedResource) string {
	var lines []string
	for _, resource := range blocked {
		var by []string
		for _, ref := range resource.By {
			by = append(by, ref.String())
		}
		line := fmt.Sprintf("%s by [%s]", resource.Resource, strings.Join(by, ", "))
		if resource.Components != nil {
			line += fmt.Sprintf(" components [%s]", strings.Join(resource.Components, ", "))
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// TestDependenciesChain checks the chain of a resource: the resource first,
// then every resource that depends on it, directly or through others, in
// the order of Order (REQ-106).
//
// This test was written by an AI agent (Claude).
func TestDependenciesChain(t *testing.T) {
	dependencies := NewDependencies(validConfiguration().Resources)
	cases := []struct {
		resource ResourceRef
		want     []ResourceRef
	}{
		// nodejs is published by itself and is a source of the merge
		// ubuntu, which publication ubuntu publishes.
		{refNodejs, []ResourceRef{refNodejs, refUbuntu, refPubNodejs, refPubUbuntu}},
		// resolute is only a source of the merge ubuntu, so publication
		// nodejs is not in its chain.
		{refResolute, []ResourceRef{refResolute, refUbuntu, refPubUbuntu}},
		// tools is a source of the merge and a component of publication
		// ubuntu: the publication comes once.
		{refTools, []ResourceRef{refTools, refUbuntu, refPubUbuntu}},
		{refUbuntu, []ResourceRef{refUbuntu, refPubUbuntu}},
		// Nothing depends on a publication.
		{refPubNodejs, []ResourceRef{refPubNodejs}},
	}
	for _, c := range cases {
		t.Run(c.resource.String(), func(t *testing.T) {
			if got := dependencies.Chain(c.resource); !slices.Equal(got, c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

// TestDependenciesOrder checks the order in which resources are processed:
// local repos and mirrors, then merges, then publications, each kind in the
// order of the configuration (REQ-065).
//
// This test was written by an AI agent (Claude).
func TestDependenciesOrder(t *testing.T) {
	dependencies := NewDependencies(validConfiguration().Resources)
	want := []ResourceRef{refTools, refWindmaker, refNodejs, refResolute, refUbuntu, refPubNodejs, refPubUbuntu}
	if got := dependencies.Order(); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// TestDependenciesDependsOn checks the direct dependencies: a merge depends
// on its sources, a publication on the origins of its components, each one
// once, and sources depend on nothing.
//
// This test was written by an AI agent (Claude).
func TestDependenciesDependsOn(t *testing.T) {
	dependencies := NewDependencies(validConfiguration().Resources)
	cases := map[ResourceRef][]ResourceRef{
		refResolute:  nil,
		refTools:     nil,
		refUbuntu:    {refResolute, refWindmaker, refTools, refNodejs},
		refPubNodejs: {refNodejs},
		refPubUbuntu: {refUbuntu, refTools},
	}
	for resource, want := range cases {
		if got := dependencies.DependsOn(resource); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", resource, got, want)
		}
	}
}

// TestDependenciesBlocked checks which resources a failure blocks (REQ-098):
// what depends on the failed resource, directly or through others; only the
// components of a publication that depend on it, along their promotions;
// nothing for a failed cleaning or a failed publication; and every failed
// resource that blocks a resource, once and in order.
//
// This test was written by an AI agent (Claude).
func TestDependenciesBlocked(t *testing.T) {
	cases := []struct {
		name     string
		failures []FailedStep
		want     string
	}{
		{"no failure", nil, ""},
		{
			"failed mirror update blocks the merge and the promoted components",
			[]FailedStep{{refResolute, StepUpdate}},
			"merge ubuntu by [mirror resolute]\n" +
				"publication ubuntu by [mirror resolute] components [latest, pre, main, safepoint]",
		},
		{
			"failed local repo synchronization, reached directly and through the merge",
			[]FailedStep{{refTools, StepUpdate}},
			"merge ubuntu by [local_repo tools]\n" +
				"publication ubuntu by [local_repo tools] components [latest, pre, main, safepoint, tools]",
		},
		{
			"failed cleaning blocks nothing",
			[]FailedStep{{refNodejs, StepClean}, {refUbuntu, StepClean}},
			"",
		},
		{
			"failed merge blocks its publication, not itself",
			[]FailedStep{{refUbuntu, StepGenerate}},
			"publication ubuntu by [merge ubuntu] components [latest, pre, main, safepoint]",
		},
		{
			"failed publication blocks nothing",
			[]FailedStep{{refPubUbuntu, StepUpdate}},
			"",
		},
		{
			"several failures, each blocker once and in order",
			[]FailedStep{{refNodejs, StepSnapshot}, {refResolute, StepCreate}, {refNodejs, StepClean}},
			"merge ubuntu by [mirror resolute, mirror nodejs]\n" +
				"publication nodejs by [mirror nodejs] components [main, testing]\n" +
				"publication ubuntu by [mirror resolute, mirror nodejs] components [latest, pre, main, safepoint]",
		},
		{
			"failed resource that is blocked too",
			[]FailedStep{{refUbuntu, StepGenerate}, {refWindmaker, StepSnapshot}},
			"merge ubuntu by [local_repo windmaker]\n" +
				"publication ubuntu by [merge ubuntu, local_repo windmaker] components [latest, pre, main, safepoint]",
		},
	}
	dependencies := NewDependencies(validConfiguration().Resources)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := describe(dependencies.Blocked(context.Background(), c.failures)); got != c.want {
				t.Fatalf("got\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

// TestBlockedComponentsWithoutOrigin checks that a chain of promotions that
// reaches a missing component or loops, which the configuration checks do
// not allow, is not taken as blocked.
//
// This test was written by an AI agent (Claude).
func TestBlockedComponentsWithoutOrigin(t *testing.T) {
	publication := Publication{Name: "p", Components: []Component{
		{Name: "a", Origin: mirrorOrigin("nodejs")},
		{Name: "b", PromotedFrom: "c"},
		{Name: "c", PromotedFrom: "b"},
		{Name: "d", PromotedFrom: "missing"},
	}}
	got := blockedComponents(publication, func(ResourceRef) bool { return true })
	if want := []string{"a"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// TestDependenciesBlockedSpan checks the span of Blocked and its counts.
//
// This test was written by an AI agent (Claude).
func TestDependenciesBlockedSpan(t *testing.T) {
	recorder := recordSpans(t)
	dependencies := NewDependencies(validConfiguration().Resources)
	dependencies.Blocked(context.Background(), []FailedStep{{refResolute, StepUpdate}, {refNodejs, StepClean}})

	spans := recorder.Ended()
	if len(spans) != 1 || spans[0].Name() != "Dependencies.Blocked" {
		t.Fatalf("got spans %v, want one Dependencies.Blocked span", spans)
	}
	counts := map[string]int64{}
	for _, attribute := range spans[0].Attributes() {
		counts[string(attribute.Key)] = attribute.Value.AsInt64()
	}
	if counts[attributeFailuresCount] != 2 || counts[attributeBlockedCount] != 2 {
		t.Fatalf("got counts %v, want 2 failures and 2 blocked", counts)
	}
}

// TestStepBlocksDependents checks that every step blocks the dependents of
// its resource except cleaning.
//
// This test was written by an AI agent (Claude).
func TestStepBlocksDependents(t *testing.T) {
	for _, step := range []Step{StepCreate, StepUpdate, StepSnapshot, StepGenerate} {
		if !step.BlocksDependents() {
			t.Errorf("%s does not block", step)
		}
	}
	if StepClean.BlocksDependents() {
		t.Error("clean blocks")
	}
}
