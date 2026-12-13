package domain

import (
	"context"
	"slices"

	"go.opentelemetry.io/otel/attribute"
)

// Step is a step that an execution does on a resource. Whether a failed step
// blocks what depends on the resource depends on the step (REQ-098).
//
// This type was written by an AI agent (Claude).
type Step string

// The steps of an execution on a resource.
//
// These constants were written by an AI agent (Claude).
const (
	// StepCreate creates the resource in aptly.
	StepCreate Step = "create"
	// StepUpdate updates the resource: a mirror update, the
	// synchronization of a local repo with its directory, or a publication
	// update. A local repo with a .deb file that has an error, or that
	// aptly rejects, fails this step (decision 0011).
	StepUpdate Step = "update"
	// StepSnapshot creates a snapshot of a mirror or a local repo.
	StepSnapshot Step = "snapshot"
	// StepGenerate generates a merge.
	StepGenerate Step = "generate"
	// StepClean removes the snapshots that the retention does not keep.
	StepClean Step = "clean"
)

// BlocksDependents reports whether a failure of the step blocks the
// resources that depend on the resource. A failed step blocks them only when
// it changes what they use; cleaning snapshots does not.
//
// This function was written by an AI agent (Claude).
func (s Step) BlocksDependents() bool {
	return s != StepClean
}

// FailedStep is a step that failed on a resource in an execution.
//
// This type was written by an AI agent (Claude).
type FailedStep struct {
	// Resource is the resource the step failed on.
	Resource ResourceRef
	// Step is the step that failed.
	Step Step
}

// BlockedResource is a resource that is not updated in an execution because
// a resource it depends on failed (REQ-098).
//
// This type was written by an AI agent (Claude).
type BlockedResource struct {
	// Resource is the blocked resource.
	Resource ResourceRef
	// By are the failed resources it depends on, directly or through
	// others, in the order in which they are found from its dependencies.
	By []ResourceRef
	// Components are, for a publication, its blocked components, in the
	// order of the publication. A publication with any blocked component is
	// not touched at all; the list says which ones caused it.
	Components []string
}

// Dependencies holds the dependencies between the resources of a
// configuration that passed the configuration checks (REQ-098): a merge
// depends on its sources, each component of a publication on its origin,
// and a promoted component on the component it is promoted from, so a
// publication depends on the origins of all its components.
//
// This type was written by an AI agent (Claude).
type Dependencies struct {
	// order is the order in which resources are processed.
	order []ResourceRef
	// direct are the resources that each resource depends on directly,
	// each one once, in the order of the configuration.
	direct map[ResourceRef][]ResourceRef
	// publications are the publications, to find their blocked components.
	publications map[ResourceRef]Publication
}

// NewDependencies returns the dependencies between the resources of a
// configuration that passed the configuration checks.
//
// The resources are processed sources first, then merges, then publications
// (REQ-065): local repos and mirrors depend on nothing, merges only on local
// repos and mirrors, and publications on any of them, so every resource
// comes after everything it depends on. Inside each kind, the order of the
// configuration is kept.
//
// This function was written by an AI agent (Claude).
func NewDependencies(resources Resources) Dependencies {
	dependencies := Dependencies{
		direct:       map[ResourceRef][]ResourceRef{},
		publications: map[ResourceRef]Publication{},
	}
	for _, repo := range resources.LocalRepos {
		dependencies.order = append(dependencies.order, repo.Ref())
	}
	for _, mirror := range resources.Mirrors {
		dependencies.order = append(dependencies.order, mirror.Ref())
	}
	for _, merge := range resources.Merges {
		dependencies.order = append(dependencies.order, merge.Ref())
		for _, source := range merge.Sources {
			dependencies.add(merge.Ref(), source.Origin)
		}
	}
	for _, publication := range resources.Publications {
		dependencies.order = append(dependencies.order, publication.Ref())
		dependencies.publications[publication.Ref()] = publication
		for _, component := range publication.Components {
			// A promoted component has no origin of its own: it depends on
			// the component it is promoted from, whose origin is already
			// one of the publication.
			if component.Origin != nil {
				dependencies.add(publication.Ref(), *component.Origin)
			}
		}
	}
	return dependencies
}

// add records that a resource depends directly on another, once.
//
// This function was written by an AI agent (Claude).
func (d Dependencies) add(resource, dependency ResourceRef) {
	if !slices.Contains(d.direct[resource], dependency) {
		d.direct[resource] = append(d.direct[resource], dependency)
	}
}

// Order returns the resources in the order in which they are processed:
// local repos and mirrors, then merges, then publications (REQ-065).
//
// This function was written by an AI agent (Claude).
func (d Dependencies) Order() []ResourceRef {
	return append([]ResourceRef(nil), d.order...)
}

