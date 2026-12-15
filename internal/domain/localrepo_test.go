//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"context"
	"testing"
)

// file returns a .deb file of the directory with the given content hash.
//
// This function was written by an AI agent (Claude).
func file(path, name, version, sha string) PackageFile {
	return PackageFile{Path: path, Name: name, Version: version, Architecture: "amd64", SHA256: sha}
}

// pkg returns a package of the repo with the given content hash.
//
// This function was written by an AI agent (Claude).
func pkg(name, version, sha string) Package {
	return Package{Key: "Pamd64 " + name + " " + version + " " + sha, Name: name, Version: version, Architecture: "amd64", SHA256: sha}
}

// TestCompareLocalRepo checks REQ-038 to REQ-041: new packages are added
// once, present ones are left alone, conflicts are reported, and missing
// ones are only warned about.
//
// This test was written by an AI agent (Claude).
func TestCompareLocalRepo(t *testing.T) {
	repo := LocalRepo{Name: "windmaker"}
	files := []PackageFile{
		file("b/new.deb", "new", "1.0", "aa"),
		file("a/new-copy.deb", "new", "1.0", "AA"), // same package, same content, other name
		file("present.deb", "present", "2.0", "bb"),
		file("rebuilt.deb", "rebuilt", "3.0", "cc"),
		file("x/clash-1.deb", "clash", "1.0", "dd"),
		file("y/clash-2.deb", "clash", "1.0", "ee"),
		file("ignored-name.deb", "renamed", "1.0", "ff"),
	}
	packages := []Package{
		pkg("present", "2.0", "BB"),
		pkg("rebuilt", "3.0", "c0"),
		pkg("renamed", "1.0", "ff"),
		pkg("zgone", "1.0", "11"),
		pkg("agone", "1.0", "22"),
	}

	result := CompareLocalRepo(context.Background(), repo, files, packages, false)

	if len(result.ToAdd) != 2 || result.ToAdd[0].Path != "a/new-copy.deb" || result.ToAdd[1].Path != "x/clash-1.deb" {
		t.Fatalf("unexpected packages to add %+v", result.ToAdd)
	}
	if len(result.Conflicts) != 2 {
		t.Fatalf("unexpected conflicts %+v", result.Conflicts)
	}
	if c := result.Conflicts[0]; c.File.Name != "rebuilt" || c.InRepo == nil || c.InRepo.SHA256 != "c0" {
		t.Fatalf("unexpected conflict with the repo %+v", c)
	}
	if c := result.Conflicts[1]; c.File.Path != "y/clash-2.deb" || c.OtherFile == nil || c.OtherFile.Path != "x/clash-1.deb" {
		t.Fatalf("unexpected conflict between files %+v", c)
	}
	if len(result.Missing) != 2 || result.Missing[0].Name != "agone" || result.Missing[1].Name != "zgone" {
		t.Fatalf("unexpected missing packages %+v", result.Missing)
	}
	if len(result.ToRemove) != 0 {
		t.Fatalf("packages removed without a one-to-one synchronization: %+v", result.ToRemove)
	}
	if !result.Failed() || !result.Changes() {
		t.Fatal("the comparison should fail and have changes")
	}
}

// TestCompareLocalRepoSynchronization checks that a one-to-one
// synchronization removes the missing packages, whether the repo always
// does it or the user forces it (REQ-040).
//
// This test was written by an AI agent (Claude).
func TestCompareLocalRepoSynchronization(t *testing.T) {
	packages := []Package{pkg("kept", "1.0", "aa"), pkg("gone", "1.0", "bb")}
	files := []PackageFile{file("kept.deb", "kept", "1.0", "aa")}

	always := CompareLocalRepo(context.Background(), LocalRepo{Name: "r", MaintainSyncWithFolder: true}, files, packages, false)
	forced := CompareLocalRepo(context.Background(), LocalRepo{Name: "r"}, files, packages, true)
	for _, result := range []LocalRepoComparison{always, forced} {
		if len(result.ToRemove) != 1 || result.ToRemove[0].Name != "gone" || result.Failed() || !result.Changes() {
			t.Fatalf("unexpected result %+v", result)
		}
	}

	untouched := CompareLocalRepo(context.Background(), LocalRepo{Name: "r"}, files, packages[:1], false)
	if untouched.Changes() || untouched.Failed() {
		t.Fatalf("an up-to-date repo has changes: %+v", untouched)
	}
}
