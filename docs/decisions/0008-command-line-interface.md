# 0008. Command line interface

- Status: Accepted
- Date: 2026-11-29

## Context

Apothikarios is run through the `apothikarios` executable, which performs every operation of the requirements (`REQ-083`). The requirements list its commands, and this decision fixes how they are written, which options they share, what they print and how they end.

Several requirements constrain the interface:

- Resources are defined only in the configuration file. The executable checks, maintains and inspects them, but does not define or modify them.
- Every command runs the configuration check before doing anything else (`REQ-029`).
- The user can list resources and inspect each one, with the information read from aptly (`REQ-101`), and see the state of a publication as a fragment of the configuration (`REQ-102`).
- The user can force a one-to-one synchronization of a local repo (`REQ-040`), list its packages (`REQ-042`), and force a snapshot even when nothing changed (`REQ-070`).
- The user can update a mirror of the configuration at any time, outside its schedule, and what depends on it follows as the configuration says (`REQ-105`, `REQ-106`).
- A resource that is in aptly but missing from the configuration is reported, and the user may accept removing it, with the snapshots that Apothikarios made for it (`REQ-034`, `REQ-107`).
- Every command that changes something can run as a dry run, which reports what it would do without changing aptly or the configuration (`REQ-103`).
- An execution that fails on some resources goes on with the others (`REQ-098`), and one that cannot rely on aptly aborts (`REQ-099`).
- An execution that finds another one running is rejected (`REQ-093`); when it is a scheduled one, that is not a failure (`REQ-097`).
- Apothikarios runs from a terminal, from a systemd timer, from cron or from a container (`REQ-092`), so it cannot always ask the user anything ([0006](0006-locations.md)).

## Decision

### Structure

Every command is written as a noun followed by a verb:

```
apothikarios [global options] <noun> <verb> [arguments] [options]
```

The nouns for resources are the same words as the keys of the configuration, written with a hyphen instead of an underscore: `mirror`, `local-repo`, `merge` and `publication`.

| Command                                                                        | What it does                                                                                                                                                                     |
| ------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `config init`                                                                  | Creates the configuration file ([0006](0006-locations.md)).                                                                                                                      |
| `config check`                                                                 | Checks the configuration and reports every issue found (`REQ-029`).                                                                                                              |
| `state check`                                                                  | Checks the communication with aptly and compares aptly with the configuration (`REQ-030`).                                                                                       |
| `state maintain`                                                               | Brings aptly to the state that the configuration defines (`REQ-084`). Scheduled executions run it (`REQ-086`).                                                                   |
| `mirror list`, `local-repo list`, `merge list`, `publication list`             | List the resources of each kind, read from aptly (`REQ-101`).                                                                                                                    |
| `mirror inspect`, `local-repo inspect`, `merge inspect`, `publication inspect` | Show the information of one resource, read from aptly (`REQ-101`). `publication inspect` also shows the state of the publication as a fragment of the configuration (`REQ-102`). |
| `local-repo packages`                                                          | Lists the packages of a local repo (`REQ-042`).                                                                                                                                  |
| `mirror update`                                                                | Updates a mirror outside its schedule, and then what depends on it as the configuration says (`REQ-105`, `REQ-106`).                                                             |
| `local-repo sync`                                                              | Forces a one-to-one synchronization of a local repo with its directory (`REQ-040`).                                                                                              |
| `snapshot create`                                                              | Creates a snapshot of a mirror or a local repo even when nothing changed (`REQ-070`). Its name carries the `custom` origin ([0005](0005-snapshot-naming.md)).                    |
| `timer show`, `timer install`                                                  | Show the systemd user timer configuration, or configure the timer (`REQ-090`).                                                                                                   |

The commands that work on one resource take its name as an argument, for example `apothikarios mirror inspect nodejs`.

`snapshot create` takes the kind and the name of the resource as arguments, with the same nouns as the commands: `apothikarios snapshot create mirror nodejs` or `apothikarios snapshot create local-repo windmaker`.

`mirror update` takes the name of one mirror of the configuration: `apothikarios mirror update golang`. To update several mirrors, it is run once for each one. It works only on that mirror and on what depends on it:

1. If aptly does not have the mirror yet, it creates it first, with the verification keys that the mirror needs, as `state maintain` would.
2. It updates the mirror.
3. It does what follows from the update as the configuration says, as `state maintain` does after a scheduled update: the snapshot of the mirror, if it takes one on new packages and the update brought changes, the merges regenerated on each new snapshot of a source, and the publications updated on each new snapshot of an origin. A merge or a publication of that chain that aptly does not have yet is created once its origins have a snapshot. A snapshot or a publication on a schedule waits for it.

Nothing else is done: the scheduled actions of the other resources, the cleanings included, wait for the next `state maintain`. Like `state maintain`, `mirror update` holds the lock while it runs (`REQ-093`), sends the webhooks of each change ([0010](0010-webhooks.md)), and ends with the same exit codes. The update is recorded in the state file as a successful update of the mirror ([0007](0007-state-file-and-lock.md)).

### Global options

- `--config <path>`: the path of the configuration file. It takes precedence over `APOTHIKARIOS_CONFIG`, which takes precedence over the default location ([0006](0006-locations.md)).
- `--dry-run`: reports what the command would do, without changing aptly or the configuration (`REQ-103`). It applies to every command that can change something: `state maintain`, `mirror update`, `local-repo sync`, `snapshot create` and `timer install`.
- `--output <format>`: `text`, the default, or `json`, for scripts. It applies to the commands that report information: `config check`, `state check`, the `list` and `inspect` commands, and `local-repo packages`.

