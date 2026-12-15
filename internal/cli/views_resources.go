package cli

import (
	"strings"
	"time"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
)

// resourceView is a resource in the JSON document.
//
// This type was written by an AI agent (Claude).
type resourceView struct {
	// Kind is mirror, local_repo, merge, publication or verification_key.
	Kind string `json:"kind"`
	// Name is the name of the resource.
	Name string `json:"name"`
}

// viewResource returns the view of a resource.
//
// This function was written by an AI agent (Claude).
func viewResource(ref domain.ResourceRef) resourceView {
	return resourceView{Kind: string(ref.Kind), Name: ref.Name}
}

// viewResources returns the views of several resources.
//
// This function was written by an AI agent (Claude).
func viewResources(refs []domain.ResourceRef) []resourceView {
	views := make([]resourceView, 0, len(refs))
	for _, ref := range refs {
		views = append(views, viewResource(ref))
	}
	return views
}

// snapshotView is a snapshot in the JSON document.
//
// This type was written by an AI agent (Claude).
type snapshotView struct {
	// Name is the name of the snapshot.
	Name string `json:"name"`
	// CreatedAt is its creation date in aptly, in UTC and RFC 3339.
	CreatedAt string `json:"created_at"`
}

// viewSnapshots returns the views of snapshots.
//
// This function was written by an AI agent (Claude).
func viewSnapshots(snapshots []domain.Snapshot) []snapshotView {
	views := make([]snapshotView, 0, len(snapshots))
	for _, snapshot := range snapshots {
		views = append(views, snapshotView{Name: snapshot.Name, CreatedAt: formatTime(snapshot.CreatedAt)})
	}
	return views
}

// formatTime writes a time in UTC and RFC 3339, as the state file and the
// webhooks do.
//
// This function was written by an AI agent (Claude).
func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// writeSnapshots writes the snapshots of an inspected resource, oldest
// first.
//
// This function was written by an AI agent (Claude).
func writeSnapshots(w *textWriter, snapshots []domain.Snapshot) {
	if len(snapshots) == 0 {
		w.line("snapshots: none")
		return
	}
	w.line("snapshots:")
	for _, snapshot := range snapshots {
		w.line("  %s  %s", formatTime(snapshot.CreatedAt), snapshot.Name)
	}
}

// managedLabel is how a list says whether the configuration defines a
// resource.
//
// This function was written by an AI agent (Claude).
func managedLabel(managed bool) string {
	if managed {
		return "managed"
	}
	return "not in the configuration"
}

// mirrorView is a mirror in the JSON document (REQ-101).
//
// This type was written by an AI agent (Claude).
type mirrorView struct {
	// Name is the name of the mirror.
	Name string `json:"name"`
	// Managed says whether the configuration defines it.
	Managed bool `json:"managed"`
	// ArchiveURL is the archive URL of the original repository.
	ArchiveURL string `json:"archive_url"`
	// Distribution is the mirrored distribution.
	Distribution string `json:"distribution"`
	// Components are the mirrored components.
	Components []string `json:"components"`
	// Architectures are the mirrored architectures.
	Architectures []string `json:"architectures"`
	// DownloadSources says whether source packages are downloaded.
	DownloadSources bool `json:"download_sources"`
	// Snapshots are its snapshots, oldest first; only inspect has them.
	Snapshots []snapshotView `json:"snapshots,omitzero"`
}

// viewMirror returns the view of a mirror.
//
// This function was written by an AI agent (Claude).
func viewMirror(info app.MirrorInfo, inspected bool) mirrorView {
	view := mirrorView{
		Name:            info.Mirror.Name,
		Managed:         info.Managed,
		ArchiveURL:      info.Mirror.ArchiveURL,
		Distribution:    info.Mirror.Distribution,
		Components:      nonNil(info.Mirror.Components),
		Architectures:   nonNil(info.Mirror.Architectures),
		DownloadSources: info.Mirror.DownloadSources,
	}
	if inspected {
		view.Snapshots = viewSnapshots(info.Snapshots)
	}
	return view
}

// nonNil returns an empty slice instead of nil, so that the JSON document
// has [] rather than null.
//
// This function was written by an AI agent (Claude).
func nonNil[T any](values []T) []T {
	if values == nil {
		return []T{}
	}
	return values
}

// mirrorsReport is the report of mirror list.
//
// This function was written by an AI agent (Claude).
func mirrorsReport(mirrors []app.MirrorInfo) report {
	views := make([]mirrorView, 0, len(mirrors))
	for _, mirror := range mirrors {
		views = append(views, viewMirror(mirror, false))
	}
	return report{result: views, text: func(w *textWriter) {
		for _, mirror := range mirrors {
			w.line("%s  %s %s  (%s)", mirror.Mirror.Name, mirror.Mirror.ArchiveURL, mirror.Mirror.Distribution, managedLabel(mirror.Managed))
		}
	}}
}