// DependsOn returns the resources that a resource depends on directly: the
// sources of a merge, or the origins of the components of a publication.
//
// This function was written by an AI agent (Claude).
func (d Dependencies) DependsOn(resource ResourceRef) []ResourceRef {
	return append([]ResourceRef(nil), d.direct[resource]...)
}

// Chain returns a resource and every resource that depends on it, directly
// or through others: what follows when the resource changes, such as the
// merges and publications of a mirror updated by a command (REQ-106). The
// resource comes first, and the others in the order of Order, so each one
// comes after everything it depends on.
//
// The resources are walked in the order of Order, so the dependencies of
// each resource have already been walked: a resource is in the chain when
// any resource it depends on directly is.
//
// This function was written by an AI agent (Claude).
func (d Dependencies) Chain(resource ResourceRef) []ResourceRef {
	inChain := map[ResourceRef]bool{resource: true}
	chain := []ResourceRef{resource}
	for _, ref := range d.order {
		if inChain[ref] {
			continue
		}
		if slices.ContainsFunc(d.direct[ref], func(dependency ResourceRef) bool { return inChain[dependency] }) {
			inChain[ref] = true
			chain = append(chain, ref)
		}
	}
	return chain
}

// Blocked returns the resources that cannot be updated in this execution
// because a resource they depend on, directly or through others, failed a
// step that blocks its dependents (REQ-098). They are returned in the order
// of Order. A resource that failed is not blocked by its own failure, but it
// is listed when a resource it depends on failed too.
//
// The resources are walked in the order of Order, so the dependencies of
// each resource have already been walked: a resource is blocked by each
// dependency that failed, and by whatever blocks each dependency.
//
// This function was written by an AI agent (Claude).
func (d Dependencies) Blocked(ctx context.Context, failures []FailedStep) []BlockedResource {
	ctx, span, log := startSpan(ctx, "Dependencies.Blocked", attribute.Int(attributeFailuresCount, len(failures)))
	defer span.End()

	failed := map[ResourceRef]bool{}
	for _, failure := range failures {
		if failure.Step.BlocksDependents() {
			failed[failure.Resource] = true
		}
	}

	blockers := map[ResourceRef][]ResourceRef{}
	var blocked []BlockedResource
	for _, resource := range d.order {
		by := d.blockersOf(resource, failed, blockers)
		if len(by) == 0 {
			continue
		}
		blockers[resource] = by
		result := BlockedResource{Resource: resource, By: by}
		if publication, ok := d.publications[resource]; ok {
			result.Components = blockedComponents(publication, func(origin ResourceRef) bool {
				return failed[origin] || len(blockers[origin]) > 0
			})
		}
		log.DebugContext(ctx, "resource is blocked by a failed resource", logKeyResource, resource.String(), logKeyCount, len(by))
		blocked = append(blocked, result)
	}
	span.SetAttributes(attribute.Int(attributeBlockedCount, len(blocked)))
	return blocked
}

// blockersOf returns the failed resources that block a resource: each of
// its dependencies that failed, and whatever blocks each dependency, which
// was found before because dependencies come first in the order. Each
// failed resource is listed once.
//
// This function was written by an AI agent (Claude).
func (d Dependencies) blockersOf(resource ResourceRef, failed map[ResourceRef]bool, blockers map[ResourceRef][]ResourceRef) []ResourceRef {
	var by []ResourceRef
	appendOnce := func(ref ResourceRef) {
		if !slices.Contains(by, ref) {
			by = append(by, ref)
		}
	}
	for _, dependency := range d.direct[resource] {
		if failed[dependency] {
			appendOnce(dependency)
		}
		for _, blocker := range blockers[dependency] {
			appendOnce(blocker)
		}
	}
	return by
}

// blockedComponents returns the components of a publication that are
// blocked, in the order of the publication: those whose origin is unusable,
// as the function says, and those promoted from a blocked component,
// directly or along a chain of promotions.
//
// This function was written by an AI agent (Claude).
func blockedComponents(publication Publication, unusable func(ResourceRef) bool) []string {
	var names []string
	for _, component := range publication.Components {
		if componentBlocked(publication, component, unusable) {
			names = append(names, component.Name)
		}
	}
	return names
}

// componentBlocked follows the chain of promotions from a component up to
// the component that has an origin, and reports whether that origin is
// unusable. A chain that reaches a missing component, or loops, which the
// configuration checks do not allow, is not blocked.
//
// This function was written by an AI agent (Claude).
func componentBlocked(publication Publication, component Component, unusable func(ResourceRef) bool) bool {
	passed := map[string]bool{}
	for component.Origin == nil {
		if passed[component.Name] {
			return false
		}
		passed[component.Name] = true
		next, exists := publication.Component(component.PromotedFrom)
		if !exists {
			return false
		}
		component = next
	}
	return unusable(*component.Origin)
}
