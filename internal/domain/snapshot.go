package domain

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"
)

// Snapshot is a snapshot in aptly: its name and the creation date that aptly
// records. Snapshots are not resources (REQ-069); they belong to a resource
// only through their name (decision 0005).
//
// This type was written by an AI agent (Claude).
type Snapshot struct {
	// Name is the name of the snapshot.
	Name string
	// CreatedAt is the creation date that aptly records. Snapshots are
	// ordered by it, never by name (REQ-075).
	CreatedAt time.Time
}

// SnapshotOrigin says why a snapshot was created (decision 0005).
//
// This type was written by an AI agent (Claude).
type SnapshotOrigin string

// The three origins of decision 0005.
//
// These constants were written by an AI agent (Claude).
const (
	// OriginScheduled is a snapshot created because a snapshot schedule
	// came due.
	OriginScheduled SnapshotOrigin = "scheduled"
	// OriginManaged is a snapshot that Apothikarios created outside the
	// schedules, such as after new packages or a merge generation.
	OriginManaged SnapshotOrigin = "managed"
	// OriginCustom is a snapshot that the user asked for (REQ-070).
	OriginCustom SnapshotOrigin = "custom"
)

// Valid reports whether the origin is one of the three origins.
//
// This function was written by an AI agent (Claude).
func (o SnapshotOrigin) Valid() bool {
	switch o {
	case OriginScheduled, OriginManaged, OriginCustom:
		return true
	default:
		return false
	}
}

// SnapshotOwner is what a snapshot belongs to: a resource or, for the merges
// that Apothikarios generates for a publication component (REQ-052), a
// component of a publication.
//
// This type was written by an AI agent (Claude).
type SnapshotOwner struct {
	// Kind is the kind of the resource.
	Kind ResourceKind
	// Name is the name of the resource.
	Name string
	// Component is the publication component, only for the merges generated
	// for a component; empty otherwise.
	Component string
}

// OwnerOf returns the owner of the snapshots of a resource.
//
// This function was written by an AI agent (Claude).
func OwnerOf(ref ResourceRef) SnapshotOwner {
	return SnapshotOwner{Kind: ref.Kind, Name: ref.Name}
}

// ComponentOwner returns the owner of the merges generated for a component
// of a publication.
//
// This function was written by an AI agent (Claude).
func ComponentOwner(publication, component string) SnapshotOwner {
	return SnapshotOwner{Kind: KindPublication, Name: publication, Component: component}
}

// snapshotSeparator separates the parts of a snapshot name. It cannot appear
// in any name of the configuration.
const snapshotSeparator = "~"

// snapshotWord is the fixed word of every snapshot name.
const snapshotWord = "snapshot"

// snapshotDateLayout is the layout of the date of a snapshot name, in UTC.
const snapshotDateLayout = "20060102150405"

// snapshotDatePattern matches the date part of a snapshot name: fourteen
// digits.
var snapshotDatePattern = regexp.MustCompile(`^[0-9]{14}$`)

// SnapshotName is the name of a snapshot that Apothikarios creates, with the
// pattern of decision 0005:
//
//	<type>~<name>[~<component>]~snapshot~<origin>~<YYYYMMDDHHMMSS>
//
// This type was written by an AI agent (Claude).
type SnapshotName struct {
	// Owner is the resource, or publication component, the snapshot
	// belongs to.
	Owner SnapshotOwner
	// Origin says why the snapshot was created.
	Origin SnapshotOrigin
	// Date is the moment written in the name, kept in UTC to the second.
	Date time.Time
}

// NewSnapshotName returns the name of a snapshot of the owner, created now
// for the given reason. The date is converted to UTC and truncated to the
// second, as the name only carries seconds.
//
// This function was written by an AI agent (Claude).
func NewSnapshotName(owner SnapshotOwner, origin SnapshotOrigin, now time.Time) SnapshotName {
	return SnapshotName{Owner: owner, Origin: origin, Date: now.UTC().Truncate(time.Second)}
}

// String returns the name as aptly stores it.
//
// This function was written by an AI agent (Claude).
func (n SnapshotName) String() string {
	parts := []string{string(n.Owner.Kind), n.Owner.Name}
	if n.Owner.Component != "" {
		parts = append(parts, n.Owner.Component)
	}
	parts = append(parts, snapshotWord, string(n.Origin), n.Date.UTC().Format(snapshotDateLayout))
	return strings.Join(parts, snapshotSeparator)
}

