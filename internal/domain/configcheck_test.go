//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
)

// Snapshot names of the test configuration, following decision 0005.
const (
	nodejsSnapshot   = "mirror~nodejs~snapshot~scheduled~20261115071000"
	resoluteSnapshot = "mirror~resolute~snapshot~scheduled~20261115061000"
	mergeSnapshot    = "merge~ubuntu~snapshot~managed~20261101060512"
)

// every returns a schedule that matches minute 10 of the given hours, every
// day.
//
// This function was written by an AI agent (Claude).
func every(hour string) *Schedule {
	return &Schedule{Weekday: "*", Hour: hour, Minute: "10"}
}

// mirrorOrigin returns a reference to a mirror.
//
// This function was written by an AI agent (Claude).
func mirrorOrigin(name string) *ResourceRef {
	return &ResourceRef{Kind: KindMirror, Name: name}
}

// localRepoOrigin returns a reference to a local repo.
//
// This function was written by an AI agent (Claude).
func localRepoOrigin(name string) *ResourceRef {
	return &ResourceRef{Kind: KindLocalRepo, Name: name}
}

// mergeOrigin returns a reference to a merge.
//
// This function was written by an AI agent (Claude).
func mergeOrigin(name string) *ResourceRef {
	return &ResourceRef{Kind: KindMerge, Name: name}
}

// validConfiguration returns a consistent configuration that uses every
// kind of resource and reference: local repos and mirrors with and without
// retention, a merge with every selection, publications with origins of
// every kind, a chain of promotions, a safepoint and every schedule field.
// Each test changes one part of it.
//
// This function was written by an AI agent (Claude).
func validConfiguration() Configuration {
	return Configuration{
		API:               API{URL: "http://aptly:8081"},
		ExecutionSchedule: &Schedule{Weekday: "*", Hour: "*", Minute: "*/15"},
		GPG: GPG{
			SigningKeys: []SigningKey{
				{Name: "internal", KeyID: "EDD33E42C5BB182558923F493F4AEF2547056F49"},
				{Name: "release", KeyID: "0123456789ABCDEF0123456789ABCDEF01234567", PassphraseFile: "/etc/aptly/release.pass", Keyring: "release.gpg", SecretKeyring: "release-secret.gpg"},
			},
			Verification: VerificationKeys{ReportUnmanaged: true, Keys: []VerificationKey{
				{Name: "nodesource", KeyIDs: []string{"6F71F525282841EEDAF851B42F59B5F99B1BE0B4"}, Keyserver: "hkp://keyserver.ubuntu.com:80"},
			}},
		},
		Resources: Resources{
			LocalRepos: []LocalRepo{
				{Name: "tools", PackagesFolder: "/srv/tools", Snapshots: SnapshotPolicy{Trigger: SnapshotOnNewPackages}, Retention: &Retention{KeepDays: 30}},
				{
					Name: "windmaker", PackagesFolder: "/srv/windmaker",
					Snapshots:     SnapshotPolicy{Trigger: SnapshotOnSchedule, Schedule: every("8,12,18")},
					Retention:     &Retention{KeepLast: 10},
					CleanSchedule: every("6"),
				},
			},
			Mirrors: []Mirror{
				{
					Name:           "nodejs",
					Original:       OriginalRepo{URL: "https://deb.nodesource.com/node_26.x", Distribution: "nodistro", Components: []string{"main"}},
					UpdateSchedule: every("7"),
					Snapshots:      SnapshotPolicy{Trigger: SnapshotOnSchedule, Schedule: every("8")},
					Retention:      &Retention{KeepLast: 10},
				},
				{
					Name:           "resolute",
					Original:       OriginalRepo{URL: "http://archive.ubuntu.com/ubuntu", Distribution: "resolute", Components: []string{"main", "universe"}, Architectures: []string{"amd64", "arm64"}},
					UpdateSchedule: every("6"),
					Snapshots:      SnapshotPolicy{Trigger: SnapshotOnNewPackages},
					Retention:      &Retention{KeepLast: 5, KeepDays: 90},
					CleanSchedule:  every("5"),
				},
			},
			Merges: []Merge{{
				Name: "ubuntu",
				Sources: []MergeSource{
					{Origin: *mirrorOrigin("resolute"), Selection: SnapshotSelection{Mode: SelectLast, Last: 3}},
					{Origin: *localRepoOrigin("windmaker")},
					{Origin: *localRepoOrigin("tools"), Selection: SnapshotSelection{Mode: SelectLast, Last: 7}},
					{Origin: *mirrorOrigin("nodejs"), Selection: SnapshotSelection{Mode: SelectList, List: []string{nodejsSnapshot}}},
				},
				Retention:     &Retention{KeepLast: 10},
				CleanSchedule: every("5"),
			}},
			Publications: []Publication{
				{
					Name: "nodejs", Prefix: "nodejs", Distribution: "nodistro",
					Update:  UpdatePolicy{Trigger: UpdateOnNewSnapshot},
					Signing: PublicationSigning{Key: "release"},
					Components: []Component{
						{Name: "main", Origin: mirrorOrigin("nodejs"), Selection: SnapshotSelection{Mode: SelectLast, Last: 5}},
						{Name: "testing", Origin: mirrorOrigin("nodejs"), Selection: SnapshotSelection{Mode: SelectList, List: []string{nodejsSnapshot}}},
					},
				},
				{
					Name: "ubuntu", Prefix: "ubuntu", Distribution: "resolute",
					Update:  UpdatePolicy{Trigger: UpdateOnSchedule, Schedule: every("9")},
					Signing: PublicationSigning{Unsigned: true},
					Components: []Component{
						{Name: "latest", Origin: mergeOrigin("ubuntu")},
						{Name: "pre", PromotedFrom: "latest"},
						{Name: "main", PromotedFrom: "pre"},
						{Name: "safepoint", Origin: mergeOrigin("ubuntu"), PinnedSnapshot: mergeSnapshot},
						{Name: "tools", Origin: localRepoOrigin("tools")},
					},
				},
			},
		},
	}
}

