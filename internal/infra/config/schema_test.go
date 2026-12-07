//go:build integration_tests || unit_tests || config_tests || config_unit_tests

package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

// decisionsDir is the directory of the design decisions, whose examples the
// schema has to accept.
const decisionsDir = "../../../docs/decisions"

// compileSchema compiles the embedded schema, failing the test if it cannot.
//
// This function was written by an AI agent (Claude).
func compileSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	schema, err := CompileSchema()
	if err != nil {
		t.Fatalf("compiling the schema: %v", err)
	}
	return schema
}

// decodeYAML decodes a YAML document into maps, lists and scalars, as the
// schema validates it.
//
// This function was written by an AI agent (Claude).
func decodeYAML(t *testing.T, text []byte) any {
	t.Helper()
	var document any
	if err := yaml.Unmarshal(text, &document); err != nil {
		t.Fatalf("decoding YAML: %v\n%s", err, text)
	}
	return document
}

// fullConfiguration returns testdata/full.yaml decoded, a configuration that
// uses every key of the schema. Each call decodes it again, so that a test
// can change it freely.
//
// This function was written by an AI agent (Claude).
func fullConfiguration(t *testing.T) map[string]any {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("testdata", "full.yaml"))
	if err != nil {
		t.Fatalf("reading the test configuration: %v", err)
	}
	return decodeYAML(t, text).(map[string]any)
}

// yamlBlockPattern matches a fenced YAML block of a markdown document.
var yamlBlockPattern = regexp.MustCompile("(?s)```yaml\n(.*?)```")

// yamlExamples returns the YAML examples of a design decision, each one
// decoded into a map of its top-level keys.
//
// This function was written by an AI agent (Claude).
func yamlExamples(t *testing.T, decision string) []map[string]any {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(decisionsDir, decision))
	if err != nil {
		t.Fatalf("reading %s: %v", decision, err)
	}
	var examples []map[string]any
	for _, match := range yamlBlockPattern.FindAllSubmatch(text, -1) {
		examples = append(examples, decodeYAML(t, match[1]).(map[string]any))
	}
	if len(examples) == 0 {
		t.Fatalf("%s has no YAML example", decision)
	}
	return examples
}

// segments splits a path of the test configuration, with its parts
// separated by slashes, as in "merges/ubuntu/sources/0/mirror".
//
// This function was written by an AI agent (Claude).
func segments(path string) []string {
	return strings.Split(path, "/")
}

// container returns the map or the list that holds the last part of a path,
// failing the test when the path does not exist.
//
// This function was written by an AI agent (Claude).
func container(t *testing.T, document map[string]any, path string) (any, string) {
	t.Helper()
	parts := segments(path)
	var current any = document
	for _, part := range parts[:len(parts)-1] {
		switch node := current.(type) {
		case map[string]any:
			current = node[part]
		case []any:
			index, err := strconv.Atoi(part)
			if err != nil || index >= len(node) {
				t.Fatalf("path %s: %q is not an index of the list", path, part)
			}
			current = node[index]
		}
		if current == nil {
			t.Fatalf("path %s does not exist", path)
		}
	}
	return current, parts[len(parts)-1]
}

// set sets the value at a path of the test configuration: a key of a map,
// added if missing, or an element of a list.
//
// This function was written by an AI agent (Claude).
func set(t *testing.T, document map[string]any, path string, value any) {
	t.Helper()
	parent, last := container(t, document, path)
	switch node := parent.(type) {
	case map[string]any:
		node[last] = value
	case []any:
		index, err := strconv.Atoi(last)
		if err != nil || index >= len(node) {
			t.Fatalf("path %s: %q is not an index of the list", path, last)
		}
		node[index] = value
	default:
		t.Fatalf("path %s: %T is neither a map nor a list", path, parent)
	}
}

// remove removes the key at a path of the test configuration, failing the
// test when the key does not exist.
//
// This function was written by an AI agent (Claude).
func remove(t *testing.T, document map[string]any, path string) {
	t.Helper()
	parent, last := container(t, document, path)
	node, ok := parent.(map[string]any)
	if _, exists := node[last]; !ok || !exists {
		t.Fatalf("path %s does not exist", path)
	}
	delete(node, last)
}

