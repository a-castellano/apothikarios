# Commands

Every operation of Apothikarios is a command of the `apothikarios` executable, written as a noun followed by a verb:

```text
apothikarios [--config <path>] <noun> <verb> [arguments] [options]
```

| Command | What it does |
| ------- | ------------ |
| [`config init`](#config-init) | Creates the configuration file. |
| [`config check`](#config-check) | Checks the configuration and reports every error. |
| [`state check`](#state-check) | Checks the connection with aptly and compares aptly with the configuration. |
| [`state maintain`](#state-maintain) | Brings aptly to the state that the configuration defines. |
| [`mirror list`, `local-repo list`, `merge list`, `publication list`](#list-and-inspect) | List the resources of each kind, read from aptly. |
| [`mirror inspect`, `local-repo inspect`, `merge inspect`, `publication inspect`](#list-and-inspect) | Show one resource, read from aptly. |
| [`mirror update`](#mirror-update) | Updates a mirror outside its schedule, and what depends on it. |
| [`local-repo packages`](#local-repo-packages) | Lists the packages of a local repo. |
| [`local-repo sync`](#local-repo-sync) | Synchronizes a local repo one to one with its directory. |
| [`snapshot create`](#snapshot-create) | Creates a snapshot of a mirror or a local repo, even when nothing changed. |
| [`timer show`, `timer install`](#timer-show-and-timer-install) | Show or install the systemd timer that runs Apothikarios. |

The nouns of resources are the keys of the configuration, with a hyphen instead of an underscore: `mirror`, `local-repo`, `merge` and `publication`. The commands that work on one resource take the name it has in the configuration, such as `apothikarios mirror inspect nodejs`.

Every command except `config init` checks the configuration first, as `config check` does, and does nothing else when it has errors.

## Options

| Option | Applies to | Meaning |
| ------ | ---------- | ------- |
| `--config <path>` | every command | The configuration file. It takes precedence over `APOTHIKARIOS_CONFIG`, which takes precedence over the default location (see [Configuration](configuration.md#where-the-file-is-stored)). |
| `--dry-run` | `state maintain`, `mirror update`, `local-repo sync`, `snapshot create`, `timer install` | Reports what the command would do, without changing aptly, the state file, the systemd units or the configuration. |
| `--output text\|json` | `config check`, `state check`, the `list` and `inspect` commands, `local-repo packages` | The format of the result: `text`, the default, or `json`, for scripts. |
| `--help`, `-h` | every command | Shows the help of the command. |
| `--version`, `-v` | the executable | Prints the version of Apothikarios. |

An option given to a command it does not apply to is an error. `--help` lists the options that a command accepts:

```console
$ apothikarios state maintain --help
Bring aptly to the state that the configuration defines

Usage:
  apothikarios state maintain [flags]

Flags:
      --dry-run   report what the command would do, without changing aptly or the configuration
  -h, --help      help for maintain

Global Flags:
      --config string   path of the configuration file; it takes precedence over APOTHIKARIOS_CONFIG
```

## Shell completion

In bash, zsh and fish, the tab key completes the commands and their options, with a short description of each one:

```console
$ apothikarios mirror <TAB><TAB>
inspect  (Show a mirror of aptly)
list     (List the mirrors of aptly)
update   (Update a mirror outside its schedule, and what depends on it)
```

In the commands that work on one resource, it completes the names that the configuration has for that kind of resource. `snapshot create` completes first the kind, `mirror` or `local-repo`, and then the name:

```console
$ apothikarios mirror update <TAB><TAB>
nodejs    resolute
$ apothikarios snapshot create local-repo <TAB><TAB>
tools      windmaker
```

The names come from the configuration file that the command would use: that of `--config` if you have already typed it, then that of `APOTHIKARIOS_CONFIG`, then the default one. Some consequences:

- Without a configuration, or with one that has errors, no name is suggested and no error is shown. `apothikarios config check` says what is wrong.
- A resource that aptly has but the configuration does not is not suggested. The `inspect` commands still show it if you type its name.
- After `sudo`, the completion still runs as your own user, so the names are those of your configuration, not those of the configuration of root.

The values of `--output` and `--config` are not completed. [Installation](installation.md#shell-completion) says what to do when the tab key completes nothing.

## Output

A command writes its result to standard output. With `--output text`, the default, the result is readable text, and its warnings are lines that start with `warning:`. With `--output json`, standard output carries a single JSON document and nothing else:

```json
{
  "result": {
    "path": "/etc/apothikarios/config.yaml",
    "valid": true
  },
  "warnings": [],
  "errors": []
}
```

`result` holds the result of the command, `warnings` the warnings and `errors` the errors, each as a string. `warnings` and `errors` are always present, empty when there are none. The fields of `result` use `snake_case` and depend on the command; the examples below show them.

The log level applies to the JSON document as it does to text (see [Logs and environment variables](#logs-and-environment-variables)): with `SLOG_LEVEL=Warn`, `result` is left out, and with `SLOG_LEVEL=Error`, `warnings` is always empty too. `errors` is always complete. Scripts that read the JSON document should leave `SLOG_LEVEL` unset or at `Info`.

In text, errors are written as log records at the `error` level. Each layer of Apothikarios that sees an error logs it with what it was trying to do, so an error can take several records, and the last ones carry each problem on its own. By default, records are JSON documents, which suits log collectors; at a terminal, `SLOG_FORMAT=plain` makes them easier to read:

```console
$ SLOG_FORMAT=plain SLOG_ADD_SOURCE=false apothikarios config check
...
configuration /etc/apothikarios/config.yaml is not valid
time=2026-12-13T09:58:51.572Z level=ERROR msg="configuration is not valid" app=apothikarios operation=printer.print error="local_repo internal: colour: is not a key of the configuration"
```

To get the errors without log records, use `--output json` where it applies.

### Logs and environment variables

Apothikarios writes its logs to standard output, and the log level decides what reaches it. The result of a command is written at the `info` level, its warnings at the `warn` level and its errors at the `error` level; every other record, such as the internal steps of a command, at the `debug` level. With the default level, a command therefore prints only its result, its warnings and its errors. With `--output json`, no log record is written to standard output.

Logs and telemetry are configured with environment variables, never in the configuration file:

| Variable | Values | Default |
| -------- | ------ | ------- |
| `SLOG_LEVEL` | `Debug`, `Info`, `Warn` or `Error` | `Info` |
| `SLOG_FORMAT` | `JSON` or `plain` | `JSON` |
| `SLOG_ADD_SOURCE` | `true` or `false`: whether each record names the place of the code that wrote it | `true` |
| `APP_NAME` | the name of the service in logs and telemetry | `apothikarios` |
| `ENABLE_TELEMETRY` | `true` or `false`: whether traces, metrics and logs are sent with OpenTelemetry | `false` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | with `ENABLE_TELEMETRY=true`, the `http://` or `https://` URL of an OTLP collector, which receives the telemetry over gRPC, usually on port `4317`; without it, telemetry is written to standard output, mixed with the output of the command | |

`OTEL_SERVICE_NAME` and `OTEL_RESOURCE_ATTRIBUTES` are not accepted: `APP_NAME` names the service, and setting either of them leaves telemetry off. An invalid log variable stops the command with exit code `1`, with its error on standard error, since there are no logs yet. An invalid telemetry setting, or a collector that cannot be reached, is logged and never stops the command.

### Terminal and questions

Some commands ask questions, such as the offer to create a missing configuration file, or whether to remove a resource that is in aptly but not in the configuration. They only ask in a terminal, that is, when standard input is a terminal, and they write the questions to standard error, so that standard output only carries the result. `y` or `yes`, in any case, accepts; any other answer, an empty one included, declines. Without a terminal, as from a systemd timer, cron or a container, a missing answer is an error, except for the removal of resources, which only warns.

An execution without a terminal also counts as scheduled, and one in a terminal as manual. That decides the exit code when another execution holds the lock (see [Exit codes](#exit-codes)).

### Dry runs

With `--dry-run`, a command reports what it would do and changes nothing: not aptly, not the state file, not the systemd units, and not the configuration. It takes no lock and sends no webhooks; instead, it lists the webhooks it would send. Its first line says that it is a dry run:

```console
$ apothikarios snapshot create mirror nodejs --dry-run
dry run: nothing has been changed
would do: snapshot.created  mirror nodejs  snapshot mirror~nodejs~snapshot~custom~20261213095623
```

A dry run of `state maintain` reports what the current state of aptly already decides: the resources to create, the keys to add, the mirrors whose update is due, the packages to add to or remove from local repos, and the snapshots, merges, publication changes and cleanings that the current snapshots call for. It cannot guess what a mirror update would bring, so it does not report what would follow from it. Neither does a dry run of [`mirror update`](#mirror-update), which only reports that the mirror would be updated.

## config init

`apothikarios config init` creates the configuration file at the path that applies, with the schema line and a commented-out example, as [Configuration](configuration.md#creating-the-file) explains. It refuses to overwrite an existing file.

```console
$ apothikarios config init
configuration file /home/aptly/.config/apothikarios/config.yaml has been created: edit it and run the command again
```

## config check

`apothikarios config check` checks the configuration file and reports every error it finds (see [Configuration](configuration.md#checking-the-configuration)). It does not contact aptly.

```console
$ apothikarios config check
configuration /etc/apothikarios/config.yaml is valid
```

With `--output json`, `result` holds the `path` of the file and whether it is `valid`, and `errors` holds each problem:

```json
{
  "result": {
    "path": "/etc/apothikarios/config.yaml",
    "valid": false
  },
  "warnings": [],
  "errors": [
    "configuration is not valid: local_repo internal: colour: is not a key of the configuration",
    "configuration is not valid: local_repo internal: snapshot_schedule is required with snapshot_on_schedule"
  ]
}
```

## state check

`apothikarios state check` connects to aptly, checks its version, and compares aptly with the configuration. It never changes anything. It reports:

- whether another execution holds the lock, and which one;
- the resources of the configuration that aptly does not have yet, which the next `state maintain` creates;
- the verification keys of the configuration that aptly does not have yet;
- the resources whose settings differ from aptly, with the field and both values;
- the mirrors, local repos, merges and publications of aptly that are not in the configuration, with the number of snapshots that Apothikarios made for each one (see [Resources missing from the configuration](#resources-missing-from-the-configuration));
- the verification keys of aptly that are not in the configuration, unless `report_unmanaged_keys` is `false`;
- the snapshots named in a `list` or a `pinned_snapshot` that do not exist in aptly.

```console
$ apothikarios state check
to create: mirror nodejs
to create: publication nodejs
verification key to add: nodesource
aptly follows the configuration
```

`aptly follows the configuration` means that nothing differs from the configuration and nothing is missing from it; resources still to create do not count. Otherwise, each problem has its line, and the command ends with exit code `2`:

```console
$ apothikarios state check
lock is held by process 4211 on aptly-01 since 2026-12-13T10:00:02Z
differs: mirror nodejs: original_repo.url is "https://deb.nodesource.com/node_24.x" in the configuration and "https://deb.nodesource.com/node_26.x" in aptly
not in the configuration: merge old-combined, with 1 snapshot
not in the configuration: mirror old-nodejs, with 2 snapshots
not in the configuration: publication old/nodistro
verification key not in the configuration: 3F4AEF2547056F49 Old repository key <repo@example.com>
```

A lock held by another execution is only information: it does not change the exit code.

With `--output json`, `result` holds one list per kind of finding, and `lock_holder`, `null` when the lock is free:

```json
{
  "result": {
    "lock_holder": null,
    "to_create": [],
    "discrepancies": [],
    "unmanaged": [],
    "verification_keys_to_add": [],
    "unmanaged_verification_keys": [],
    "missing_snapshots": []
  },
  "warnings": [],
  "errors": []
}
```

Each entry of `unmanaged` holds the `kind` and the `name` of a resource, and its `snapshots`, from the oldest to the newest:

```json
{
  "kind": "mirror",
  "name": "old-example",
  "snapshots": [
    "mirror~old-example~snapshot~managed~20261213194803",
    "mirror~old-example~snapshot~custom~20261213194919"
  ]
}
```

A configuration without the credentials that aptly requires passes `config check` and fails here.

## state maintain

`apothikarios state maintain` brings aptly to the state that the configuration defines, as the [introduction](introduction.md#how-apothikarios-runs) describes: it creates what is missing and runs every scheduled action that is due. The systemd timer runs this command. It accepts `--dry-run`.

It takes the lock first: if another execution holds it, the command is rejected without waiting.

Its report has one line per item:

| Line | Meaning |
| ---- | ------- |
| `to create: <resource>` | A resource of the configuration that aptly does not have, listed before the work starts. |
| `done: <event>  <resource>  <details>` | A change that was made, named by its [webhook event](webhooks.md#events). |
| `would do: ...` | In a dry run, a change that would be made. |
| `failed: ...` | A change that failed. Its error is logged. |
| `waiting: <resource> for <what>` | A merge or a publication that cannot be generated yet, because what it uses has no snapshot yet. |
| `blocked: <resource> by <resources>` | A resource that is not updated in this execution because something it depends on failed or differs from the configuration. |
| `aptly database has been cleaned up` | The database cleanup that follows any cleaning of snapshots. |
| `timer: <state>` | What happened to the systemd timer: `not installed`, `unchanged`, `rewritten`, `removed`, or `other configuration` when the installed timer uses another configuration file (see [Timer](timer.md#keeping-the-timer-up-to-date)). |
| `webhook that would be sent: <event> <id>` | In a dry run, a webhook that would be sent. |
| `nothing to do` | Nothing was due. |
| `warning: ...` | A warning, such as a resource of aptly that is not in the configuration, a package of a local repo that is no longer in its directory, or a snapshot that a cleaning keeps because aptly does not allow removing it. |

The first execution with a new configuration:

```console
$ apothikarios state maintain
to create: mirror example
to create: local_repo internal
to create: publication combined
done: verification_key.added  verification_key example-repo  keys EDD33E42C5BB182558923F493F4AEF2547056F49
done: local_repo.created  local_repo internal
done: local_repo.updated  local_repo internal  packages +1 -0
done: snapshot.created  local_repo internal  snapshot local_repo~internal~snapshot~managed~20261213095612  packages +1 -0
done: mirror.created  mirror example
waiting: merge combined for mirror example
waiting: publication combined for latest, main
timer: not installed
```

The mirror is created but stays empty until its first scheduled update, so the merge and the publication wait. After that update:

```console
$ apothikarios state maintain
to create: publication combined
done: mirror.updated  mirror example  packages +1 -0
done: snapshot.created  mirror example  snapshot mirror~example~snapshot~managed~20261213095713  packages +1 -0
done: merge.created  merge combined  snapshot merge~combined~snapshot~managed~20261213095723  packages +2 -0
done: publication.created  publication combined
timer: not installed
```

### Resources missing from the configuration

A mirror, local repo, merge or publication that is in aptly but not in the configuration is reported with a warning, with the number of snapshots that Apothikarios made for it. A merge is reported through its snapshots, since in aptly it is nothing else. In a terminal, `state maintain` also asks, for each one, whether to remove it with its snapshots. Publications come first, then merges, then mirrors and local repos, so that what uses a snapshot is removed before the snapshot:

```console
$ apothikarios state maintain
publication old-example/testing is in aptly but not in the configuration, with 1 snapshot. Remove it? [y/N] y
publication old/testing is in aptly but not in the configuration. Remove it? [y/N] y
merge old-combined is in aptly but not in the configuration, with 1 snapshot. Remove it? [y/N] y
local repo old-internal is in aptly but not in the configuration, with 1 snapshot. Remove it? [y/N] y
mirror old-example is in aptly but not in the configuration, with 2 snapshots. Remove it? [y/N] y
done: publication.removed  publication old-example/testing
done: snapshot.removed  publication old-example/testing  snapshot publication~old-example~main~snapshot~managed~20261213195523
done: publication.removed  publication old/testing
done: snapshot.removed  merge old-combined  snapshot merge~old-combined~snapshot~managed~20261213195419
done: snapshot.removed  local_repo old-internal  snapshot local_repo~old-internal~snapshot~managed~20261213195311
done: local_repo.removed  local_repo old-internal
done: snapshot.removed  mirror old-example  snapshot mirror~old-example~snapshot~scheduled~20261213195408
done: snapshot.removed  mirror old-example  snapshot mirror~old-example~snapshot~custom~20261213195513
done: mirror.removed  mirror old-example
aptly database has been cleaned up
timer: not installed
```

What goes with each resource:

- A publication is removed first, and then the snapshots that Apothikarios generated for its components (see [Several snapshots of a mirror](publications.md#several-snapshots-of-a-mirror)).
- A merge is removed by removing its snapshots.
- A mirror or a local repo is removed after its snapshots, since aptly refuses to remove one that still has snapshots. That includes the snapshots that the snapshots of a merge were made from, which aptly only removes when forced: the snapshots of the merge keep their packages.

Each removal sends its webhook: `publication.removed`, `local_repo.removed` or `mirror.removed` for the resource, and `snapshot.removed` for each snapshot. After removing anything, `state maintain` cleans up the database of aptly.

aptly refuses to remove a snapshot that a publication still publishes. Before removing anything of a resource, `state maintain` checks its snapshots: if a publication still publishes one of them, nothing of that resource is removed, its removal fails, the resource is reported again, and the command ends with exit code `2`. Here, the removal of `old/testing` was declined, and that publication publishes the snapshot of the merge:

```console
$ apothikarios state maintain
publication old-example/testing is in aptly but not in the configuration, with 1 snapshot. Remove it? [y/N] y
publication old/testing is in aptly but not in the configuration. Remove it? [y/N] n
merge old-combined is in aptly but not in the configuration, with 1 snapshot. Remove it? [y/N] y
...
failed: snapshot.removed  merge old-combined  snapshot merge~old-combined~snapshot~managed~20261213194813
...
warning: publication old/testing is in aptly but not in the configuration
warning: merge old-combined is in aptly but not in the configuration, with 1 snapshot
```

Its error log names the publication: `snapshot is still published by publication old/testing`. Once the publication is removed, or publishes something else, the merge can be removed.

Without a terminal, `state maintain` only warns, so that a scheduled execution never removes anything and never fails because of them. A dry run only warns too.

## List and inspect

The `list` and `inspect` commands read from aptly, not from the configuration nor from the state file. Each entry of a mirror, a local repo or a merge says whether the resource is in the configuration, `managed`, or `not in the configuration`. aptly keeps a merge only as its snapshots, so `merge list` only lists the merges that have snapshots, and `merge inspect` shows a merge of the configuration without snapshots as `snapshots: none`.

```console
$ apothikarios mirror list
example  http://test-repository:8080/ testing  (managed)
$ apothikarios mirror inspect example
mirror: example (managed)
archive URL: http://test-repository:8080/
distribution: testing
components: main
architectures: amd64
download sources: false
snapshots:
  2026-12-13T09:57:13Z  mirror~example~snapshot~managed~20261213095713
$ apothikarios local-repo list
internal  (managed)
$ apothikarios local-repo inspect internal
local repo: internal (managed)
packages: 2
snapshots:
  2026-12-13T09:56:12Z  local_repo~internal~snapshot~managed~20261213095612
  2026-12-13T09:58:02Z  local_repo~internal~snapshot~managed~20261213095802
$ apothikarios merge list
combined  (managed)
$ apothikarios merge inspect combined
merge: combined (managed)
snapshots:
  2026-12-13T09:57:23Z  merge~combined~snapshot~managed~20261213095723
```

`inspect` lists the snapshots of a resource with the date that aptly records, which is the list to copy names from into a `list` or a `pinned_snapshot`.

`publication list` shows each publication with its name in the configuration, its prefix and its distribution; a publication that is not in the configuration has no name, and ends with `(not in the configuration)`:

```console
$ apothikarios publication list
combined  example testing
old testing (not in the configuration)
```

`publication inspect` takes the name of the publication in the configuration, or `<prefix>/<distribution>`, such as `old/testing`, for one that is not in the configuration, and shows what each component publishes and, for a publication of the configuration, under `as configuration:`, the current state of the publication as a fragment of the configuration, with every component pinned to the snapshot that it publishes:

```console
$ apothikarios publication inspect combined
publication: combined  example testing
publishes: snapshot
  latest: merge~combined~snapshot~managed~20261213095812
  main: merge~combined~snapshot~managed~20261213095723
as configuration:
publications:
    combined:
        prefix: example
        distribution: testing
        signing_key: release
        update_trigger: update_on_new_snapshot
        components:
            latest:
                merge: combined
                pinned_snapshot: merge~combined~snapshot~managed~20261213095812
            main:
                merge: combined
                pinned_snapshot: merge~combined~snapshot~managed~20261213095723
```

Here `main`, promoted from `latest`, still publishes what `latest` had before its last update. To keep that state as a safepoint, copy the `main` entry into the configuration as a new component, such as `safepoint` (see [Publications](publications.md#promotion)).

With `--output json`, `list` returns an array and `inspect` an object, with the same information; `publication inspect` gives the fragment as a string in `fragment`:

```json
{
  "result": [
    {
      "name": "example",
      "managed": true,
      "archive_url": "http://test-repository:8080/",
      "distribution": "testing",
      "components": ["main"],
      "architectures": ["amd64"],
      "download_sources": false
    }
  ],
  "warnings": [],
  "errors": []
}
```

Inspecting a resource that aptly does not have is an error, with exit code `2`.

## mirror update

`apothikarios mirror update <mirror>` updates a mirror of the configuration at once, whether its `update_schedule` is due or not, and then does what follows from the update as the configuration says, as `state maintain` does after a scheduled update: the snapshot of the mirror, when it uses `snapshot_on_new_packages` and the update changed its packages, the merges that use it with `regenerate_on_new_snapshot`, and the publications that follow them with `update_on_new_snapshot`, promotions included. A merge or a publication of that chain that aptly does not have yet is created once what it uses has a snapshot. If aptly does not have the mirror yet, it is created first and, when it verifies signatures, the verification keys of the configuration that aptly does not have are added before. It accepts `--dry-run`, and takes the lock.

For example, a mirror added to the configuration is created by the next `state maintain`, but stays empty until the first time of its schedule (see [Mirrors](mirrors.md#the-first-update)). `mirror update` fills it at once, and creates the merge and the publication that were waiting for it:

```console
$ apothikarios state maintain
...
done: mirror.created  mirror example
waiting: merge combined for mirror example
waiting: publication combined for main
timer: not installed
$ apothikarios mirror update example
to create: publication combined
done: mirror.updated  mirror example  packages +1 -0
done: snapshot.created  mirror example  snapshot mirror~example~snapshot~managed~20261213173444  packages +1 -0
done: merge.created  merge combined  snapshot merge~combined~snapshot~managed~20261213173454  packages +2 -0
done: publication.created  publication combined
```

It only works on that mirror and on what depends on it. A snapshot or a publication on a schedule waits for its schedule, and the scheduled actions of the other resources, cleanings included, wait for the next `state maintain`. The update counts in the state file as an update of the mirror: an update that its `update_schedule` already called for is not repeated, and the next one comes at the next time of the schedule. A mirror without `update_schedule` is only updated by this command.

## local-repo packages

`apothikarios local-repo packages <repo>` lists the packages of a local repo, read from aptly, with their name, version and architecture. With `--output json`, each package also carries its aptly `key`:

```console
$ apothikarios local-repo packages internal
apothikarios-test-hello 1.0.0 all
apothikarios-test-hello 1.1.0 all
```

## local-repo sync

`apothikarios local-repo sync <repo>` synchronizes a local repo one to one with its directory: it adds the new packages and removes from the repo those that are no longer in the directory (see [Local repos](local-repos.md#removing-packages)). When the repo uses `snapshot_on_new_packages` and something changed, it takes a snapshot. It accepts `--dry-run`, and takes the lock.

```console
$ apothikarios local-repo sync internal --dry-run
dry run: nothing has been changed
would do: local_repo.updated  local_repo internal  packages +0 -1
would do: snapshot.created  local_repo internal  snapshot local_repo~internal~snapshot~managed~20261213095833
```

It only works on that repo: the merges and publications that use it are brought up to date by the next `state maintain`.

## snapshot create

`apothikarios snapshot create <mirror|local-repo> <name>` takes a snapshot of a mirror or a local repo even when nothing changed since its latest snapshot. Its name carries the `custom` origin, and it counts for the retention like any other. It accepts `--dry-run`, and takes the lock.

```console
$ apothikarios snapshot create local-repo internal
done: snapshot.created  local_repo internal  snapshot local_repo~internal~snapshot~custom~20261213101500  packages +0 -0
```

It only takes the snapshot: the merges and publications that use the resource are brought up to date by the next `state maintain`.

## timer show and timer install

`apothikarios timer show` prints the systemd units that run `state maintain` at the times of `execution_schedule`, and where they go. `apothikarios timer install` writes them, reloads systemd and starts the timer; it accepts `--dry-run`. Both are described in [Running Apothikarios regularly](timer.md).

## Exit codes

| Code | Meaning |
| ---- | ------- |
| `0` | Everything went well, or a scheduled execution was rejected because another execution was running. |
| `1` | The command did not start: the configuration has errors, is missing or cannot be written by the user, a log variable is invalid, or the command line itself is wrong, such as an unknown command, a missing argument or an option where it does not apply. `config init` also ends with `1` when the file already exists. |
| `2` | The command started and something failed: some resources failed and the execution went on with the others, a resource named on the command line does not exist, or any other error, such as a state file that cannot be read. `state check` also ends with `2` when it finds resources that differ from the configuration or are missing from it. |
| `3` | aptly was not available, or its version is older than 1.6.3, and the execution was aborted. |
| `4` | A manual execution was rejected because another execution was running. |

Accepting the offer to create a missing configuration file ends the command with `0`: the new file only holds the commented-out example, so the command cannot go on with it.
