//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"context"
	"testing"
	"time"
)

// TestPlanCleaning checks the retention rules of REQ-071 to REQ-077 on six
// daily snapshots, s0 the oldest and s5 the newest, cleaned the day after s5.
//
// This test was written by an AI agent (Claude).
func TestPlanCleaning(t *testing.T) {
	owner := OwnerOf(mirrorRef)
	var s []Snapshot
	for day := range 6 {
		s = append(s, snap(owner, OriginScheduled, day*24))
	}
	now := s[5].CreatedAt.Add(24 * time.Hour)
	none := Protected()

	cases := map[string]struct {
		retention  *Retention
		protected  func(string) bool
		wantKeep   []string
		wantRemove []string
	}{
		"no retention keeps everything": {
			nil, none, names(s), nil,
		},
		"keep last": {
			&Retention{KeepLast: 2}, none, names(s[4:]), names(s[:4]),
		},
		"keep days": {
			// s4 is 2 days old and s3 is 3 days old: younger than 3 days
			// keeps s4 and s5 only.
			&Retention{KeepDays: 3}, none, names(s[4:]), names(s[:4]),
		},
		"both keep the union": {
			&Retention{KeepLast: 1, KeepDays: 4}, none, names(s[3:]), names(s[:3]),
		},
		"protected count within keep last": {
			&Retention{KeepLast: 3}, Protected(s[0].Name), []string{s[0].Name, s[4].Name, s[5].Name}, names(s[1:4]),
		},
		"more protected than keep last": {
			&Retention{KeepLast: 1}, Protected(s[0].Name, s[2].Name), []string{s[0].Name, s[2].Name}, []string{s[1].Name, s[3].Name, s[4].Name, s[5].Name},
		},
		"protected beyond the age are kept": {
			// Only s5 is younger than two days; s1 stays because it is
			// protected.
			&Retention{KeepDays: 2}, Protected(s[1].Name), []string{s[1].Name, s[5].Name}, []string{s[0].Name, s[2].Name, s[3].Name, s[4].Name},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			shuffled := []Snapshot{s[3], s[0], s[5], s[1], s[4], s[2]}
			plan := PlanCleaning(context.Background(), owner, shuffled, tc.retention, tc.protected, now)
			assertNames(t, names(plan.Keep), tc.wantKeep...)
			assertNames(t, names(plan.Remove), tc.wantRemove...)
		})
	}
}

// TestPlanCleaningAgeBoundary checks that a snapshot exactly as old as the
// retention allows is removed: it has to be younger to be kept.
//
// This test was written by an AI agent (Claude).
func TestPlanCleaningAgeBoundary(t *testing.T) {
	owner := OwnerOf(repoRef)
	old := snap(owner, OriginManaged, 0)
	now := old.CreatedAt.Add(2 * 24 * time.Hour)
	plan := PlanCleaning(context.Background(), owner, []Snapshot{old}, &Retention{KeepDays: 2}, Protected(), now)
	assertNames(t, names(plan.Remove), old.Name)

	plan = PlanCleaning(context.Background(), owner, []Snapshot{old}, &Retention{KeepDays: 2}, Protected(), now.Add(-time.Second))
	assertNames(t, names(plan.Keep), old.Name)
}