// ParseSnapshotName reads a snapshot name and reports whether it follows the
// pattern of decision 0005. A name that does not follow it does not belong
// to any resource, and Apothikarios ignores it.
//
// The name is split on "~". A snapshot of a mirror, a local repo or a merge
// has five parts; a merge generated for a publication component has six,
// since it carries the publication and the component. Every part is checked:
// the kind, non-empty names, the fixed word, the origin, and a date of
// fourteen digits that is a valid UTC time.
//
// This function was written by an AI agent (Claude).
func ParseSnapshotName(name string) (SnapshotName, bool) {
	parts := strings.Split(name, snapshotSeparator)
	if len(parts) < 5 {
		return SnapshotName{}, false
	}
	kind := ResourceKind(parts[0])
	if !kind.Valid() {
		return SnapshotName{}, false
	}
	owner := SnapshotOwner{Kind: kind, Name: parts[1]}
	rest := parts[2:]
	switch {
	case kind == KindPublication && len(parts) == 6:
		// Only publications have generated merges, one per component.
		owner.Component = parts[2]
		rest = parts[3:]
	case len(parts) == 5 && kind != KindPublication:
	default:
		return SnapshotName{}, false
	}
	if owner.Name == "" || (kind == KindPublication && owner.Component == "") {
		return SnapshotName{}, false
	}
	if rest[0] != snapshotWord {
		return SnapshotName{}, false
	}
	origin := SnapshotOrigin(rest[1])
	if !origin.Valid() || !snapshotDatePattern.MatchString(rest[2]) {
		return SnapshotName{}, false
	}
	date, err := time.ParseInLocation(snapshotDateLayout, rest[2], time.UTC)
	if err != nil {
		return SnapshotName{}, false
	}
	return SnapshotName{Owner: owner, Origin: origin, Date: date}, true
}

// FreeSnapshotName returns the first name, starting from the given one, that
// no existing snapshot uses (decision 0005). Each time the name is taken, it
// is logged at the debug level, as every record that is not the result of a
// command (decision 0008), and one second is added to its date.
//
// This function was written by an AI agent (Claude).
func FreeSnapshotName(ctx context.Context, name SnapshotName, taken func(string) bool) SnapshotName {
	ctx, span, log := startSpan(ctx, "FreeSnapshotName")
	defer span.End()

	attempts := 0
	for taken(name.String()) {
		log.DebugContext(ctx, "snapshot name is already taken, trying one second later", logKeySnapshot, name.String())
		name.Date = name.Date.Add(time.Second)
		attempts++
	}
	span.SetAttributes(attribute.Int(attributeNameAttempts, attempts))
	log.DebugContext(ctx, "free snapshot name found", logKeySnapshot, name.String())
	return name
}

// SnapshotIndex groups the snapshots of aptly by owner, following their
// names, with each group ordered by creation date, oldest first (REQ-075).
// Snapshots whose name does not follow the pattern are left out.
//
// This type was written by an AI agent (Claude).
type SnapshotIndex struct {
	// byOwner holds the snapshots of each owner, oldest first.
	byOwner map[SnapshotOwner][]Snapshot
	// byName holds every snapshot of aptly by name, including those whose
	// name does not follow the pattern.
	byName map[string]Snapshot
}

// NewSnapshotIndex builds the index of every snapshot listed by aptly.
// Snapshots with the same creation date keep their order by name, so that
// the order is always the same.
//
// This function was written by an AI agent (Claude).
func NewSnapshotIndex(snapshots []Snapshot) SnapshotIndex {
	index := SnapshotIndex{byOwner: map[SnapshotOwner][]Snapshot{}, byName: map[string]Snapshot{}}
	for _, snapshot := range snapshots {
		index.byName[snapshot.Name] = snapshot
		parsed, ok := ParseSnapshotName(snapshot.Name)
		if !ok {
			continue
		}
		index.byOwner[parsed.Owner] = append(index.byOwner[parsed.Owner], snapshot)
	}
	for owner := range index.byOwner {
		sortByCreation(index.byOwner[owner])
	}
	return index
}

// Of returns the snapshots of the owner, oldest first. The returned slice is
// a copy.
//
// This function was written by an AI agent (Claude).
func (i SnapshotIndex) Of(owner SnapshotOwner) []Snapshot {
	return slices.Clone(i.byOwner[owner])
}

// Latest returns the most recent snapshot of the owner, and whether it has
// any.
//
// This function was written by an AI agent (Claude).
func (i SnapshotIndex) Latest(owner SnapshotOwner) (Snapshot, bool) {
	snapshots := i.byOwner[owner]
	if len(snapshots) == 0 {
		return Snapshot{}, false
	}
	return snapshots[len(snapshots)-1], true
}

// Find returns the snapshot with the given name, whatever its name pattern,
// and whether aptly has it.
//
// This function was written by an AI agent (Claude).
func (i SnapshotIndex) Find(name string) (Snapshot, bool) {
	snapshot, ok := i.byName[name]
	return snapshot, ok
}

// Taken reports whether a snapshot with the given name exists. It is meant
// to be passed to FreeSnapshotName.
//
// This function was written by an AI agent (Claude).
func (i SnapshotIndex) Taken(name string) bool {
	_, ok := i.byName[name]
	return ok
}

// sortByCreation orders snapshots by creation date, oldest first, and by name
// when two have the same date.
//
// This function was written by an AI agent (Claude).
func sortByCreation(snapshots []Snapshot) {
	slices.SortStableFunc(snapshots, func(a, b Snapshot) int {
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
}

// snapshotNames returns the names of the snapshots, in the same order.
//
// This function was written by an AI agent (Claude).
func snapshotNames(snapshots []Snapshot) []string {
	names := make([]string, 0, len(snapshots))
	for _, snapshot := range snapshots {
		names = append(names, snapshot.Name)
	}
	return names
}
