package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel/trace"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// MirrorInfo is a mirror as aptly has it (REQ-101).
//
// This type was written by an AI agent (Claude).
type MirrorInfo struct {
	// Mirror is the mirror of aptly.
	Mirror domain.AptlyMirror
	// Managed says whether the configuration defines it.
	Managed bool
	// Snapshots are its snapshots, oldest first. Only inspect fills them.
	Snapshots []domain.Snapshot
}

// LocalRepoInfo is a local repo as aptly has it (REQ-101).
//
// This type was written by an AI agent (Claude).
type LocalRepoInfo struct {
	// Name is the name of the local repo.
	Name string
	// Managed says whether the configuration defines it.
	Managed bool
	// Snapshots are its snapshots, oldest first. Only inspect fills them.
	Snapshots []domain.Snapshot
	// Packages is how many packages it has. Only inspect fills it.
	Packages int
}

// MergeInfo is a merge, as the snapshots of aptly show it: aptly keeps a
// merge only as its snapshots (REQ-101).
//
// This type was written by an AI agent (Claude).
type MergeInfo struct {
	// Name is the name of the merge.
	Name string
	// Managed says whether the configuration defines it.
	Managed bool
	// Snapshots are its snapshots, oldest first. Only inspect fills them.
	Snapshots []domain.Snapshot
}

// PublicationInfo is a publication as aptly has it (REQ-101).
//
// This type was written by an AI agent (Claude).
type PublicationInfo struct {
	// Publication is the publication of aptly, with the snapshot that each
	// component publishes.
	Publication domain.AptlyPublication
	// Name is its name in the configuration, or empty when the
	// configuration does not define it.
	Name string
	// Fragment is its current state as a publication of the configuration,
	// with each component pinned to the snapshot it publishes (REQ-102).
	// Only inspect fills it, and only for a publication that the
	// configuration defines.
	Fragment *domain.Publication
}

// reader prepares a use case that only reads aptly: the configuration
// check, then the version of aptly (REQ-029, REQ-003).
//
// This function was written by an AI agent (Claude).
func (a *App) reader(ctx context.Context) (*execution, error) {
	configuration, services, err := a.connect(ctx)
	if err != nil {
		return nil, err
	}
	e := a.newExecution(services, configuration, true)
	if err := e.checkVersion(ctx); err != nil {
		return nil, err
	}
	return e, nil
}

// readFailed marks the span of a use case that reads as failed: a resource
// that is not found, or a timer without an execution schedule, is an error
// that no instrumented callee recorded, and any other error was already
// recorded by the port or the check that found it.
//
// This function was written by an AI agent (Claude).
func readFailed(ctx context.Context, span trace.Span, log logger.Client, errorString string, err error) {
	if errors.Is(err, ErrResourceNotFound) || errors.Is(err, domain.ErrNoExecutionSchedule) {
		failSpan(ctx, span, log, errorString, err)
		return
	}
	markSpanFailed(ctx, span, log, errorString, err)
}

// notFound returns the error of a resource that aptly does not have.
//
// This function was written by an AI agent (Claude).
func notFound(kind domain.ResourceKind, name string) error {
	return fmt.Errorf("%w: aptly has no %s %s", ErrResourceNotFound, strings.ReplaceAll(string(kind), "_", " "), name)
}

// configured returns the set of the names of the given resources of the
// configuration.
//
// This function was written by an AI agent (Claude).
func configured[T any](values []T, name func(T) string) map[string]bool {
	names := make(map[string]bool, len(values))
	for _, value := range values {
		names[name(value)] = true
	}
	return names
}

// mirrorName, localRepoName and mergeName return the name
// of a resource of the configuration.
//
// These functions were written by an AI agent (Claude).
func mirrorName(m domain.Mirror) string       { return m.Name }
func localRepoName(r domain.LocalRepo) string { return r.Name }
func mergeName(m domain.Merge) string         { return m.Name }

// ListMirrors is mirror list: the mirrors of aptly, by name (REQ-101).
//
// This function was written by an AI agent (Claude).
func (a *App) ListMirrors(ctx context.Context) ([]MirrorInfo, error) {
	ctx, span, log := startSpan(ctx, "App.ListMirrors")
	defer span.End()

	mirrors, managed, err := a.mirrors(ctx)
	if err != nil {
		readFailed(ctx, span, log, "mirrors cannot be listed", err)
		return nil, err
	}
	infos := make([]MirrorInfo, 0, len(mirrors))
	for _, mirror := range mirrors {
		infos = append(infos, MirrorInfo{Mirror: mirror, Managed: managed[mirror.Name]})
	}
	slices.SortFunc(infos, func(x, y MirrorInfo) int { return strings.Compare(x.Mirror.Name, y.Mirror.Name) })
	return infos, nil
}

