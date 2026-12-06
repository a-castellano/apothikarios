//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"errors"
	"testing"
)

// Package keys used in the tests, in aptly's format.
const (
	keyNode1 = "Pamd64 nodejs 26.3.0-1 1111111111111111"
	keyNode2 = "Pamd64 nodejs 26.3.1-1 2222222222222222"
	keyTools = "Pall tools 1.0 3333333333333333"
)

// TestParsePackageKey checks how aptly keys are read, and that malformed
// keys are errors.
//
// This test was written by an AI agent (Claude).
func TestParsePackageKey(t *testing.T) {
	ref, err := ParsePackageKey(keyTools)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := (PackageRef{Name: "tools", Version: "1.0", Architecture: "all", Key: keyTools}); ref != want {
		t.Fatalf("got %+v, want %+v", ref, want)
	}
	for _, key := range []string{"", "Pamd64 nodejs 26.3.0-1", "Xamd64 nodejs 1 hash", "P nodejs 1 hash", "Pamd64 a b c d"} {
		var invalid *InvalidPackageKeyError
		if _, err := ParsePackageKey(key); !errors.As(err, &invalid) || invalid.Error() == "" {
			t.Fatalf("%q: got %v", key, err)
		}
	}
}

// TestDiffPackageKeys checks the packages added and removed by a change, for
// the webhooks (REQ-080).
//
// This test was written by an AI agent (Claude).
func TestDiffPackageKeys(t *testing.T) {
	diff, err := DiffPackageKeys([]string{keyNode1, keyTools, keyTools}, []string{keyNode2, keyTools})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diff.Added) != 1 || diff.Added[0].Key != keyNode2 || len(diff.Removed) != 1 || diff.Removed[0].Key != keyNode1 {
		t.Fatalf("unexpected diff %+v", diff)
	}
	if diff.Empty() {
		t.Fatal("a diff with changes is empty")
	}
	same, err := DiffPackageKeys([]string{keyTools}, []string{keyTools})
	if err != nil || !same.Empty() {
		t.Fatalf("got %+v, %v", same, err)
	}
	if _, err := DiffPackageKeys(nil, []string{"bad"}); err == nil {
		t.Fatal("a malformed added key is not an error")
	}
	if _, err := DiffPackageKeys([]string{"bad"}, nil); err == nil {
		t.Fatal("a malformed removed key is not an error")
	}
}

// TestDiffFromPairs checks how aptly's diff between two snapshots becomes
// the packages added and removed, including a replaced package.
//
// This test was written by an AI agent (Claude).
func TestDiffFromPairs(t *testing.T) {
	diff, err := DiffFromPairs([]PackageKeyPair{
		{Left: keyNode1, Right: keyNode2},
		{Left: "", Right: keyTools},
		{Left: "Pamd64 gone 1 4444444444444444", Right: ""},
		{Left: "Pamd64 same 1 5555555555555555", Right: "Pamd64 same 1 5555555555555555"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(diff.Added) != 2 || diff.Added[0].Name != "nodejs" || diff.Added[1].Name != "tools" {
		t.Fatalf("unexpected added %+v", diff.Added)
	}
	if len(diff.Removed) != 2 || diff.Removed[0].Name != "gone" || diff.Removed[1].Key != keyNode1 {
		t.Fatalf("unexpected removed %+v", diff.Removed)
	}
}

// TestNeedsSnapshot checks REQ-043, REQ-046, REQ-070 and decision 0011.
//
// This test was written by an AI agent (Claude).
func TestNeedsSnapshot(t *testing.T) {
	cases := map[string]struct {
		current, latest []string
		hasSnapshot     bool
		forced          bool
		want            bool
	}{
		"no snapshot yet":          {[]string{keyNode1}, nil, false, false, true},
		"same packages":            {[]string{keyTools, keyNode1}, []string{keyNode1, keyTools}, true, false, false},
		"same packages but forced": {[]string{keyNode1}, []string{keyNode1}, true, true, true},
		"new package":              {[]string{keyNode1, keyTools}, []string{keyNode1}, true, false, true},
		"package disappeared":      {[]string{keyNode1}, []string{keyNode1, keyTools}, true, false, true},
		"package replaced":         {[]string{keyNode2}, []string{keyNode1}, true, false, true},
		"empty and no snapshot":    {nil, nil, false, false, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := NeedsSnapshot(tc.current, tc.latest, tc.hasSnapshot, tc.forced); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
