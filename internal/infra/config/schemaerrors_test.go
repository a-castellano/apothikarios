//go:build integration_tests || unit_tests || config_tests || config_unit_tests

package config

import (
	"encoding/json/v2"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// TestSchemaErrorMessages checks the message of each kind of schema error,
// one change of the full test configuration at a time: every message names
// the resource and the property, and says what is wrong in legible words
// (REQ-013).
//
// This test was written by an AI agent (Claude).
func TestSchemaErrorMessages(t *testing.T) {
	const ubuntu = "publications/ubuntu"
	cases := []struct {
		name   string
		change func(*testing.T, map[string]any)
		want   []string
	}{
		{"missing api", removeAt("api"), []string{`the property "api" is required`}},
		{"url and socket", setAt("api/socket", "/run/aptly.sock"), []string{"api: needs exactly one of url and socket"}},
		{"neither url nor socket", removeAt("api/url"), []string{"api: needs exactly one of url and socket"}},
		{"URL of another scheme", setAt("api/url", "ftp://aptly"), []string{`api.url: "ftp://aptly" is not valid: it must be a URL that starts with http:// or https://`}},
		{"empty password", setAt("api/credentials/password", ""), []string{"api.credentials.password: cannot be empty"}},
		{"empty credentials", setAt("api/credentials", map[string]any{}), []string{`api.credentials: the properties "username", "password" are required`}},
		{"weekday out of range", setAt("execution_schedule/weekday", 8), []string{"execution_schedule.weekday: 8 is not valid: it must be a number from 0 to 7, where 0 and 7 are Sunday, or cron field syntax with those numbers"}},
		{"weekday by name", setAt("execution_schedule/weekday", "mon"), []string{`execution_schedule.weekday: "mon" is not valid: it must be a number from 0 to 7, where 0 and 7 are Sunday, or cron field syntax with those numbers`}},
		{"minute out of range", setAt("execution_schedule/minute", "0-60"), []string{`execution_schedule.minute: "0-60" is not valid: it must be a number from 0 to 59, or cron field syntax with those numbers`}},
		{"state file of the wrong type", setAt("state_file", 3), []string{"state_file: must be a string, not a number"}},
		{"unknown snapshot trigger", setAt("local_repos/tools/snapshot_trigger", "never"), []string{`local_repo tools: snapshot_trigger: "never" is not valid: it must be one of "snapshot_on_new_packages", "snapshot_on_schedule"`}},
		{"snapshot schedule with new packages", setAt("local_repos/tools/snapshot_schedule", map[string]any{"weekday": "*", "hour": 1, "minute": 0}), []string{"local_repo tools: snapshot_schedule is not allowed with snapshot_on_new_packages"}},
		{"missing snapshot schedule", removeAt("local_repos/windmaker/snapshot_schedule"), []string{"local_repo windmaker: snapshot_schedule is required with snapshot_on_schedule"}},
		{"empty retention", setAt("local_repos/tools/snapshot_retention", map[string]any{}), []string{"local_repo tools: snapshot_retention: needs keep_last, keep_days or both"}},
		{"zero keep_last", setAt("local_repos/windmaker/snapshot_retention/keep_last", 0), []string{"local_repo windmaker: snapshot_retention.keep_last: must be at least 1"}},
		{"unknown key of a mirror", setAt("mirrors/nodejs/keyrings", []any{"trustedkeys.gpg"}), []string{"mirror nodejs: keyrings: is not a key of the configuration"}},
		{"boolean as text", setAt("mirrors/nodejs/verify_signatures", "yes"), []string{"mirror nodejs: verify_signatures: must be true or false, not a string"}},
		{"no components", setAt("mirrors/nodejs/original_repo/components", []any{}), []string{"mirror nodejs: original_repo.components: needs at least 1 item"}},
		{"source with mirror and local repo", setAt("merges/ubuntu/sources/0/local_repo", "tools"), []string{"merge ubuntu: sources[0]: needs exactly one of mirror and local_repo"}},
		{"snapshots last without last", removeAt("merges/ubuntu/sources/0/last"), []string{"merge ubuntu: sources[0]: last is required with snapshots: last"}},
		{"snapshots list without list", removeAt("merges/ubuntu/sources/3/list"), []string{"merge ubuntu: sources[3]: list is required with snapshots: list"}},
		{"list with snapshots latest", setAt("merges/ubuntu/sources/1/list", []any{"x"}), []string{`merge ubuntu: sources[1].snapshots: must be "list" when list is given`}},
		{"list without snapshots", setAt("merges/ubuntu/sources/2/list", []any{"x"}), []string{"merge ubuntu: sources[2]: list is only allowed with snapshots: list"}},
		{"last with snapshots latest", setAt("merges/ubuntu/sources/1/last", 2), []string{`merge ubuntu: sources[1].snapshots: must be "last" when last is given`}},
		{"last without snapshots", setAt("merges/ubuntu/sources/2/last", 2), []string{"merge ubuntu: sources[2]: last is only allowed with snapshots: last"}},
		{"source with a name with ~", setAt("merges/ubuntu/sources/0/mirror", "a~b"), []string{`merge ubuntu: sources[0].mirror: "a~b" is not valid: it cannot contain ~, which separates the parts of snapshot names`}},
		{"no components in a publication", setAt(ubuntu+"/components", map[string]any{}), []string{"publication ubuntu: components: needs at least 1 entry"}},
		{"signing key with sign false", setAt(ubuntu+"/sign", false), []string{"publication ubuntu: signing_key is not allowed with sign: false"}},
		{"no signing key", removeAt(ubuntu + "/signing_key"), []string{"publication ubuntu: signing_key is required unless sign is false"}},
		{"update schedule with new snapshots", setAt("publications/nodejs/update_schedule", map[string]any{"weekday": "*", "hour": 1, "minute": 0}), []string{"publication nodejs: update_schedule is not allowed with update_on_new_snapshot"}},
		{"missing update schedule", removeAt(ubuntu + "/update_schedule"), []string{"publication ubuntu: update_schedule is required with update_on_schedule"}},
		{"merge rule of a local repo component", setAt(ubuntu+"/components/tools/merge_rule", "latest"), []string{"publication ubuntu: components.tools: merge_rule is only allowed in a component whose origin is a mirror"}},
		{"component without origin", removeAt(ubuntu + "/components/latest/merge"), []string{"publication ubuntu: components.latest: needs exactly one of mirror, local_repo, merge and promoted_from"}},
		{"pinned promoted component", setAt(ubuntu+"/components/main/pinned_snapshot", "x"), []string{"publication ubuntu: components.main: a component with promoted_from cannot be pinned"}},
		{"short key ID", setAt("gpg/signing_keys/release/key_id", "3F4AEF2547056F49"), []string{`gpg.signing_keys.release.key_id: "3F4AEF2547056F49" is not valid: it must be a full fingerprint: 40 hexadecimal characters`}},
		{"keyserver of another scheme", setAt("gpg/verification_keys/keys/nodesource/keyserver", "ldap://keys"), []string{`gpg.verification_keys.keys.nodesource.keyserver: "ldap://keys" is not valid: it must be a keyserver URL that starts with hkp://, hkps://, http:// or https://`}},
		{"keyserver and armored key", setAt("gpg/verification_keys/keys/nodesource/armored_key", "-----BEGIN PGP PUBLIC KEY BLOCK-----"), []string{"gpg.verification_keys.keys.nodesource: needs exactly one of keyserver and armored_key"}},
		{"negative retries", setAt("webhooks/retries", -1), []string{"webhooks.retries: must be at least 0"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			document := fullConfiguration(t)
			c.change(t, document)
			assertEqual(t, "messages", schemaMessages(t, writeDocument(t, document)), c.want)
		})
	}
}

// TestNamesWithTildeMessages checks that a name with ~, or an empty name, in
// any map keyed by names is reported as an invalid name, naming the map
// where it is, and not as an unknown key (decision 0005, REQ-013).
//
// This test was written by an AI agent (Claude).
func TestNamesWithTildeMessages(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"local_repos/tools", `local_repos: the name "tools~1" is not valid: names cannot contain ~`},
		{"mirrors/nodejs", `mirrors: the name "nodejs~1" is not valid: names cannot contain ~`},
		{"merges/ubuntu", `merges: the name "ubuntu~1" is not valid: names cannot contain ~`},
		{"publications/nodejs", `publications: the name "nodejs~1" is not valid: names cannot contain ~`},
		{"publications/ubuntu/components/tools", `publication ubuntu: components: the name "tools~1" is not valid: names cannot contain ~`},
		{"gpg/signing_keys/release", `gpg.signing_keys: the name "release~1" is not valid: names cannot contain ~`},
		{"gpg/verification_keys/keys/nodesource", `gpg.verification_keys.keys: the name "nodesource~1" is not valid: names cannot contain ~`},
		{"webhooks/endpoints/chat", `webhooks.endpoints: the name "chat~1" is not valid: names cannot contain ~`},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			document := fullConfiguration(t)
			parts := segments(c.path)
			rename(t, document, c.path, parts[len(parts)-1]+"~1")
			messages := schemaMessages(t, writeDocument(t, document))
			if !slices.Contains(messages, c.want) {
				t.Fatalf("got %q, want it to include %q", messages, c.want)
			}
		})
	}

	document := fullConfiguration(t)
	rename(t, document, "local_repos/tools", "")
	assertEqual(t, "empty name", schemaMessages(t, writeDocument(t, document))[0], "local_repos: a name cannot be empty")
}

