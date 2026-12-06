package domain

import (
	"context"
	"fmt"
	"slices"

	"go.opentelemetry.io/otel/attribute"
)

// PublicationSourceKindSnapshot is the source kind of a publication that
// publishes snapshots, the only kind Apothikarios uses (REQ-064).
const PublicationSourceKindSnapshot = "snapshot"

// AptlyPublication is a publication as aptly has it.
//
// This type was written by an AI agent (Claude).
type AptlyPublication struct {
	// Prefix is the publication prefix; the root is ".".
	Prefix string
	// Distribution is the publication distribution.
	Distribution string
	// SourceKind is what the publication publishes: snapshot or local.
	SourceKind string
	// Sources holds, for each component, the snapshot (or local repo) that
	// it publishes now.
	Sources map[string]string
}

// PublicationKey identifies a publication in aptly: its prefix and its
// distribution (REQ-061).
//
// This type was written by an AI agent (Claude).
type PublicationKey struct {
	// Prefix is the publication prefix; the root is ".".
	Prefix string
	// Distribution is the publication distribution.
	Distribution string
}

// String returns the key as "<prefix>/<distribution>".
//
// This function was written by an AI agent (Claude).
func (k PublicationKey) String() string {
	return k.Prefix + "/" + k.Distribution
}

// Key returns the key of the publication of the configuration.
//
// This function was written by an AI agent (Claude).
func (p Publication) Key() PublicationKey {
	return PublicationKey{Prefix: p.Prefix, Distribution: p.Distribution}
}

// Key returns the key of the publication in aptly.
//
// This function was written by an AI agent (Claude).
func (p AptlyPublication) Key() PublicationKey {
	return PublicationKey{Prefix: p.Prefix, Distribution: p.Distribution}
}

// PromotionError reports a component whose promotion cannot be followed: it
// is promoted from a component that the publication does not have, or its
// chain of promotions loops back on itself (REQ-067).
//
// This type was written by an AI agent (Claude).
type PromotionError struct {
	// Publication is the name of the publication.
	Publication string
	// Component is the component whose promotion fails.
	Component string
	// Reason says what is wrong.
	Reason string
}

// Error returns the message of the error.
//
// This function was written by an AI agent (Claude).
func (e *PromotionError) Error() string {
	return fmt.Sprintf("component %s of publication %s: %s", e.Component, e.Publication, e.Reason)
}

// PlanComponentMerges works out, for each component of a publication whose
// origin is a mirror and that publishes several of its snapshots, the merge
// that Apothikarios generates for it (REQ-052). Those merges follow the rule
// of decision 0011: a new one is generated when there is none yet, or when
// any snapshot it uses is newer than the latest one.
//
// Pinned components publish their pinned snapshot, so they get no merge. A
// component that uses a single snapshot publishes it directly, and one
// whose mirror has no snapshot yet gets nothing until it has one.
//
// This function was written by an AI agent (Claude).
func PlanComponentMerges(ctx context.Context, publication Publication, index SnapshotIndex) ([]MergePlan, error) {
	ctx, span, log := startSpan(ctx, "PlanComponentMerges", resourceAttributes(publication.Ref())...)
	defer span.End()

	var plans []MergePlan
	for _, component := range publication.Components {
		if component.Origin == nil || component.Origin.Kind != KindMirror || component.PinnedSnapshot != "" {
			continue
		}
		selected, err := SelectSnapshots(ctx, OwnerOf(*component.Origin), component.Selection, index)
		if err != nil {
			// SelectSnapshots already recorded the error event.
			markSpanFailed(ctx, span, log, "cannot select the snapshots of a publication component", err)
			return nil, err
		}
		if len(selected) < 2 {
			continue
		}
		owner := ComponentOwner(publication.Name, component.Name)
		plans = append(plans, MergePlan{
			Owner:    owner,
			Sources:  snapshotNames(selected),
			Rule:     ruleOrDefault(component.Rule),
			Generate: needsGeneration(selected, index.Of(owner), true),
		})
	}
	span.SetAttributes(attribute.Int(attributeSnapshotsCount, len(plans)))
	log.DebugContext(ctx, "component merges planned", logKeyResource, publication.Name, logKeyCount, len(plans))
	return plans, nil
}

