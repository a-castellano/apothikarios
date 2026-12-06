package domain

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// PackageRef is a package as webhooks and messages show it: its name, its
// version, its architecture, and the aptly key it comes from.
//
// This type was written by an AI agent (Claude).
type PackageRef struct {
	// Name is the package name.
	Name string
	// Version is the package version.
	Version string
	// Architecture is the package architecture, such as amd64 or all.
	Architecture string
	// Key is the aptly key of the package.
	Key string
}

// InvalidPackageKeyError reports a package key that does not follow aptly's
// format.
//
// This type was written by an AI agent (Claude).
type InvalidPackageKeyError struct {
	// Key is the key that cannot be read.
	Key string
}

// Error returns the message of the error.
//
// This function was written by an AI agent (Claude).
func (e *InvalidPackageKeyError) Error() string {
	return fmt.Sprintf("invalid package key %q", e.Key)
}

// ParsePackageKey reads an aptly package key, "P<architecture> <name>
// <version> <hash>", where the hash covers the files of the package
// (decision 0011).
//
// This function was written by an AI agent (Claude).
func ParsePackageKey(key string) (PackageRef, error) {
	fields := strings.Fields(key)
	if len(fields) != 4 || len(fields[0]) < 2 || fields[0][0] != 'P' {
		return PackageRef{}, &InvalidPackageKeyError{Key: key}
	}
	return PackageRef{Name: fields[1], Version: fields[2], Architecture: fields[0][1:], Key: key}, nil
}

// PackageDiff holds the packages that a change added and removed, for the
// webhooks (REQ-080, decision 0011).
//
// This type was written by an AI agent (Claude).
type PackageDiff struct {
	// Added are the packages that the change added.
	Added []PackageRef
	// Removed are the packages that the change removed.
	Removed []PackageRef
}

// Empty reports whether the change added and removed nothing.
//
// This function was written by an AI agent (Claude).
func (d PackageDiff) Empty() bool {
	return len(d.Added) == 0 && len(d.Removed) == 0
}

// DiffPackageKeys compares the package keys of a resource before and after a
// change, such as a mirror update that creates no snapshot: keys only after
// are added, keys only before are removed. Repeated keys count once.
//
// This function was written by an AI agent (Claude).
func DiffPackageKeys(before, after []string) (PackageDiff, error) {
	beforeSet := keySet(before)
	afterSet := keySet(after)
	var diff PackageDiff
	for key := range afterSet {
		if !beforeSet[key] {
			ref, err := ParsePackageKey(key)
			if err != nil {
				return PackageDiff{}, err
			}
			diff.Added = append(diff.Added, ref)
		}
	}
	for key := range beforeSet {
		if !afterSet[key] {
			ref, err := ParsePackageKey(key)
			if err != nil {
				return PackageDiff{}, err
			}
			diff.Removed = append(diff.Removed, ref)
		}
	}
	sortPackageRefs(diff.Added)
	sortPackageRefs(diff.Removed)
	return diff, nil
}

// PackageKeyPair is one line of aptly's diff between two snapshots: the key
// of a package on the left (older) snapshot and on the right (newer) one.
// A side is empty when the package is missing from that snapshot.
//
// This type was written by an AI agent (Claude).
type PackageKeyPair struct {
	// Left is the key in the older snapshot, or empty.
	Left string
	// Right is the key in the newer snapshot, or empty.
	Right string
}

// DiffFromPairs turns aptly's diff between the previous snapshot of a
// resource (left) and its new snapshot (right) into the packages added and
// removed. A package present on both sides with different keys was replaced:
// its old key is removed and its new key added.
//
// This function was written by an AI agent (Claude).
func DiffFromPairs(pairs []PackageKeyPair) (PackageDiff, error) {
	var before, after []string
	for _, pair := range pairs {
		if pair.Left == pair.Right {
			continue
		}
		if pair.Left != "" {
			before = append(before, pair.Left)
		}
		if pair.Right != "" {
			after = append(after, pair.Right)
		}
	}
	return DiffPackageKeys(before, after)
}

// NeedsSnapshot reports whether a mirror or a local repo needs a new
// snapshot (REQ-043, REQ-046, REQ-070, decision 0011): when it is forced,
// when the resource has no snapshot yet (hasSnapshot is false), or when the
// set of package keys of the resource differs from that of its latest
// snapshot.
// Packages that disappear count as a change as much as new ones.
//
// This function was written by an AI agent (Claude).
func NeedsSnapshot(current []string, latest []string, hasSnapshot bool, forced bool) bool {
	if forced || !hasSnapshot {
		return true
	}
	currentSet := keySet(current)
	latestSet := keySet(latest)
	if len(currentSet) != len(latestSet) {
		return true
	}
	for key := range currentSet {
		if !latestSet[key] {
			return true
		}
	}
	return false
}

// keySet returns the set of the given keys.
//
// This function was written by an AI agent (Claude).
func keySet(keys []string) map[string]bool {
	set := make(map[string]bool, len(keys))
	for _, key := range keys {
		set[key] = true
	}
	return set
}

// sortPackageRefs orders packages by name, version, architecture and key, so
// that results are always in the same order.
//
// This function was written by an AI agent (Claude).
func sortPackageRefs(refs []PackageRef) {
	slices.SortFunc(refs, func(a, b PackageRef) int {
		return cmp.Or(
			strings.Compare(a.Name, b.Name),
			strings.Compare(a.Version, b.Version),
			strings.Compare(a.Architecture, b.Architecture),
			strings.Compare(a.Key, b.Key),
		)
	})
}
