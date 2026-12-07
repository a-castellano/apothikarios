package domain

import "fmt"

// ResourceKind is the kind of a resource, written as the configuration key of
// that kind in singular: mirror, local_repo, merge or publication. The same
// words are used in snapshot names (decision 0005) and in webhooks (decision
// 0010).
//
// This type was written by an AI agent (Claude).
type ResourceKind string

// The four kinds of resource that Apothikarios declares in its configuration
// and manages in aptly. Snapshots are not resources (REQ-069).
//
// These constants were written by an AI agent (Claude).
const (
	// KindMirror is a mirror of a remote repository.
	KindMirror ResourceKind = "mirror"
	// KindLocalRepo is a local repo linked to a directory of packages.
	KindLocalRepo ResourceKind = "local_repo"
	// KindMerge is a merge of several mirrors or local repos.
	KindMerge ResourceKind = "merge"
	// KindPublication is a publication, identified in aptly by its prefix
	// and distribution.
	KindPublication ResourceKind = "publication"
)

// Valid reports whether the kind is one of the four kinds of resource.
//
// This function was written by an AI agent (Claude).
func (k ResourceKind) Valid() bool {
	switch k {
	case KindMirror, KindLocalRepo, KindMerge, KindPublication:
		return true
	default:
		return false
	}
}

// ResourceRef names a resource of the configuration: its kind and its name.
// Merge sources and publication origins refer to resources with it.
//
// This type was written by an AI agent (Claude).
type ResourceRef struct {
	// Kind is the kind of the resource.
	Kind ResourceKind
	// Name is the name of the resource in the configuration.
	Name string
}

// String returns the reference as "<kind> <name>", for messages and logs.
//
// This function was written by an AI agent (Claude).
func (r ResourceRef) String() string {
	return fmt.Sprintf("%s %s", r.Kind, r.Name)
}

// Schedule is a schedule of the configuration, with the weekday, hour and
// minute fields of decision 0003, each one kept as the text the user wrote.
// Parse turns it into a ParsedSchedule, which finds its occurrences.
//
// This type was written by an AI agent (Claude).
type Schedule struct {
	// Weekday is the weekday field, in cron field syntax with numbers only.
	Weekday string
	// Hour is the hour field, in cron field syntax.
	Hour string
	// Minute is the minute field, in cron field syntax.
	Minute string
}

// SnapshotTrigger says when a snapshot of a mirror or a local repo is created
// (snapshot_trigger in decision 0002).
//
// This type was written by an AI agent (Claude).
type SnapshotTrigger string

// The two snapshot triggers of decision 0002.
//
// These constants were written by an AI agent (Claude).
const (
	// SnapshotOnNewPackages creates a single snapshot after each update or
	// synchronization that changes the packages (REQ-043, REQ-045).
	SnapshotOnNewPackages SnapshotTrigger = "snapshot_on_new_packages"
	// SnapshotOnSchedule creates snapshots when the snapshot schedule comes
	// due and the packages changed (REQ-070).
	SnapshotOnSchedule SnapshotTrigger = "snapshot_on_schedule"
)

// SnapshotPolicy says when the snapshots of a mirror or a local repo are
// created.
//
// This type was written by an AI agent (Claude).
type SnapshotPolicy struct {
	// Trigger is what creates the snapshots.
	Trigger SnapshotTrigger
	// Schedule is the snapshot schedule. It is set only when Trigger is
	// SnapshotOnSchedule.
	Schedule *Schedule
}

// Retention says which snapshots of a resource a cleaning keeps (REQ-074).
// A field set to zero is not set. A resource without retention keeps every
// snapshot (REQ-077), which is written as a nil *Retention.
//
// This type was written by an AI agent (Claude).
type Retention struct {
	// KeepLast keeps the given number of most recent snapshots.
	KeepLast int
	// KeepDays keeps the snapshots younger than the given number of days.
	KeepDays int
}

// MergeRule says what happens when two snapshots of a merge contain a package
// with the same name and architecture (REQ-055, REQ-056).
//
// This type was written by an AI agent (Claude).
type MergeRule string

// The three merge rules of decision 0002.
//
// These constants were written by an AI agent (Claude).
const (
	// MergeRuleSourceOrder keeps the package of the later source, as aptly
	// does by default. It is the default rule.
	MergeRuleSourceOrder MergeRule = "source_order"
	// MergeRuleLatest keeps the highest version, whatever its source
	// (aptly's latest option).
	MergeRuleLatest MergeRule = "latest"
	// MergeRuleNoRemove keeps every version of the packages that clash
	// (aptly's no-remove option).
	MergeRuleNoRemove MergeRule = "no_remove"
)

