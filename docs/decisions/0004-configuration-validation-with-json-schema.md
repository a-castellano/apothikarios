# 0004. Configuration validation with JSON Schema

- Status: Accepted
- Date: 2026-11-27

## Context

The [configuration schema](0002-configuration-schema.md) defines which keys the configuration file has, how each resource is declared and which values each field accepts. Whether a file follows those rules has to be checked somewhere, and the rules fall into two groups:

- Syntax: which keys exist, which are required, the type and range of each value, which values an enumerated field accepts, and which fields exclude each other, such as `url` and `socket`, or `mirror`, `local_repo`, `merge` and `promoted_from` in a publication component. Schedules have their own field syntax ([0003](0003-schedule-syntax.md)).
- Semantics: whether the parts of the file agree with each other. A merge that uses a mirror that is not declared (`REQ-028`), a promotion loop, a retention that keeps fewer snapshots than a merge source takes (`REQ-053`), or duplicated or conflicting content (`REQ-010`).

Several requirements constrain how the file is checked:

- A JSON Schema validates the configuration syntax, and its URL is provided so that users can write the file with help from their editor (`REQ-012`).
- Any unrecognized parameter is an error (`REQ-011`).
- Errors say where and what the problem is (`REQ-013`), and all of them are reported, not just the first one (`REQ-014`).
- The configuration is checked before any action (`REQ-027`), and the user can check it on demand (`REQ-026`).

## Decision

The syntax of the configuration file is described by a JSON Schema, following the 2020-12 version of the JSON Schema specification. The schema is written separately from the Go types that hold the configuration.

The schema checks the syntax: every key, whether it is required, the type and range of every value, the values of enumerated fields, and the fields that exclude each other. It does not allow keys that it does not define, which is how unrecognized parameters become errors (`REQ-011`). The code of Apothikarios checks only the semantics: references between parts of the file, promotion loops, retention against the snapshots that merges take, and duplicated or conflicting content.

Apothikarios validates the configuration against the schema itself, every time it checks the configuration. It uses the copy of the schema embedded in its executable, so the schema it applies is always the one of its own version. Each error names the resource and the property where it is found, for example that the local repo `repo` has a property `nonexistent` that the schema does not define. Every error found is reported, not just the first one (`REQ-014`).

The checks run in order. A file that is not valid YAML is reported with the error of the YAML parser, which gives the line, and nothing else is checked. A valid YAML file is then validated against the schema. The semantic checks run only when the schema finds no error, because they rely on the structure that the schema guarantees.

The schema is distributed in two ways besides the executable:

- It is installed with the other files of the package.
- The developer publishes it at a public URL. The URL carries the version of Apothikarios, the same one as the program, so each version of the schema stays available and a configuration is never checked in the editor against the schema of another version.

`config init` writes the following line at the start of the configuration file it creates, with the URL of the schema of the running version:

```yaml
# yaml-language-server: $schema=<URL of the schema of this version>
```

Editors that use `yaml-language-server` read that line and check the file against the schema while the user writes it.

Apothikarios writes the line only when it creates the file. It does not add the line to a file that lacks it, nor correct a line that points to the schema of another version, for example after Apothikarios is upgraded. The documentation of Apothikarios recommends having the line at the start of the file, pointing to the schema of the version in use.

Apothikarios has to be able to read and write the configuration file. If the user that runs it cannot write the file, the configuration check reports it as an error and the command stops.

## Alternatives considered

- A schema used only by editors, while the program checks the syntax with its own code. Discarded because the same rules would be written twice, once in the schema and once in the code, and could diverge. With the program using the schema, the code only has to check the semantics.
- A schema generated from the Go types of the configuration. Discarded because many rules of the configuration schema, such as the fields that exclude each other, cannot be derived from the types alone and would have to be completed by hand anyway.
- Earlier versions of JSON Schema, such as draft-07, which older editors support better. Discarded: current `yaml-language-server` supports 2020-12.
- Reading the schema installed with the package at run time. Discarded because a file that was changed, or that belongs to another version, would make the program check the configuration against the wrong rules.
- A URL with a version of the schema of its own, which would change only when the configuration syntax changes. Discarded in favour of the version of the program, which needs no table of which program version uses which schema.
- Making sure on every configuration check that the line is there and points to the schema of the running version, inserting it when it is missing and replacing it when it points to another version. Discarded: a recommendation in the documentation is enough, and the file does not need to change on every execution.

## Consequences

- Positive: the syntax rules are written once, in the schema, and the same schema helps the user in the editor and checks the file in the program.
- Positive: the code of the configuration check only deals with the semantics, which makes it easier to write and to maintain (`REQ-012`).
- Positive: validation does not need network access, since the program uses its embedded copy.
- Negative: the schema and the Go types of the configuration are both written by hand and have to be kept in step. A change in the configuration syntax means changing both.
- Negative: errors point to the resource and the property, not to the line of the file.
- Negative: a file written by hand without the line, or one kept after an upgrade, gives the editor no schema or the schema of another version until the user adds or updates the line.
- Conditions: the installation path of the schema belongs to the decision on locations. The JSON Schema library used by the program belongs to the decisions on the code. The address of the server where the schema is published is not part of this decision.

## Considerations

- The validator works on the YAML once it is decoded into data like JSON, made of maps, lists and scalars. YAML allows map keys that are not strings, such as a resource named `2024`, which JSON does not; the decoding has to turn them into strings before validation.
- A test that validates the examples of [0002](0002-configuration-schema.md) and [0003](0003-schedule-syntax.md), and the configuration files used in the tests, against the schema would catch a schema that falls behind the code.
- A schema can check the shape of a schedule field with a pattern, but not every rule of [0003](0003-schedule-syntax.md), such as a range whose start is greater than its end. A rule like that is syntax, but if the schema cannot express it, the code has to check it.