// schemaPointers walks the schema and returns the JSON pointer of every
// place that holds the given keyword.
//
// This function was written by an AI agent (Claude).
func schemaPointers(value any, pointer, keyword string, found map[string]bool) {
	switch node := value.(type) {
	case map[string]any:
		if _, has := node[keyword]; has {
			found[pointer] = true
		}
		for key, child := range node {
			schemaPointers(child, pointer+"/"+key, keyword, found)
		}
	case []any:
		for index, child := range node {
			schemaPointers(child, pointer+"/"+strconv.Itoa(index), keyword, found)
		}
	}
}

// decodedSchema returns the embedded schema decoded.
//
// This function was written by an AI agent (Claude).
func decodedSchema(t *testing.T) map[string]any {
	t.Helper()
	var schema map[string]any
	if err := json.Unmarshal(Schema(), &schema); err != nil {
		t.Fatalf("decoding the schema: %v", err)
	}
	return schema
}

// TestNameMapsCoverSchema checks that every map of the schema keyed by names
// (every patternProperties) is known as such, so that an invalid name in it
// is never reported as an unknown key.
//
// This test was written by an AI agent (Claude).
func TestNameMapsCoverSchema(t *testing.T) {
	found := map[string]bool{}
	schemaPointers(decodedSchema(t), "", "patternProperties", found)
	assertEqual(t, "maps keyed by names", found, nameMaps)
}

