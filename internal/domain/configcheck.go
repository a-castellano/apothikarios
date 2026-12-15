package domain

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"go.opentelemetry.io/otel/attribute"
)

// CheckConfiguration checks a configuration that has passed the schema, and
// returns every error it finds (REQ-013, REQ-014, decision 0004), joined with
// errors.Join, each one as a *ConfigurationError. It returns nil when the
// configuration is consistent.
//
// The check has two steps. Building the domain model parses every schedule
// (decision 0003); if any of them is not valid, the check ends there and the
// semantic checks do not run. The semantic checks then report, in this
// order:
//
//   - Two local repos with the same packages_folder, and two mirrors with
//     the same original_repo (REQ-010).
//   - A keep_last smaller than the largest N of last that uses a mirror or a
//     local repo; a retention with only keep_days is accepted (REQ-053).
//   - For each merge: sources that are not in the configuration (REQ-028),
//     the same source twice (REQ-010), and names in list that are not
//     snapshots of that source (decision 0005).
//   - Two publications with the same prefix and distribution (REQ-010).
//   - For each publication: its signing, which needs a signing key of the
//     configuration unless the publication says sign: false (REQ-063,
//     REQ-028); origins that are not in the configuration and list names
//     that are not snapshots of the mirror (REQ-028), a pinned_snapshot that
//     is not a snapshot of the origin or, for a mirror origin, of the
//     publication (decision 0005), a promoted_from that names a component
//     the publication does not have, a promoted component that is pinned,
//     and promotions that loop (REQ-067).
//
// This function was written by an AI agent (Claude). The check of
// pinned_snapshot was added later by an AI agent (Claude).
func CheckConfiguration(ctx context.Context, configuration Configuration) error {
	ctx, span, log := startSpan(ctx, "CheckConfiguration")
	defer span.End()

	errs := scheduleErrors(configuration)
	if len(errs) == 0 {
		errs = semanticErrors(configuration)
	}
	span.SetAttributes(attribute.Int(attributeConfigurationErrors, len(errs)))
	if len(errs) == 0 {
		log.DebugContext(ctx, "configuration is consistent")
		return nil
	}
	err := errors.Join(errs...)
	failSpan(ctx, span, log, "configuration is not valid", err)
	return err
}

// resourceError returns the error of a problem found in a property of a
// resource.
//
// This function was written by an AI agent (Claude).
func resourceError(ref ResourceRef, property, problem string) error {
	return &ConfigurationError{Resource: &ref, Property: property, Problem: problem}
}

// scheduleAt is a schedule of the configuration and where it is.
//
// This type was written by an AI agent (Claude).
type scheduleAt struct {
	// resource is the resource that has the schedule, or nil for
	// execution_schedule.
	resource *ResourceRef
	// property is the configuration key of the schedule.
	property string
	// schedule is the schedule, or nil when it is not set.
	schedule *Schedule
}

// configurationSchedules returns every schedule field of the configuration,
// set or not, in the order of the file: the execution schedule, then the
// schedules of local repos, mirrors, merges and publications.
//
// This function was written by an AI agent (Claude).
func configurationSchedules(configuration Configuration) []scheduleAt {
	at := func(ref ResourceRef, property string, schedule *Schedule) scheduleAt {
		return scheduleAt{resource: &ref, property: property, schedule: schedule}
	}
	schedules := []scheduleAt{{property: "execution_schedule", schedule: configuration.ExecutionSchedule}}
	resources := configuration.Resources
	for _, repo := range resources.LocalRepos {
		schedules = append(schedules,
			at(repo.Ref(), "snapshot_schedule", repo.Snapshots.Schedule),
			at(repo.Ref(), "snapshot_clean_schedule", repo.CleanSchedule))
	}
	for _, mirror := range resources.Mirrors {
		schedules = append(schedules,
			at(mirror.Ref(), "update_schedule", mirror.UpdateSchedule),
			at(mirror.Ref(), "snapshot_schedule", mirror.Snapshots.Schedule),
			at(mirror.Ref(), "snapshot_clean_schedule", mirror.CleanSchedule))
	}
	for _, merge := range resources.Merges {
		schedules = append(schedules, at(merge.Ref(), "snapshot_clean_schedule", merge.CleanSchedule))
	}
	for _, publication := range resources.Publications {
		schedules = append(schedules, at(publication.Ref(), "update_schedule", publication.Update.Schedule))
	}
	return schedules
}