// rename renames a key of the map at a path of the test configuration.
//
// This function was written by an AI agent (Claude).
func rename(t *testing.T, document map[string]any, path, newName string) {
	t.Helper()
	parent, last := container(t, document, path)
	node := parent.(map[string]any)
	node[newName] = node[last]
	delete(node, last)
}

// leafLocations returns the instance location of every error that has no
// cause below it, written as a JSON pointer such as "/mirrors/nodejs": the
// places where the schema found each problem.
//
// This function was written by an AI agent (Claude).
func leafLocations(err *jsonschema.ValidationError) []string {
	if len(err.Causes) == 0 {
		return []string{"/" + strings.Join(err.InstanceLocation, "/")}
	}
	var locations []string
	for _, cause := range err.Causes {
		locations = append(locations, leafLocations(cause)...)
	}
	return locations
}

// assertValid fails the test when the document does not pass the schema.
//
// This function was written by an AI agent (Claude).
func assertValid(t *testing.T, schema *jsonschema.Schema, document any) {
	t.Helper()
	if err := schema.Validate(document); err != nil {
		t.Fatalf("the schema rejects a valid document: %v", err)
	}
}

// assertInvalidAt fails the test unless the schema rejects the document with
// an error found at the given location or below it.
//
// This function was written by an AI agent (Claude).
func assertInvalidAt(t *testing.T, schema *jsonschema.Schema, document any, location string) {
	t.Helper()
	err := schema.Validate(document)
	var validationError *jsonschema.ValidationError
	if !errors.As(err, &validationError) {
		t.Fatalf("got %v, want a validation error at %s", err, location)
	}
	locations := leafLocations(validationError)
	if !slices.ContainsFunc(locations, func(found string) bool {
		return found == location || strings.HasPrefix(found, location+"/")
	}) {
		t.Fatalf("got errors at %v, want one at %s:\n%v", locations, location, err)
	}
}

// TestSchemaIsJSONSchema202012 checks that the schema declares JSON Schema
// 2020-12, that it is valid against the metaschema of that version, and
// that it compiles.
//
// This test was written by an AI agent (Claude).
func TestSchemaIsJSONSchema202012(t *testing.T) {
	const metaschemaURL = "https://json-schema.org/draft/2020-12/schema"
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(Schema()))
	if err != nil {
		t.Fatalf("decoding the schema: %v", err)
	}
	if declared := document.(map[string]any)["$schema"]; declared != metaschemaURL {
		t.Fatalf("the schema declares %v, want %s", declared, metaschemaURL)
	}
	metaschema, err := jsonschema.NewCompiler().Compile(metaschemaURL)
	if err != nil {
		t.Fatalf("compiling the metaschema: %v", err)
	}
	if err := metaschema.Validate(document); err != nil {
		t.Fatalf("the schema is not valid against its metaschema: %v", err)
	}
	compileSchema(t)
}

// TestCompileSchemaErrors checks that a schema that is not JSON, or that is
// not valid against its metaschema, does not compile.
//
// This test was written by an AI agent (Claude).
func TestCompileSchemaErrors(t *testing.T) {
	cases := map[string]string{
		"not JSON":                     `{"type": `,
		"two documents":                `{} {}`,
		"not valid against metaschema": `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": 5}`,
		"unknown metaschema":           `{"$schema": "https://example.com/unknown-metaschema"}`,
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := compileSchemaText([]byte(text)); err == nil {
				t.Fatalf("the schema %s compiles", text)
			}
		})
	}
}

// TestEmbeddedSchemaIsRepositoryFile checks that the schema embedded in the
// executable is the file of the repository, byte for byte, and that Schema
// returns a copy that cannot change it.
//
// This test was written by an AI agent (Claude).
func TestEmbeddedSchemaIsRepositoryFile(t *testing.T) {
	file, err := os.ReadFile("config.schema.json")
	if err != nil {
		t.Fatalf("reading the schema file: %v", err)
	}
	embedded := Schema()
	if !bytes.Equal(embedded, file) {
		t.Fatal("the embedded schema differs from config.schema.json")
	}
	embedded[0] = 'x'
	if !bytes.Equal(Schema(), file) {
		t.Fatal("changing the copy that Schema returns changed the embedded schema")
	}
}