// messages returns the messages of the errors that CheckConfiguration
// joined, in order.
//
// This function was written by an AI agent (Claude).
func messages(t *testing.T, err error) []string {
	t.Helper()
	if err == nil {
		return nil
	}
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		t.Fatalf("the error %v does not join the errors found", err)
	}
	var list []string
	for _, single := range joined.Unwrap() {
		var problem *ConfigurationError
		if !errors.As(single, &problem) {
			t.Fatalf("error %v is not a *ConfigurationError", single)
		}
		list = append(list, problem.Error())
	}
	return list
}

// TestCheckConfiguration checks every case that the configuration check
// reports, each one on a change to a consistent configuration, and that the
// consistent configuration passes.
//
// This test was written by an AI agent (Claude).
func TestCheckConfiguration(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Configuration)
		want   []string
	}{
		{"consistent configuration", func(*Configuration) {}, nil},
		{
			"same packages folder (REQ-010)",
			func(c *Configuration) { c.Resources.LocalRepos[1].PackagesFolder = "/srv/tools/" },
			[]string{`local_repo windmaker: packages_folder: local repo "tools" already uses the folder "/srv/tools/"`},
		},
		{
			"nested packages folders are accepted",
			func(c *Configuration) { c.Resources.LocalRepos[1].PackagesFolder = "/srv/tools/windmaker" },
			nil,
		},
		{
			"same original repository, lists in another order (REQ-010)",
			func(c *Configuration) {
				c.Resources.Mirrors[0].Original = c.Resources.Mirrors[1].Original
				c.Resources.Mirrors[1].Original.Components = []string{"universe", "main"}
				c.Resources.Mirrors[1].Original.Architectures = []string{"arm64", "amd64"}
			},
			[]string{`mirror resolute: original_repo: mirror "nodejs" already mirrors the same original_repo`},
		},
		{
			"original repositories that differ only in source packages",
			func(c *Configuration) {
				c.Resources.Mirrors[0].Original = c.Resources.Mirrors[1].Original
				c.Resources.Mirrors[0].Original.DownloadSources = true
			},
			nil,
		},
		{
			"keep_last smaller than the last of a merge (REQ-053)",
			func(c *Configuration) { c.Resources.Mirrors[1].Retention.KeepLast = 2 },
			[]string{`mirror resolute: snapshot_retention.keep_last: keeps 2 snapshots, but merge "ubuntu" (sources[0]) uses the last 3`},
		},
		{
			"keep_last smaller than the largest last, from a publication (REQ-053)",
			func(c *Configuration) {
				c.Resources.Mirrors[0].Retention.KeepLast = 4
				c.Resources.Merges[0].Sources[3].Selection = SnapshotSelection{Mode: SelectLast, Last: 2}
			},
			[]string{`mirror nodejs: snapshot_retention.keep_last: keeps 4 snapshots, but publication "nodejs" (components.main) uses the last 5`},
		},
		{
			"keep_last of a local repo (REQ-053)",
			func(c *Configuration) {
				c.Resources.LocalRepos[0].Retention = &Retention{KeepLast: 6, KeepDays: 30}
			},
			[]string{`local_repo tools: snapshot_retention.keep_last: keeps 6 snapshots, but merge "ubuntu" (sources[2]) uses the last 7`},
		},
		{
			"keep_last equal to the last",
			func(c *Configuration) { c.Resources.Mirrors[1].Retention.KeepLast = 3 },
			nil,
		},
		{
			"without retention every snapshot is kept",
			func(c *Configuration) { c.Resources.Mirrors[1].Retention = nil },
			nil,
		},
		{
			"merge sources not in the configuration (REQ-028)",
			func(c *Configuration) {
				c.Resources.Merges[0].Sources[0].Origin = *mirrorOrigin("focal")
				c.Resources.Merges[0].Sources[1].Origin = *localRepoOrigin("other")
			},
			[]string{
				`merge ubuntu: sources[0].mirror: mirror "focal" is not in the configuration`,
				`merge ubuntu: sources[1].local_repo: local_repo "other" is not in the configuration`,
			},
		},
		{
			"same source twice in a merge (REQ-010)",
			func(c *Configuration) {
				c.Resources.Merges[0].Sources = append(c.Resources.Merges[0].Sources, MergeSource{Origin: *localRepoOrigin("windmaker")})
			},
			[]string{`merge ubuntu: sources[4]: local_repo "windmaker" is already sources[1]`},
		},
		{
			"list names that are not snapshots of the source",
			func(c *Configuration) {
				c.Resources.Merges[0].Sources[3].Selection.List = []string{resoluteSnapshot, nodejsSnapshot, "nodejs-old"}
			},
			[]string{
				`merge ubuntu: sources[3].list[0]: "mirror~resolute~snapshot~scheduled~20261115061000" is not the name of a snapshot of mirror "nodejs"`,
				`merge ubuntu: sources[3].list[2]: "nodejs-old" is not the name of a snapshot of mirror "nodejs"`,
			},
		},
		{
			"same prefix and distribution (REQ-010)",
			func(c *Configuration) {
				c.Resources.Publications[1].Prefix = "nodejs"
				c.Resources.Publications[1].Distribution = "nodistro"
			},
			[]string{`publication ubuntu: distribution: publication "nodejs" already uses prefix "nodejs" and distribution "nodistro"`},
		},
		{
			"same prefix, other distribution",
			func(c *Configuration) { c.Resources.Publications[1].Prefix = "nodejs" },
			nil,
		},
		{
			"signing key not in the configuration (REQ-063, REQ-028)",
			func(c *Configuration) {
				c.Resources.Publications[0].Signing.Key = "archive"
				c.Resources.Publications[1].Signing = PublicationSigning{Key: "internal"}
			},
			[]string{`publication nodejs: signing_key: signing key "archive" is not in the configuration`},
		},
		{
			"signed publication without a signing key (REQ-063)",
			func(c *Configuration) { c.Resources.Publications[0].Signing = PublicationSigning{} },
			[]string{`publication nodejs: signing_key: a publication is signed unless it says sign: false, so it needs a signing key`},
		},
		{
			"signing key with sign: false (REQ-063)",
			func(c *Configuration) { c.Resources.Publications[1].Signing.Key = "release" },
			[]string{`publication ubuntu: signing_key: a publication with sign: false cannot have a signing key`},
		},
		{
			"component origins not in the configuration (REQ-028)",
			func(c *Configuration) {
				c.Resources.Publications[1].Components[0].Origin = mergeOrigin("debian")
				c.Resources.Publications[0].Components[0].Origin = mirrorOrigin("node")
			},
			[]string{
				`publication nodejs: components.main.mirror: mirror "node" is not in the configuration`,
				`publication ubuntu: components.latest.merge: merge "debian" is not in the configuration`,
			},
		},
		{
			"list names of a component that are not snapshots of its mirror",
			func(c *Configuration) {
				c.Resources.Publications[0].Components[1].Selection.List = []string{resoluteSnapshot}
			},
			[]string{`publication nodejs: components.testing.list[0]: "mirror~resolute~snapshot~scheduled~20261115061000" is not the name of a snapshot of mirror "nodejs"`},
		},
		{
			"pinned snapshots that are not snapshots of the origin (decision 0005)",
			func(c *Configuration) {
				c.Resources.Publications[1].Components[3].PinnedSnapshot = nodejsSnapshot
				c.Resources.Publications[1].Components[4].PinnedSnapshot = "tools-by-hand"
			},
			[]string{
				`publication ubuntu: components.safepoint.pinned_snapshot: "mirror~nodejs~snapshot~scheduled~20261115071000" is not the name of a snapshot of merge "ubuntu"`,
				`publication ubuntu: components.tools.pinned_snapshot: "tools-by-hand" is not the name of a snapshot of local_repo "tools"`,
			},
		},
		{
			"pinned snapshots of the origin",
			func(c *Configuration) {
				c.Resources.Publications[0].Components[1].PinnedSnapshot = nodejsSnapshot
				c.Resources.Publications[1].Components[4].PinnedSnapshot = "local_repo~tools~snapshot~managed~20261128093012"
			},
			nil,
		},
		{
			"mirror component pinned to a merge generated for its publication (decision 0005, REQ-102)",
			func(c *Configuration) {
				c.Resources.Publications[0].Components[1].PinnedSnapshot = "publication~nodejs~main~snapshot~managed~20261128061530"
			},
			nil,
		},
		{
			"pinned to a merge generated for another publication, or without a mirror origin (decision 0005)",
			func(c *Configuration) {
				c.Resources.Publications[0].Components[1].PinnedSnapshot = "publication~ubuntu~latest~snapshot~managed~20261128061530"
				c.Resources.Publications[1].Components[3].PinnedSnapshot = "publication~ubuntu~latest~snapshot~managed~20261128061530"
			},
			[]string{
				`publication nodejs: components.testing.pinned_snapshot: "publication~ubuntu~latest~snapshot~managed~20261128061530" is not the name of a snapshot of mirror "nodejs" or of publication "nodejs"`,
				`publication ubuntu: components.safepoint.pinned_snapshot: "publication~ubuntu~latest~snapshot~managed~20261128061530" is not the name of a snapshot of merge "ubuntu"`,
			},
		},
		{
			"promoted from a component that does not exist (REQ-067)",
			func(c *Configuration) { c.Resources.Publications[1].Components[2].PromotedFrom = "beta" },
			[]string{`publication ubuntu: components.main.promoted_from: component "beta" is not in the publication`},
		},
		{
			"pinned promoted component (REQ-067)",
			func(c *Configuration) { c.Resources.Publications[1].Components[2].PinnedSnapshot = mergeSnapshot },
			[]string{`publication ubuntu: components.main.pinned_snapshot: a promoted component cannot be pinned: it always follows component "pre"`},
		},
		{
			"promotions that loop, reported once (REQ-067)",
			func(c *Configuration) {
				components := c.Resources.Publications[1].Components
				components[0] = Component{Name: "latest", PromotedFrom: "main"}
				// A component that leads into the loop is not reported.
				c.Resources.Publications[1].Components = append(components, Component{Name: "edge", PromotedFrom: "latest"})
			},
			[]string{`publication ubuntu: components.latest.promoted_from: promotions loop, each component promoted from the next: latest → main → pre → latest`},
		},
		{
			"component promoted from itself (REQ-067)",
			func(c *Configuration) { c.Resources.Publications[1].Components[2].PromotedFrom = "main" },
			[]string{`publication ubuntu: components.main.promoted_from: promotions loop, each component promoted from the next: main → main`},
		},
		{
			"every semantic error, in order",
			func(c *Configuration) {
				c.Resources.LocalRepos[1].PackagesFolder = "/srv/tools"
				c.Resources.Mirrors[1].Original = c.Resources.Mirrors[0].Original
				c.Resources.Mirrors[0].Retention.KeepLast = 4
				c.Resources.Merges[0].Sources[0].Origin = *mirrorOrigin("focal")
				c.Resources.Publications[1].Prefix, c.Resources.Publications[1].Distribution = "nodejs", "nodistro"
				c.Resources.Publications[1].Signing = PublicationSigning{Key: "archive"}
				c.Resources.Publications[1].Components[1].PinnedSnapshot = mergeSnapshot
			},
			[]string{
				`local_repo windmaker: packages_folder: local repo "tools" already uses the folder "/srv/tools"`,
				`mirror resolute: original_repo: mirror "nodejs" already mirrors the same original_repo`,
				`mirror nodejs: snapshot_retention.keep_last: keeps 4 snapshots, but publication "nodejs" (components.main) uses the last 5`,
				`merge ubuntu: sources[0].mirror: mirror "focal" is not in the configuration`,
				`publication ubuntu: distribution: publication "nodejs" already uses prefix "nodejs" and distribution "nodistro"`,
				`publication ubuntu: signing_key: signing key "archive" is not in the configuration`,
				`publication ubuntu: components.pre.pinned_snapshot: a promoted component cannot be pinned: it always follows component "latest"`,
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			configuration := validConfiguration()
			c.change(&configuration)
			got := messages(t, CheckConfiguration(context.Background(), configuration))
			if !slices.Equal(got, c.want) {
				t.Fatalf("got\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(c.want, "\n  "))
			}
		})
	}
}