// InspectMirror is mirror inspect: a mirror of aptly with its snapshots
// (REQ-101).
//
// This function was written by an AI agent (Claude).
func (a *App) InspectMirror(ctx context.Context, name string) (MirrorInfo, error) {
	ref := domain.ResourceRef{Kind: domain.KindMirror, Name: name}
	ctx, span, log := startSpan(ctx, "App.InspectMirror", resourceAttributes(ref)...)
	defer span.End()

	info, err := a.inspectMirror(ctx, name)
	if err != nil {
		readFailed(ctx, span, log, "mirror cannot be inspected", err)
	}
	return info, err
}

// mirrors returns the mirrors of aptly and the names of those of the
// configuration, with the execution that read them.
//
// This function was written by an AI agent (Claude).
func (a *App) mirrors(ctx context.Context) ([]domain.AptlyMirror, map[string]bool, error) {
	e, err := a.reader(ctx)
	if err != nil {
		return nil, nil, err
	}
	mirrors, err := e.services.Mirrors.ListMirrors(ctx)
	return mirrors, configured(e.configuration.Resources.Mirrors, mirrorName), err
}

// inspectMirror returns a mirror of aptly with its snapshots.
//
// This function was written by an AI agent (Claude).
func (a *App) inspectMirror(ctx context.Context, name string) (MirrorInfo, error) {
	e, err := a.reader(ctx)
	if err != nil {
		return MirrorInfo{}, err
	}
	mirrors, err := e.services.Mirrors.ListMirrors(ctx)
	if err != nil {
		return MirrorInfo{}, err
	}
	mirror, found := findByName(mirrors, name, func(m domain.AptlyMirror) string { return m.Name })
	if !found {
		return MirrorInfo{}, notFound(domain.KindMirror, name)
	}
	if err := e.readSnapshots(ctx); err != nil {
		return MirrorInfo{}, err
	}
	managed := configured(e.configuration.Resources.Mirrors, mirrorName)
	return MirrorInfo{Mirror: mirror, Managed: managed[name], Snapshots: e.index.Of(domain.OwnerOf(domain.ResourceRef{Kind: domain.KindMirror, Name: name}))}, nil
}

// ListLocalRepos is local-repo list: the local repos of aptly, by name
// (REQ-101).
//
// This function was written by an AI agent (Claude).
func (a *App) ListLocalRepos(ctx context.Context) ([]LocalRepoInfo, error) {
	ctx, span, log := startSpan(ctx, "App.ListLocalRepos")
	defer span.End()

	infos, err := a.listLocalRepos(ctx)
	if err != nil {
		readFailed(ctx, span, log, "local repos cannot be listed", err)
	}
	return infos, err
}

// listLocalRepos returns the local repos of aptly, by name.
//
// This function was written by an AI agent (Claude).
func (a *App) listLocalRepos(ctx context.Context) ([]LocalRepoInfo, error) {
	e, err := a.reader(ctx)
	if err != nil {
		return nil, err
	}
	repos, err := e.services.LocalRepos.ListLocalRepos(ctx)
	if err != nil {
		return nil, err
	}
	managed := configured(e.configuration.Resources.LocalRepos, localRepoName)
	infos := make([]LocalRepoInfo, 0, len(repos))
	for _, repo := range repos {
		infos = append(infos, LocalRepoInfo{Name: repo.Name, Managed: managed[repo.Name]})
	}
	slices.SortFunc(infos, func(x, y LocalRepoInfo) int { return strings.Compare(x.Name, y.Name) })
	return infos, nil
}

// InspectLocalRepo is local-repo inspect: a local repo of aptly with its
// snapshots and how many packages it has (REQ-101).
//
// This function was written by an AI agent (Claude).
func (a *App) InspectLocalRepo(ctx context.Context, name string) (LocalRepoInfo, error) {
	ref := domain.ResourceRef{Kind: domain.KindLocalRepo, Name: name}
	ctx, span, log := startSpan(ctx, "App.InspectLocalRepo", resourceAttributes(ref)...)
	defer span.End()

	info, err := a.inspectLocalRepo(ctx, ref)
	if err != nil {
		readFailed(ctx, span, log, "local repo cannot be inspected", err)
	}
	return info, err
}