// TestDecisionExamples checks that every YAML example of decision 0002
// passes the schema, together with the api it requires when the example
// does not have it, and that the examples cover every top-level key; and
// that every schedule of the examples of decision 0003 passes the schema.
//
// This test was written by an AI agent (Claude).
func TestDecisionExamples(t *testing.T) {
	schema := compileSchema(t)

	covered := map[string]bool{}
	for i, example := range yamlExamples(t, "0002-configuration-schema.md") {
		for key := range example {
			covered[key] = true
		}
		if _, ok := example["api"]; !ok {
			example["api"] = map[string]any{"url": "http://aptly:8081"}
		}
		t.Run("0002 example "+strconv.Itoa(i), func(t *testing.T) { assertValid(t, schema, example) })
	}
	topLevel := []string{"api", "state_file", "execution_schedule", "gpg", "local_repos", "mirrors", "merges", "publications", "webhooks"}
	for _, key := range topLevel {
		if !covered[key] {
			t.Errorf("no example of 0002 has %s", key)
		}
	}

	schedules := 0
	for _, example := range yamlExamples(t, "0003-schedule-syntax.md") {
		for name, schedule := range example {
			schedules++
			document := map[string]any{"api": map[string]any{"url": "http://aptly:8081"}, "execution_schedule": schedule}
			t.Run("0003 "+name, func(t *testing.T) { assertValid(t, schema, document) })
		}
	}
	if schedules != 4 {
		t.Errorf("got %d schedules in the examples of 0003, want 4", schedules)
	}
}

// TestSchemaAccepts checks the configuration that uses every key, and
// variants that the schema has to accept: the smallest configuration, the
// socket instead of the URL, optional blocks left out or reduced, and both
// spellings of a signed publication.
//
// This test was written by an AI agent (Claude).
func TestSchemaAccepts(t *testing.T) {
	schema := compileSchema(t)
	cases := []struct {
		name   string
		change func(t *testing.T, c map[string]any)
	}{
		{"every key", func(*testing.T, map[string]any) {}},
		{"only the api", func(t *testing.T, c map[string]any) {
			for key := range c {
				if key != "api" {
					delete(c, key)
				}
			}
			remove(t, c, "api/credentials")
		}},
		{"socket instead of url", func(t *testing.T, c map[string]any) {
			remove(t, c, "api/url")
			set(t, c, "api/socket", "/run/aptly/aptly.sock")
		}},
		{"signed publication without sign", func(t *testing.T, c map[string]any) { remove(t, c, "publications/ubuntu/sign") }},
		{"verification keys that only silence unmanaged keys", func(t *testing.T, c map[string]any) {
			remove(t, c, "gpg/verification_keys/keys")
		}},
		{"signing key in the default keyrings, without passphrase", func(t *testing.T, c map[string]any) {
			set(t, c, "gpg/signing_keys/release", map[string]any{"key_id": "edd33e42c5bb182558923f493f4aef2547056f49"})
		}},
		{"mirror without the optional fields", func(t *testing.T, c map[string]any) {
			for _, key := range []string{"architectures", "download_sources"} {
				remove(t, c, "mirrors/resolute/original_repo/"+key)
			}
			for _, key := range []string{"verify_signatures", "update_schedule", "snapshot_retention", "snapshot_clean_schedule", "comment"} {
				remove(t, c, "mirrors/resolute/"+key)
			}
		}},
		{"webhooks without endpoints", func(t *testing.T, c map[string]any) { remove(t, c, "webhooks/endpoints") }},
		{"zero retries", func(t *testing.T, c map[string]any) { set(t, c, "webhooks/retries", 0) }},
		{"empty resource maps", func(t *testing.T, c map[string]any) {
			for _, key := range []string{"local_repos", "mirrors", "merges", "publications"} {
				set(t, c, key, map[string]any{})
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			document := fullConfiguration(t)
			c.change(t, document)
			assertValid(t, schema, document)
		})
	}
}

// schemaRejection is a change to the configuration that uses every key,
// which the schema has to reject with an error at location.
type schemaRejection struct {
	name     string
	change   func(t *testing.T, c map[string]any)
	location string
}

// setAt returns a change that sets a value at a path.
//
// This function was written by an AI agent (Claude).
func setAt(path string, value any) func(*testing.T, map[string]any) {
	return func(t *testing.T, c map[string]any) { set(t, c, path, value) }
}

// removeAt returns a change that removes the key at a path.
//
// This function was written by an AI agent (Claude).
func removeAt(path string) func(*testing.T, map[string]any) {
	return func(t *testing.T, c map[string]any) { remove(t, c, path) }
}

// runRejections checks that the schema rejects each change at its location.
//
// This function was written by an AI agent (Claude).
func runRejections(t *testing.T, cases []schemaRejection) {
	t.Helper()
	schema := compileSchema(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			document := fullConfiguration(t)
			c.change(t, document)
			assertInvalidAt(t, schema, document, c.location)
		})
	}
}

