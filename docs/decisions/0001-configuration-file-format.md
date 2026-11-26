# 0001. Configuration file format

- Status: Proposed
- Date: 2026-11-19

## Context

Apothikarios keeps its whole configuration in a single file (`REQ-009`): the aptly API location and credentials (`REQ-006`), the location of the state file, the GPG keys, and every resource with its schedules, retention, merges and publications (`REQ-016`, `REQ-017`). The file needs a concrete format before any code that reads it can be written.

Several requirements constrain that format:

- The configuration is deeply nested and full of lists: a merge has an ordered list of sources (`REQ-055`), and a publication has several components, each with its own origin, pin and promotion (`REQ-062`).
- Users write comments in the file, and Apothikarios ignores them (`REQ-014`). The format therefore has to support comments.
- Apothikarios also writes to the file when the user defines or modifies a resource from the executable (`REQ-084`). Comments written with the format's own syntax may be lost on those writes (`REQ-014`), while the per-resource comment field survives them, because it is data (`REQ-015`).
- Unknown parameters are errors (`REQ-011`), duplicated content is an error (`REQ-010`), and every error must say where the problem is (`REQ-012`) without stopping at the first one (`REQ-013`). The parser has to reject unknown keys and report positions.

## Decision

The configuration file is written in YAML.

A resource could look like this. The example only illustrates the format; the schema itself is not part of this decision.

```yaml
mirrors:
  debian-bookworm:
    comment: Main Debian mirror for the build servers
    url: http://deb.debian.org/debian
    distribution: bookworm
    components:
      - main
      - contrib
    architectures:
      - amd64
```

The file is decoded strictly: any key that does not belong to the schema is reported as an error, together with its line and column.

## Alternatives considered

- TOML. Its syntax is strict and leaves little room for ambiguity, and it supports comments. It was discarded because lists of nested objects, such as the components of a publication inside a list of publications, become verbose and hard to follow (`[[publications.components]]` blocks far from their parent).
- JSON. Every language parses it, and its grammar is the simplest. It was discarded because it does not support comments, which `REQ-014` assumes, and because it is uncomfortable to write by hand.

## Consequences

- Positive: YAML is familiar to most operators, and it expresses nested lists, such as merge sources and publication components, more readably than the alternatives.
- Positive: mature Go libraries can decode YAML strictly and report the position of each error, which covers `REQ-011` and `REQ-012`.
- Negative: indentation is significant, so a misplaced space changes the meaning of the file. The configuration check (`REQ-025`) has to report such mistakes clearly.
- Conditions: the configuration schema, which will be its own decision, must be expressed in YAML terms (maps, lists and scalars).

## Considerations

- When Apothikarios writes the file (`REQ-084`), it rewrites it from its own data, so `#` comments are lost and the order or layout of the file may change. The user documentation must warn about it (`REQ-014`).
