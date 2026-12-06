package domain

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"go.opentelemetry.io/otel/attribute"
)

// PackageFile is a .deb file of the directory of a local repo, with what is
// read from the package itself and the SHA256 of the file (decision 0011).
// The file name never identifies the package.
//
// This type was written by an AI agent (Claude).
type PackageFile struct {
	// Path is the path of the file.
	Path string
	// Name is the package name, read from its control file.
	Name string
	// Version is the package version, read from its control file.
	Version string
	// Architecture is the package architecture, read from its control file.
	Architecture string
	// SHA256 is the SHA256 of the file, in hexadecimal.
	SHA256 string
}

// Package is a package of a local repo in aptly, as aptly lists it with its
// fields.
//
// This type was written by an AI agent (Claude).
type Package struct {
	// Key is the aptly key of the package.
	Key string
	// Name is the package name.
	Name string
	// Version is the package version.
	Version string
	// Architecture is the package architecture.
	Architecture string
	// SHA256 is the SHA256 of the package file, in hexadecimal.
	SHA256 string
}

// packageIdentity is what identifies a package for the comparison: its name,
// version and architecture. Its content is compared apart, by SHA256.
//
// This type was written by an AI agent (Claude).
type packageIdentity struct {
	// name is the package name.
	name string
	// version is the package version.
	version string
	// architecture is the package architecture.
	architecture string
}

// PackageConflict is a package of the directory that has the same name,
// version and architecture as another package but a different content
// (REQ-041). Uploading it would replace a package, which is not allowed.
//
// This type was written by an AI agent (Claude).
type PackageConflict struct {
	// File is the file of the directory.
	File PackageFile
	// InRepo is the package of the repo it conflicts with, or nil when it
	// conflicts with another file of the directory that is not in the repo.
	InRepo *Package
	// OtherFile is the other file of the directory it conflicts with, when
	// InRepo is nil.
	OtherFile *PackageFile
}

// LocalRepoComparison is the result of comparing the directory of a local
// repo with the packages of the repo in aptly.
//
// This type was written by an AI agent (Claude).
type LocalRepoComparison struct {
	// ToAdd are the files whose package is not in the repo, one per package
	// even when several files hold the same package (REQ-038).
	ToAdd []PackageFile
	// Missing are the packages of the repo that no file of the directory
	// holds (REQ-039).
	Missing []Package
	// ToRemove are the missing packages that a one-to-one synchronization
	// removes (REQ-040). It is empty without such a synchronization.
	ToRemove []Package
	// Conflicts are the files that would replace a package (REQ-041). While
	// there is any, the local repo is a failed resource and is not updated.
	Conflicts []PackageConflict
}

// Failed reports whether the comparison found conflicts, which make the local
// repo a failed resource (REQ-098).
//
// This function was written by an AI agent (Claude).
func (c LocalRepoComparison) Failed() bool {
	return len(c.Conflicts) > 0
}

// Changes reports whether the repo has packages to add or remove.
//
// This function was written by an AI agent (Claude).
func (c LocalRepoComparison) Changes() bool {
	return len(c.ToAdd) > 0 || len(c.ToRemove) > 0
}

// CompareLocalRepo compares the .deb files of the directory of a local repo
// with the packages of the repo (REQ-038 to REQ-041, decision 0011).
// Packages are matched by name, version and architecture, and their content
// by SHA256:
//
//   - A file whose package is not in the repo is added. When several files
//     hold the same package with the same content, it is added once.
//   - A file whose package is in the repo with the same SHA256 is already
//     there.
//   - A file with the same name, version and architecture as a package of
//     the repo, or as another file being added, but a different SHA256 is a
//     conflict: it would replace a package.
//   - A package of the repo that no file holds is missing: it is only
//     warned about, unless the repo synchronizes one to one, always or
//     because the user forces it, and then it is removed.
//
// This function was written by an AI agent (Claude).
func CompareLocalRepo(ctx context.Context, repo LocalRepo, files []PackageFile, packages []Package, forceSync bool) LocalRepoComparison {
	ctx, span, log := startSpan(ctx, "CompareLocalRepo", resourceAttributes(repo.Ref())...)
	defer span.End()

	inRepo := map[packageIdentity][]Package{}
	for _, pkg := range packages {
		id := packageIdentity{pkg.Name, pkg.Version, pkg.Architecture}
		inRepo[id] = append(inRepo[id], pkg)
	}

	// Files are walked in a fixed order, so that the result does not
	// depend on the order in which the directory was read.
	ordered := append([]PackageFile(nil), files...)
	slices.SortFunc(ordered, func(a, b PackageFile) int { return strings.Compare(a.Path, b.Path) })

	var result LocalRepoComparison
	inDirectory := map[packageIdentity]bool{}
	result.ToAdd, result.Conflicts = classifyFiles(ordered, inRepo, inDirectory)

	for _, pkg := range packages {
		if !inDirectory[packageIdentity{pkg.Name, pkg.Version, pkg.Architecture}] {
			result.Missing = append(result.Missing, pkg)
		}
	}
	slices.SortFunc(result.Missing, func(a, b Package) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Version, b.Version), strings.Compare(a.Architecture, b.Architecture))
	})
	if repo.MaintainSyncWithFolder || forceSync {
		result.ToRemove = result.Missing
	}

	span.SetAttributes(
		attribute.Int(attributePackagesToAdd, len(result.ToAdd)),
		attribute.Int(attributePackagesConflicts, len(result.Conflicts)))
	log.DebugContext(ctx, "local repo compared with its directory", logKeyResource, repo.Name, logKeyCount, len(result.ToAdd))
	return result
}

// classifyFiles walks the files of the directory, in order, and returns the
// files to add and the conflicts. It also marks in inDirectory every package
// that a file holds. A file is added when its package is neither in the repo
// nor already being added; it conflicts when the same name, version and
// architecture are in the repo, or being added, with another SHA256.
//
// This function was written by an AI agent (Claude).
func classifyFiles(files []PackageFile, inRepo map[packageIdentity][]Package, inDirectory map[packageIdentity]bool) ([]PackageFile, []PackageConflict) {
	var toAdd []PackageFile
	var conflicts []PackageConflict
	adding := map[packageIdentity]PackageFile{}
	for _, file := range files {
		id := packageIdentity{file.Name, file.Version, file.Architecture}
		inDirectory[id] = true
		if repoPackages, found := inRepo[id]; found {
			if !slices.ContainsFunc(repoPackages, func(p Package) bool { return strings.EqualFold(p.SHA256, file.SHA256) }) {
				conflicting := repoPackages[0]
				conflicts = append(conflicts, PackageConflict{File: file, InRepo: &conflicting})
			}
			continue
		}
		if other, found := adding[id]; found {
			if !strings.EqualFold(other.SHA256, file.SHA256) {
				conflicts = append(conflicts, PackageConflict{File: file, OtherFile: &other})
			}
			continue
		}
		adding[id] = file
		toAdd = append(toAdd, file)
	}
	return toAdd, conflicts
}