// TestSchemaRejectsTopLevel checks the top level, the api and the state
// file: an unknown key (REQ-011), a missing required key, values of the
// wrong type or out of range, and fields that exclude each other.
//
// This test was written by an AI agent (Claude).
func TestSchemaRejectsTopLevel(t *testing.T) {
	runRejections(t, []schemaRejection{
		{"unknown top-level key", setAt("logging", "debug"), ""},
		{"missing api", removeAt("api"), ""},
		{"api: unknown key", setAt("api/insecure", true), "/api"},
		{"api: neither url nor socket", removeAt("api/url"), "/api"},
		{"api: url and socket", setAt("api/socket", "/run/aptly/aptly.sock"), "/api"},
		{"api: url without http or https", setAt("api/url", "ftp://aptly"), "/api/url"},
		{"api: relative socket", func(t *testing.T, c map[string]any) {
			remove(t, c, "api/url")
			set(t, c, "api/socket", "aptly.sock")
		}, "/api/socket"},
		{"api: credentials without password", removeAt("api/credentials/password"), "/api/credentials"},
		{"api: credentials with an unknown key", setAt("api/credentials/token", "x"), "/api/credentials"},
		{"api: username of the wrong type", setAt("api/credentials/username", 7), "/api/credentials/username"},
		{"state_file: relative path", setAt("state_file", "state"), "/state_file"},
		{"state_file: wrong type", setAt("state_file", true), "/state_file"},
	})
}

// TestSchemaRejectsGPGKeys checks the signing keys and the verification
// keys: unknown keys, missing required keys, values of the wrong type or
// format, and fields that exclude or require each other.
//
// This test was written by an AI agent (Claude).
func TestSchemaRejectsGPGKeys(t *testing.T) {
	const signing = "gpg/signing_keys/release"
	const verification = "gpg/verification_keys/keys/nodesource"
	runRejections(t, []schemaRejection{
		{"gpg: unknown key", setAt("gpg/trusted_keys", map[string]any{}), "/gpg"},
		{"signing key: unknown key", setAt(signing+"/passphrase", "secret"), "/" + signing},
		{"signing key: missing key_id", removeAt(signing + "/key_id"), "/" + signing},
		{"signing key: 16-character key_id", setAt(signing+"/key_id", "3F4AEF2547056F49"), "/" + signing + "/key_id"},
		{"signing key: key_id that is not hexadecimal", setAt(signing+"/key_id", "XDD33E42C5BB182558923F493F4AEF2547056F49"), "/" + signing + "/key_id"},
		{"signing key: relative passphrase_file", setAt(signing+"/passphrase_file", "release.pass"), "/" + signing + "/passphrase_file"},
		{"signing key: keyring without secret_keyring", removeAt(signing + "/secret_keyring"), "/" + signing},
		{"signing key: secret_keyring without keyring", removeAt(signing + "/keyring"), "/" + signing},
		{"verification keys: unknown key", setAt("gpg/verification_keys/report", true), "/gpg/verification_keys"},
		{"verification keys: report_unmanaged_keys of the wrong type", setAt("gpg/verification_keys/report_unmanaged_keys", "no"), "/gpg/verification_keys/report_unmanaged_keys"},
		{"verification keys: empty keys", setAt("gpg/verification_keys/keys", map[string]any{}), "/gpg/verification_keys/keys"},
		{"verification key: unknown key", setAt(verification+"/fingerprint", "x"), "/" + verification},
		{"verification key: missing key_ids", removeAt(verification + "/key_ids"), "/" + verification},
		{"verification key: empty key_ids", setAt(verification+"/key_ids", []any{}), "/" + verification + "/key_ids"},
		{"verification key: short key ID", setAt(verification+"/key_ids/0", "2F59B5F99B1BE0B4"), "/" + verification + "/key_ids/0"},
		{"verification key: keyserver and armored_key", setAt(verification+"/armored_key", "-----BEGIN PGP PUBLIC KEY BLOCK-----"), "/" + verification},
		{"verification key: neither keyserver nor armored_key", removeAt(verification + "/keyserver"), "/" + verification},
		{"verification key: keyserver of another scheme", setAt(verification+"/keyserver", "ldap://keys.example.com"), "/" + verification + "/keyserver"},
	})
}