// PublicationPlan says what each component of a publication publishes after
// an update, and whether the publication has to be created or changed.
//
// This type was written by an AI agent (Claude).
type PublicationPlan struct {
	// Publication is the name of the publication in the configuration.
	Publication string
	// Create says that the publication is not in aptly yet.
	Create bool
	// Changed says that at least one component publishes another snapshot
	// than now. It is always true when Create is true.
	Changed bool
	// Ready says that every component has a snapshot to publish. A
	// publication that is not ready cannot be created yet.
	Ready bool
	// Targets holds, for each component, the snapshot it publishes after
	// the update.
	Targets map[string]string
	// Waiting lists the components that have nothing to publish yet,
	// because their origin has no snapshot or their merge is not generated.
	Waiting []string
}

// PlanPublication works out what each component of a publication publishes
// after an update (REQ-064 to REQ-067, decision 0011), given what aptly
// publishes now, or nil when the publication is not in aptly yet.
//
// Components that are not promoted publish their pinned snapshot, or else
// the latest snapshot of their origin. A component whose origin is a mirror
// and that uses several of its snapshots publishes the latest merge
// generated for it, so PlanComponentMerges has to run, and its merges be
// generated, before this plan.
//
// A promoted component takes what the component it is promoted from
// publishes now, and only when that component changes: if both change in
// the same update, the promoted one takes what the other had before, so
// chains such as latest, pre and main move one step at a time. When the
// publication is created there is nothing published yet, so a promoted
// component starts with what its source component starts with.
//
// A component with nothing to publish keeps what it publishes now, or
// leaves the publication not ready when it is created.
//
// This function was written by an AI agent (Claude).
func PlanPublication(ctx context.Context, publication Publication, index SnapshotIndex, current *AptlyPublication) (PublicationPlan, error) {
	ctx, span, log := startSpan(ctx, "PlanPublication", resourceAttributes(publication.Ref())...)
	defer span.End()

	planner := publicationPlanner{publication: publication, current: current, targets: map[string]string{}, resolving: map[string]bool{}}

	// Components that are not promoted first: their target only depends
	// on their pin or their origin.
	if err := planner.planBaseTargets(ctx, index); err != nil {
		// SelectSnapshots already recorded the error event.
		markSpanFailed(ctx, span, log, "cannot work out what a publication component publishes", err)
		return PublicationPlan{}, err
	}
	// Promoted components next, each after the component it is promoted
	// from, following the chains of promotions.
	for _, component := range publication.Components {
		if err := planner.planPromotion(component); err != nil {
			failSpan(ctx, span, log, "cannot follow the promotions of a publication", err)
			return PublicationPlan{}, err
		}
	}

	plan := planner.plan()
	span.SetAttributes(attribute.Bool(attributePublicationChanged, plan.Changed))
	log.DebugContext(ctx, "publication planned", logKeyResource, publication.Name, logKeyCount, len(plan.Targets))
	return plan, nil
}

// publicationPlanner holds the work in progress of PlanPublication.
//
// This type was written by an AI agent (Claude).
type publicationPlanner struct {
	// publication is the publication of the configuration.
	publication Publication
	// current is what aptly publishes now, or nil for a new publication.
	current *AptlyPublication
	// targets holds the components whose target is already known.
	targets map[string]string
	// resolving holds the promoted components being resolved, to detect
	// loops of promotions.
	resolving map[string]bool
}

// published returns the snapshot that a component publishes now in aptly,
// and whether it publishes one.
//
// This function was written by an AI agent (Claude).
func (p *publicationPlanner) published(component string) (string, bool) {
	if p.current == nil {
		return "", false
	}
	snapshot, ok := p.current.Sources[component]
	return snapshot, ok
}

