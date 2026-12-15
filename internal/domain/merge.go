package domain

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
)

// MergePlan says how a merge is generated now and whether it has to be. It
// serves both the merges of the configuration and the merges that
// Apothikarios generates for a publication component that publishes several
// snapshots of a mirror (REQ-052).
//
// This type was written by an AI agent (Claude).
type MergePlan struct {
	// Owner is the merge, or the publication component, the generated
	// snapshot belongs to.
	Owner SnapshotOwner
	// Sources are the snapshots to merge, in the order aptly merges them
	// (REQ-050, REQ-055).
	Sources []string
	// Rule is the merge rule, never empty.
	Rule MergeRule
	// Generate says whether a new merge has to be generated now.
	Generate bool
	// Waiting lists the sources that have no snapshot yet. While a source
	// is waiting, the merge cannot be generated and Generate is false.
	Waiting []ResourceRef
}

// PlanMerge works out how a merge of the configuration is generated now,
// and whether it has to be (REQ-054 to REQ-057, decision 0011).
//
// Each source contributes the snapshots that its selection chooses, oldest
// first, in its place in the order of the sources. A merge is generated
// when it has no snapshot yet, and, with RegenerateOnNewSnapshot, when any
// of the snapshots it would use was created after its latest snapshot. It
// is never generated while one of its sources has no snapshot.
//
// This function was written by an AI agent (Claude).
func PlanMerge(ctx context.Context, merge Merge, index SnapshotIndex) (MergePlan, error) {
	ctx, span, log := startSpan(ctx, "PlanMerge", resourceAttributes(merge.Ref())...)
	defer span.End()

	plan := MergePlan{Owner: OwnerOf(merge.Ref()), Rule: ruleOrDefault(merge.Rule)}
	var used []Snapshot
	for _, source := range merge.Sources {
		selected, err := SelectSnapshots(ctx, OwnerOf(source.Origin), source.Selection, index)
		if err != nil {
			// SelectSnapshots already recorded the error event.
			markSpanFailed(ctx, span, log, "cannot select the snapshots of a merge source", err)
			return MergePlan{}, err
		}
		if len(selected) == 0 {
			plan.Waiting = append(plan.Waiting, source.Origin)
			continue
		}
		used = append(used, selected...)
		plan.Sources = append(plan.Sources, snapshotNames(selected)...)
	}

	if len(plan.Waiting) == 0 {
		plan.Generate = needsGeneration(used, index.Of(plan.Owner), merge.RegenerateOnNewSnapshot)
	}
	span.SetAttributes(attribute.Bool(attributeMergeGenerate, plan.Generate))
	log.DebugContext(ctx, "merge planned", logKeyResource, merge.Name, logKeyCount, len(plan.Sources))
	return plan, nil
}

// needsGeneration applies the rule of decision 0011: a merge is generated
// when it has no snapshot yet and, when it regenerates, when any snapshot it
// uses was created after its latest snapshot.
//
// This function was written by an AI agent (Claude).
func needsGeneration(used []Snapshot, generated []Snapshot, regenerate bool) bool {
	if len(generated) == 0 {
		return true
	}
	if !regenerate {
		return false
	}
	latest := generated[len(generated)-1]
	for _, snapshot := range used {
		if snapshot.CreatedAt.After(latest.CreatedAt) {
			return true
		}
	}
	return false
}

// ruleOrDefault returns the rule, or MergeRuleSourceOrder when it is empty.
//
// This function was written by an AI agent (Claude).
func ruleOrDefault(rule MergeRule) MergeRule {
	if rule == "" {
		return MergeRuleSourceOrder
	}
	return rule
}