// SelectionMode says which snapshots of a mirror or a local repo are used
// where it is a merge source or a publication origin (REQ-049).
//
// This type was written by an AI agent (Claude).
type SelectionMode string

// The three selection modes of decision 0002.
//
// These constants were written by an AI agent (Claude).
const (
	// SelectLatest uses the most recent snapshot. It is the default.
	SelectLatest SelectionMode = "latest"
	// SelectLast uses the N most recent snapshots (REQ-051).
	SelectLast SelectionMode = "last"
	// SelectList uses the snapshots named in a fixed list (REQ-051).
	SelectList SelectionMode = "list"
)

// SnapshotSelection says which snapshots of a resource are used at one place
// of the configuration (the snapshots, last and list fields of decision 0002).
// Its zero value selects the latest snapshot.
//
// This type was written by an AI agent (Claude).
type SnapshotSelection struct {
	// Mode is the selection mode. An empty mode means SelectLatest.
	Mode SelectionMode
	// Last is the number of most recent snapshots, used with SelectLast.
	Last int
	// List holds the names of the snapshots, used with SelectList.
	List []string
}

// LocalRepo is a local repo of the configuration, linked to a directory of
// packages (REQ-037, REQ-038). Local repos cannot be modified, not even
// renamed: a renamed local repo is a different resource.
//
// This type was written by an AI agent (Claude).
type LocalRepo struct {
	// Name is the name of the local repo, in the configuration and in aptly.
	Name string
	// PackagesFolder is the directory whose packages are added to the repo,
	// read recursively (REQ-038).
	PackagesFolder string
	// MaintainSyncWithFolder makes every execution synchronize the repo one
	// to one with its directory (REQ-040).
	MaintainSyncWithFolder bool
	// Snapshots says when snapshots of the repo are created.
	Snapshots SnapshotPolicy
	// Retention is the retention of the snapshots of the repo, or nil.
	Retention *Retention
	// CleanSchedule is the cleaning schedule, or nil (REQ-079).
	CleanSchedule *Schedule
	// Comment is free text that belongs only to Apothikarios (REQ-016).
	Comment string
}

// Ref returns the reference of the local repo.
//
// This function was written by an AI agent (Claude).
func (r LocalRepo) Ref() ResourceRef {
	return ResourceRef{Kind: KindLocalRepo, Name: r.Name}
}

// OriginalRepo holds what a mirror mirrors. None of its fields can change for
// an existing mirror (REQ-048).
//
// This type was written by an AI agent (Claude).
type OriginalRepo struct {
	// URL is the archive URL of the original repository.
	URL string
	// Distribution is the distribution that is mirrored.
	Distribution string
	// Components are the components that are mirrored.
	Components []string
	// Architectures are the architectures that are mirrored. When empty,
	// aptly chooses them, and they are not compared with aptly.
	Architectures []string
	// DownloadSources says whether source packages are downloaded too.
	DownloadSources bool
}

// Mirror is a mirror of the configuration (REQ-044 to REQ-048).
//
// This type was written by an AI agent (Claude).
type Mirror struct {
	// Name is the name of the mirror, in the configuration and in aptly.
	Name string
	// Original holds what is mirrored, which cannot change.
	Original OriginalRepo
	// VerifySignatures says whether the signatures of the original
	// repository are verified (REQ-047).
	VerifySignatures bool
	// UpdateSchedule is the update schedule, or nil when the mirror is never
	// updated by Apothikarios on its own.
	UpdateSchedule *Schedule
	// Snapshots says when snapshots of the mirror are created.
	Snapshots SnapshotPolicy
	// Retention is the retention of the snapshots of the mirror, or nil.
	Retention *Retention
	// CleanSchedule is the cleaning schedule, or nil (REQ-079).
	CleanSchedule *Schedule
	// Comment is free text that belongs only to Apothikarios (REQ-016).
	Comment string
}

// Ref returns the reference of the mirror.
//
// This function was written by an AI agent (Claude).
func (m Mirror) Ref() ResourceRef {
	return ResourceRef{Kind: KindMirror, Name: m.Name}
}

// MergeSource is one source of a merge: a mirror or a local repo, and the
// snapshots of it that the merge uses (REQ-049, REQ-054).
//
// This type was written by an AI agent (Claude).
type MergeSource struct {
	// Origin is the mirror or the local repo.
	Origin ResourceRef
	// Selection says which of its snapshots are used.
	Selection SnapshotSelection
}

