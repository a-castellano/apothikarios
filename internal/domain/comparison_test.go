//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"
)

// TestCompareWithAptly checks REQ-031, REQ-033 and REQ-034: resources to
// create, settings that differ, and resources of aptly missing from the
// configuration.
//
// This test was written by an AI agent (Claude).
func TestCompareWithAptly(t *testing.T) {
	origin := mergeRef
	desired := Resources{
		Mirrors: []Mirror{
			{Name: "same", Original: OriginalRepo{URL: "http://repo.example.com/apt", Distribution: "resolute", Components: []string{"main", "universe"}}},
			{Name: "changed", Original: OriginalRepo{URL: "http://new.example.com", Distribution: "noble", Components: []string{"main"}, Architectures: []string{"amd64"}, DownloadSources: true}},
			{Name: "new", Original: OriginalRepo{URL: "http://new.example.com"}},
		},
		LocalRepos: []LocalRepo{{Name: "existing", Comment: "comments are never compared"}, {Name: "new-repo"}},
		Publications: []Publication{
			{Name: "same-pub", Prefix: "ubuntu", Distribution: "resolute", Components: []Component{{Name: "main", Origin: &origin}}},
			{Name: "local-pub", Prefix: ".", Distribution: "stable", Components: []Component{{Name: "main", Origin: &origin}, {Name: "contrib", Origin: &origin}}},
			{Name: "new-pub", Prefix: "new", Distribution: "d"},
		},
	}
	actual := AptlyResources{
		Mirrors: []AptlyMirror{
			// Architectures chosen by aptly are not compared when the
			// configuration sets none.
			{Name: "same", ArchiveURL: "http://repo.example.com/apt/", Distribution: "resolute", Components: []string{"universe", "main"}, Architectures: []string{"amd64", "arm64"}},
			{Name: "changed", ArchiveURL: "http://old.example.com", Distribution: "resolute", Components: []string{"main", "contrib"}, Architectures: []string{"i386"}},
			{Name: "unmanaged-mirror"},
		},
		LocalRepos: []AptlyLocalRepo{{Name: "existing"}, {Name: "unmanaged-repo"}},
		Publications: []AptlyPublication{
			{Prefix: "ubuntu", Distribution: "resolute", SourceKind: "snapshot", Sources: map[string]string{"main": "anything"}},
			{Prefix: ".", Distribution: "stable", SourceKind: "local", Sources: map[string]string{"main": "repo"}},
			{Prefix: "old", Distribution: "d", SourceKind: "snapshot"},
		},
	}

	result := CompareWithAptly(context.Background(), desired, actual)

	wantCreate := []ResourceRef{{Kind: KindMirror, Name: "new"}, {Kind: KindLocalRepo, Name: "new-repo"}, {Kind: KindPublication, Name: "new-pub"}}
	if !slices.Equal(result.ToCreate, wantCreate) {
		t.Fatalf("to create %v, want %v", result.ToCreate, wantCreate)
	}

	var fields []string
	for _, d := range result.Discrepancies {
		fields = append(fields, d.Resource.Name+" "+d.Field)
	}
	assertNames(t, fields,
		"changed original_repo.url",
		"changed original_repo.distribution",
		"changed original_repo.components",
		"changed original_repo.architectures",
		"changed original_repo.download_sources",
		"local-pub source_kind",
		"local-pub components",
	)
	if d := result.Discrepancies[4]; d.Configured != "true" || d.Actual != "false" {
		t.Fatalf("unexpected discrepancy %+v", d)
	}
	if d := result.Discrepancies[6]; d.Configured != "contrib,main" || d.Actual != "main" {
		t.Fatalf("unexpected discrepancy %+v", d)
	}

	wantUnmanaged := []UnmanagedResource{
		{Kind: KindLocalRepo, Name: "unmanaged-repo"},
		{Kind: KindMirror, Name: "unmanaged-mirror"},
		{Kind: KindPublication, Name: "old/d"},
	}
	if !reflect.DeepEqual(result.Unmanaged, wantUnmanaged) {
		t.Fatalf("unmanaged %v, want %v", result.Unmanaged, wantUnmanaged)
	}
}