// TestSchemaRejectsLocalRepos checks local repos, their snapshot trigger,
// their retention and their schedules.
//
// This test was written by an AI agent (Claude).
func TestSchemaRejectsLocalRepos(t *testing.T) {
	const repo = "local_repos/windmaker"
	runRejections(t, []schemaRejection{
		{"unknown key", setAt(repo+"/packages", "/srv"), "/" + repo},
		{"missing packages_folder", removeAt(repo + "/packages_folder"), "/" + repo},
		{"relative packages_folder", setAt(repo+"/packages_folder", "srv/windmaker"), "/" + repo + "/packages_folder"},
		{"maintain_sync_with_folder of the wrong type", setAt(repo+"/maintain_sync_with_folder", "yes"), "/" + repo + "/maintain_sync_with_folder"},
		{"missing snapshot_trigger", func(t *testing.T, c map[string]any) {
			remove(t, c, repo+"/snapshot_trigger")
			remove(t, c, repo+"/snapshot_schedule")
		}, "/" + repo},
		{"unknown snapshot_trigger", setAt(repo+"/snapshot_trigger", "snapshot_on_update"), "/" + repo + "/snapshot_trigger"},
		{"snapshot_on_schedule without snapshot_schedule", removeAt(repo + "/snapshot_schedule"), "/" + repo},
		{"snapshot_on_new_packages with snapshot_schedule", setAt(repo+"/snapshot_trigger", "snapshot_on_new_packages"), "/" + repo},
		{"retention with neither field", setAt(repo+"/snapshot_retention", map[string]any{}), "/" + repo + "/snapshot_retention"},
		{"retention with an unknown key", setAt(repo+"/snapshot_retention/keep_weeks", 2), "/" + repo + "/snapshot_retention"},
		{"keep_last of zero", setAt(repo+"/snapshot_retention/keep_last", 0), "/" + repo + "/snapshot_retention/keep_last"},
		{"keep_days of the wrong type", setAt(repo+"/snapshot_retention/keep_days", "30"), "/" + repo + "/snapshot_retention/keep_days"},
		{"keep_last that is not whole", setAt(repo+"/snapshot_retention/keep_last", 2.5), "/" + repo + "/snapshot_retention/keep_last"},
		{"comment of the wrong type", setAt(repo+"/comment", 7), "/" + repo + "/comment"},
		{"clean schedule with an unknown key", setAt(repo+"/snapshot_clean_schedule/day", 1), "/" + repo + "/snapshot_clean_schedule"},
	})
}

