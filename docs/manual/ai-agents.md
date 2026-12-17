# Reference for AI agents

This chapter is for an AI agent that operates Apothikarios on behalf of a user: writing its configuration, checking it, and running its commands from scripts. It gathers what such an agent needs, and links to the chapters that explain each part. An agent that works on the code of Apothikarios reads [`AGENTS.md`](../../AGENTS.md) instead.

## Rules of thumb

- Change aptly only through the configuration file and `apothikarios state maintain`. Editing aptly by hand makes it differ from the configuration.
- Check every change of the configuration with `apothikarios config check --output json` before anything else.
- Run every command that changes something with `--dry-run` first, read its report, and only then run it for real.
- Use `--output json` on every command that accepts it, and decide on the exit code, not on the text.
- Run commands without a terminal: Apothikarios then never waits for an answer, and never removes resources that are missing from the configuration. Such an execution counts as scheduled, so when another execution holds the lock it ends with exit code `0` and a warning, not `4`.
- Never write the password of the aptly API into a log, a message or a commit. Apothikarios never shows it.

## Writing the configuration

The configuration is a single YAML file, located as [Configuration](configuration.md#where-the-file-is-stored) explains: `--config`, then `APOTHIKARIOS_CONFIG`, then `/etc/apothikarios/config.yaml` for root or `~/.config/apothikarios/config.yaml` for any other user. `apothikarios config init` creates it with a commented-out example.

Its syntax is a JSON Schema, 2020-12. Read it to know every key, its type and its allowed values:

- installed with the package at `/usr/share/apothikarios/config.schema.json`;
- published for each version at `https://apothikarios.windmaker.net/v<version>.schema.json`, where `<version>` is what `apothikarios --version` prints, such as `v0.1.1` for `apothikarios 0.1.1`;
- `https://apothikarios.windmaker.net/dev.schema.json` for development builds, whose version contains `~git` or `+git`.

Rules that the schema does not express, and that `config check` enforces:

- Every reference names something that exists: merge sources, publication origins, `promoted_from`, `signing_key`.
- Names cannot contain `~`. Snapshot names in `list` and `pinned_snapshot` follow `<type>~<name>~snapshot~<scheduled|managed|custom>~<YYYYMMDDHHMMSS>` and belong to the resource they are listed under: the source of a `list`, the origin of a pinned component or, for a pinned component whose origin is a mirror, also its publication, `publication~<publication>~<component>~snapshot~…` ([Snapshot names](introduction.md#snapshot-names)).
- The `keep_last` of a mirror or a local repo is at least the largest `last` that uses it.
- Promotions do not loop, and a promoted component is not pinned.
- Nothing is duplicated: two publications with the same prefix and distribution, two mirrors of the same repository, two local repos with the same directory, or the same source twice in a merge.

The fields of each kind of resource are in [GPG keys](gpg-keys.md), [Local repos](local-repos.md), [Mirrors](mirrors.md), [Merges](merges.md), [Publications](publications.md) and [Webhooks](webhooks.md); schedules and retention in [Schedules, snapshots and retention](schedules-and-retention.md).

Fields that cannot change once the resource exists: the whole `original_repo` of a mirror, and the set of components of a publication. Changing them makes the resource differ from aptly; declare a new resource with another name instead. A local repo cannot be renamed without losing its packages.

## Checking a configuration

```sh
apothikarios --config /path/to/config.yaml config check --output json
```

Exit code `0` and `"valid": true` mean the configuration is valid. Exit code `1` means it is not, and `errors` lists every problem, each naming the resource and the field:

```json
{
  "result": {
    "path": "/path/to/config.yaml",
    "valid": false
  },
  "warnings": [],
  "errors": [
    "configuration is not valid: local_repo internal: packages_folder: \"relative/path\" is not valid: it must be an absolute path"
  ]
}
```

`config check` does not contact aptly. Then run `apothikarios state check --output json`, which connects to aptly and compares it with the configuration: exit code `0` means aptly follows the configuration, apart from resources still to create, listed in `to_create`; exit code `2` means that `discrepancies`, `unmanaged`, `unmanaged_verification_keys` or `missing_snapshots` need attention. Each entry of `unmanaged` has the `kind` and `name` of the resource, `mirror`, `local_repo`, `merge` or `publication`, and the `snapshots` that would be removed with it, from the oldest to the newest; a merge is only its snapshots.

## Commands

| Command | Changes aptly | `--dry-run` | `--output json` |
| ------- | ------------- | ----------- | --------------- |
| `config init` | no, creates the configuration file | no | no |
| `config check` | no | no | yes |
| `state check` | no | no | yes |
| `state maintain` | yes | yes | no |
| `mirror list`, `local-repo list`, `merge list`, `publication list` | no | no | yes |
| `mirror inspect <name>`, `local-repo inspect <name>`, `merge inspect <name>`, `publication inspect <name>` | no | no | yes |
| `mirror update <name>` | yes | yes | no |
| `local-repo packages <name>` | no | no | yes |
| `local-repo sync <name>` | yes | yes | no |
| `snapshot create <mirror\|local-repo> <name>` | yes | yes | no |
| `timer show` | no | no | no |
| `timer install` | writes systemd units | yes | no |

[Commands](commands.md) describes each command and its output. Names are the names in the configuration.

## JSON output

With `--output json`, standard output carries exactly one JSON document, with no log records:

```json
{
  "result": {},
  "warnings": [],
  "errors": []
}
```

`warnings` and `errors` are always arrays of strings. `result` is left out when `SLOG_LEVEL` is `Warn` or `Error`, so leave that variable unset. `result` depends on the command: an object for `config check`, `state check` and `inspect`, an array for `list` and `local-repo packages`. Its keys are `snake_case`. `publication inspect` returns the current state of the publication as configuration YAML in `result.fragment`.

The commands without `--output` write text. Their report has one line per item, which starts with a fixed word: `to create:`, `done:`, `would do:`, `failed:`, `waiting:`, `blocked:`, `timer:`, `warning:`, `nothing to do` (see [state maintain](commands.md#state-maintain)). Errors are log records, JSON by default.

## Dry runs

`--dry-run` changes nothing: not aptly, not the state file, not the systemd units, not the configuration. It takes no lock and sends no webhooks. Its first line is `dry run: nothing has been changed`, and each change it would make is a `would do:` line, named by its [webhook event](webhooks.md#events).

A dry run of `state maintain` cannot predict what a mirror update will bring: it reports the update, not what follows from it.

## Exit codes

| Code | Meaning | What to do |
| ---- | ------- | ---------- |
| `0` | Success, or a scheduled execution rejected by the lock. | Nothing. |
| `1` | The command did not start: invalid or missing configuration, a configuration file that the user cannot write, invalid log variable, or wrong command line. | Fix the configuration or the command. |
| `2` | The command ran and something failed, or `state check` found differences. | Read `errors`, or the log records. The resources that did not fail were processed. |
| `3` | aptly was not available, or older than 1.6.3. Nothing was done. | Check aptly and the `api` section, then retry. |
| `4` | A manual execution was rejected because another execution holds the lock. | Retry later; `state check` says who holds it. |

## Logs

Logs go to standard output. `SLOG_LEVEL=Debug` shows every internal step, which helps to understand a failure; `SLOG_FORMAT=plain` gives `key=value` records instead of JSON. The variables are listed in [Commands](commands.md#logs-and-environment-variables).
