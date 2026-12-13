//go:build integration_tests || unit_tests || cli_tests || cli_unit_tests

package cli

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/webhook"
)

// createdAt is the creation date of the snapshots of the tests.
var createdAt = time.Date(2026, 12, 1, 6, 5, 12, 0, time.UTC)

// render returns a report as text, at the debug level, and as JSON.
//
// This function was written by an AI agent (Claude).
func render(t *testing.T, r report) (string, map[string]any) {
	t.Helper()
	var text, document bytes.Buffer
	ctx := captureContext(t, &text)
	if err := (printer{output: &text, format: outputText, level: slog.LevelDebug}).print(ctx, r); err != nil {
		t.Fatal(err)
	}
	if err := (printer{output: &document, format: outputJSON, level: slog.LevelDebug}).print(ctx, r); err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(document.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	return text.String(), doc
}

// containsAll reports whether a text contains every part.
//
// This function was written by an AI agent (Claude).
func containsAll(text string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(text, part) {
			return false
		}
	}
	return true
}

// jsonText returns a value of the JSON document encoded again, to look for
// parts of it.
//
// This function was written by an AI agent (Claude).
func jsonText(t *testing.T, value any) string {
	t.Helper()
	text, err := json.Marshal(value, json.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// TestExecutionReport checks the report of an execution with every kind of
// outcome: a dry run with its webhooks, resources to create, changes with
// packages, keys and failures, waiting and blocked resources, the database
// cleanup and the timer, with the resources missing from the
// configuration, the packages missing from a directory and the kept
// snapshots as warnings, and the failures, the discrepancies and the other
// errors as errors. The merge missing from the configuration, with the
// number of its snapshots, was added for the milestone of the snapshots of
// removed resources.
//
// This test was written by an AI agent (Claude).
func TestExecutionReport(t *testing.T) {
	nodejs := domain.ResourceRef{Kind: domain.KindMirror, Name: "nodejs"}
	tools := domain.ResourceRef{Kind: domain.KindLocalRepo, Name: "tools"}
	ubuntu := domain.ResourceRef{Kind: domain.KindPublication, Name: "ubuntu"}
	result := app.ExecutionResult{
		DryRun:   true,
		ToCreate: []domain.ResourceRef{tools},
		Changes: []domain.Change{
			{Event: domain.EventSnapshotCreated, At: createdAt, Resource: nodejs, Snapshot: "mirror~nodejs~snapshot~managed~20261201060512", Origin: domain.OriginManaged,
				Packages: &domain.PackageDiff{Added: []domain.PackageRef{{Key: "Pamd64 node 22.0 abc"}}, Removed: []domain.PackageRef{{Key: "Pamd64 node 21.0 def"}}}},
			{Event: domain.EventVerificationKeyAdded, At: createdAt, Resource: domain.ResourceRef{Kind: domain.KindVerificationKey, Name: "nodesource"}, KeyIDs: []string{"1655A0AB68576280"}},
			{Event: domain.EventPublicationUpdated, At: createdAt, Resource: ubuntu, Components: map[string]string{"main": "s1"}, Err: errors.New("aptly refused")},
		},
		Unmanaged:       []domain.UnmanagedResource{{Kind: domain.KindMirror, Name: "old"}, {Kind: domain.KindMerge, Name: "gone", Snapshots: []string{"m1", "m2"}, OnlySnapshots: true}},
		Discrepancies:   []domain.Discrepancy{{Resource: nodejs, Field: "url", Configured: "https://a", Actual: ""}},
		MissingPackages: []app.MissingPackages{{Repo: "tools", Packages: []domain.Package{{Key: "Pall hello 1.0 abc"}}}},
		Waiting:         []app.Waiting{{Resource: domain.ResourceRef{Kind: domain.KindMerge, Name: "web"}, For: []string{"mirror nodejs"}}},
		Blocked:         []domain.BlockedResource{{Resource: ubuntu, By: []domain.ResourceRef{nodejs}, Components: []string{"main"}}},
		Kept:            []app.KeptSnapshot{{Resource: nodejs, Snapshot: "s0", Reason: errors.New("used by merge web")}},
		DatabaseCleaned: true,
		Timer:           domain.TimerOtherConfiguration,
		Errors:          []error{errors.New("state file cannot be saved")},
	}
	webhooks := []webhook.Webhook{{ID: "id-1", Event: "snapshot.created"}}
	text, doc := render(t, executionReport(result, webhooks))
	if !containsAll(text,
		"dry run: nothing has been changed\n", "to create: local_repo tools\n",
		"would do: snapshot.created  mirror nodejs  snapshot mirror~nodejs~snapshot~managed~20261201060512  packages +1 -1\n",
		"would do: verification_key.added  verification_key nodesource  keys 1655A0AB68576280\n",
		"failed: publication.updated  publication ubuntu\n", "waiting: merge web for mirror nodejs\n",
		"blocked: publication ubuntu by mirror nodejs\n", "aptly database has been cleaned up\n", "timer: other configuration\n",
		"webhook that would be sent: snapshot.created id-1\n",
		"warning: mirror old is in aptly but not in the configuration\n", "warning: merge gone is in aptly but not in the configuration, with 2 snapshots\n",
		"warning: package Pall hello 1.0 abc of local repo tools is not in its directory\n",
		"warning: snapshot s0 of mirror nodejs is kept because aptly does not allow removing it: used by merge web\n",
		`"msg":"step has failed"`, `"error":"publication.updated  publication ubuntu: aptly refused"`,
		`"msg":"resource differs from the configuration"`, `"error":"mirror nodejs: url is \"https://a\" in the configuration and \"\" in aptly"`,
		`"msg":"execution has failed"`, `"error":"state file cannot be saved"`) {
		t.Fatalf("text %s", text)
	}
	if strings.Contains(text, "nothing to do") {
		t.Fatalf("nothing to do in %s", text)
	}
	if !containsAll(jsonText(t, doc["result"]),
		`"dry_run":true`, `"to_create":[{"kind":"local_repo","name":"tools"}]`, `"origin":"managed"`,
		`"packages_added":["Pamd64 node 22.0 abc"]`, `"packages_removed":["Pamd64 node 21.0 def"]`, `"key_ids":["1655A0AB68576280"]`,
		`"components":{"main":"s1"}`, `"error":"aptly refused"`, `"at":"2026-12-01T06:05:12Z"`,
		`"waiting":[{"for":["mirror nodejs"],"resource":{"kind":"merge","name":"web"}}]`,
		`"blocked":[{"by":[{"kind":"mirror","name":"nodejs"}],"components":["main"],"resource":{"kind":"publication","name":"ubuntu"}}]`,
		`"database_cleaned":true`, `"timer":"other_configuration"`, `"aborted":false`, `"webhooks":[{`) {
		t.Fatalf("result %s", jsonText(t, doc["result"]))
	}
	if len(stringsOf(t, doc["warnings"])) != 4 || len(stringsOf(t, doc["errors"])) != 3 {
		t.Fatalf("document %v", doc)
	}

	text, doc = render(t, executionReport(app.ExecutionResult{
		Changes: []domain.Change{{Event: domain.EventExecutionAborted, Err: domain.ErrAptlyUnavailable}},
		Aborted: true,
	}, nil))
	if !containsAll(text, "failed: execution.aborted\n") || !containsAll(jsonText(t, doc["result"]), `"resource":null`, `"aborted":true`) {
		t.Fatalf("aborted: text %s, document %v", text, doc)
	}
	if strings.Contains(jsonText(t, doc["result"]), "webhooks") {
		t.Fatalf("webhooks outside a dry run in %v", doc)
	}
	text, _ = render(t, executionReport(app.ExecutionResult{Changes: []domain.Change{{Event: domain.EventMirrorUpdated, Resource: nodejs}}}, nil))
	if !containsAll(text, "done: mirror.updated  mirror nodejs\n") {
		t.Fatalf("done: text %s", text)
	}
	text, _ = render(t, executionReport(app.ExecutionResult{}, nil))
	if text != "nothing to do\n" {
		t.Fatalf("nothing to do: text %q", text)
	}
}

// TestStateCheckReport checks the report of state check, with every kind
// of finding as its result, and a state that follows the configuration.
// The snapshots of the resources missing from the configuration, a merge
// among them, were added for the milestone of the snapshots of removed
// resources.
//
// This test was written by an AI agent (Claude).
func TestStateCheckReport(t *testing.T) {
	result := app.StateCheckResult{
		LockHolder:                &domain.LockHolder{PID: 42, Machine: "repo", StartedAt: createdAt},
		ToCreate:                  []domain.ResourceRef{{Kind: domain.KindMirror, Name: "nodejs"}},
		Discrepancies:             []domain.Discrepancy{{Resource: domain.ResourceRef{Kind: domain.KindMirror, Name: "web"}, Field: "distribution", Configured: "noble", Actual: "jammy"}},
		Unmanaged: []domain.UnmanagedResource{{Kind: domain.KindLocalRepo, Name: "old"},
			{Kind: domain.KindMerge, Name: "gone", Snapshots: []string{"merge~gone~snapshot~managed~20261201060000"}, OnlySnapshots: true},
			{Kind: domain.KindMirror, Name: "older", Snapshots: []string{"m1", "m2"}}},
		VerificationKeysToAdd:     []string{"nodesource"},
		UnmanagedVerificationKeys: []domain.AptlyVerificationKey{{KeyID: "ABCDEF0123456789", UserIDs: []string{"Someone <a@example.com>"}}},
		MissingSnapshots:          []*domain.SnapshotsNotFoundError{{Owner: domain.SnapshotOwner{Kind: domain.KindMirror, Name: "nodejs"}, Names: []string{"s9"}}},
	}
	text, doc := render(t, stateCheckReport(result))
	if !containsAll(text,
		"lock is held by process 42 on repo since 2026-12-01T06:05:12Z\n", "to create: mirror nodejs\n", "verification key to add: nodesource\n",
		"differs: mirror web: distribution is \"noble\" in the configuration and \"jammy\" in aptly\n",
		"not in the configuration: local_repo old\n", "not in the configuration: merge gone, with 1 snapshot\n",
		"not in the configuration: mirror older, with 2 snapshots\n", "verification key not in the configuration: ABCDEF0123456789 Someone <a@example.com>\n",
		"snapshots that do not exist: mirror nodejs has no snapshots named s9\n") || strings.Contains(text, "follows") {
		t.Fatalf("text %s", text)
	}
	if !containsAll(jsonText(t, doc["result"]),
		`"lock_holder":{"machine":"repo","pid":42,"started_at":"2026-12-01T06:05:12Z"}`,
		`"discrepancies":[{"actual":"jammy","configured":"noble","field":"distribution","resource":{"kind":"mirror","name":"web"}}]`,
		`"unmanaged":[{"kind":"local_repo","name":"old","snapshots":[]},{"kind":"merge","name":"gone","snapshots":["merge~gone~snapshot~managed~20261201060000"]},{"kind":"mirror","name":"older","snapshots":["m1","m2"]}]`, `"verification_keys_to_add":["nodesource"]`,
		`"unmanaged_verification_keys":[{"key_id":"ABCDEF0123456789","user_ids":["Someone <a@example.com>"]}]`,
		`"missing_snapshots":[{"resource":{"kind":"mirror","name":"nodejs"},"snapshots":["s9"]}]`) {
		t.Fatalf("result %s", jsonText(t, doc["result"]))
	}
	text, doc = render(t, stateCheckReport(app.StateCheckResult{}))
	if text != "aptly follows the configuration\n" || !containsAll(jsonText(t, doc["result"]), `"lock_holder":null`, `"to_create":[]`, `"unmanaged":[]`) {
		t.Fatalf("clean: text %q, document %v", text, doc)
	}
}

// TestResourceReports checks the reports of the list and inspect commands
// and of local-repo packages, in text and in JSON: lists without
// snapshots, inspections with them, even when there are none.
//
// This test was written by an AI agent (Claude).
func TestResourceReports(t *testing.T) {
	snapshots := []domain.Snapshot{{Name: "s1", CreatedAt: createdAt}}
	mirror := app.MirrorInfo{
		Mirror:    domain.AptlyMirror{Name: "nodejs", ArchiveURL: "https://deb.nodesource.com/node_22.x", Distribution: "nodistro", Components: []string{"main"}, Architectures: []string{"amd64", "arm64"}},
		Managed:   true,
		Snapshots: snapshots,
	}
	tests := []struct {
		name   string
		report report
		text   []string
		json   []string
		absent string
	}{
		{"mirror list", mirrorsReport([]app.MirrorInfo{mirror, {Mirror: domain.AptlyMirror{Name: "old"}}}),
			[]string{"nodejs  https://deb.nodesource.com/node_22.x nodistro  (managed)\n", "\nold ", "(not in the configuration)\n"},
			[]string{`"archive_url":"https://deb.nodesource.com/node_22.x"`, `"components":[]`}, "snapshots"},
		{"mirror inspect", mirrorReport(mirror),
			[]string{"mirror: nodejs (managed)\n", "architectures: amd64, arm64\n", "download sources: false\n", "snapshots:\n  2026-12-01T06:05:12Z  s1\n"},
			[]string{`"snapshots":[{"created_at":"2026-12-01T06:05:12Z","name":"s1"}]`}, ""},
		{"local-repo list", localReposReport([]app.LocalRepoInfo{{Name: "tools", Managed: true}}),
			[]string{"tools  (managed)\n"}, []string{`[{"managed":true,"name":"tools"}]`}, "packages"},
		{"local-repo inspect", localRepoReport(app.LocalRepoInfo{Name: "tools", Packages: 3}),
			[]string{"local repo: tools (not in the configuration)\n", "packages: 3\n", "snapshots: none\n"},
			[]string{`"packages":3`, `"snapshots":[]`}, ""},
		{"local-repo packages", packagesReport([]domain.Package{{Key: "Pall hello 1.0 abc", Name: "hello", Version: "1.0", Architecture: "all"}}),
			[]string{"hello 1.0 all\n"}, []string{`[{"architecture":"all","key":"Pall hello 1.0 abc","name":"hello","version":"1.0"}]`}, ""},
		{"merge list", mergesReport([]app.MergeInfo{{Name: "web"}}),
			[]string{"web  (not in the configuration)\n"}, []string{`[{"managed":false,"name":"web"}]`}, "snapshots"},
		{"merge inspect", mergeReport(app.MergeInfo{Name: "web", Managed: true, Snapshots: snapshots}),
			[]string{"merge: web (managed)\n", "  2026-12-01T06:05:12Z  s1\n"}, []string{`"snapshots":[{`}, ""},
	}
	for _, tc := range tests {
		text, doc := render(t, tc.report)
		result := jsonText(t, doc["result"])
		if !containsAll(text, tc.text...) || !containsAll(result, tc.json...) || (tc.absent != "" && strings.Contains(result, tc.absent)) {
			t.Errorf("%s: text %q, result %s", tc.name, text, result)
		}
	}
}

// TestPublicationReports checks the reports of publication list and
// publication inspect, the latter with the state of a managed publication
// as a fragment of the configuration (REQ-102).
//
// This test was written by an AI agent (Claude).
func TestPublicationReports(t *testing.T) {
	origin := domain.ResourceRef{Kind: domain.KindMerge, Name: "ubuntu"}
	managed := app.PublicationInfo{
		Name:        "ubuntu",
		Publication: domain.AptlyPublication{Prefix: ".", Distribution: "resolute", SourceKind: "snapshot", Sources: map[string]string{"main": "s2", "latest": "s1"}},
		Fragment: &domain.Publication{Name: "ubuntu", Prefix: ".", Distribution: "resolute",
			Components: []domain.Component{{Name: "latest", Origin: &origin, PinnedSnapshot: "s1"}}},
	}
	unmanaged := app.PublicationInfo{Publication: domain.AptlyPublication{Prefix: "old", Distribution: "jammy", SourceKind: "local"}}

	text, doc := render(t, publicationsReport([]app.PublicationInfo{managed, unmanaged}))
	if !containsAll(text, "ubuntu  . resolute\n", "old jammy (not in the configuration)\n") ||
		!containsAll(jsonText(t, doc["result"]), `"managed":true`, `"managed":false`, `"sources":{}`) || strings.Contains(jsonText(t, doc["result"]), "fragment") {
		t.Fatalf("list: text %q, document %v", text, doc)
	}
	r, err := publicationReport(managed)
	if err != nil {
		t.Fatal(err)
	}
	text, doc = render(t, r)
	fragment := "publications:\n    ubuntu:\n        prefix: .\n        distribution: resolute\n        components:\n            latest:\n                merge: ubuntu\n                pinned_snapshot: s1\n"
	if !containsAll(text, "publication: ubuntu  . resolute\n", "publishes: snapshot\n  latest: s1\n  main: s2\n", "as configuration:\n"+fragment) {
		t.Fatalf("inspect: text %q", text)
	}
	if doc["result"].(map[string]any)["fragment"] != fragment {
		t.Fatalf("inspect: document %v", doc)
	}
	r, _ = publicationReport(unmanaged)
	if text, _ = render(t, r); strings.Contains(text, "as configuration") {
		t.Fatalf("unmanaged inspect: text %q", text)
	}
}

// TestTimerReport checks the report of the timer commands: the units, what
// was done, and the warning about lingering.
//
// This test was written by an AI agent (Claude).
func TestTimerReport(t *testing.T) {
	units := domain.TimerUnits{
		Service: domain.TimerUnit{Path: "/home/u/.config/systemd/user/apothikarios.service", Content: "[Service]\nType=oneshot"},
		Timer:   domain.TimerUnit{Path: "/home/u/.config/systemd/user/apothikarios.timer", Content: "[Timer]\nOnCalendar=*-*-* 03:00:00\n"},
	}
	tests := []struct {
		name    string
		result  app.TimerResult
		text    string
		warning string
	}{
		{"show", app.TimerResult{Units: units, Lingering: true}, "", ""},
		{"installed", app.TimerResult{Units: units, Installed: true, Lingering: true}, "the units have been installed\n", ""},
		{"dry run", app.TimerResult{Units: units, DryRun: true}, "dry run: the units have not been installed\n", "unless lingering is enabled"},
		{"lingering unknown", app.TimerResult{Units: units, LingeringError: errors.New("loginctl not found")}, "", "lingering of the user cannot be checked: loginctl not found"},
	}
	for _, tc := range tests {
		text, doc := render(t, timerReport(tc.result))
		if !containsAll(text, "# /home/u/.config/systemd/user/apothikarios.service\n[Service]\nType=oneshot\n# /home/u/.config/systemd/user/apothikarios.timer\n[Timer]\n", tc.text) {
			t.Errorf("%s: text %q", tc.name, text)
		}
		warnings := stringsOf(t, doc["warnings"])
		if (tc.warning == "") != (len(warnings) == 0) || (tc.warning != "" && !strings.Contains(warnings[0], tc.warning)) {
			t.Errorf("%s: warnings %q", tc.name, warnings)
		}
		if !containsAll(jsonText(t, doc["result"]), `"units":[{"content":"[Service]`) {
			t.Errorf("%s: document %v", tc.name, doc)
		}
	}
}

// TestConfigCheckReport checks the report of config check: a valid
// configuration, and an invalid one with each problem as an error.
//
// This test was written by an AI agent (Claude).
func TestConfigCheckReport(t *testing.T) {
	text, doc := render(t, configCheckReport("/etc/apothikarios/config.yaml", app.ConfigCheckResult{}))
	if text != "configuration /etc/apothikarios/config.yaml is valid\n" || !containsAll(jsonText(t, doc["result"]), `"valid":true`) {
		t.Fatalf("valid: text %q, document %v", text, doc)
	}
	problems := []error{errors.New("line 3: mirrors.nodejs: url is required"), errors.New("merge web: source mirror missing does not exist")}
	text, doc = render(t, configCheckReport("/etc/apothikarios/config.yaml", app.ConfigCheckResult{Problems: problems}))
	if !containsAll(text, "configuration /etc/apothikarios/config.yaml is not valid\n", `"error":"line 3: mirrors.nodejs: url is required"`, `"error":"merge web: source mirror missing does not exist"`) {
		t.Fatalf("invalid: text %q", text)
	}
	if errs := stringsOf(t, doc["errors"]); len(errs) != 2 || errs[0] != "configuration is not valid: line 3: mirrors.nodejs: url is required" {
		t.Fatalf("invalid: errors %q", errs)
	}
}