// TestSchemaRejectsMirrors checks mirrors and their original repository.
//
// This test was written by an AI agent (Claude).
func TestSchemaRejectsMirrors(t *testing.T) {
	const mirror = "mirrors/resolute"
	const original = mirror + "/original_repo"
	runRejections(t, []schemaRejection{
		{"unknown key", setAt(mirror+"/keyrings", []any{"trustedkeys.gpg"}), "/" + mirror},
		{"missing original_repo", removeAt(original), "/" + mirror},
		{"verify_signatures of the wrong type", setAt(mirror+"/verify_signatures", "no"), "/" + mirror + "/verify_signatures"},
		{"missing snapshot_trigger", removeAt(mirror + "/snapshot_trigger"), "/" + mirror},
		{"snapshot_on_new_packages with snapshot_schedule", setAt(mirror+"/snapshot_schedule", map[string]any{"weekday": "*", "hour": 8, "minute": 0}), "/" + mirror},
		{"snapshot_on_schedule without snapshot_schedule", setAt(mirror+"/snapshot_trigger", "snapshot_on_schedule"), "/" + mirror},
		{"update schedule without minute", removeAt(mirror + "/update_schedule/minute"), "/" + mirror + "/update_schedule"},
		{"original_repo: unknown key", setAt(original+"/suite", "resolute"), "/" + original},
		{"original_repo: missing url", removeAt(original + "/url"), "/" + original},
		{"original_repo: missing distribution", removeAt(original + "/distribution"), "/" + original},
		{"original_repo: missing components", removeAt(original + "/components"), "/" + original},
		{"original_repo: url without http or https", setAt(original+"/url", "archive.ubuntu.com/ubuntu"), "/" + original + "/url"},
		{"original_repo: components of the wrong type", setAt(original+"/components", "main"), "/" + original + "/components"},
		{"original_repo: empty components", setAt(original+"/components", []any{}), "/" + original + "/components"},
		{"original_repo: empty architectures", setAt(original+"/architectures", []any{}), "/" + original + "/architectures"},
		{"original_repo: empty architecture name", setAt(original+"/architectures/0", ""), "/" + original + "/architectures/0"},
		{"original_repo: download_sources of the wrong type", setAt(original+"/download_sources", 1), "/" + original + "/download_sources"},
	})
}

// TestSchemaRejectsMerges checks merges and their sources, including the
// snapshot selection of a source.
//
// This test was written by an AI agent (Claude).
func TestSchemaRejectsMerges(t *testing.T) {
	const merge = "merges/ubuntu"
	const source = merge + "/sources/0"
	runRejections(t, []schemaRejection{
		{"unknown key", setAt(merge+"/rule", "latest"), "/" + merge},
		{"missing sources", removeAt(merge + "/sources"), "/" + merge},
		{"empty sources", setAt(merge+"/sources", []any{}), "/" + merge + "/sources"},
		{"sources as a map", setAt(merge+"/sources", map[string]any{"mirror": "resolute"}), "/" + merge + "/sources"},
		{"unknown merge_rule", setAt(merge+"/merge_rule", "newest"), "/" + merge + "/merge_rule"},
		{"regenerate_on_new_snapshot of the wrong type", setAt(merge+"/regenerate_on_new_snapshot", "true"), "/" + merge + "/regenerate_on_new_snapshot"},
		{"source: unknown key", setAt(source+"/merge", "other"), "/" + source},
		{"source: mirror and local_repo", setAt(source+"/local_repo", "tools"), "/" + source},
		{"source: neither mirror nor local_repo", setAt(source, map[string]any{"snapshots": "latest"}), "/" + source},
		{"source: unknown snapshots", setAt(source+"/snapshots", "all"), "/" + source + "/snapshots"},
		{"source: last without its number", removeAt(source + "/last"), "/" + source},
		{"source: last of zero", setAt(source+"/last", 0), "/" + source + "/last"},
		{"source: last of the wrong type", setAt(source+"/last", "3"), "/" + source + "/last"},
		{"source: last with snapshots latest", setAt(source+"/snapshots", "latest"), "/" + source},
		{"source: last without snapshots", removeAt(source + "/snapshots"), "/" + source},
		{"source: list without names", setAt(merge+"/sources/3/list", []any{}), "/" + merge + "/sources/3/list"},
		{"source: snapshots list without list", removeAt(merge + "/sources/3/list"), "/" + merge + "/sources/3"},
		{"source: list with snapshots last", setAt(merge+"/sources/3/last", 2), "/" + merge + "/sources/3"},
	})
}

