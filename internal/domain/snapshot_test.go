//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"
	_ "time/tzdata" // The tests convert from Europe/Madrid whatever zone data the image has.

	logger "github.com/a-castellano/go-services/infra/logger"
)

// TestSnapshotNameString checks the pattern of decision 0005 for a resource
// and for a publication component.
//
// This test was written by an AI agent (Claude).
func TestSnapshotNameString(t *testing.T) {
	at := time.Date(2026, 11, 15, 7, 10, 0, 0, time.UTC)
	cases := map[string]struct {
		owner  SnapshotOwner
		origin SnapshotOrigin
		want   string
	}{
		"mirror":      {OwnerOf(mirrorRef), OriginScheduled, "mirror~nodejs~snapshot~scheduled~20261115071000"},
		"local repo":  {OwnerOf(repoRef), OriginManaged, "local_repo~windmaker~snapshot~managed~20261115071000"},
		"merge":       {OwnerOf(mergeRef), OriginManaged, "merge~ubuntu_resolute~snapshot~managed~20261115071000"},
		"custom":      {OwnerOf(mirrorRef), OriginCustom, "mirror~nodejs~snapshot~custom~20261115071000"},
		"publication": {ComponentOwner("nodejs", "main"), OriginManaged, "publication~nodejs~main~snapshot~managed~20261115071000"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := NewSnapshotName(tc.owner, tc.origin, at).String(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// TestSnapshotNameUsesUTC checks that the date of a name is in UTC and
// truncated to the second, whatever the time zone of the given time.
//
// This test was written by an AI agent (Claude).
func TestSnapshotNameUsesUTC(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatalf("cannot load Europe/Madrid: %v", err)
	}
	// 08:10:00.9 in Madrid in November is 07:10:00 UTC.
	at := time.Date(2026, 11, 15, 8, 10, 0, 900_000_000, madrid)
	got := NewSnapshotName(OwnerOf(mirrorRef), OriginScheduled, at).String()
	if want := "mirror~nodejs~snapshot~scheduled~20261115071000"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestParseSnapshotName checks which names follow the pattern of decision
// 0005 and what is read from them.
//
// This test was written by an AI agent (Claude).
func TestParseSnapshotName(t *testing.T) {
	valid := map[string]SnapshotName{
		"mirror~nodejs~snapshot~scheduled~20261115071000": {
			Owner: OwnerOf(mirrorRef), Origin: OriginScheduled, Date: time.Date(2026, 11, 15, 7, 10, 0, 0, time.UTC),
		},
		"publication~ubuntu-resolute~latest~snapshot~managed~20261128061530": {
			Owner: ComponentOwner("ubuntu-resolute", "latest"), Origin: OriginManaged, Date: time.Date(2026, 11, 28, 6, 15, 30, 0, time.UTC),
		},
	}
	for name, want := range valid {
		t.Run(name, func(t *testing.T) {
			got, ok := ParseSnapshotName(name)
			if !ok {
				t.Fatalf("%q was not recognized", name)
			}
			if got.Owner != want.Owner || got.Origin != want.Origin || !got.Date.Equal(want.Date) {
				t.Fatalf("got %+v, want %+v", got, want)
			}
			if got.String() != name {
				t.Fatalf("round trip gave %q", got.String())
			}
		})
	}

	invalid := []string{
		"",
		"nightly-backup",
		"mirror~nodejs~snapshot~scheduled",
		"repo~nodejs~snapshot~scheduled~20261115071000",
		"mirror~~snapshot~scheduled~20261115071000",
		"mirror~nodejs~snap~scheduled~20261115071000",
		"mirror~nodejs~snapshot~daily~20261115071000",
		"mirror~nodejs~snapshot~scheduled~2026111507100",
		"mirror~nodejs~snapshot~scheduled~2026111507100x",
		"mirror~nodejs~snapshot~scheduled~20261315071000",
		"mirror~nodejs~main~snapshot~scheduled~20261115071000",
		"publication~nodejs~snapshot~managed~20261115071000",
		"publication~nodejs~~snapshot~managed~20261115071000",
		"mirror~nodejs~snapshot~scheduled~20261115071000~extra",
	}
	for _, name := range invalid {
		t.Run("invalid "+name, func(t *testing.T) {
			if _, ok := ParseSnapshotName(name); ok {
				t.Fatalf("%q should not follow the pattern", name)
			}
		})
	}
}

// TestFreeSnapshotName checks that a taken name moves one second at a time
// until it is free, and that a free name is kept.
//
// This test was written by an AI agent (Claude).
func TestFreeSnapshotName(t *testing.T) {
	name := NewSnapshotName(OwnerOf(mirrorRef), OriginCustom, base)
	taken := map[string]bool{
		"mirror~nodejs~snapshot~custom~20261101060000": true,
		"mirror~nodejs~snapshot~custom~20261101060001": true,
	}
	got := FreeSnapshotName(context.Background(), name, func(n string) bool { return taken[n] })
	if want := "mirror~nodejs~snapshot~custom~20261101060002"; got.String() != want {
		t.Fatalf("got %q, want %q", got.String(), want)
	}
	free := FreeSnapshotName(context.Background(), name, func(string) bool { return false })
	if free.String() != name.String() {
		t.Fatalf("a free name changed to %q", free.String())
	}
}

// testLogger is a logger.Client over a slog.Logger, so that tests read what
// the domain logs.
//
// This type was written by an AI agent (Claude).
type testLogger struct {
	*slog.Logger
}

// With returns a logger that adds the attributes to every record.
//
// This function was written by an AI agent (Claude).
func (l testLogger) With(args ...any) logger.Client {
	return testLogger{l.Logger.With(args...)}
}

// TestFreeSnapshotNameLogs checks that each taken name is logged at the
// debug level, with the name that is taken (decision 0005), and that nothing
// is logged above it, since only the result of a command is (decision 0008).
//
// This test was written by an AI agent (Claude).
func TestFreeSnapshotNameLogs(t *testing.T) {
	var output bytes.Buffer
	handler := slog.NewJSONHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug})
	ctx := logger.WithLogger(context.Background(), testLogger{slog.New(handler)})
	name := NewSnapshotName(OwnerOf(mirrorRef), OriginCustom, base)
	taken := map[string]bool{
		"mirror~nodejs~snapshot~custom~20261101060000": true,
		"mirror~nodejs~snapshot~custom~20261101060001": true,
	}
	FreeSnapshotName(ctx, name, func(n string) bool { return taken[n] })
	FreeSnapshotName(ctx, NewSnapshotName(OwnerOf(repoRef), OriginCustom, base), func(string) bool { return false })

	var logged []string
	decoder := json.NewDecoder(&output)
	for decoder.More() {
		var record map[string]any
		if err := decoder.Decode(&record); err != nil {
			t.Fatalf("decoding a log record: %v", err)
		}
		if record["level"] != "DEBUG" {
			t.Errorf("record above the debug level: %v", record)
		}
		if record["msg"] == "snapshot name is already taken, trying one second later" {
			logged = append(logged, record[logKeySnapshot].(string))
		}
	}
	assertNames(t, logged, "mirror~nodejs~snapshot~custom~20261101060000", "mirror~nodejs~snapshot~custom~20261101060001")
}

// TestSnapshotIndex checks that snapshots are grouped by owner, ordered by
// creation date and not by name, and that names outside the pattern are
// ignored but can still be found.
//
// This test was written by an AI agent (Claude).
func TestSnapshotIndex(t *testing.T) {
	owner := OwnerOf(mirrorRef)
	older := snap(owner, OriginScheduled, 0)
	newer := snap(owner, OriginScheduled, 1)
	// A custom snapshot whose name sorts after the others but that was
	// created first.
	custom := Snapshot{Name: "mirror~nodejs~snapshot~custom~20991231235959", CreatedAt: base.Add(-time.Hour)}
	sameDateA := Snapshot{Name: "mirror~nodejs~snapshot~managed~20261101080000", CreatedAt: base.Add(2 * time.Hour)}
	sameDateB := Snapshot{Name: "mirror~nodejs~snapshot~custom~20261101080000", CreatedAt: base.Add(2 * time.Hour)}
	handMade := Snapshot{Name: "nodejs-by-hand", CreatedAt: base}
	other := snap(OwnerOf(repoRef), OriginManaged, 3)

	index := NewSnapshotIndex([]Snapshot{newer, handMade, sameDateA, older, other, custom, sameDateB})

	assertNames(t, names(index.Of(owner)), custom.Name, older.Name, newer.Name, sameDateB.Name, sameDateA.Name)
	assertNames(t, names(index.Of(OwnerOf(repoRef))), other.Name)
	assertNames(t, names(index.Of(OwnerOf(mergeRef))))

	latest, ok := index.Latest(owner)
	if !ok || latest.Name != sameDateA.Name {
		t.Fatalf("latest is %q (%v)", latest.Name, ok)
	}
	if _, ok := index.Latest(OwnerOf(mergeRef)); ok {
		t.Fatal("a resource without snapshots has a latest one")
	}
	if found, ok := index.Find(handMade.Name); !ok || found != handMade {
		t.Fatal("a snapshot outside the pattern cannot be found by name")
	}
	if !index.Taken(handMade.Name) || index.Taken("missing") {
		t.Fatal("Taken does not follow the snapshots of aptly")
	}
}

// TestSnapshotOriginValid checks the three origins of decision 0005.
//
// This test was written by an AI agent (Claude).
func TestSnapshotOriginValid(t *testing.T) {
	for _, origin := range []SnapshotOrigin{OriginScheduled, OriginManaged, OriginCustom} {
		if !origin.Valid() {
			t.Fatalf("%q should be valid", origin)
		}
	}
	if SnapshotOrigin("daily").Valid() {
		t.Fatal("an unknown origin is valid")
	}
}