// inspectLocalRepo returns a local repo of aptly with its snapshots and how
// many packages it has.
//
// This function was written by an AI agent (Claude).
func (a *App) inspectLocalRepo(ctx context.Context, ref domain.ResourceRef) (LocalRepoInfo, error) {
	e, err := a.reader(ctx)
	if err != nil {
		return LocalRepoInfo{}, err
	}
	repos, err := e.services.LocalRepos.ListLocalRepos(ctx)
	if err != nil {
		return LocalRepoInfo{}, err
	}
	if _, found := findByName(repos, ref.Name, func(r domain.AptlyLocalRepo) string { return r.Name }); !found {
		return LocalRepoInfo{}, notFound(ref.Kind, ref.Name)
	}
	packages, err := e.services.LocalRepos.LocalRepoPackages(ctx, ref.Name)
	if err != nil {
		return LocalRepoInfo{}, err
	}
	if err := e.readSnapshots(ctx); err != nil {
		return LocalRepoInfo{}, err
	}
	managed := configured(e.configuration.Resources.LocalRepos, localRepoName)
	return LocalRepoInfo{Name: ref.Name, Managed: managed[ref.Name], Snapshots: e.index.Of(domain.OwnerOf(ref)), Packages: len(packages)}, nil
}

// ListLocalRepoPackages is local-repo packages: the packages of a local
// repo of aptly, by name, version and architecture (REQ-042).
//
// This function was written by an AI agent (Claude).
func (a *App) ListLocalRepoPackages(ctx context.Context, name string) ([]domain.Package, error) {
	ref := domain.ResourceRef{Kind: domain.KindLocalRepo, Name: name}
	ctx, span, log := startSpan(ctx, "App.ListLocalRepoPackages", resourceAttributes(ref)...)
	defer span.End()

	e, err := a.reader(ctx)
	var packages []domain.Package
	if err == nil {
		packages, err = e.services.LocalRepos.LocalRepoPackages(ctx, name)
	}
	if err != nil {
		readFailed(ctx, span, log, "packages of the local repo cannot be listed", err)
		return nil, err
	}
	slices.SortFunc(packages, func(x, y domain.Package) int {
		return cmp.Or(strings.Compare(x.Name, y.Name), strings.Compare(x.Version, y.Version), strings.Compare(x.Architecture, y.Architecture))
	})
	return packages, nil
}

// ListMerges is merge list: the merges that aptly has snapshots of, by name
// (REQ-101). aptly keeps a merge only as its snapshots, so a merge of the
// configuration that has none yet is not listed.
//
// This function was written by an AI agent (Claude).
func (a *App) ListMerges(ctx context.Context) ([]MergeInfo, error) {
	ctx, span, log := startSpan(ctx, "App.ListMerges")
	defer span.End()

	e, err := a.reader(ctx)
	if err == nil {
		err = e.readSnapshots(ctx)
	}
	if err != nil {
		readFailed(ctx, span, log, "merges cannot be listed", err)
		return nil, err
	}
	managed := configured(e.configuration.Resources.Merges, mergeName)
	seen := map[string]bool{}
	var infos []MergeInfo
	for _, snapshot := range e.snapshots {
		parsed, ok := domain.ParseSnapshotName(snapshot.Name)
		if !ok || parsed.Owner.Kind != domain.KindMerge || seen[parsed.Owner.Name] {
			continue
		}
		seen[parsed.Owner.Name] = true
		infos = append(infos, MergeInfo{Name: parsed.Owner.Name, Managed: managed[parsed.Owner.Name]})
	}
	slices.SortFunc(infos, func(x, y MergeInfo) int { return strings.Compare(x.Name, y.Name) })
	return infos, nil
}

// InspectMerge is merge inspect: the snapshots of a merge (REQ-101). A
// merge of the configuration without snapshots yet is shown without them.
//
// This function was written by an AI agent (Claude).
func (a *App) InspectMerge(ctx context.Context, name string) (MergeInfo, error) {
	ref := domain.ResourceRef{Kind: domain.KindMerge, Name: name}
	ctx, span, log := startSpan(ctx, "App.InspectMerge", resourceAttributes(ref)...)
	defer span.End()

	e, err := a.reader(ctx)
	if err == nil {
		err = e.readSnapshots(ctx)
	}
	var info MergeInfo
	if err == nil {
		managed := configured(e.configuration.Resources.Merges, mergeName)
		info = MergeInfo{Name: name, Managed: managed[name], Snapshots: e.index.Of(domain.OwnerOf(ref))}
		if !info.Managed && len(info.Snapshots) == 0 {
			err = notFound(ref.Kind, name)
		}
	}
	if err != nil {
		readFailed(ctx, span, log, "merge cannot be inspected", err)
		return MergeInfo{}, err
	}
	return info, nil
}

