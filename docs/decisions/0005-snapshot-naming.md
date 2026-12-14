# 0005. Snapshot naming

- Status: Accepted
- Date: 2026-11-28

## Context

Apothikarios creates snapshots of mirrors and local repos, generates merges, which aptly stores as snapshots too, and generates a merge for each publication component that publishes several snapshots of a mirror (`REQ-052`). Each of them needs a name when it is created, and aptly requires that name to be unique among all snapshots of the server, whatever resource they come from.

Several parts of Apothikarios depend on those names:

- Retention and cleaning work on the snapshots of each resource (`REQ-074`, `REQ-078`), so Apothikarios has to know which snapshots belong to which resource.
- The configuration refers to snapshots by name: a pinned component (`REQ-066`), a merge source that fixes its snapshots with a list (`REQ-051`), and therefore an extraordinary merge (`REQ-059`).
- The aptly API does not say where a snapshot comes from: `GET /api/snapshots/{name}` returns the kind of source, but not which mirror, local repo or snapshots it was made from. The description that aptly writes by default says it, but it can be changed by whoever creates or edits the snapshot. The name is the only reliable place where Apothikarios can record it.
- The user can force the creation of a snapshot (`REQ-070`), besides the snapshots that schedules and new packages create.
- Snapshots are ordered by the creation date that aptly records, not by their name (`REQ-075`).

## Decision

Every snapshot that Apothikarios creates is named with this pattern:

```
<type>~<name>~snapshot~<origin>~<date>
```

- `<type>` is the kind of resource the snapshot belongs to, written as the configuration key of that kind in singular: `mirror`, `local_repo`, `merge` or `publication`.
- `<name>` is the name of the resource in the configuration. For the merges generated for a publication component, it is the name of the publication followed by the name of the component: `<publication>~<component>`.
- `snapshot` is a fixed word.
- `<origin>` says why the snapshot was created:
  - `scheduled`: a snapshot schedule of the resource came due (`snapshot_schedule`).
  - `managed`: Apothikarios created it outside the schedules, as part of its own work. For example, a local repo or a mirror with `snapshot_on_new_packages` that gets new packages, a merge generated when it is created or regenerated with `regenerate_on_new_snapshot`, or the merge generated for a publication component.
  - `custom`: the user asked for it, for example by forcing a snapshot (`REQ-070`).
- `<date>` is the moment Apothikarios creates the snapshot, in UTC, written as `YYYYMMDDHHMMSS`.

```
mirror~nodejs~snapshot~scheduled~20261115071000
local_repo~windmaker-testing~snapshot~managed~20261128093012
merge~ubuntu_resolute~snapshot~managed~20261101060512
publication~nodejs~main~snapshot~managed~20261128061530
mirror~percona-valkey-91-resolute~snapshot~custom~20261128104500
```

The `~` character separates the parts and cannot appear in any name that the user chooses in the configuration: resources, publications, components, GPG keys or webhook endpoints. The schema ([0004](0004-configuration-validation-with-json-schema.md)) rejects a name that contains it, so the editor reports it too.

Apothikarios recognizes its snapshots by matching the whole name against the pattern: the type, a resource that exists in the configuration, the word `snapshot`, one of the three origins and a date of fourteen digits that ends the name. A snapshot whose name does not follow the pattern is ignored: it does not belong to any resource, it does not count in the retention, and Apothikarios never removes it.

A snapshot whose name follows the pattern except that its resource is missing from the configuration belongs to that missing resource: a mirror, a local repo or a publication that is still in aptly, or a merge, which only exists in aptly as its snapshots. Apothikarios removes such snapshots only together with their resource, when the user accepts removing it (`REQ-107`, [0008](0008-command-line-interface.md#questions-without-a-terminal)).

`pinned_snapshot` and the `list` of a merge source cannot name a snapshot that does not follow the pattern, such as one created by hand with the aptly CLI. Such a snapshot is ignored by retention and cleaning, so publishing it or merging it from the configuration would let a snapshot that Apothikarios does not manage reach the clients. `config check` reports as an error a name that does not follow the pattern or that belongs to another resource than the one it is listed under; whether the snapshot exists in aptly is checked against the server.

Before creating a snapshot, Apothikarios builds its name and checks that no snapshot with that name exists in aptly. It creates the snapshot only if the name is free. If the name is taken, Apothikarios adds one second to the date in the name and checks again, until it finds a free name, logging each attempt at the `debug` level, as every record that is not the result of a command ([0008](0008-command-line-interface.md#output-and-logs)). The date in the name may then be a few seconds later than the moment of creation.

The date in the name is only informative. Snapshots are still ordered by the creation date that aptly records (`REQ-075`), and the age used by the retention is measured from that date too ([0002](0002-configuration-schema.md#local-repos)).

## Alternatives considered

- `_` as separator. Discarded because the names that the user chooses may contain `_`. In the merges generated for publications, which carry two names, `publication_a_b_c` could be the publication `a_b` with the component `c` or the publication `a` with the component `b_c`.
- `:` or `.` as separator. Discarded because of how they read in YAML files.
- `;` as separator. Discarded because the shell reads `;` as the end of a command, so a snapshot name written in a terminal without quotes would run several commands.
- The date in local time. Discarded because, when the clock goes back, the same local time happens twice and two snapshots of the same resource could get the same name, which aptly refuses. In UTC, names never repeat and their order matches the real order.
- Without the type of resource. Discarded because a mirror and a local repo may have the same name in the configuration, and their snapshots would get the same names.
- Counting the snapshots that do not follow the pattern as snapshots of a resource. Discarded because the API only tells where a snapshot comes from through `GET /api/graph.dot`, a whole-server dump in Graphviz format meant for drawing, not a data contract.
- Recording the sources of each merge in its name. Discarded: the configuration already says which sources a merge has. When those sources change, the sources of older snapshots of the merge are not known, and that is accepted.

## Consequences

- Positive: the name says, for every snapshot that Apothikarios creates, which resource it belongs to, why it was created and when, without depending on anything that aptly does not return.
- Positive: Apothikarios can tell its snapshots from the ones created by other means, and never touches the latter.
- Positive: with the date in UTC, the names of a resource follow the real order of creation and only repeat in the rare case described in [Considerations](#considerations).
- Negative: names are long, above all for the merges generated for publications.
- Negative: the sources of older merges are lost when the sources of the merge change in the configuration.
- Conditions: the snapshot names in the examples of [0002](0002-configuration-schema.md) follow this pattern.

## Considerations

- The aptly API cannot filter snapshots by name: `GET /api/snapshots` returns all of them, so Apothikarios filters the list itself.
- aptly sets no length limit and no character check on snapshot names. A `~` needs no encoding in a URL, so names reach `/api/snapshots/{name}` as written.
- In a shell, `~` is only expanded at the start of a word. Names always start with the type of resource, so they can be written in a terminal without quotes.
- Two snapshots of the same resource created in the same second would get the same name. It is unlikely: executions do not overlap (`REQ-094`) and each one creates at most one snapshot per resource, but two `custom` requests in a row within the same second could. The check made before creating a snapshot finds it, and the `debug` records leave a trace of it.
- Renaming resources is not supported in this version. A resource whose name changes in the configuration is a different resource for Apothikarios, and the snapshots made under the old name are ignored from then on. Renaming may be supported in a future release.
