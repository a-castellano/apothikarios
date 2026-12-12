//go:build integration_tests || unit_tests || config_tests || config_unit_tests

package config

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/a-castellano/apothikarios/internal/domain"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.yaml.in/yaml/v3"
)

// minimalConfiguration is the smallest valid configuration file.
const minimalConfiguration = "api:\n  url: \"http://aptly:8081\"\n"

// writeFile writes a configuration file with the given text in a temporary
// directory and returns its path.
//
// This function was written by an AI agent (Claude).
func writeFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatalf("writing the configuration file: %v", err)
	}
	return path
}

// writeDocument writes a decoded configuration as a configuration file and
// returns its path.
//
// This function was written by an AI agent (Claude).
func writeDocument(t *testing.T, document map[string]any) string {
	t.Helper()
	text, err := yaml.Marshal(document)
	if err != nil {
		t.Fatalf("encoding the configuration: %v", err)
	}
	return writeFile(t, string(text))
}

// read reads the configuration file at the path.
//
// This function was written by an AI agent (Claude).
func read(path string) (domain.Configuration, error) {
	return NewReader(path).ReadConfiguration(context.Background())
}

// readText writes a configuration file with the given text and reads it.
//
// This function was written by an AI agent (Claude).
func readText(t *testing.T, text string) (domain.Configuration, error) {
	t.Helper()
	return read(writeFile(t, text))
}

// schemaMessages reads a configuration file that must not follow the schema
// and returns the message of each of its problems.
//
// This function was written by an AI agent (Claude).
func schemaMessages(t *testing.T, path string) []string {
	t.Helper()
	_, err := read(path)
	var schemaErr *SchemaError
	if !errors.As(err, &schemaErr) {
		t.Fatalf("got %v, want a schema error", err)
	}
	messages := make([]string, 0, len(schemaErr.Errors))
	for _, problem := range schemaErr.Errors {
		messages = append(messages, problem.Error())
	}
	return messages
}

// assertEqual fails the test when the two values differ.
//
// This function was written by an AI agent (Claude).
func assertEqual[T any](t *testing.T, what string, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s: got %#v, want %#v", what, got, want)
	}
}

// names returns the names of the items, in order.
//
// This function was written by an AI agent (Claude).
func names[T any](items []T, name func(T) string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		result = append(result, name(item))
	}
	return result
}