// ListPublications is publication list: the publications of aptly, by
// prefix and distribution, with their names in the configuration (REQ-101).
//
// This function was written by an AI agent (Claude).
func (a *App) ListPublications(ctx context.Context) ([]PublicationInfo, error) {
	ctx, span, log := startSpan(ctx, "App.ListPublications")
	defer span.End()

	e, publications, err := a.publications(ctx)
	if err != nil {
		readFailed(ctx, span, log, "publications cannot be listed", err)
		return nil, err
	}
	names := map[domain.PublicationKey]string{}
	for _, publication := range e.configuration.Resources.Publications {
		names[publication.Key()] = publication.Name
	}
	infos := make([]PublicationInfo, 0, len(publications))
	for _, publication := range publications {
		infos = append(infos, PublicationInfo{Publication: publication, Name: names[publication.Key()]})
	}
	slices.SortFunc(infos, func(x, y PublicationInfo) int {
		return strings.Compare(x.Publication.Key().String(), y.Publication.Key().String())
	})
	return infos, nil
}

// publications returns the publications of aptly, with the execution that
// read them.
//
// This function was written by an AI agent (Claude).
func (a *App) publications(ctx context.Context) (*execution, []domain.AptlyPublication, error) {
	e, err := a.reader(ctx)
	if err != nil {
		return nil, nil, err
	}
	publications, err := e.services.Publications.ListPublications(ctx)
	return e, publications, err
}

// InspectPublication is publication inspect: a publication of aptly, named
// by its name in the configuration or by its prefix and distribution, as
// "<prefix>/<distribution>", with what each component publishes (REQ-101)
// and, for a publication of the configuration, its current state as a
// fragment of the configuration (REQ-102).
//
// This function was written by an AI agent (Claude).
func (a *App) InspectPublication(ctx context.Context, name string) (PublicationInfo, error) {
	ref := domain.ResourceRef{Kind: domain.KindPublication, Name: name}
	ctx, span, log := startSpan(ctx, "App.InspectPublication", resourceAttributes(ref)...)
	defer span.End()

	e, publications, err := a.publications(ctx)
	var info PublicationInfo
	if err == nil {
		info, err = inspectPublication(e.configuration.Resources.Publications, publications, name)
	}
	if err != nil {
		readFailed(ctx, span, log, "publication cannot be inspected", err)
		return PublicationInfo{}, err
	}
	return info, nil
}

// inspectPublication finds a publication of aptly by its name in the
// configuration or by its key, and builds its fragment when the
// configuration defines it.
//
// This function was written by an AI agent (Claude).
func inspectPublication(configured []domain.Publication, publications []domain.AptlyPublication, name string) (PublicationInfo, error) {
	key, inConfiguration := domain.PublicationKey{}, false
	var publication domain.Publication
	for _, candidate := range configured {
		if candidate.Name == name || candidate.Key().String() == name {
			publication, key, inConfiguration = candidate, candidate.Key(), true
			break
		}
	}
	for _, actual := range publications {
		if (inConfiguration && actual.Key() == key) || (!inConfiguration && actual.Key().String() == name) {
			info := PublicationInfo{Publication: actual}
			if inConfiguration {
				fragment := PublicationFragment(publication, actual)
				info.Name, info.Fragment = publication.Name, &fragment
			}
			return info, nil
		}
	}
	return PublicationInfo{}, notFound(domain.KindPublication, name)
}

// PublicationFragment returns the current state of a publication of the
// configuration as a publication of the configuration (REQ-102): the same
// publication, with every component that aptly publishes pinned to the
// snapshot it publishes now. A promoted component cannot be pinned, so it
// takes the origin at the start of its chain of promotions instead. The
// user copies the fragment, or part of it, into the configuration.
//
// This function was written by an AI agent (Claude).
func PublicationFragment(publication domain.Publication, actual domain.AptlyPublication) domain.Publication {
	fragment := publication
	fragment.Comment = ""
	fragment.Components = nil
	var names []string
	for _, component := range publication.Components {
		if _, published := actual.Sources[component.Name]; published {
			names = append(names, component.Name)
		}
	}
	var others []string
	for name := range actual.Sources {
		if _, found := publication.Component(name); !found {
			others = append(others, name)
		}
	}
	slices.Sort(others)
	for _, name := range append(names, others...) {
		pinned := domain.Component{Name: name, PinnedSnapshot: actual.Sources[name]}
		if component, found := publication.Component(name); found {
			pinned.Origin = chainOrigin(publication, component)
		}
		fragment.Components = append(fragment.Components, pinned)
	}
	return fragment
}

// chainOrigin returns the origin of a component or, for a promoted one, the
// origin of the component at the start of its chain of promotions, or nil
// when the chain does not reach one.
//
// This function was written by an AI agent (Claude).
func chainOrigin(publication domain.Publication, component domain.Component) *domain.ResourceRef {
	passed := map[string]bool{}
	for component.Origin == nil && component.PromotedFrom != "" && !passed[component.Name] {
		passed[component.Name] = true
		next, found := publication.Component(component.PromotedFrom)
		if !found {
			return nil
		}
		component = next
	}
	if component.Origin == nil {
		return nil
	}
	origin := *component.Origin
	return &origin
}
