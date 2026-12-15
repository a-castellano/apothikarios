package domain

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.opentelemetry.io/otel/attribute"
)

// AptlyMirror is a mirror as aptly has it.
//
// This type was written by an AI agent (Claude).
type AptlyMirror struct {
	// Name is the name of the mirror.
	Name string
	// ArchiveURL is the archive URL of the original repository.
	ArchiveURL string
	// Distribution is the mirrored distribution.
	Distribution string
	// Components are the mirrored components.
	Components []string
	// Architectures are the mirrored architectures.
	Architectures []string
	// DownloadSources says whether source packages are downloaded.
	DownloadSources bool
}

// AptlyLocalRepo is a local repo as aptly has it.
//
// This type was written by an AI agent (Claude).
type AptlyLocalRepo struct {
	// Name is the name of the local repo.
	Name string
}

// AptlyResources holds the resources that aptly has: mirrors, local repos
// and publications. Merges are snapshots in aptly, so they are not here.
//
// This type was written by an AI agent (Claude).
type AptlyResources struct {
	// Mirrors are the mirrors of aptly.
	Mirrors []AptlyMirror
	// LocalRepos are the local repos of aptly.
	LocalRepos []AptlyLocalRepo
	// Publications are the publications of aptly.
	Publications []AptlyPublication
	// Snapshots are the snapshots of aptly. Those that Apothikarios made for
	// a resource missing from the configuration go with that resource
	// (REQ-107, decision 0005).
	Snapshots []Snapshot
}

// Discrepancy is a setting of a resource that differs between the
// configuration and aptly (REQ-033). It is an error.
//
// This type was written by an AI agent (Claude).
type Discrepancy struct {
	// Resource is the resource of the configuration.
	Resource ResourceRef
	// Field is the setting that differs, with the name of the configuration.
	Field string
	// Configured is the value of the configuration.
	Configured string
	// Actual is the value in aptly.
	Actual string
}

// UnmanagedResource is a resource of aptly that the configuration does not
// define (REQ-034), with the snapshots that Apothikarios made for it
// (REQ-107). Publications of aptly are named by their prefix and
// distribution.
//
// This type was written by an AI agent (Claude).
type UnmanagedResource struct {
	// Kind is the kind of the resource.
	Kind ResourceKind
	// Name is the name of the resource in aptly or, when aptly only has its
	// snapshots, the name in its snapshot names.
	Name string
	// Snapshots are the names of the snapshots that Apothikarios made for
	// the resource, oldest first: those of a mirror, a local repo or a
	// merge, and the merges generated for the components of a publication
	// (decision 0005).
	Snapshots []string
	// OnlySnapshots says that aptly has only the snapshots of the resource:
	// a merge, which aptly stores as snapshots, or a mirror, a local repo
	// or a publication that aptly no longer has, for example after a
	// removal that failed halfway.
	OnlySnapshots bool
}

// Comparison is the result of comparing the resources of the configuration
// with those of aptly.
//
// This type was written by an AI agent (Claude).
type Comparison struct {
	// ToCreate are the resources of the configuration that aptly does not
	// have yet (REQ-031).
	ToCreate []ResourceRef
	// Discrepancies are the settings that differ (REQ-033).
	Discrepancies []Discrepancy
	// Unmanaged are the resources of aptly missing from the configuration,
	// with their snapshots, which are a configuration warning (REQ-034,
	// REQ-107).
	Unmanaged []UnmanagedResource
}