// TestReadFullConfiguration checks that a configuration with every key is
// turned into the Configuration of the domain, field by field, and that it
// passes the semantic checks.
//
// This test was written by an AI agent (Claude).
func TestReadFullConfiguration(t *testing.T) {
	configuration, err := read(filepath.Join("testdata", "full.yaml"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := domain.CheckConfiguration(context.Background(), configuration); err != nil {
		t.Fatalf("the configuration does not pass the checks: %v", err)
	}

	assertEqual(t, "api", configuration.API, domain.API{URL: "http://aptly:8081", Credentials: &domain.Credentials{Username: "apothikarios", Password: "apothikarios-test-password"}})
	assertEqual(t, "state file", configuration.StateFile, "/srv/apothikarios/state")
	assertEqual(t, "execution schedule", configuration.ExecutionSchedule, &domain.Schedule{Weekday: "*", Hour: "*", Minute: "*/15"})

	resources := configuration.Resources
	assertEqual(t, "local repos", names(resources.LocalRepos, func(r domain.LocalRepo) string { return r.Name }), []string{"tools", "windmaker"})
	assertEqual(t, "local repo windmaker", resources.LocalRepos[1], domain.LocalRepo{
		Name:           "windmaker",
		PackagesFolder: "/srv/windmaker",
		Snapshots:      domain.SnapshotPolicy{Trigger: domain.SnapshotOnSchedule, Schedule: &domain.Schedule{Weekday: "1-5", Hour: "8,12,18", Minute: "10"}},
		Retention:      &domain.Retention{KeepLast: 10},
		CleanSchedule:  &domain.Schedule{Weekday: "0", Hour: "6", Minute: "0"},
		Comment:        "Our own builds.",
	})
	assertEqual(t, "local repo tools sync", resources.LocalRepos[0].MaintainSyncWithFolder, true)
	assertEqual(t, "local repo tools retention", resources.LocalRepos[0].Retention, &domain.Retention{KeepDays: 30})

	assertEqual(t, "mirrors", names(resources.Mirrors, func(m domain.Mirror) string { return m.Name }), []string{"nodejs", "resolute"})
	assertEqual(t, "mirror resolute", resources.Mirrors[1], domain.Mirror{
		Name: "resolute",
		Original: domain.OriginalRepo{
			URL: "http://archive.ubuntu.com/ubuntu", Distribution: "resolute",
			Components: []string{"main", "universe"}, Architectures: []string{"amd64", "arm64"}, DownloadSources: true,
		},
		VerifySignatures: true,
		UpdateSchedule:   &domain.Schedule{Weekday: "*", Hour: "6", Minute: "0"},
		Snapshots:        domain.SnapshotPolicy{Trigger: domain.SnapshotOnNewPackages},
		Retention:        &domain.Retention{KeepLast: 5, KeepDays: 90},
		CleanSchedule:    &domain.Schedule{Weekday: "7", Hour: "5", Minute: "0-30/10"},
		Comment:          "Ubuntu resolute.",
	})
	assertEqual(t, "mirror nodejs verifies by default", resources.Mirrors[0].VerifySignatures, true)

	assertEqual(t, "merge ubuntu", resources.Merges, []domain.Merge{{
		Name: "ubuntu",
		Sources: []domain.MergeSource{
			{Origin: domain.ResourceRef{Kind: domain.KindMirror, Name: "resolute"}, Selection: domain.SnapshotSelection{Mode: domain.SelectLast, Last: 3}},
			{Origin: domain.ResourceRef{Kind: domain.KindLocalRepo, Name: "windmaker"}, Selection: domain.SnapshotSelection{Mode: domain.SelectLatest}},
			{Origin: domain.ResourceRef{Kind: domain.KindLocalRepo, Name: "tools"}, Selection: domain.SnapshotSelection{Mode: domain.SelectLatest}},
			{Origin: domain.ResourceRef{Kind: domain.KindMirror, Name: "nodejs"}, Selection: domain.SnapshotSelection{Mode: domain.SelectList, List: []string{"mirror~nodejs~snapshot~scheduled~20261115071000"}}},
		},
		Rule:                    domain.MergeRuleLatest,
		RegenerateOnNewSnapshot: true,
		Retention:               &domain.Retention{KeepLast: 10},
		CleanSchedule:           &domain.Schedule{Weekday: "0", Hour: "5", Minute: "30"},
		Comment:                 "Resolute with our own builds.",
	}})

	publications := resources.Publications
	assertEqual(t, "publications", names(publications, func(p domain.Publication) string { return p.Name }), []string{"nodejs", "ubuntu"})
	nodejs := domain.ResourceRef{Kind: domain.KindMirror, Name: "nodejs"}
	assertEqual(t, "publication nodejs", publications[0], domain.Publication{
		Name: "nodejs", Prefix: "nodejs", Distribution: "nodistro",
		Update: domain.UpdatePolicy{Trigger: domain.UpdateOnNewSnapshot},
		Components: []domain.Component{
			{Name: "main", Origin: &nodejs, Selection: domain.SnapshotSelection{Mode: domain.SelectLast, Last: 5}, Rule: domain.MergeRuleNoRemove},
			{Name: "testing", Origin: &nodejs, Selection: domain.SnapshotSelection{Mode: domain.SelectLatest}, Rule: domain.MergeRuleSourceOrder, PinnedSnapshot: "mirror~nodejs~snapshot~scheduled~20261115071000"},
		},
		Signing: domain.PublicationSigning{Unsigned: true},
	})
	ubuntu := publications[1]
	assertEqual(t, "publication ubuntu components", names(ubuntu.Components, func(c domain.Component) string { return c.Name }), []string{"latest", "main", "safepoint", "tools"})
	assertEqual(t, "publication ubuntu signing", ubuntu.Signing, domain.PublicationSigning{Key: "release"})
	assertEqual(t, "publication ubuntu update", ubuntu.Update, domain.UpdatePolicy{Trigger: domain.UpdateOnSchedule, Schedule: &domain.Schedule{Weekday: "*", Hour: "9", Minute: "0"}})
	assertEqual(t, "promoted component", ubuntu.Components[1], domain.Component{Name: "main", PromotedFrom: "latest", Selection: domain.SnapshotSelection{Mode: domain.SelectLatest}, Rule: domain.MergeRuleSourceOrder})
	assertEqual(t, "local repo component", *ubuntu.Components[3].Origin, domain.ResourceRef{Kind: domain.KindLocalRepo, Name: "tools"})
	assertEqual(t, "publication ubuntu comment", ubuntu.Comment, "Clients choose their stage.")

	assertEqual(t, "signing keys", configuration.GPG.SigningKeys, []domain.SigningKey{{
		Name: "release", KeyID: "EDD33E42C5BB182558923F493F4AEF2547056F49",
		PassphraseFile: "/etc/aptly/release.pass", Keyring: "release.gpg", SecretKeyring: "release-secret.gpg",
	}})
	verification := configuration.GPG.Verification
	assertEqual(t, "report unmanaged keys", verification.ReportUnmanaged, false)
	assertEqual(t, "verification keys", names(verification.Keys, func(k domain.VerificationKey) string { return k.Name }), []string{"nodesource", "test-repository"})
	assertEqual(t, "verification key nodesource", verification.Keys[0], domain.VerificationKey{Name: "nodesource", KeyIDs: []string{"6F71F525282841EEDAF851B42F59B5F99B1BE0B4"}, Keyserver: "hkps://keyserver.ubuntu.com"})
	if !strings.HasPrefix(verification.Keys[1].ArmoredKey, "-----BEGIN PGP PUBLIC KEY BLOCK-----") {
		t.Fatalf("armored key: got %q", verification.Keys[1].ArmoredKey)
	}

	assertEqual(t, "webhooks", configuration.Webhooks, domain.Webhooks{
		Endpoints: []domain.WebhookEndpoint{
			{Name: "alerts", URL: "https://automation.example.com/hooks/apothikarios", Comment: "Package alerts."},
			{Name: "chat", URL: "http://chat.example.com/hooks/repo-team"},
		},
		Retries:                3,
		NotifyFailedExecutions: true,
	})
}

// TestReadDefaults checks the defaults of decision 0002 for the optional
// fields, and a socket with no credentials.
//
// This test was written by an AI agent (Claude).
func TestReadDefaults(t *testing.T) {
	configuration, err := readText(t, `
api:
  socket: /run/aptly/aptly.sock
gpg:
  verification_keys:
    keys:
      debian:
        key_ids: [4CB50190207B4758A3F73A2C6ED0E7B82643E131]
        keyserver: hkps://keyserver.ubuntu.com
local_repos:
  internal:
    packages_folder: /srv/internal
    snapshot_trigger: snapshot_on_new_packages
mirrors:
  debian:
    original_repo:
      url: http://deb.debian.org/debian
      distribution: trixie
      components: [main]
    snapshot_trigger: snapshot_on_new_packages
merges:
  all:
    sources:
      - mirror: debian
      - local_repo: internal
publications:
  all:
    prefix: debian
    distribution: trixie
    sign: false
    update_trigger: update_on_new_snapshot
    components:
      main:
        merge: all
webhooks:
  endpoints:
    alerts:
      url: https://alerts.example.com
`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertEqual(t, "api", configuration.API, domain.API{Socket: "/run/aptly/aptly.sock"})
	assertEqual(t, "state file", configuration.StateFile, "")
	assertEqual(t, "execution schedule", configuration.ExecutionSchedule, (*domain.Schedule)(nil))
	assertEqual(t, "report unmanaged keys", configuration.GPG.Verification.ReportUnmanaged, true)
	repo := configuration.Resources.LocalRepos[0]
	assertEqual(t, "sync with folder", repo.MaintainSyncWithFolder, false)
	assertEqual(t, "retention", repo.Retention, (*domain.Retention)(nil))
	assertEqual(t, "clean schedule", repo.CleanSchedule, (*domain.Schedule)(nil))
	mirror := configuration.Resources.Mirrors[0]
	assertEqual(t, "verify signatures", mirror.VerifySignatures, true)
	assertEqual(t, "download sources", mirror.Original.DownloadSources, false)
	assertEqual(t, "architectures", mirror.Original.Architectures, []string(nil))
	assertEqual(t, "update schedule", mirror.UpdateSchedule, (*domain.Schedule)(nil))
	merge := configuration.Resources.Merges[0]
	assertEqual(t, "merge rule", merge.Rule, domain.MergeRuleSourceOrder)
	assertEqual(t, "regenerate", merge.RegenerateOnNewSnapshot, false)
	assertEqual(t, "source selection", merge.Sources[0].Selection, domain.SnapshotSelection{Mode: domain.SelectLatest})
	assertEqual(t, "webhooks", configuration.Webhooks, domain.Webhooks{Endpoints: []domain.WebhookEndpoint{{Name: "alerts", URL: "https://alerts.example.com"}}})

	empty, err := readText(t, minimalConfiguration)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertEqual(t, "resources of a configuration without resources", empty.Resources, domain.Resources{})
	assertEqual(t, "verification of a configuration without keys", empty.GPG.Verification, domain.VerificationKeys{ReportUnmanaged: true})
}

// TestReadMissingFile checks that a file that does not exist is reported as
// such, so that the caller can offer creating it.
//
// This test was written by an AI agent (Claude).
func TestReadMissingFile(t *testing.T) {
	_, err := read(filepath.Join(t.TempDir(), "missing.yaml"))
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

// TestReadUnreadableFile checks that a path that cannot be read as a file
// is an error, but not a missing file.
//
// This test was written by an AI agent (Claude).
func TestReadUnreadableFile(t *testing.T) {
	_, err := read(t.TempDir())
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

// TestReadInvalidYAML checks that a file that is not valid YAML reports the
// line of the error and is not validated against the schema (decision
// 0004).
//
// This test was written by an AI agent (Claude).
func TestReadInvalidYAML(t *testing.T) {
	cases := []struct {
		name string
		text string
		line string
	}{
		{"unclosed flow sequence", "api:\n  url: [http://aptly:8081\nmirrors: {}\n", "line "},
		{"bad indentation", "api:\n  url: http://aptly:8081\n bad: indentation\n", "line 2"},
		{"key defined twice", "api:\n  url: http://aptly:8081\nmirrors: {}\nmirrors: {}\n", `line 4: the key "mirrors" is already defined at line 3`},
		{"key that is a list", "api:\n  url: http://aptly:8081\n? [a, b]\n: c\n", "line 3: a key must be a single value"},
		{"merge key of a scalar", "api:\n  <<: 3\n  url: http://aptly:8081\n", "line 2: the value of a merge key"},
		{"invalid scalar inside a list", "api:\n  url: http://aptly:8081\nlocal_repos:\n  - !!int abc\n", "line 4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := readText(t, c.text)
			var yamlErr *YAMLError
			if !errors.As(err, &yamlErr) {
				t.Fatalf("got %v, want a YAML error", err)
			}
			var schemaErr *SchemaError
			if errors.As(err, &schemaErr) {
				t.Fatal("a file that is not valid YAML was validated against the schema")
			}
			if !strings.Contains(err.Error(), c.line) || yamlErr.Unwrap() == nil {
				t.Fatalf("got %q, want it to say %q", err.Error(), c.line)
			}
		})
	}
}

// TestReadYAMLFeatures checks anchors, aliases and merge keys, and that a
// date stays the text the user wrote.
//
// This test was written by an AI agent (Claude).
func TestReadYAMLFeatures(t *testing.T) {
	configuration, err := readText(t, `
api:
  url: http://aptly:8081
x-schedule: &daily {weekday: "*", hour: 6, minute: 0}
`)
	var schemaErr *SchemaError
	if !errors.As(err, &schemaErr) {
		t.Fatalf("got %v, %v: an unknown key must fail the schema", configuration, err)
	}

	configuration, err = readText(t, `
api:
  url: http://aptly:8081
local_repos:
  a: &repo
    packages_folder: /srv/a
    snapshot_trigger: snapshot_on_schedule
    snapshot_schedule: &daily {weekday: "*", hour: 6, minute: 0}
    comment: 2026-01-01
  b:
    <<: *repo
    packages_folder: /srv/b
  c:
    <<: [{comment: first}, {comment: second, packages_folder: /srv/c}]
    snapshot_trigger: snapshot_on_schedule
    snapshot_schedule: *daily
`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	repos := configuration.Resources.LocalRepos
	daily := &domain.Schedule{Weekday: "*", Hour: "6", Minute: "0"}
	assertEqual(t, "repo a", repos[0], domain.LocalRepo{Name: "a", PackagesFolder: "/srv/a", Snapshots: domain.SnapshotPolicy{Trigger: domain.SnapshotOnSchedule, Schedule: daily}, Comment: "2026-01-01"})
	assertEqual(t, "repo b", repos[1], domain.LocalRepo{Name: "b", PackagesFolder: "/srv/b", Snapshots: domain.SnapshotPolicy{Trigger: domain.SnapshotOnSchedule, Schedule: daily}, Comment: "2026-01-01"})
	assertEqual(t, "repo c", repos[2], domain.LocalRepo{Name: "c", PackagesFolder: "/srv/c", Snapshots: domain.SnapshotPolicy{Trigger: domain.SnapshotOnSchedule, Schedule: daily}, Comment: "first"})
}

// TestReadNumbersWithDecimalPoint checks that whole numbers written with a
// decimal point, which the schema accepts, are read as whole numbers.
//
// This test was written by an AI agent (Claude).
func TestReadNumbersWithDecimalPoint(t *testing.T) {
	configuration, err := readText(t, minimalConfiguration+`
local_repos:
  internal:
    packages_folder: /srv/internal
    snapshot_trigger: snapshot_on_schedule
    snapshot_schedule: {weekday: 1.0, hour: 6.0, minute: 30}
    snapshot_retention:
      keep_last: 3.0
`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	repo := configuration.Resources.LocalRepos[0]
	assertEqual(t, "schedule", repo.Snapshots.Schedule, &domain.Schedule{Weekday: "1", Hour: "6", Minute: "30"})
	assertEqual(t, "retention", repo.Retention, &domain.Retention{KeepLast: 3})
}

// TestReadEmptyFile checks that an empty file fails the schema, which
// requires api.
//
// This test was written by an AI agent (Claude).
func TestReadEmptyFile(t *testing.T) {
	messages := schemaMessages(t, writeFile(t, "# only a comment\n"))
	assertEqual(t, "messages", messages, []string{"must be a map, not empty"})
}

// TestReadSeveralSchemaErrors checks that a file with several schema errors
// reports all of them, each naming the resource and the property, in
// legible words (REQ-013, REQ-014).
//
// This test was written by an AI agent (Claude).
func TestReadSeveralSchemaErrors(t *testing.T) {
	document := fullConfiguration(t)
	set(t, document, "local_repos/tools/packages_folder", "relative/path")
	set(t, document, "mirrors/nodejs/update_schedule/hour", 24)
	remove(t, document, "merges/ubuntu/sources")
	set(t, document, "publications/ubuntu/components/main/pinned_snapshot", "merge~ubuntu~snapshot~managed~20261101060512")
	set(t, document, "webhooks/retries", -1)
	set(t, document, "state", "/srv/state")

	path := writeDocument(t, document)
	assertEqual(t, "messages", schemaMessages(t, path), []string{
		`local_repo tools: packages_folder: "relative/path" is not valid: it must be an absolute path`,
		`merge ubuntu: the property "sources" is required`,
		`mirror nodejs: update_schedule.hour: 24 is not valid: it must be a number from 0 to 23, or cron field syntax with those numbers`,
		`publication ubuntu: components.main: a component with promoted_from cannot be pinned`,
		`state: is not a key of the configuration`,
		`webhooks.retries: must be at least 0`,
	})

	_, err := read(path)
	var problem *domain.ConfigurationError
	if !errors.As(err, &problem) || problem.Resource == nil || *problem.Resource != (domain.ResourceRef{Kind: domain.KindLocalRepo, Name: "tools"}) || problem.Property != "packages_folder" {
		t.Fatalf("the first problem does not name its resource and property: %#v", problem)
	}
	if !strings.Contains(err.Error(), path) || strings.Count(err.Error(), "\n  - ") != 6 {
		t.Fatalf("the message does not list every problem:\n%s", err)
	}
}

// TestReadNumericNames checks that resources with names that YAML reads as
// numbers or booleans are validated and named as strings, with the text the
// user wrote (decision 0004).
//
// This test was written by an AI agent (Claude).
func TestReadNumericNames(t *testing.T) {
	configuration, err := readText(t, minimalConfiguration+`
local_repos:
  2024:
    packages_folder: /srv/2024
    snapshot_trigger: snapshot_on_new_packages
  0x10:
    packages_folder: /srv/hex
    snapshot_trigger: snapshot_on_new_packages
  true:
    packages_folder: /srv/true
    snapshot_trigger: snapshot_on_new_packages
publications:
  2026:
    prefix: "2026"
    distribution: "1.0"
    sign: false
    update_trigger: update_on_new_snapshot
    components:
      1:
        local_repo: "2024"
`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertEqual(t, "local repos", names(configuration.Resources.LocalRepos, func(r domain.LocalRepo) string { return r.Name }), []string{"0x10", "2024", "true"})
	publication := configuration.Resources.Publications[0]
	assertEqual(t, "publication", publication.Name, "2026")
	assertEqual(t, "component", publication.Components[0].Name, "1")

	// A number where a name is expected is not a name: the schema says so.
	messages := schemaMessages(t, writeFile(t, minimalConfiguration+`
merges:
  m:
    sources:
      - local_repo: 2024
`))
	assertEqual(t, "messages", messages, []string{"merge m: sources[0].local_repo: must be a string, not a number"})
}

// TestReadKeepsFileUnchanged checks that reading and validating a file
// leaves it byte for byte as it was, with its mode, whether its schema line
// is missing, points to another version or is correct (decision 0004).
//
// This test was written by an AI agent (Claude).
func TestReadKeepsFileUnchanged(t *testing.T) {
	cases := map[string]string{
		"missing schema line":       "",
		"schema of another version": "# yaml-language-server: $schema=https://apothikarios.windmaker.net/v0.1.0.schema.json\n",
		"correct schema line":       "# yaml-language-server: $schema=" + SchemaLineURL("") + "\n",
	}
	for name, line := range cases {
		t.Run(name, func(t *testing.T) {
			text := line + "# a comment the user wrote\n" + minimalConfiguration
			path := writeFile(t, text)
			if err := os.Chmod(path, 0o640); err != nil {
				t.Fatal(err)
			}
			before, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := read(path); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(after, []byte(text)) {
				t.Fatalf("the file changed:\n%s", after)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode() != before.Mode() || !info.ModTime().Equal(before.ModTime()) {
				t.Fatalf("mode or modification time changed: %v %v, was %v %v", info.Mode(), info.ModTime(), before.Mode(), before.ModTime())
			}
		})
	}
}

// notWritableVariable passes the path of the file to check to the test
// binary run again as another user by TestReadNotWritableFile.
const notWritableVariable = "APOTHIKARIOS_TEST_NOT_WRITABLE"

// nobody is the user and group ID that TestReadNotWritableFile uses when
// the tests run as root.
const nobody = 65534

// TestReadNotWritableFile checks that a file the user cannot write is
// reported as an error (decision 0004), with the real check of the system.
// Root can write any file, so when the tests run as root, as they do in the
// development container, the test binary runs this check again as the user
// nobody, on a file that belongs to root.
//
// This test was written by an AI agent (Claude).
func TestReadNotWritableFile(t *testing.T) {
	if os.Geteuid() != 0 {
		path := writeFile(t, minimalConfiguration)
		if err := os.Chmod(path, 0o400); err != nil {
			t.Fatal(err)
		}
		if _, err := read(path); !errors.Is(err, ErrNotWritable) {
			t.Fatalf("got %v, want ErrNotWritable", err)
		}
		return
	}

	directory, err := os.MkdirTemp("", "apothikarios-not-writable-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	if err := os.Chmod(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(directory, "config.test")
	copyFile(t, os.Args[0], binary, 0o755)
	path := filepath.Join(directory, FileName)
	if err := os.WriteFile(path, []byte(minimalConfiguration), 0o644); err != nil {
		t.Fatal(err)
	}

	command := exec.Command(binary, "-test.run=^TestReadNotWritableFileAsAnotherUser$", "-test.v", "-test.count=1")
	command.Dir = directory
	command.Env = append(os.Environ(), notWritableVariable+"="+path)
	command.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: nobody, Gid: nobody}}
	output, err := command.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "--- PASS: TestReadNotWritableFileAsAnotherUser") {
		t.Fatalf("the check as user %d failed: %v\n%s", nobody, err, output)
	}
}

// TestReadNotWritableFileAsAnotherUser is the half of
// TestReadNotWritableFile that runs as the user nobody: it only runs when
// that test starts it.
//
// This test was written by an AI agent (Claude).
func TestReadNotWritableFileAsAnotherUser(t *testing.T) {
	path, found := os.LookupEnv(notWritableVariable)
	if !found {
		t.Skip("only run by TestReadNotWritableFile")
	}
	if _, err := read(path); !errors.Is(err, ErrNotWritable) {
		t.Fatalf("got %v, want ErrNotWritable", err)
	}
}

// TestReadNotWritableReported checks the error of a file that the system
// says the user cannot write, in this same process.
//
// This test was written by an AI agent (Claude).
func TestReadNotWritableReported(t *testing.T) {
	cause := errors.New("permission denied")
	original := writable
	writable = func(string) error { return cause }
	t.Cleanup(func() { writable = original })
	if _, err := readText(t, minimalConfiguration); !errors.Is(err, ErrNotWritable) || !errors.Is(err, cause) {
		t.Fatalf("got %v", err)
	}
}

// copyFile copies a file with the given mode.
//
// This function was written by an AI agent (Claude).
func copyFile(t *testing.T, from, to string, mode os.FileMode) {
	t.Helper()
	source, err := os.Open(from)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	target, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(target, source); err != nil {
		t.Fatal(err)
	}
	if err := target.Close(); err != nil {
		t.Fatal(err)
	}
}

// recordSpans installs a tracer provider that records every span until the
// test ends.
//
// This function was written by an AI agent (Claude).
func recordSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })
	return recorder
}

// TestSpanConventions checks the tracing conventions of the project on a
// failed read and a failed creation: one span each, named after the
// operation, with the operation attribute equal to the span name, from the
// tracer of the package, with the error status and the error event recorded
// once.
//
// This test was written by an AI agent (Claude).
func TestSpanConventions(t *testing.T) {
	recorder := recordSpans(t)
	_, _ = readText(t, "api: [\n")
	existing := writeFile(t, minimalConfiguration)
	_ = Create(context.Background(), existing, "")

	spans := recorder.Ended()
	assertEqual(t, "spans", names(spans, func(s sdktrace.ReadOnlySpan) string { return s.Name() }), []string{"Reader.ReadConfiguration", "Create"})
	for _, span := range spans {
		if span.InstrumentationScope().Name != tracerName {
			t.Fatalf("span %q comes from tracer %q", span.Name(), span.InstrumentationScope().Name)
		}
		operation := ""
		for _, attribute := range span.Attributes() {
			if string(attribute.Key) == attributeOperation {
				operation = attribute.Value.AsString()
			}
		}
		if operation != span.Name() {
			t.Fatalf("span %q has operation %q", span.Name(), operation)
		}
		if span.Status().Code != codes.Error || len(span.Events()) != 1 {
			t.Fatalf("span %q: status %v, %d events", span.Name(), span.Status(), len(span.Events()))
		}
	}
}