// TestCheckConfigurationSchedules checks that an invalid schedule is
// reported at every schedule field of the configuration, with its resource
// and the property of its field, that every error is reported (REQ-014), and
// that the semantic checks do not run when the model cannot be built.
//
// This test was written by an AI agent (Claude).
func TestCheckConfigurationSchedules(t *testing.T) {
	configuration := validConfiguration()
	resources := &configuration.Resources
	configuration.ExecutionSchedule.Hour = "24"
	resources.LocalRepos[1].Snapshots.Schedule.Hour = "8-6"
	resources.LocalRepos[1].CleanSchedule.Minute = "60"
	resources.Mirrors[0].UpdateSchedule.Minute = "*/0"
	resources.Mirrors[0].Snapshots.Schedule.Weekday = "mon"
	resources.Mirrors[1].CleanSchedule.Weekday = ""
	resources.Mirrors[1].UpdateSchedule.Hour = "1,,2"
	resources.Merges[0].CleanSchedule.Hour = "x"
	resources.Publications[1].Update.Schedule.Minute = "5/10"
	// A semantic error that is not reported, since the model was not built.
	resources.Merges[0].Sources[0].Origin = *mirrorOrigin("focal")

	err := CheckConfiguration(context.Background(), configuration)
	want := []string{
		`execution_schedule.hour: "24": a value is out of range`,
		`local_repo windmaker: snapshot_schedule.hour: "8-6": the start of the range is greater than its end`,
		`local_repo windmaker: snapshot_clean_schedule.minute: "60": a value is out of range`,
		`mirror nodejs: update_schedule.minute: "*/0": the step is 0`,
		`mirror nodejs: snapshot_schedule.weekday: "mon": it does not follow the syntax of a schedule field`,
		`mirror resolute: update_schedule.hour: "": it does not follow the syntax of a schedule field`,
		`mirror resolute: snapshot_clean_schedule.weekday: "": the field is missing`,
		`merge ubuntu: snapshot_clean_schedule.hour: "x": it does not follow the syntax of a schedule field`,
		`publication ubuntu: update_schedule.minute: "5/10": it does not follow the syntax of a schedule field`,
	}
	if got := messages(t, err); !slices.Equal(got, want) {
		t.Fatalf("got\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}

	var invalid *InvalidScheduleError
	if !errors.As(err, &invalid) || invalid.Field != ScheduleHour || invalid.Value != "24" {
		t.Fatalf("the schedule error is not wrapped: got %+v", invalid)
	}
}

// TestCheckConfigurationSpan checks the span of the check: the number of
// errors found, and the error status only when the configuration is not
// valid.
//
// This test was written by an AI agent (Claude).
func TestCheckConfigurationSpan(t *testing.T) {
	recorder := recordSpans(t)
	if err := CheckConfiguration(context.Background(), validConfiguration()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	invalid := validConfiguration()
	invalid.Resources.Merges[0].Sources[0].Origin = *mirrorOrigin("focal")
	if err := CheckConfiguration(context.Background(), invalid); err == nil {
		t.Fatal("expected an error")
	}

	spans := recorder.Ended()
	if len(spans) != 2 {
		t.Fatalf("got %d spans, want 2", len(spans))
	}
	for i, wantErrors := range []int64{0, 1} {
		span := spans[i]
		if span.Name() != "CheckConfiguration" {
			t.Fatalf("got span %q", span.Name())
		}
		for _, attribute := range span.Attributes() {
			if string(attribute.Key) == attributeConfigurationErrors && attribute.Value.AsInt64() != wantErrors {
				t.Fatalf("span %d: got %d errors, want %d", i, attribute.Value.AsInt64(), wantErrors)
			}
		}
		if failed := len(span.Events()) == 1; failed != (wantErrors > 0) {
			t.Fatalf("span %d: error event recorded: %v, want %v", i, failed, wantErrors > 0)
		}
	}
}

// TestConfigurationErrorMessage checks the message of an error outside the
// resources and the error it wraps.
//
// This test was written by an AI agent (Claude).
func TestConfigurationErrorMessage(t *testing.T) {
	cause := errors.New("cause")
	err := &ConfigurationError{Property: "execution_schedule.hour", Problem: "out of range", Err: cause}
	if got, want := err.Error(), "execution_schedule.hour: out of range"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if !errors.Is(err, cause) {
		t.Fatal("the cause is not wrapped")
	}
}

// TestConfigurationErrorMessageWithoutProperty checks the messages of
// problems of a whole resource and of the whole file, which have no
// property.
//
// This test was written by an AI agent (Claude).
func TestConfigurationErrorMessageWithoutProperty(t *testing.T) {
	ref := ResourceRef{Kind: KindMirror, Name: "nodejs"}
	cases := map[string]*ConfigurationError{
		`mirror nodejs: the property "original_repo" is required`: {Resource: &ref, Problem: `the property "original_repo" is required`},
		`the property "api" is required`:                          {Problem: `the property "api" is required`},
	}
	for want, err := range cases {
		if got := err.Error(); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}

// TestCredentialsLogValue checks that logging the credentials never shows
// the password (REQ-007).
//
// This test was written by an AI agent (Claude).
func TestCredentialsLogValue(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	logger.Info("credentials", "credentials", Credentials{Username: "apothikarios", Password: "secret-password"})
	if strings.Contains(output.String(), "secret-password") || !strings.Contains(output.String(), "apothikarios") {
		t.Fatalf("got %s", output.String())
	}
}