// TestCompareWithAptlySnapshots checks REQ-107 and decision 0005: each
// resource missing from the configuration gets the snapshots that
// Apothikarios made for it, oldest first. A mirror and a local repo of
// aptly get theirs by name; a publication of aptly gets the merges of its
// components through the snapshots it publishes, the unpublished ones
// included; a merge, and the snapshots of resources that aptly no longer
// has, are reported on their own, as resources of which aptly only has the
// snapshots. The snapshots of the resources of the configuration, and those
// whose names do not follow the pattern, are left out.
//
// This test was written by an AI agent (Claude).
func TestCompareWithAptlySnapshots(t *testing.T) {
	at := func(year int) time.Time { return time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC) }
	name := func(kind, owner string, year int) string {
		return fmt.Sprintf("%s~%s~snapshot~managed~%d0101000000", kind, owner, year)
	}
	desired := Resources{
		Mirrors:      []Mirror{{Name: "kept"}},
		LocalRepos:   []LocalRepo{{Name: "kept-repo"}},
		Merges:       []Merge{{Name: "kept-merge"}},
		Publications: []Publication{{Name: "kept-pub", Prefix: "kept", Distribution: "d"}},
	}
	publishedComponent := name("publication", "oldpub~main", 2024)
	actual := AptlyResources{
		Mirrors:    []AptlyMirror{{Name: "kept"}, {Name: "old-mirror"}},
		LocalRepos: []AptlyLocalRepo{{Name: "old-repo"}},
		Publications: []AptlyPublication{{Prefix: "old", Distribution: "d", SourceKind: "snapshot",
			Sources: map[string]string{"main": publishedComponent}}},
		Snapshots: []Snapshot{
			{Name: name("mirror", "old-mirror", 2023), CreatedAt: at(2023)},
			{Name: name("mirror", "old-mirror", 2021), CreatedAt: at(2021)},
			{Name: name("mirror", "kept", 2021), CreatedAt: at(2021)},
			{Name: name("mirror", "gone-mirror", 2022), CreatedAt: at(2022)},
			{Name: name("local_repo", "old-repo", 2022), CreatedAt: at(2022)},
			{Name: name("local_repo", "kept-repo", 2022), CreatedAt: at(2022)},
			{Name: name("merge", "old-merge", 2022), CreatedAt: at(2022)},
			{Name: name("merge", "kept-merge", 2022), CreatedAt: at(2022)},
			{Name: publishedComponent, CreatedAt: at(2024)},
			{Name: name("publication", "oldpub~main", 2020), CreatedAt: at(2020)},
			{Name: name("publication", "gonepub~main", 2022), CreatedAt: at(2022)},
			{Name: name("publication", "kept-pub~main", 2022), CreatedAt: at(2022)},
			{Name: "made-by-hand", CreatedAt: at(2022)},
		},
	}

	result := CompareWithAptly(context.Background(), desired, actual)

	want := []UnmanagedResource{
		{Kind: KindLocalRepo, Name: "old-repo", Snapshots: []string{name("local_repo", "old-repo", 2022)}},
		{Kind: KindMerge, Name: "old-merge", Snapshots: []string{name("merge", "old-merge", 2022)}, OnlySnapshots: true},
		{Kind: KindMirror, Name: "gone-mirror", Snapshots: []string{name("mirror", "gone-mirror", 2022)}, OnlySnapshots: true},
		{Kind: KindMirror, Name: "old-mirror", Snapshots: []string{name("mirror", "old-mirror", 2021), name("mirror", "old-mirror", 2023)}},
		{Kind: KindPublication, Name: "gonepub", Snapshots: []string{name("publication", "gonepub~main", 2022)}, OnlySnapshots: true},
		{Kind: KindPublication, Name: "old/d", Snapshots: []string{name("publication", "oldpub~main", 2020), publishedComponent}},
	}
	if !reflect.DeepEqual(result.Unmanaged, want) {
		t.Fatalf("unmanaged:\n%+v\nwant:\n%+v", result.Unmanaged, want)
	}
}
