# Configuration schema

- Order: 8
- Status: Not started

## Goal

Write the JSON Schema of the configuration file, which the program embeds to validate the syntax and which editors use while the user writes the file (`REQ-012`).

## Scope

- The schema follows JSON Schema 2020-12 and is written by hand, separately from the Go types of the configuration ([0004](../decisions/0004-configuration-validation-with-json-schema.md)).
- It describes every key of [0002](../decisions/0002-configuration-schema.md): the API, the state file, the execution schedule, the GPG keys, local repos, mirrors, merges, publications and webhooks. For each key it says whether it is required, the type and range of its value, its enumerated values, and the fields that exclude each other or require each other.
- It allows no key that it does not define, which is how an unrecognized parameter becomes an error (`REQ-011`).
- Resource names cannot contain `~`, which separates the parts of snapshot names ([0005](../decisions/0005-snapshot-naming.md)).
- Schedule fields follow the syntax of [0003](../decisions/0003-schedule-syntax.md) as far as a pattern can express it. Whatever a pattern cannot express, such as a range whose start is greater than its end, is checked by the domain in the [schedules](schedules.md) milestone.
- The schema is embedded in the executable. The same file is the one that the package installs at `/usr/share/apothikarios/config.schema.json` ([0006](../decisions/0006-locations.md)) and that the developer publishes at a versioned URL ([0004](../decisions/0004-configuration-validation-with-json-schema.md)).
- Semantic checks are not part of the schema: they belong to the [configuration checks](configuration-checks.md) milestone.

The developer settled what the schema accepts where [0002](../decisions/0002-configuration-schema.md) does not say it:

- `snapshot_trigger`, in local repos and mirrors, and `update_trigger`, in publications, are required.
- The `sources` of a merge, the `components` of a publication, the `components` and `architectures` of an `original_repo`, the `key_ids` of a verification key, the `keys` of `verification_keys` and the `endpoints` of `webhooks` need at least one element when they are present.
- The `url` of an `original_repo` and of a webhook endpoint starts with `http://` or `https://`, and a `keyserver` with `hkp://`, `hkps://`, `http://` or `https://`.
- `state_file`, `socket`, `packages_folder` and `passphrase_file` are absolute paths.
- The rule on `~` is written with `patternProperties` instead of `propertyNames`, because jsonschema v6.0.3, the validator of [0013](../decisions/0013-code-structure-and-tests.md), reports a `propertyNames` error at the location of another key.

## Acceptance criteria

- [ ] The schema declares JSON Schema 2020-12 and is valid against its metaschema.
- [ ] Every example of [0002](../decisions/0002-configuration-schema.md) and [0003](../decisions/0003-schedule-syntax.md) passes the schema, checked by a test.
- [ ] Tests check that the schema rejects, for every kind of resource, an unknown key, a missing required key, a value of the wrong type or out of range, and a pair of fields that exclude each other.
- [ ] A test checks that a resource name with `~` is rejected.
- [ ] The schema is embedded in the executable, and a test checks that the embedded copy is the file of the repository.
- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
