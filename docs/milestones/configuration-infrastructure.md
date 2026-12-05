# Configuration infrastructure

- Order: 10
- Status: Not started

> PENDING: written by an AI agent (Claude) at the developer's request, to be reviewed by the developer.

## Goal

Read, validate, create and keep the configuration file (`internal/infra/config`, [0013](../decisions/0013-code-structure-and-tests.md)), and turn it into the `Configuration` of the domain.

## Scope

- Where the file is: the path given by `--config`, then `APOTHIKARIOS_CONFIG`, then the default location for the user, `/etc/apothikarios/config.yaml` for root and `$XDG_CONFIG_HOME/apothikarios/config.yaml` for any other user, with `~/.config` when `XDG_CONFIG_HOME` is not set (`REQ-008`, [0006](../decisions/0006-locations.md), [0008](../decisions/0008-command-line-interface.md)). A missing file is reported to the caller, which decides whether to offer creating it.
- Reading follows the order of [0004](../decisions/0004-configuration-validation-with-json-schema.md): a file that is not valid YAML is reported with the error of the YAML parser, which gives the line, and nothing else is checked; a valid YAML file is validated against the embedded schema of the [configuration schema](configuration-schema.md) milestone, and every error is reported, each naming the resource and the property where it is (`REQ-013`, `REQ-014`). Comments are ignored (`REQ-015`).
- Map keys that are not strings in YAML, such as a resource named `2024`, are turned into strings before validation ([0004](../decisions/0004-configuration-validation-with-json-schema.md)).
- A file that passes the schema is turned into the `Configuration` of the domain, through the port that the domain defines. Building the model and the semantic checks are domain work ([configuration checks](configuration-checks.md)).
- The schema line: if `# yaml-language-server: $schema=<URL>` is missing, it is inserted at the start of the file; if it points to the schema of another version, it is replaced. Nothing else in the file changes, a warning is logged each time, and a dry run only reports it ([0004](../decisions/0004-configuration-validation-with-json-schema.md), `REQ-103`).
- A file that the user cannot write is an error ([0004](../decisions/0004-configuration-validation-with-json-schema.md)).
- Creating the file (`config init`, or the offer of [0006](../decisions/0006-locations.md)): it creates the missing directories with mode `0700` and the file with mode `0600`, owned by the user, with the schema line at the start followed by an example configuration, commented out, so that nothing is created in aptly until the user edits it. It never changes the permissions of a directory or file that already exists.

The URL of the schema line is the one where the schema is published, which the [schema publication](schema-publication.md) milestone defines.

## Acceptance criteria

- [ ] Tests check the order of precedence of the location: `--config`, `APOTHIKARIOS_CONFIG`, and the default for root and for another user, with and without `XDG_CONFIG_HOME`.
- [ ] A test checks that a file that is not valid YAML reports the line of the error and is not validated against the schema.
- [ ] A test checks that a file with several schema errors reports all of them, each naming the resource and the property.
- [ ] A test checks that a resource with a name that YAML reads as a number is validated as a string.
- [ ] Tests check that the schema line is inserted when missing and replaced when it points to another version, that the rest of the file is left byte for byte as it was, and that a dry run changes nothing.
- [ ] A test checks that a file the user cannot write is reported as an error.
- [ ] A test checks that the file that `config init` creates has the schema line and an example configuration that is entirely commented out.
- [ ] A test checks that creating the file creates the missing directories with mode `0700` and the file with mode `0600`, and leaves existing directories as they were.
- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
