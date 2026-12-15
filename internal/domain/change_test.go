//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import "testing"

// TestChangeEventFailed checks the failure events of decision 0010.
//
// This test was written by an AI agent (Claude).
func TestChangeEventFailed(t *testing.T) {
	cases := map[ChangeEvent]ChangeEvent{
		EventMirrorUpdated:        "mirror.update_failed",
		EventSnapshotCreated:      "snapshot.create_failed",
		EventSnapshotRemoved:      "snapshot.remove_failed",
		EventVerificationKeyAdded: "verification_key.add_failed",
		EventExecutionAborted:     EventExecutionAborted,
		"mirror.update_failed":    "mirror.update_failed",
		"nonsense":                "nonsense",
	}
	for event, want := range cases {
		if got := event.Failed(); got != want {
			t.Fatalf("%q: got %q, want %q", event, got, want)
		}
	}
}