// TestSchemaRejectsPublications checks publications, their signing and
// update trigger, and their components.
//
// This test was written by an AI agent (Claude).
func TestSchemaRejectsPublications(t *testing.T) {
	const publication = "publications/ubuntu"
	const components = publication + "/components"
	runRejections(t, []schemaRejection{
		{"unknown key", setAt(publication+"/label", "Ubuntu"), "/" + publication},
		{"missing prefix", removeAt(publication + "/prefix"), "/" + publication},
		{"missing distribution", removeAt(publication + "/distribution"), "/" + publication},
		{"missing update_trigger", func(t *testing.T, c map[string]any) {
			remove(t, c, publication+"/update_trigger")
			remove(t, c, publication+"/update_schedule")
		}, "/" + publication},
		{"missing components", removeAt(components), "/" + publication},
		{"empty components", setAt(components, map[string]any{}), "/" + components},
		{"empty prefix", setAt(publication+"/prefix", ""), "/" + publication + "/prefix"},
		{"sign of the wrong type", setAt(publication+"/sign", "false"), "/" + publication + "/sign"},
		{"neither signing_key nor sign: false", removeAt(publication + "/signing_key"), "/" + publication},
		{"signing_key and sign: false", setAt(publication+"/sign", false), "/" + publication},
		{"unknown update_trigger", setAt(publication+"/update_trigger", "update_daily"), "/" + publication + "/update_trigger"},
		{"update_on_schedule without update_schedule", removeAt(publication + "/update_schedule"), "/" + publication},
		{"update_on_new_snapshot with update_schedule", setAt(publication+"/update_trigger", "update_on_new_snapshot"), "/" + publication},
		{"component: unknown key", setAt(components+"/latest/snapshot", "x"), "/" + components + "/latest"},
		{"component: no origin", setAt(components+"/latest", map[string]any{}), "/" + components + "/latest"},
		{"component: merge and promoted_from", setAt(components+"/latest/promoted_from", "main"), "/" + components + "/latest"},
		{"component: mirror and local_repo", setAt(components+"/tools/mirror", "nodejs"), "/" + components + "/tools"},
		{"component: promoted and pinned", setAt(components+"/main/pinned_snapshot", "merge~ubuntu~snapshot~managed~20261101060512"), "/" + components + "/main"},
		{"component: snapshots of a merge", setAt(components+"/latest/snapshots", "latest"), "/" + components + "/latest"},
		{"component: merge_rule of a local repo", setAt(components+"/tools/merge_rule", "latest"), "/" + components + "/tools"},
		{"component: list of a promoted component", setAt(components+"/main/list", []any{"merge~ubuntu~snapshot~managed~20261101060512"}), "/" + components + "/main"},
		{"component: last without snapshots last", setAt("publications/nodejs/components/main/snapshots", "list"), "/publications/nodejs/components/main"},
		{"component: unknown merge_rule", setAt("publications/nodejs/components/main/merge_rule", "first"), "/publications/nodejs/components/main/merge_rule"},
		{"component: empty pinned_snapshot", setAt(components+"/safepoint/pinned_snapshot", ""), "/" + components + "/safepoint/pinned_snapshot"},
	})
}

// TestSchemaRejectsWebhooks checks the webhooks and their endpoints.
//
// This test was written by an AI agent (Claude).
func TestSchemaRejectsWebhooks(t *testing.T) {
	const endpoint = "webhooks/endpoints/alerts"
	runRejections(t, []schemaRejection{
		{"unknown key", setAt("webhooks/secret", "x"), "/webhooks"},
		{"negative retries", setAt("webhooks/retries", -1), "/webhooks/retries"},
		{"retries of the wrong type", setAt("webhooks/retries", "3"), "/webhooks/retries"},
		{"notify_failed_executions of the wrong type", setAt("webhooks/notify_failed_executions", 1), "/webhooks/notify_failed_executions"},
		{"empty endpoints", setAt("webhooks/endpoints", map[string]any{}), "/webhooks/endpoints"},
		{"endpoint: unknown key", setAt(endpoint+"/method", "POST"), "/" + endpoint},
		{"endpoint: missing url", removeAt(endpoint + "/url"), "/" + endpoint},
		{"endpoint: url without http or https", setAt(endpoint+"/url", "automation.example.com/hooks"), "/" + endpoint + "/url"},
	})
}