// TestTextPlacesExist checks that every place of the schema that has a text
// of its own exists, so that a change of the schema cannot leave a text
// behind silently.
//
// This test was written by an AI agent (Claude).
func TestTextPlacesExist(t *testing.T) {
	schema := decodedSchema(t)
	for _, texts := range []map[string]string{exactlyOneTexts, scheduleFieldTexts, notTexts, requiredTexts, constTexts, dependentTexts} {
		for place := range texts {
			var current any = schema
			for _, part := range strings.Split(strings.TrimPrefix(place, "/"), "/") {
				switch node := current.(type) {
				case map[string]any:
					current = node[part]
				case []any:
					index, _ := strconv.Atoi(part)
					current = node[index]
				}
				if current == nil {
					t.Fatalf("the place %s is not in the schema", place)
				}
			}
		}
	}
	patterns := map[string]bool{}
	collectPatterns(schema, patterns)
	for pattern := range patternTexts {
		if !patterns[pattern] {
			t.Fatalf("the pattern %s is not in the schema", pattern)
		}
	}
}

// collectPatterns adds every value of a pattern keyword of the schema.
//
// This function was written by an AI agent (Claude).
func collectPatterns(value any, patterns map[string]bool) {
	switch node := value.(type) {
	case map[string]any:
		if pattern, isString := node["pattern"].(string); isString {
			patterns[pattern] = true
		}
		for _, child := range node {
			collectPatterns(child, patterns)
		}
	case []any:
		for _, child := range node {
			collectPatterns(child, patterns)
		}
	}
}

// TestFallbackTexts checks the messages of errors that the schema of
// Apothikarios does not produce today, which keep the words of the
// validator or generic ones.
//
// This test was written by an AI agent (Claude).
func TestFallbackTexts(t *testing.T) {
	cases := map[string]string{
		kindText("", &kind.MaxLength{Got: 5, Want: 3}):                                "maxLength: got 5, want 3",
		kindText("", &kind.Pattern{Got: "x", Want: "^y$"}):                            `"x" is not valid: it does not match the pattern ^y$`,
		kindText("", &kind.MinItems{Got: 1, Want: 2}):                                 "needs at least 2 items",
		kindText("", &kind.MinProperties{Got: 0, Want: 1}):                            "needs at least 1 entry",
		kindText("", &kind.Maximum{Got: big.NewRat(9, 1), Want: big.NewRat(7, 1)}):    "must be at most 7",
		kindText("", &kind.Const{Got: 1, Want: 2}):                                    "must be 2",
		kindText("", &kind.DependentRequired{Prop: "a", Missing: []string{"b", "c"}}): "a is only allowed with b and c",
		kindText("", &kind.Type{Got: "thing", Want: []string{"string", "null"}}):      "must be a string or empty, not thing",
		oneOfText(nil, "/elsewhere", nil, &kind.OneOf{}):                              "'oneOf' failed, none matched",
	}
	for got, want := range cases {
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}

	group := &jsonschema.ValidationError{SchemaURL: SchemaURL + "#/x", ErrorKind: &kind.Group{}}
	not := &jsonschema.ValidationError{SchemaURL: SchemaURL + "#/x", ErrorKind: &kind.Not{}}
	problems := collectProblems(nil, group, nil)
	problems = collectProblems(nil, not, problems)
	assertEqual(t, "problems", problems, []problem{{nil, "validation failed"}, {nil, "has a combination of properties that is not allowed"}})

	assertEqual(t, "value of a list out of range", valueAt([]any{1}, []string{"3"}), any(nil))
	assertEqual(t, "value under a scalar", valueAt("x", []string{"a"}), any(nil))
}