// Merge is a merge of the configuration (REQ-054 to REQ-059). An
// extraordinary merge is a merge whose sources all use SelectList.
//
// This type was written by an AI agent (Claude).
type Merge struct {
	// Name is the name of the merge in the configuration.
	Name string
	// Sources are the sources of the merge, in order: a package of a later
	// source wins with MergeRuleSourceOrder (REQ-055).
	Sources []MergeSource
	// Rule is the merge rule. An empty rule means MergeRuleSourceOrder.
	Rule MergeRule
	// RegenerateOnNewSnapshot generates the merge again each time one of
	// its sources gets a new snapshot (REQ-057).
	RegenerateOnNewSnapshot bool
	// Retention is the retention of the snapshots of the merge, or nil
	// (REQ-058).
	Retention *Retention
	// CleanSchedule is the cleaning schedule, or nil (REQ-079).
	CleanSchedule *Schedule
	// Comment is free text that belongs only to Apothikarios (REQ-016).
	Comment string
}

// Ref returns the reference of the merge.
//
// This function was written by an AI agent (Claude).
func (m Merge) Ref() ResourceRef {
	return ResourceRef{Kind: KindMerge, Name: m.Name}
}

// UpdateTrigger says when a publication is updated (REQ-065).
//
// This type was written by an AI agent (Claude).
type UpdateTrigger string

// The two update triggers of decision 0002.
//
// These constants were written by an AI agent (Claude).
const (
	// UpdateOnNewSnapshot updates the publication each time one of its
	// components should publish another snapshot.
	UpdateOnNewSnapshot UpdateTrigger = "update_on_new_snapshot"
	// UpdateOnSchedule updates the publication when its update schedule
	// comes due.
	UpdateOnSchedule UpdateTrigger = "update_on_schedule"
)

// UpdatePolicy says when a publication is updated. All its components share
// it (REQ-065).
//
// This type was written by an AI agent (Claude).
type UpdatePolicy struct {
	// Trigger is what updates the publication.
	Trigger UpdateTrigger
	// Schedule is the update schedule. It is set only when Trigger is
	// UpdateOnSchedule.
	Schedule *Schedule
}

// Component is a component of a publication (REQ-062). It has either an
// origin or a component it is promoted from, never both.
//
// This type was written by an AI agent (Claude).
type Component struct {
	// Name is the aptly component name, such as main.
	Name string
	// Origin is the mirror, local repo or merge whose snapshots the
	// component publishes, or nil for a promoted component.
	Origin *ResourceRef
	// PromotedFrom is the name of the component of the same publication it
	// is promoted from, or empty (REQ-067).
	PromotedFrom string
	// Selection says which snapshots of a mirror origin are published. It
	// is only used when the origin is a mirror (REQ-049).
	Selection SnapshotSelection
	// Rule combines several snapshots of a mirror origin. An empty rule
	// means MergeRuleSourceOrder (REQ-050).
	Rule MergeRule
	// PinnedSnapshot is the snapshot that the component always publishes,
	// or empty (REQ-066).
	PinnedSnapshot string
}

// Publication is a publication of the configuration (REQ-060 to REQ-067).
// How it is signed is added by the GPG keys milestone.
//
// This type was written by an AI agent (Claude).
type Publication struct {
	// Name is the name of the publication in the configuration. aptly does
	// not know it: it identifies the publication by Prefix and Distribution.
	Name string
	// Prefix is the publication prefix; the root is written as ".".
	Prefix string
	// Distribution is the publication distribution.
	Distribution string
	// Update says when the publication is updated.
	Update UpdatePolicy
	// Components are the components of the publication.
	Components []Component
	// Signing says how the publication is signed (REQ-063).
	Signing PublicationSigning
	// Comment is free text that belongs only to Apothikarios (REQ-016).
	Comment string
}

// Ref returns the reference of the publication.
//
// This function was written by an AI agent (Claude).
func (p Publication) Ref() ResourceRef {
	return ResourceRef{Kind: KindPublication, Name: p.Name}
}

// Component returns the component with the given name, and whether the
// publication has it.
//
// This function was written by an AI agent (Claude).
func (p Publication) Component(name string) (Component, bool) {
	for _, component := range p.Components {
		if component.Name == name {
			return component, true
		}
	}
	return Component{}, false
}

// Resources holds every resource of the configuration. The configuration
// checks milestone builds the whole Configuration around it.
//
// This type was written by an AI agent (Claude).
type Resources struct {
	// LocalRepos are the local repos of the configuration.
	LocalRepos []LocalRepo
	// Mirrors are the mirrors of the configuration.
	Mirrors []Mirror
	// Merges are the merges of the configuration.
	Merges []Merge
	// Publications are the publications of the configuration.
	Publications []Publication
}