// planBaseTargets sets the target of every component that is not promoted:
// what baseTarget gives or, when it gives nothing, what it publishes now.
//
// This function was written by an AI agent (Claude).
func (p *publicationPlanner) planBaseTargets(ctx context.Context, index SnapshotIndex) error {
	for _, component := range p.publication.Components {
		if component.PromotedFrom != "" {
			continue
		}
		target, ok, err := baseTarget(ctx, p.publication, component, index)
		if err != nil {
			return err
		}
		if !ok {
			target, ok = p.published(component.Name)
		}
		if ok {
			p.targets[component.Name] = target
		}
	}
	return nil
}

// planPromotion sets the target of a promoted component, after resolving the
// component it is promoted from, recursively along the chain:
//
//   - When either of them is not published yet, the promoted component
//     starts with what its source starts with.
//   - When the source changes, the promoted component takes what the source
//     publishes now.
//   - Otherwise it keeps what it publishes now.
//
// A component that is already resolved, or that is not promoted, is left as
// it is.
//
// This function was written by an AI agent (Claude).
func (p *publicationPlanner) planPromotion(component Component) error {
	if _, done := p.targets[component.Name]; done || component.PromotedFrom == "" {
		return nil
	}
	if p.resolving[component.Name] {
		return &PromotionError{Publication: p.publication.Name, Component: component.Name, Reason: "its promotions loop back on itself"}
	}
	source, ok := p.publication.Component(component.PromotedFrom)
	if !ok {
		return &PromotionError{Publication: p.publication.Name, Component: component.Name, Reason: "it is promoted from a component that does not exist"}
	}
	p.resolving[component.Name] = true
	if err := p.planPromotion(source); err != nil {
		return err
	}
	delete(p.resolving, component.Name)

	sourceTarget, sourceHasTarget := p.targets[source.Name]
	sourceNow, sourceIsPublished := p.published(source.Name)
	ownNow, ownIsPublished := p.published(component.Name)
	switch {
	case !ownIsPublished || !sourceIsPublished:
		if sourceHasTarget {
			p.targets[component.Name] = sourceTarget
		}
	case sourceHasTarget && sourceTarget != sourceNow:
		p.targets[component.Name] = sourceNow
	default:
		p.targets[component.Name] = ownNow
	}
	return nil
}

// plan returns the plan from the targets: the components that wait, whether
// any component changes, and whether the publication is ready.
//
// This function was written by an AI agent (Claude).
func (p *publicationPlanner) plan() PublicationPlan {
	plan := PublicationPlan{Publication: p.publication.Name, Create: p.current == nil, Targets: p.targets}
	for _, component := range p.publication.Components {
		target, ok := p.targets[component.Name]
		if !ok {
			plan.Waiting = append(plan.Waiting, component.Name)
			continue
		}
		if now, published := p.published(component.Name); !published || now != target {
			plan.Changed = true
		}
	}
	slices.Sort(plan.Waiting)
	plan.Ready = len(plan.Waiting) == 0
	return plan
}

// baseTarget returns the snapshot that a component that is not promoted
// publishes now, and whether it has one: its pinned snapshot, the latest
// snapshot of its origin or, for a mirror origin with several selected
// snapshots, the latest merge generated for it.
//
// This function was written by an AI agent (Claude).
func baseTarget(ctx context.Context, publication Publication, component Component, index SnapshotIndex) (string, bool, error) {
	if component.PinnedSnapshot != "" {
		return component.PinnedSnapshot, true, nil
	}
	if component.Origin == nil {
		return "", false, nil
	}
	if component.Origin.Kind != KindMirror {
		latest, ok := index.Latest(OwnerOf(*component.Origin))
		return latest.Name, ok, nil
	}
	selected, err := SelectSnapshots(ctx, OwnerOf(*component.Origin), component.Selection, index)
	if err != nil {
		return "", false, err
	}
	switch len(selected) {
	case 0:
		return "", false, nil
	case 1:
		return selected[0].Name, true, nil
	default:
		latest, ok := index.Latest(ComponentOwner(publication.Name, component.Name))
		return latest.Name, ok, nil
	}
}
