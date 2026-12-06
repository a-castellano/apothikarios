//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"context"
	"slices"
	"testing"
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
	if !slices.Equal(result.Unmanaged, wantUnmanaged) {
		t.Fatalf("unmanaged %v, want %v", result.Unmanaged, wantUnmanaged)
	}
}