// mirrorReport is the report of mirror inspect.
//
// This function was written by an AI agent (Claude).
func mirrorReport(mirror app.MirrorInfo) report {
	return report{result: viewMirror(mirror, true), text: func(w *textWriter) {
		w.line("mirror: %s (%s)", mirror.Mirror.Name, managedLabel(mirror.Managed))
		w.line("archive URL: %s", mirror.Mirror.ArchiveURL)
		w.line("distribution: %s", mirror.Mirror.Distribution)
		w.line("components: %s", strings.Join(mirror.Mirror.Components, ", "))
		w.line("architectures: %s", strings.Join(mirror.Mirror.Architectures, ", "))
		w.line("download sources: %t", mirror.Mirror.DownloadSources)
		writeSnapshots(w, mirror.Snapshots)
	}}
}

// localRepoView is a local repo in the JSON document (REQ-101).
//
// This type was written by an AI agent (Claude).
type localRepoView struct {
	// Name is the name of the local repo.
	Name string `json:"name"`
	// Managed says whether the configuration defines it.
	Managed bool `json:"managed"`
	// Packages is how many packages it has; only inspect has it.
	Packages *int `json:"packages,omitzero"`
	// Snapshots are its snapshots, oldest first; only inspect has them.
	Snapshots []snapshotView `json:"snapshots,omitzero"`
}

// localReposReport is the report of local-repo list.
//
// This function was written by an AI agent (Claude).
func localReposReport(repos []app.LocalRepoInfo) report {
	views := make([]localRepoView, 0, len(repos))
	for _, repo := range repos {
		views = append(views, localRepoView{Name: repo.Name, Managed: repo.Managed})
	}
	return report{result: views, text: func(w *textWriter) {
		for _, repo := range repos {
			w.line("%s  (%s)", repo.Name, managedLabel(repo.Managed))
		}
	}}
}

// localRepoReport is the report of local-repo inspect.
//
// This function was written by an AI agent (Claude).
func localRepoReport(repo app.LocalRepoInfo) report {
	packages := repo.Packages
	view := localRepoView{Name: repo.Name, Managed: repo.Managed, Packages: &packages, Snapshots: viewSnapshots(repo.Snapshots)}
	return report{result: view, text: func(w *textWriter) {
		w.line("local repo: %s (%s)", repo.Name, managedLabel(repo.Managed))
		w.line("packages: %d", repo.Packages)
		writeSnapshots(w, repo.Snapshots)
	}}
}

// packageView is a package of a local repo in the JSON document (REQ-042).
//
// This type was written by an AI agent (Claude).
type packageView struct {
	// Name is the package name.
	Name string `json:"name"`
	// Version is the package version.
	Version string `json:"version"`
	// Architecture is the package architecture.
	Architecture string `json:"architecture"`
	// Key is the aptly key of the package.
	Key string `json:"key"`
}

// packagesReport is the report of local-repo packages.
//
// This function was written by an AI agent (Claude).
func packagesReport(packages []domain.Package) report {
	views := make([]packageView, 0, len(packages))
	for _, pkg := range packages {
		views = append(views, packageView{Name: pkg.Name, Version: pkg.Version, Architecture: pkg.Architecture, Key: pkg.Key})
	}
	return report{result: views, text: func(w *textWriter) {
		for _, pkg := range packages {
			w.line("%s %s %s", pkg.Name, pkg.Version, pkg.Architecture)
		}
	}}
}

// mergeView is a merge in the JSON document (REQ-101).
//
// This type was written by an AI agent (Claude).
type mergeView struct {
	// Name is the name of the merge.
	Name string `json:"name"`
	// Managed says whether the configuration defines it.
	Managed bool `json:"managed"`
	// Snapshots are its snapshots, oldest first; only inspect has them.
	Snapshots []snapshotView `json:"snapshots,omitzero"`
}

// mergesReport is the report of merge list.
//
// This function was written by an AI agent (Claude).
func mergesReport(merges []app.MergeInfo) report {
	views := make([]mergeView, 0, len(merges))
	for _, merge := range merges {
		views = append(views, mergeView{Name: merge.Name, Managed: merge.Managed})
	}
	return report{result: views, text: func(w *textWriter) {
		for _, merge := range merges {
			w.line("%s  (%s)", merge.Name, managedLabel(merge.Managed))
		}
	}}
}

// mergeReport is the report of merge inspect.
//
// This function was written by an AI agent (Claude).
func mergeReport(merge app.MergeInfo) report {
	view := mergeView{Name: merge.Name, Managed: merge.Managed, Snapshots: viewSnapshots(merge.Snapshots)}
	return report{result: view, text: func(w *textWriter) {
		w.line("merge: %s (%s)", merge.Name, managedLabel(merge.Managed))
		writeSnapshots(w, merge.Snapshots)
	}}
}