// TestScheduleFields checks the syntax of the three fields of a schedule
// (decision 0003): numbers and strings, every form of a cron field within
// the range of each field, and the values that a pattern can tell apart as
// wrong. A range whose start is greater than its end and a step of 0 pass
// the schema: the domain reports them.
//
// This test was written by an AI agent (Claude).
func TestScheduleFields(t *testing.T) {
	schema := compileSchema(t)
	valid := map[string][]any{
		"weekday": {0, 7, "*", "0", "7", "1-5", "1-5,0", "*/2", "0-6/2", "6-1", "*/0"},
		"hour":    {0, 23, "*", "8,12,18", "08", "0-23/6", "20-23,0-4", "*/24"},
		"minute":  {0, 59, "*", "*/15", "0-30/10", "0,15,30,45", "05", "59"},
	}
	invalid := map[string][]any{
		"weekday": {-1, 8, "8", "mon", "1-8", "1,", ""},
		"hour":    {24, "24", "8, 12", "*/", "5/10", "1-", "-1", "**", 7.5},
		"minute":  {60, "60", "100", "0-60", "*/15,", "a", true, nil},
	}
	base := map[string]any{"weekday": "*", "hour": 7, "minute": 10}
	document := func(field string, value any) map[string]any {
		schedule := map[string]any{}
		for key, baseValue := range base {
			schedule[key] = baseValue
		}
		schedule[field] = value
		return map[string]any{"api": map[string]any{"url": "http://aptly:8081"}, "execution_schedule": schedule}
	}
	for field, values := range valid {
		for _, value := range values {
			t.Run(field+" accepts "+strconv.Quote(toText(value)), func(t *testing.T) {
				assertValid(t, schema, document(field, value))
			})
		}
	}
	for field, values := range invalid {
		for _, value := range values {
			t.Run(field+" rejects "+strconv.Quote(toText(value)), func(t *testing.T) {
				assertInvalidAt(t, schema, document(field, value), "/execution_schedule/"+field)
			})
		}
	}
	for _, field := range []string{"weekday", "hour", "minute"} {
		t.Run("missing "+field, func(t *testing.T) {
			configuration := document(field, nil)
			delete(configuration["execution_schedule"].(map[string]any), field)
			assertInvalidAt(t, schema, configuration, "/execution_schedule")
		})
	}
}

// toText writes a value of the schedule tests as text, for the names of
// the subtests.
//
// This function was written by an AI agent (Claude).
func toText(value any) string {
	text, _ := yaml.Marshal(value)
	return strings.TrimSpace(string(text))
}

// TestNamesWithTilde checks that every name the user chooses, of resources,
// publications, components, GPG keys and webhook endpoints, is rejected when
// it contains ~, which separates the parts of snapshot names (decision
// 0005), and that references to names follow the same rule.
//
// This test was written by an AI agent (Claude).
func TestNamesWithTilde(t *testing.T) {
	names := []string{
		"local_repos/tools", "mirrors/nodejs", "merges/ubuntu", "publications/nodejs",
		"publications/ubuntu/components/tools", "gpg/signing_keys/release",
		"gpg/verification_keys/keys/nodesource", "webhooks/endpoints/chat",
	}
	cases := []schemaRejection{}
	for _, path := range names {
		parts := segments(path)
		parent := strings.Join(parts[:len(parts)-1], "/")
		cases = append(cases, schemaRejection{
			"name of " + path,
			func(t *testing.T, c map[string]any) { rename(t, c, path, "with~tilde") },
			"/" + parent,
		})
	}
	cases = append(cases,
		schemaRejection{"merge source", setAt("merges/ubuntu/sources/2/local_repo", "to~ols"), "/merges/ubuntu/sources/2/local_repo"},
		schemaRejection{"signing_key", setAt("publications/ubuntu/signing_key", "rel~ease"), "/publications/ubuntu/signing_key"},
		schemaRejection{"promoted_from", setAt("publications/ubuntu/components/main/promoted_from", "lat~est"), "/publications/ubuntu/components/main/promoted_from"},
	)
	runRejections(t, cases)
}