// scheduleErrors parses every schedule of the configuration and returns an
// error for each field element that is not valid, at the property of its
// field, such as snapshot_schedule.hour.
//
// This function was written by an AI agent (Claude).
func scheduleErrors(configuration Configuration) []error {
	var errs []error
	for _, at := range configurationSchedules(configuration) {
		if at.schedule == nil {
			continue
		}
		_, err := at.schedule.Parse()
		if err == nil {
			continue
		}
		// Parse joins one *InvalidScheduleError per element that is not
		// valid.
		for _, single := range err.(interface{ Unwrap() []error }).Unwrap() {
			var invalid *InvalidScheduleError
			if errors.As(single, &invalid) {
				errs = append(errs, &ConfigurationError{
					Resource: at.resource,
					Property: at.property + "." + string(invalid.Field),
					Problem:  fmt.Sprintf("%q: %s", invalid.Value, invalid.Reason),
					Err:      invalid,
				})
			}
		}
	}
	return errs
}

// semanticErrors runs the semantic checks on the resources of a
// configuration whose model was built, in the order that CheckConfiguration
// describes.
//
// This function was written by an AI agent (Claude).
func semanticErrors(configuration Configuration) []error {
	resources := configuration.Resources
	signingKeys := map[string]bool{}
	for _, key := range configuration.GPG.SigningKeys {
		signingKeys[key.Name] = true
	}
	declared := map[ResourceRef]bool{}
	for _, repo := range resources.LocalRepos {
		declared[repo.Ref()] = true
	}
	for _, mirror := range resources.Mirrors {
		declared[mirror.Ref()] = true
	}
	for _, merge := range resources.Merges {
		declared[merge.Ref()] = true
	}

	errs := duplicatedFolders(resources.LocalRepos)
	errs = append(errs, duplicatedOriginals(resources.Mirrors)...)
	errs = append(errs, retentionErrors(resources)...)
	for _, merge := range resources.Merges {
		errs = append(errs, mergeErrors(merge, declared)...)
	}
	errs = append(errs, duplicatedPublications(resources.Publications)...)
	for _, publication := range resources.Publications {
		errs = append(errs, signingErrors(publication, signingKeys)...)
		errs = append(errs, publicationErrors(publication, declared)...)
	}
	return errs
}

// duplicatedFolders reports each local repo whose packages_folder is the
// folder of an earlier local repo (REQ-010). Folders are compared once
// cleaned, so that /srv/packages/ and /srv/packages are the same folder.
// Nested folders are not reported (decision 0002).
//
// This function was written by an AI agent (Claude).
func duplicatedFolders(repos []LocalRepo) []error {
	var errs []error
	owners := map[string]string{}
	for _, repo := range repos {
		folder := filepath.Clean(repo.PackagesFolder)
		if owner, taken := owners[folder]; taken {
			errs = append(errs, resourceError(repo.Ref(), "packages_folder",
				fmt.Sprintf("local repo %q already uses the folder %q", owner, repo.PackagesFolder)))
			continue
		}
		owners[folder] = repo.Name
	}
	return errs
}

// originalKey returns a key that is the same for two original repositories
// that mirror the same content: the same URL, distribution, components,
// architectures and source packages, whatever the order of the lists.
//
// This function was written by an AI agent (Claude).
func originalKey(original OriginalRepo) string {
	components := slices.Sorted(slices.Values(original.Components))
	architectures := slices.Sorted(slices.Values(original.Architectures))
	return fmt.Sprintf("%q %q %q %q %t", original.URL, original.Distribution, components, architectures, original.DownloadSources)
}