// CompareWithAptly compares the mirrors, local repos and publications of the
// configuration with those of aptly (REQ-031, REQ-033, REQ-034).
//
// The settings compared are those that aptly keeps:
//
//   - Mirrors cannot be modified (REQ-048): their archive URL, distribution,
//     components and source download are compared, and their architectures
//     only when the configuration sets them, since otherwise aptly chooses
//     them. URLs are compared without a trailing slash, and lists as sets.
//   - Local repos cannot be modified, but aptly keeps nothing of them that
//     the configuration sets, and comments are not compared (REQ-016).
//   - Publications are identified by prefix and distribution. They must
//     publish snapshots (REQ-064) and have the same components. The
//     snapshot each component publishes is not a discrepancy (REQ-033).
//
// Merges are not compared: aptly stores them as snapshots. A merge missing
// from the configuration is still reported, through its snapshots, like
// the snapshots of the other resources missing from it (REQ-107).
//
// This function was written by an AI agent (Claude).
func CompareWithAptly(ctx context.Context, desired Resources, actual AptlyResources) Comparison {
	ctx, span, log := startSpan(ctx, "CompareWithAptly")
	defer span.End()

	var result Comparison
	compareMirrors(desired.Mirrors, actual.Mirrors, &result)
	compareLocalRepos(desired.LocalRepos, actual.LocalRepos, &result)
	comparePublications(desired.Publications, actual.Publications, &result)
	compareSnapshots(desired, actual, &result)

	slices.SortFunc(result.Unmanaged, func(a, b UnmanagedResource) int {
		if c := strings.Compare(string(a.Kind), string(b.Kind)); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
	span.SetAttributes(attribute.Int(attributeDiscrepancies, len(result.Discrepancies)))
	log.DebugContext(ctx, "configuration compared with aptly", logKeyCount, len(result.Discrepancies))
	return result
}

// compareSnapshots gives each resource missing from the configuration the
// snapshots that Apothikarios made for it (REQ-107, decision 0005).
// Snapshots are grouped by the resource in their names, and the groups of a
// resource of the configuration, or whose names do not follow the pattern,
// are left out. A group goes with the resource of aptly missing from the
// configuration that it belongs to: a mirror or a local repo by its name,
// and a publication through the snapshots it publishes, since its snapshots
// carry the name it had in the configuration and aptly names it by prefix
// and distribution. A group without such a resource is reported on its own,
// as a resource of which aptly only has the snapshots.
//
// This function was written by an AI agent (Claude).
func compareSnapshots(desired Resources, actual AptlyResources, result *Comparison) {
	groups, order := missingSnapshotGroups(desired, actual.Snapshots)
	entries := map[ResourceRef]int{}
	for i, resource := range result.Unmanaged {
		if resource.Kind != KindPublication {
			entries[ResourceRef{Kind: resource.Kind, Name: resource.Name}] = i
		}
	}
	publisher := unmanagedPublishers(result.Unmanaged, actual.Publications)
	for _, ref := range order {
		snapshots := groups[ref]
		entry, found := entries[ref]
		if ref.Kind == KindPublication {
			entry, found = publishedBy(snapshots, publisher)
		}
		if found {
			result.Unmanaged[entry].Snapshots = append(result.Unmanaged[entry].Snapshots, snapshots...)
			continue
		}
		result.Unmanaged = append(result.Unmanaged, UnmanagedResource{Kind: ref.Kind, Name: ref.Name, Snapshots: snapshots, OnlySnapshots: true})
	}
}

// missingSnapshotGroups returns the names of the snapshots of each resource
// missing from the configuration, oldest first, and those resources in the
// order of their first snapshot, so that the result is always the same.
// The merges generated for the components of a publication are grouped
// under the publication.
//
// This function was written by an AI agent (Claude).
func missingSnapshotGroups(desired Resources, snapshots []Snapshot) (map[ResourceRef][]string, []ResourceRef) {
	configured := map[ResourceRef]bool{}
	for _, mirror := range desired.Mirrors {
		configured[mirror.Ref()] = true
	}
	for _, repo := range desired.LocalRepos {
		configured[repo.Ref()] = true
	}
	for _, merge := range desired.Merges {
		configured[merge.Ref()] = true
	}
	for _, publication := range desired.Publications {
		configured[publication.Ref()] = true
	}
	sorted := slices.Clone(snapshots)
	sortByCreation(sorted)
	groups := map[ResourceRef][]string{}
	var order []ResourceRef
	for _, snapshot := range sorted {
		parsed, ok := ParseSnapshotName(snapshot.Name)
		if !ok {
			continue
		}
		ref := ResourceRef{Kind: parsed.Owner.Kind, Name: parsed.Owner.Name}
		if configured[ref] {
			continue
		}
		if _, seen := groups[ref]; !seen {
			order = append(order, ref)
		}
		groups[ref] = append(groups[ref], snapshot.Name)
	}
	return groups, order
}

// unmanagedPublishers returns, for each snapshot that a publication of
// aptly missing from the configuration publishes, the entry of that
// publication among the unmanaged resources.
//
// This function was written by an AI agent (Claude).
func unmanagedPublishers(unmanaged []UnmanagedResource, publications []AptlyPublication) map[string]int {
	entries := map[string]int{}
	for i, resource := range unmanaged {
		if resource.Kind == KindPublication {
			entries[resource.Name] = i
		}
	}
	publisher := map[string]int{}
	for _, publication := range publications {
		entry, ok := entries[publication.Key().String()]
		if !ok {
			continue
		}
		for _, snapshot := range publication.Sources {
			publisher[snapshot] = entry
		}
	}
	return publisher
}

// publishedBy returns the entry of the publication of aptly, missing from
// the configuration, that publishes any of the snapshots, and whether there
// is one.
//
// This function was written by an AI agent (Claude).
func publishedBy(snapshots []string, publisher map[string]int) (int, bool) {
	for _, snapshot := range snapshots {
		if entry, ok := publisher[snapshot]; ok {
			return entry, true
		}
	}
	return 0, false
}

// compareMirrors adds to the result the mirrors to create, their
// discrepancies, and the mirrors of aptly missing from the configuration.
//
// This function was written by an AI agent (Claude).
func compareMirrors(desired []Mirror, actual []AptlyMirror, result *Comparison) {
	inAptly := map[string]AptlyMirror{}
	for _, mirror := range actual {
		inAptly[mirror.Name] = mirror
	}
	for _, mirror := range desired {
		existing, ok := inAptly[mirror.Name]
		if !ok {
			result.ToCreate = append(result.ToCreate, mirror.Ref())
			continue
		}
		delete(inAptly, mirror.Name)
		result.Discrepancies = append(result.Discrepancies, mirrorDiscrepancies(mirror, existing)...)
	}
	for name := range inAptly {
		result.Unmanaged = append(result.Unmanaged, UnmanagedResource{Kind: KindMirror, Name: name})
	}
}

// compareLocalRepos adds to the result the local repos to create and the
// local repos of aptly missing from the configuration.
//
// This function was written by an AI agent (Claude).
func compareLocalRepos(desired []LocalRepo, actual []AptlyLocalRepo, result *Comparison) {
	inAptly := map[string]bool{}
	for _, repo := range actual {
		inAptly[repo.Name] = true
	}
	for _, repo := range desired {
		if !inAptly[repo.Name] {
			result.ToCreate = append(result.ToCreate, repo.Ref())
			continue
		}
		delete(inAptly, repo.Name)
	}
	for name := range inAptly {
		result.Unmanaged = append(result.Unmanaged, UnmanagedResource{Kind: KindLocalRepo, Name: name})
	}
}

// comparePublications adds to the result the publications to create, their
// discrepancies, and the publications of aptly missing from the
// configuration, named by prefix and distribution.
//
// This function was written by an AI agent (Claude).
func comparePublications(desired []Publication, actual []AptlyPublication, result *Comparison) {
	inAptly := map[PublicationKey]AptlyPublication{}
	for _, publication := range actual {
		inAptly[publication.Key()] = publication
	}
	for _, publication := range desired {
		existing, ok := inAptly[publication.Key()]
		if !ok {
			result.ToCreate = append(result.ToCreate, publication.Ref())
			continue
		}
		delete(inAptly, publication.Key())
		result.Discrepancies = append(result.Discrepancies, publicationDiscrepancies(publication, existing)...)
	}
	for key := range inAptly {
		result.Unmanaged = append(result.Unmanaged, UnmanagedResource{Kind: KindPublication, Name: key.String()})
	}
}

// mirrorDiscrepancies returns the settings of a mirror that differ from
// aptly.
//
// This function was written by an AI agent (Claude).
func mirrorDiscrepancies(mirror Mirror, existing AptlyMirror) []Discrepancy {
	var found []Discrepancy
	add := func(field, configured, actual string) {
		found = append(found, Discrepancy{Resource: mirror.Ref(), Field: field, Configured: configured, Actual: actual})
	}
	original := mirror.Original
	if strings.TrimRight(original.URL, "/") != strings.TrimRight(existing.ArchiveURL, "/") {
		add("original_repo.url", original.URL, existing.ArchiveURL)
	}
	if original.Distribution != existing.Distribution {
		add("original_repo.distribution", original.Distribution, existing.Distribution)
	}
	if !sameSet(original.Components, existing.Components) {
		add("original_repo.components", strings.Join(original.Components, ","), strings.Join(existing.Components, ","))
	}
	if len(original.Architectures) > 0 && !sameSet(original.Architectures, existing.Architectures) {
		add("original_repo.architectures", strings.Join(original.Architectures, ","), strings.Join(existing.Architectures, ","))
	}
	if original.DownloadSources != existing.DownloadSources {
		add("original_repo.download_sources", strconv.FormatBool(original.DownloadSources), strconv.FormatBool(existing.DownloadSources))
	}
	return found
}

// publicationDiscrepancies returns the settings of a publication that differ
// from aptly.
//
// This function was written by an AI agent (Claude).
func publicationDiscrepancies(publication Publication, existing AptlyPublication) []Discrepancy {
	var found []Discrepancy
	if existing.SourceKind != PublicationSourceKindSnapshot {
		found = append(found, Discrepancy{Resource: publication.Ref(), Field: "source_kind", Configured: PublicationSourceKindSnapshot, Actual: existing.SourceKind})
	}
	configured := make([]string, 0, len(publication.Components))
	for _, component := range publication.Components {
		configured = append(configured, component.Name)
	}
	actual := make([]string, 0, len(existing.Sources))
	for component := range existing.Sources {
		actual = append(actual, component)
	}
	if !sameSet(configured, actual) {
		slices.Sort(configured)
		slices.Sort(actual)
		found = append(found, Discrepancy{Resource: publication.Ref(), Field: "components", Configured: strings.Join(configured, ","), Actual: strings.Join(actual, ",")})
	}
	return found
}

// sameSet reports whether two lists hold the same values, whatever their
// order and repetitions.
//
// This function was written by an AI agent (Claude).
func sameSet(a, b []string) bool {
	setA := keySet(a)
	setB := keySet(b)
	if len(setA) != len(setB) {
		return false
	}
	for value := range setA {
		if !setB[value] {
			return false
		}
	}
	return true
}
