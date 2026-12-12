//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

// stateConfiguration returns a configuration with a scheduled action of
// each kind of resource, and a schedule that is not set.
//
// This function was written by an AI agent (Claude).
func stateConfiguration() Configuration {
	daily := &Schedule{Weekday: "*", Hour: "6", Minute: "0"}
	return Configuration{
		ExecutionSchedule: daily,
		Resources: Resources{
			LocalRepos:   []LocalRepo{{Name: "tools", Snapshots: SnapshotPolicy{Trigger: SnapshotOnSchedule, Schedule: daily}}},
			Mirrors:      []Mirror{{Name: "nodejs", UpdateSchedule: daily, CleanSchedule: daily}},
			Merges:       []Merge{{Name: "all", CleanSchedule: daily}},
			Publications: []Publication{{Name: "ubuntu", Update: UpdatePolicy{Trigger: UpdateOnSchedule, Schedule: daily}}},
		},
	}
}

// key returns the key of an action.
//
// This function was written by an AI agent (Claude).
func key(kind ResourceKind, name, field string) ActionKey {
	return ActionKey{Resource: ResourceRef{Kind: kind, Name: name}, Field: field}
}

// TestConfiguredActions checks that every schedule a resource sets is an
// action, in the order of the file, and that the execution schedule and the
// schedules that are not set are not.
//
// This test was written by an AI agent (Claude).
func TestConfiguredActions(t *testing.T) {
	got := ConfiguredActions(stateConfiguration())
	want := []ActionKey{
		key(KindLocalRepo, "tools", "snapshot_schedule"),
		key(KindMirror, "nodejs", "update_schedule"),
		key(KindMirror, "nodejs", "snapshot_clean_schedule"),
		key(KindMerge, "all", "snapshot_clean_schedule"),
		key(KindPublication, "ubuntu", "update_schedule"),
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// TestPrune checks that the records of a removed resource and of a removed
// schedule are deleted, and that the others are kept (REQ-036, decision
// 0007).
//
// This test was written by an AI agent (Claude).
func TestPrune(t *testing.T) {
	seen := ActionRecord{FirstSeen: time.Date(2026, 11, 20, 10, 15, 0, 0, time.UTC)}
	kept := key(KindMirror, "nodejs", "update_schedule")
	removedResource := key(KindMirror, "debian", "update_schedule")
	removedSchedule := key(KindMirror, "nodejs", "snapshot_schedule")
	state := State{Actions: map[ActionKey]ActionRecord{kept: seen, removedResource: seen, removedSchedule: seen}}

	removed := state.Prune(stateConfiguration())
	slices.SortFunc(removed, func(a, b ActionKey) int { return strings.Compare(a.String(), b.String()) })
	if !slices.Equal(removed, []ActionKey{removedResource, removedSchedule}) {
		t.Fatalf("removed %v", removed)
	}
	if len(state.Actions) != 1 || state.Actions[kept] != seen {
		t.Fatalf("left %v", state.Actions)
	}

	var empty State
	if removed := empty.Prune(stateConfiguration()); len(removed) != 0 {
		t.Fatalf("an empty state removed %v", removed)
	}
}

// TestLockHeldError checks the message of the error of a held lock, with and
// without a known holder, and that errors.Is finds ErrLockHeld.
//
// This test was written by an AI agent (Claude).
func TestLockHeldError(t *testing.T) {
	known := &LockHeldError{Holder: LockHolder{PID: 42, Machine: "aptly-host", StartedAt: time.Date(2026, 12, 12, 9, 30, 0, 0, time.UTC)}}
	if got, want := known.Error(), "another execution holds the lock: process 42 on aptly-host, since 2026-12-12T09:30:00Z"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	unknown := &LockHeldError{}
	if got := unknown.Error(); got != ErrLockHeld.Error() {
		t.Fatalf("got %q", got)
	}
	if !errors.Is(known, ErrLockHeld) {
		t.Fatal("errors.Is does not find ErrLockHeld")
	}
	if got := key(KindMirror, "nodejs", "update_schedule").String(); got != "mirror nodejs update_schedule" {
		t.Fatalf("key: got %q", got)
	}
}