// duplicatedOriginals reports each mirror whose original_repo is the same as
// that of an earlier mirror (REQ-010).
//
// This function was written by an AI agent (Claude).
func duplicatedOriginals(mirrors []Mirror) []error {
	var errs []error
	owners := map[string]string{}
	for _, mirror := range mirrors {
		key := originalKey(mirror.Original)
		if owner, taken := owners[key]; taken {
			errs = append(errs, resourceError(mirror.Ref(), "original_repo",
				fmt.Sprintf("mirror %q already mirrors the same original_repo", owner)))
			continue
		}
		owners[key] = mirror.Name
	}
	return errs
}

// lastUse is the largest N of last that uses a mirror or a local repo, and
// where it is used.
//
// This type was written by an AI agent (Claude).
type lastUse struct {
	// count is the N of last.
	count int
	// user says where the resource is used with that N, such as
	// merge "ubuntu" (sources[3]).
	user string
}

// largestLastUses returns, for each mirror and local repo used with last,
// the largest N that uses it: in the sources of merges and in the components
// of publications whose origin is a mirror (REQ-049). With equal N, the first
// use is kept.
//
// This function was written by an AI agent (Claude).
func largestLastUses(resources Resources) map[ResourceRef]lastUse {
	uses := map[ResourceRef]lastUse{}
	record := func(origin ResourceRef, selection SnapshotSelection, user string) {
		if selection.Mode == SelectLast && selection.Last > uses[origin].count {
			uses[origin] = lastUse{count: selection.Last, user: user}
		}
	}
	for _, merge := range resources.Merges {
		for i, source := range merge.Sources {
			record(source.Origin, source.Selection, fmt.Sprintf("merge %q (sources[%d])", merge.Name, i))
		}
	}
	for _, publication := range resources.Publications {
		for _, component := range publication.Components {
			if component.Origin != nil && component.Origin.Kind == KindMirror {
				record(*component.Origin, component.Selection,
					fmt.Sprintf("publication %q (components.%s)", publication.Name, component.Name))
			}
		}
	}
	return uses
}

// retentionErrors reports each local repo and mirror whose keep_last is
// smaller than the largest N of last that uses it (REQ-053). A resource
// without retention keeps every snapshot, and the developer decided that a
// retention with only keep_days is accepted.
//
// This function was written by an AI agent (Claude).
func retentionErrors(resources Resources) []error {
	uses := largestLastUses(resources)
	var errs []error
	check := func(ref ResourceRef, retention *Retention) {
		use, used := uses[ref]
		if !used || retention == nil || retention.KeepLast == 0 || retention.KeepLast >= use.count {
			return
		}
		errs = append(errs, resourceError(ref, "snapshot_retention.keep_last",
			fmt.Sprintf("keeps %d snapshots, but %s uses the last %d", retention.KeepLast, use.user, use.count)))
	}
	for _, repo := range resources.LocalRepos {
		check(repo.Ref(), repo.Retention)
	}
	for _, mirror := range resources.Mirrors {
		check(mirror.Ref(), mirror.Retention)
	}
	return errs
}

// notDeclared returns the problem of a reference to a resource that the
// configuration does not have.
//
// This function was written by an AI agent (Claude).
func notDeclared(ref ResourceRef) string {
	return fmt.Sprintf("%s %q is not in the configuration", ref.Kind, ref.Name)
}

// mergeErrors reports the sources of a merge that are not in the
// configuration (REQ-028), a source that appears again (REQ-010), and names
// in the list of a source that are not snapshots of it.
//
// This function was written by an AI agent (Claude).
func mergeErrors(merge Merge, declared map[ResourceRef]bool) []error {
	var errs []error
	positions := map[ResourceRef]int{}
	for i, source := range merge.Sources {
		property := fmt.Sprintf("sources[%d]", i)
		if !declared[source.Origin] {
			errs = append(errs, resourceError(merge.Ref(), property+"."+string(source.Origin.Kind), notDeclared(source.Origin)))
		}
		if first, repeated := positions[source.Origin]; repeated {
			errs = append(errs, resourceError(merge.Ref(), property,
				fmt.Sprintf("%s %q is already sources[%d]", source.Origin.Kind, source.Origin.Name, first)))
		} else {
			positions[source.Origin] = i
		}
		errs = append(errs, listErrors(merge.Ref(), property, source.Origin, source.Selection)...)
	}
	return errs
}