Every command also accepts `--help`, and the executable accepts `--version`, which prints the version of Apothikarios, the same one that the URL of the schema carries ([0004](0004-configuration-validation-with-json-schema.md)).

### Output and logs

Logs go to standard output, as in every project of the developer, and the log level decides what reaches it. What a command reports to the user, its result, is written at the `info` level, and its errors at the `error` level. Every other record that a command writes, such as its internal steps, is written at the `debug` level. With the default level, a command therefore prints only its result and its errors, also with `--output json`, so that a script reads the result without the internal records. Setting `SLOG_LEVEL` to `debug` shows everything.

With `--output json`, the warnings and the errors of the command go inside the JSON result, in fields of their own, instead of as separate log records. A script then finds everything in a single JSON document, and standard output carries nothing else.

### Questions without a terminal

When a command needs an answer from the user, such as the offer to create a missing configuration file ([0006](0006-locations.md)), it only asks in a terminal. Without one, a missing answer is an error and the command stops, without changing anything.

There is one exception. `state maintain` asks whether to remove each resource that is in aptly but missing from the configuration (`REQ-034`). Without a terminal, it only warns about those resources and goes on, so that a scheduled execution does not fail because of them. `state check` never removes anything: it only reports those resources, as part of its comparison with the configuration.

A merge missing from the configuration is reported as such when aptly has snapshots of it, named as [0005](0005-snapshot-naming.md) says, since a merge only exists in aptly as its snapshots. Removing a resource takes its snapshots with it (`REQ-107`), and the questions come in this order, so that what uses a snapshot goes before the snapshot:

1. Publications: the publication, and then the snapshots generated for its components.
2. Merges: their snapshots.
3. Mirrors and local repos: their snapshots, and then the resource itself.

Each question says how many snapshots would be removed with the resource, when it has any:

```
publication old/nodistro is in aptly but not in the configuration. Remove it? [y/N]
merge old-combined is in aptly but not in the configuration, with 1 snapshot. Remove it? [y/N]
mirror old-nodejs is in aptly but not in the configuration, with 2 snapshots. Remove it? [y/N]
```

Every snapshot of a resource missing from the configuration is removed with `force`, which aptly requires for a snapshot that the snapshots of a merge were made from: the snapshots of the merge keep their packages. Cleanings never use `force`. A snapshot that a publication still publishes cannot be removed, so before removing anything of a resource, `state maintain` checks that none of its snapshots is published. If one is, nothing of that resource is removed: its removal fails, naming the publication, the resource stays in aptly and is reported again, and the execution ends with exit code `2` (`REQ-098`). After removing anything, `state maintain` cleans up the database of aptly, as it already does when it removes a resource.

### Exit codes

| Code | Meaning                                                                                                  |
| ---- | -------------------------------------------------------------------------------------------------------- |
| `0`  | Everything went well, or a scheduled execution was rejected because another one was running (`REQ-097`). |
| `1`  | The configuration has errors, so the command did not start.                                              |
| `2`  | Some resources failed and the execution went on with the others (`REQ-098`).                             |
| `3`  | aptly was not available, or its version is older than 1.6.3 (`REQ-003`), and the execution was aborted (`REQ-099`, [0012](0012-aptly-api-client.md)).                                       |
| `4`  | A manual execution was rejected because another one was running (`REQ-093`).                             |

An execution counts as scheduled when it runs without a terminal, as it does from a systemd timer, from cron or from a container. Otherwise it counts as manual. This is how Apothikarios tells `0` from `4` when the lock rejects it.

`state check` exits with `2` when it finds resources that differ from the configuration or are missing from it, so that a script can tell a clean state from one that needs attention.

## Alternatives considered

- A verb followed by a noun, as in `check-config` or `maintain-state`, which the first list of commands mixed with nouns followed by verbs. Discarded in favour of a single style.
- Short names for the resource commands, such as `repo` and `publish`. Discarded because they differ from the keys of the configuration and from the kinds in snapshot names ([0005](0005-snapshot-naming.md)).
- Commands that define or modify resources, both in the configuration and in aptly, including a `merge create` for one-off extraordinary merges. Left out of the first version: resources are defined in the configuration only, and an extraordinary merge is declared there ([0002](0002-configuration-schema.md#merges)).
- Several mirrors in a single `mirror update`. Discarded: it takes one mirror, like the other commands that work on one resource.
- Only the `APOTHIKARIOS_CONFIG` variable to choose the configuration file. An option is added too, since it is the usual way in a command line, and it wins over the variable.
- A single non-zero exit code for every problem. Discarded because a script cannot then tell a configuration error from a partial failure or from aptly being down.

## Consequences

- Positive: commands read as sentences, and their nouns are the words the user already writes in the configuration.
- Positive: scripts can rely on `--output json` and on the exit codes.
- Negative: a user cannot add or change a resource without editing the configuration file, at least in the first version of Apothikarios.
- Conditions: the Go library used to parse the command line belongs to the decision on the structure of the code. The units that `timer show` and `timer install` handle belong to the decision on systemd integration ([0009](0009-systemd-integration.md)).