// problemNotSnapshotOf is the problem of a snapshot name, in a list or a
// pin, that is not the name of a snapshot of a resource: it takes the name,
// and the kind and name of the resource.
const problemNotSnapshotOf = "%q is not the name of a snapshot of %s %q"

// listErrors reports each name in a list selection that is not the name of
// a snapshot of the origin, following decision 0005. owner and property say
// where the selection is.
//
// This function was written by an AI agent (Claude).
func listErrors(owner ResourceRef, property string, origin ResourceRef, selection SnapshotSelection) []error {
	if selection.Mode != SelectList {
		return nil
	}
	var errs []error
	for i, name := range selection.List {
		if parsed, ok := ParseSnapshotName(name); ok && parsed.Owner == OwnerOf(origin) {
			continue
		}
		errs = append(errs, resourceError(owner, fmt.Sprintf("%s.list[%d]", property, i),
			fmt.Sprintf(problemNotSnapshotOf, name, origin.Kind, origin.Name)))
	}
	return errs
}

// duplicatedPublications reports each publication whose prefix and
// distribution are those of an earlier publication: aptly would see them as
// the same publication (REQ-010, REQ-061).
//
// This function was written by an AI agent (Claude).
func duplicatedPublications(publications []Publication) []error {
	var errs []error
	owners := map[[2]string]string{}
	for _, publication := range publications {
		key := [2]string{publication.Prefix, publication.Distribution}
		if owner, taken := owners[key]; taken {
			errs = append(errs, resourceError(publication.Ref(), "distribution",
				fmt.Sprintf("publication %q already uses prefix %q and distribution %q", owner, publication.Prefix, publication.Distribution)))
			continue
		}
		owners[key] = publication.Name
	}
	return errs
}

// publicationErrors reports the problems of the components of a
// publication: origins that are not in the configuration, list names that
// are not snapshots of the mirror, pinned snapshots that belong to another
// resource, promotions from a component that the
// publication does not have, pinned promoted components, and promotions that
// loop (REQ-028, REQ-067).
//
// This function was written by an AI agent (Claude).
func publicationErrors(publication Publication, declared map[ResourceRef]bool) []error {
	var errs []error
	for _, component := range publication.Components {
		property := "components." + component.Name
		if component.Origin != nil {
			errs = append(errs, originErrors(publication, property, component, declared)...)
		}
		if component.PromotedFrom != "" {
			errs = append(errs, promotionErrors(publication, property, component)...)
		}
	}
	return append(errs, promotionLoops(publication)...)
}

// signingErrors reports the signing of a publication that is not valid
// (REQ-063): a signed publication without a signing key, a signing key that
// the configuration does not have (REQ-028), and a publication that names a
// signing key and says sign: false. The schema already rejects the first and
// the last; they are reported here too so that the model is never taken as
// valid without them.
//
// This function was written by an AI agent (Claude).
func signingErrors(publication Publication, signingKeys map[string]bool) []error {
	signing := publication.Signing
	switch {
	case signing.Unsigned && signing.Key != "":
		return []error{resourceError(publication.Ref(), "signing_key", "a publication with sign: false cannot have a signing key")}
	case signing.Unsigned:
		return nil
	case signing.Key == "":
		return []error{resourceError(publication.Ref(), "signing_key", "a publication is signed unless it says sign: false, so it needs a signing key")}
	case !signingKeys[signing.Key]:
		return []error{resourceError(publication.Ref(), "signing_key", fmt.Sprintf("signing key %q is not in the configuration", signing.Key))}
	default:
		return nil
	}
}

// originErrors reports the origin of a component when it is not in the
// configuration, the names of its list that are not snapshots of its
// mirror, and a pinned snapshot that belongs to another resource.
//
// This function was written by an AI agent (Claude). The check of the
// pinned snapshot was added later by an AI agent (Claude).
func originErrors(publication Publication, property string, component Component, declared map[ResourceRef]bool) []error {
	var errs []error
	origin := *component.Origin
	if !declared[origin] {
		errs = append(errs, resourceError(publication.Ref(), property+"."+string(origin.Kind), notDeclared(origin)))
	}
	if origin.Kind == KindMirror {
		errs = append(errs, listErrors(publication.Ref(), property, origin, component.Selection)...)
	}
	if component.PinnedSnapshot != "" && !pinBelongs(publication, origin, component.PinnedSnapshot) {
		errs = append(errs, resourceError(publication.Ref(), property+".pinned_snapshot", pinProblem(publication, origin, component.PinnedSnapshot)))
	}
	return errs
}

// pinBelongs reports whether a pinned snapshot follows the pattern of
// decision 0005 and belongs to the origin of its component or, when the
// origin is a mirror, to the publication it is listed under: one of the
// merges generated for a component of that publication, which is what a
// component that publishes several snapshots of a mirror, or one promoted
// from it, publishes, and what publication inspect pins it to (REQ-102).
//
// This function was written by an AI agent (Claude).
func pinBelongs(publication Publication, origin ResourceRef, name string) bool {
	parsed, ok := ParseSnapshotName(name)
	if !ok {
		return false
	}
	if parsed.Owner == OwnerOf(origin) {
		return true
	}
	return origin.Kind == KindMirror && parsed.Owner.Kind == KindPublication && parsed.Owner.Name == publication.Name
}

// pinProblem returns the problem of a pinned snapshot that does not belong
// to its origin, naming the publication too when the origin is a mirror.
//
// This function was written by an AI agent (Claude).
func pinProblem(publication Publication, origin ResourceRef, name string) string {
	if origin.Kind == KindMirror {
		return fmt.Sprintf(problemNotSnapshotOf+" or of publication %q", name, origin.Kind, origin.Name, publication.Name)
	}
	return fmt.Sprintf(problemNotSnapshotOf, name, origin.Kind, origin.Name)
}

// promotionErrors reports a promoted component whose promoted_from names a
// component that the publication does not have, and a promoted component
// that is pinned: it always follows the component it is promoted from
// (REQ-067).
//
// This function was written by an AI agent (Claude).
func promotionErrors(publication Publication, property string, component Component) []error {
	var errs []error
	if _, exists := publication.Component(component.PromotedFrom); !exists {
		errs = append(errs, resourceError(publication.Ref(), property+".promoted_from",
			fmt.Sprintf("component %q is not in the publication", component.PromotedFrom)))
	}
	if component.PinnedSnapshot != "" {
		errs = append(errs, resourceError(publication.Ref(), property+".pinned_snapshot",
			fmt.Sprintf("a promoted component cannot be pinned: it always follows component %q", component.PromotedFrom)))
	}
	return errs
}

// promotionLoops reports each loop of promotions in a publication once
// (REQ-067). Each component is promoted from one component at most, so the
// promotions form chains, and a chain that comes back to a component it
// already passed is a loop. The loop is reported at the promoted_from of
// its member that comes first in the publication, listing the components
// from it, each one promoted from the next. A component that leads into a
// loop without being part of it is not reported again.
//
// This function was written by an AI agent (Claude).
func promotionLoops(publication Publication) []error {
	var errs []error
	reported := map[string]bool{}
	for _, component := range publication.Components {
		if reported[component.Name] {
			continue
		}
		loop := promotionLoop(publication, component)
		if loop == nil {
			continue
		}
		for _, name := range loop {
			reported[name] = true
		}
		errs = append(errs, resourceError(publication.Ref(), "components."+component.Name+".promoted_from",
			"promotions loop, each component promoted from the next: "+strings.Join(loop, " → ")))
	}
	return errs
}

// promotionLoop follows the promotions from a component and returns the
// names of the components of the chain, starting and ending with it, when
// the chain comes back to it; it returns nil when the chain ends, reaches a
// component that the publication does not have, or loops without passing
// through it again.
//
// This function was written by an AI agent (Claude).
func promotionLoop(publication Publication, start Component) []string {
	chain := []string{start.Name}
	passed := map[string]bool{start.Name: true}
	current := start
	for current.PromotedFrom != "" {
		next, exists := publication.Component(current.PromotedFrom)
		if !exists {
			return nil
		}
		chain = append(chain, next.Name)
		if next.Name == start.Name {
			return chain
		}
		if passed[next.Name] {
			return nil
		}
		passed[next.Name] = true
		current = next
	}
	return nil
}
