# 0002. Configuration schema

- Status: Accepted
- Date: 2026-11-22

## Context

This decision defines how the Apothikarios configuration file is written: which keys it has, how each resource is declared, and which values each field accepts. The file is written in YAML ([0001](0001-configuration-file-format.md)), so the schema is expressed in YAML maps, lists and scalars.

Several requirements constrain that schema:

- A single file holds the whole configuration (`REQ-009`): the aptly API location, which is required (`REQ-017`), and the state file location, credentials, GPG keys, resources, schedules, retention, timer frequency and webhooks, which are optional (`REQ-018`).
- Resources refer to each other: a merge names its sources, a publication names its origins and its signing key. A reference to something that the configuration does not declare is an inconsistency (`REQ-028`), and duplicated content is an error (`REQ-010`).
- The sources of a merge are ordered, and their order decides which package wins (`REQ-055`).
- Unknown keys are errors (`REQ-011`), so every key needs a defined meaning.
- Mirrors and local repos cannot be modified (`REQ-037`, `REQ-048`), and a resource whose settings differ from aptly is an error (`REQ-033`). The schema has to make clear which fields cannot change.
- Apothikarios ignores `#` comments (`REQ-015`). The comment that each resource may have (`REQ-016`) therefore has to be a field of the schema.

## Decision

### General rules

- Every key that the schema defines, such as `signing_keys` or `passphrase_file`, is written in `snake_case`. The names that the user chooses for their own entries, such as `debian-archive`, are not bound by this rule.
- Logs and telemetry are not part of this schema: they are configured through environment variables (`REQ-009`), such as `SLOG_LEVEL` or `OTEL_EXPORTER_OTLP_ENDPOINT`.
- The names used as map keys, such as the name of a GPG key or of a mirror, are identifiers. Other parts of the configuration refer to them by that name, and a reference to a name that does not exist is an error that `config check` reports. No name may contain `~`, which separates the parts of snapshot names ([0005](0005-snapshot-naming.md)).

### API

`api` says how Apothikarios reaches aptly. It is a top-level key, it is required (`REQ-017`), and it has these fields:

- `url` or `socket`: where the aptly API is served. Exactly one of them is required; `config check` reports as errors an `api` with both and one with neither.
  - `url` is the base URL of the aptly server, with `http://` or `https://` (`REQ-004`). It may include a path, for when aptly is behind a reverse proxy under one; Apothikarios adds the API paths, such as `/api/version`, to it. There is no field to disable certificate verification or to add a CA: Apothikarios only trusts the CAs that the system trusts (`REQ-005`).
  - `socket` is the path of the Unix socket on which aptly serves its API (`aptly api serve -listen=unix://...`).
- `credentials`: the `username` and `password` for basic authentication (`REQ-006`). It is optional (`REQ-018`), but when it is present both fields are required. Apothikarios never shows them (`REQ-007`).

```yaml
api:
  url: "https://aptly.example.com"
  # socket: "/run/aptly/aptly.sock" # instead of url
  credentials: # Optional
    username: "apothikarios"
    password: "a-long-random-password"
```

### State file

`state_file` is a top-level key with the path of the state file. It is optional: without it, Apothikarios keeps the state file in the standard location for the user that runs it (`REQ-036`), under `/var/lib/apothikarios/` for root and under `$XDG_STATE_HOME/apothikarios/`, which is `~/.local/state/apothikarios/` by default, for any other user. The name of the file inside that directory belongs to the decision on the state file format. The lock goes in the same directory as the state file (`REQ-094`).

```yaml
state_file: "/srv/apothikarios/state" # Optional
```

### Execution schedule

`execution_schedule` is a top-level key that says how often Apothikarios is executed, which the `timer install` command turns into a systemd user timer (`REQ-090`, `REQ-091`). It is optional. Its format is the one in [0003](0003-schedule-syntax.md), and what `timer` does without it belongs to the decision on systemd integration.

```yaml
execution_schedule: # Optional
  weekday: "*"
  hour: "*"
  minute: 0,15,30,45
```

### GPG keys

Signing keys and verification keys are declared in separate blocks, because the requirements treat them differently and they need different fields.

Signing keys (`REQ-019`, `REQ-020`) are already on the aptly server; the configuration only names them. Each one has a single key ID, the path of its passphrase file on the aptly server if it has a passphrase, and its keyring when it is not the default one. The secret keyring is optional: with gpg2, which aptly uses by default, it has no effect, because gpg2 only looks for secret keys in its home directory, and only the keyring chooses where the public key is. Publications refer to a signing key by its name.

Verification keys (`REQ-021` to `REQ-025`) are global and Apothikarios adds them to aptly. Each one is given by one or more key IDs and either the keyserver to download them from or the ASCII-armored key itself; giving both a keyserver and an armored key, or neither, is an error. An armored key also needs its key IDs, because aptly does not say which keys an import added, and Apothikarios needs them to compare the keys of the configuration with those in aptly. The `report_unmanaged_keys` setting says whether `state check` warns about keys in aptly that are not in the configuration. It is optional and defaults to `true`.

Key IDs are full fingerprints (40 hexadecimal characters), not 16-character long IDs, because long IDs can collide.

```yaml
gpg:
  signing_keys:
    release:
      key_id: 0123456789ABCDEF0123456789ABCDEF01234567
      passphrase_file: /etc/aptly/release.pass # on the aptly server
      keyring: release.gpg # only if not the default
      secret_keyring: release-secret.gpg # optional, no effect with gpg2

  verification_keys:
    report_unmanaged_keys: true # Optional, true by default
    keys:
      debian-archive:
        key_ids:
          - 4CB50190207B4758A3F73A2C6ED0E7B82643E131
        keyserver: hkp://keyserver.ubuntu.com:80
      internal-repo:
        key_ids:
          - 89ABCDEF0123456789ABCDEF0123456789ABCDEF
        armored_key: |
          -----BEGIN PGP PUBLIC KEY BLOCK-----
          ...
          -----END PGP PUBLIC KEY BLOCK-----
```

### Local repos

Local repos are declared under `local_repos`, in a map keyed by the name of each repo. Each repo has these fields:

- `packages_folder`: the directory linked to the repo, whose packages Apothikarios adds to it (`REQ-038`). It is read recursively, so packages in its subdirectories count too. It is required.
- `maintain_sync_with_folder`: when `true`, every execution synchronizes the repo one to one with its directory, removing the packages that are no longer there (`REQ-040`). It is optional and defaults to `false`, in which case missing packages only raise a warning (`REQ-039`).
- `snapshot_trigger`: when a snapshot of the repo is created. With `snapshot_on_new_packages`, each synchronization that adds packages creates a single snapshot (`REQ-043`). With `snapshot_on_schedule`, snapshots follow `snapshot_schedule`. The two options are exclusive: `config check` reports as an error a `snapshot_on_schedule` without `snapshot_schedule`, and a `snapshot_on_new_packages` with one.
- `snapshot_retention`: which snapshots are kept (`REQ-074`). `keep_last` keeps the given number of most recent snapshots, and `keep_days` keeps those younger than the given number of days. With both, a snapshot is kept if either keeps it. Age is only given in days, and it is measured from the creation date that aptly records for each snapshot (`REQ-075`) to the current time of the machine that runs Apothikarios. Each field takes a whole number greater than zero: `config check` reports as an error a zero, an empty value, and a `snapshot_retention` with neither field. Without `snapshot_retention`, every snapshot is kept (`REQ-077`). The snapshots that cannot be removed count within `keep_last` (`REQ-076`): when there are as many of them as `keep_last`, or more, no other snapshot is kept by number, so even the newest snapshot that can be removed is removed unless `keep_days` keeps it.
- `snapshot_clean_schedule`: when the repo is cleaned. It is optional: without it, every execution of `state maintain` cleans the repo whenever its retention allows it (`REQ-079`).
- `comment`: free text that belongs only to Apothikarios (`REQ-016`). It is optional.

The format of `snapshot_schedule` and `snapshot_clean_schedule` is the one in [0003](0003-schedule-syntax.md).

```yaml
local_repos:
  windmaker: # the name of the local repo
    packages_folder: "/srv/windmaker/packages"
    maintain_sync_with_folder: false # default option
    snapshot_trigger: "snapshot_on_schedule"
    snapshot_schedule: # follow cron format
      weekday: "*"
      hour: 8,12,18
      minute: 10
    snapshot_retention:
      keep_last: 10
  windmaker-testing:
    packages_folder: "/srv/windmaker-testing/packages"
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_days: 180
  windmaker-tools:
    packages_folder: "/srv/windmaker-tools/packages"
    maintain_sync_with_folder: true
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_days: 180
      keep_last: 10
    snapshot_clean_schedule:
      weekday: "*"
      hour: 6
      minute: 10
    comment: |
      This is a large comment
      explaining repo topic
      notes, etc
```

### Mirrors

Mirrors are declared under `mirrors`, in a map keyed by the name of each mirror.

The fields that define what is mirrored are grouped in `original_repo`. A mirror cannot be modified (`REQ-048`), so changing any field inside `original_repo` for an existing mirror is a discrepancy that Apothikarios reports as an error. The fields outside `original_repo` say how Apothikarios handles the mirror, and they can change freely.

Inside `original_repo`:

- `url`: the archive URL of the original repository. It is required.
- `distribution`: the distribution to mirror. It is required.
- `components`: the list of components to mirror. It is required.
- `architectures`: the list of architectures to mirror. It is optional; without it, aptly uses the architectures set in its own configuration or, if there are none, every architecture that the original repository offers.
- `download_sources`: whether source packages are downloaded too. It is optional and defaults to `false`.

Outside `original_repo`:

- `verify_signatures`: whether the signatures of the original repository are verified, with the keys from [GPG keys](#gpg-keys) (`REQ-047`). It is optional and defaults to `true`, so turning verification off always has to be written on purpose. aptly does not store this setting in the mirror, so Apothikarios passes it on every update.
- `update_schedule`: when the mirror is updated (`REQ-044`). It is optional: without it, Apothikarios never updates the mirror on its own, and the mirror only changes when someone updates it by hand.
- `snapshot_trigger`, `snapshot_schedule`, `snapshot_retention`, `snapshot_clean_schedule` and `comment`: the same fields, with the same rules, as in [Local repos](#local-repos). With `snapshot_on_new_packages`, a snapshot is created after each update that brings new packages (`REQ-045`).

Apothikarios always sends `download_sources` and `verify_signatures` to aptly explicitly, with their defaults when they are not set, because otherwise aptly would apply the defaults of its own configuration (`downloadSourcePackages`, `gpgDisableVerify`) and the result would depend on how the aptly server is set up.

Since a snapshot is only created when something has changed (`REQ-046`), scheduling snapshots more often than updates is useless. In the `nodejs` example below, the mirror is updated at 7:00, so only the 8:00 snapshot finds anything new; the ones at 12:00 and 18:00 are skipped.

```yaml
mirrors:
  percona-valkey-91-resolute:
    original_repo:
      url: "http://repo.percona.com/valkey-91/apt"
      distribution: "resolute"
      components:
        - main
      architectures: # Optional
        - amd64
      download_sources: true # Optional, false by default
    verify_signatures: true # Optional, true by default
    update_schedule:
      weekday: "*"
      hour: 6
      minute: 10
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_days: 180
      keep_last: 10
    snapshot_clean_schedule:
      weekday: 0
      hour: 7
      minute: 10
    comment: |
      This is a large comment
      about percona-valkey-91-resolute repo,
      notes, etc
  nodejs:
    original_repo:
      url: "https://deb.nodesource.com/node_26.x"
      distribution: "nodistro"
      components:
        - main
    verify_signatures: false
    update_schedule:
      weekday: "*"
      hour: 7
      minute: 10
    snapshot_trigger: "snapshot_on_schedule"
    snapshot_schedule: # follow cron format
      weekday: "*"
      hour: 8,12,18
      minute: 10
    snapshot_retention:
      keep_last: 10
    comment: |
      This is a large comment
      about nodejs repo,
      notes, etc
```

### Merges

Merges are declared under `merges`, in a map keyed by the name of each merge.

The sources of a merge are an ordered list, `sources`, because their order decides which package wins when two sources contain one with the same name and architecture (`REQ-055`). A YAML map does not keep the order of its keys, and mirrors and local repos have to share a single order, so a list is used here instead of a map. Each entry names exactly one source, either with `mirror` or with `local_repo`; an entry with both, or with neither, is an error that `config check` reports.

Each source, mirror or local repo, chooses which of its snapshots it contributes (`REQ-049`), with the `snapshots` field:

- `latest`: its most recent snapshot. It is the default, so an entry without `snapshots` contributes its latest snapshot.
- `last`: its N most recent snapshots, with N given in `last` (`REQ-051`).
- `list`: the snapshots named in `list`, which stay fixed when the source gets new snapshots (`REQ-051`).

The snapshots of a source take its place in the order of `sources`, from the oldest to the newest (`REQ-050`).

`config check` reports as errors a `last` without a number, a `list` without names, and a `last` or `list` field that does not match the value of `snapshots`. When a source contributes its N most recent snapshots, its retention has to keep at least N of them (`REQ-053`), and `config check` reports it as an error otherwise.

Snapshot names are always written between quotes, so that YAML reads them as text: an unquoted name such as `20261001` would be read as a number. Snapshot names follow [0005](0005-snapshot-naming.md).

Besides `sources`, a merge has these fields:

- `merge_rule`: what happens when two sources contain a package with the same name and architecture. With `source_order`, the package from the later source in `sources` wins, as aptly does by default (`REQ-055`); with `latest`, the highest version is kept, whatever its source; with `no_remove`, every version is kept (`REQ-056`). It is optional and defaults to `source_order`.
- `regenerate_on_new_snapshot`: whether a new merge is generated each time one of its sources gets a new snapshot (`REQ-057`). It is optional and defaults to `false`, in which case the merge is generated once, when it is created.
- `snapshot_retention` and `snapshot_clean_schedule`: the same fields, with the same rules, as in [Local repos](#local-repos) (`REQ-058`).
- `comment`: free text that belongs only to Apothikarios (`REQ-016`), for example to explain why the sources are in that order.

An extraordinary merge, such as one that replaces a merge containing a faulty package, is an ordinary merge in which every source fixes its snapshots with `snapshots: "list"` (`REQ-059`). Its content never changes, and its name is the one that a publication uses to be pinned to it.

```yaml
merges:
  ubuntu_resolute:
    sources:
      - mirror: resolute-main
        snapshots: "latest" # Optional, latest by default
      - mirror: resolute-updates
        snapshots: "list"
        list:
          - "mirror~resolute-updates~snapshot~scheduled~20261001061000"
          - "mirror~resolute-updates~snapshot~scheduled~20261008061000"
          - "mirror~resolute-updates~snapshot~scheduled~20261015061000"
      - mirror: resolute-universe
      - mirror: resolute-updates-universe
        snapshots: "last"
        last: 3
      - local_repo: windmaker
    merge_rule: "latest" # Optional, source_order by default
    regenerate_on_new_snapshot: true # Optional, false by default
    snapshot_retention:
      keep_last: 10
      keep_days: 90
    snapshot_clean_schedule:
      weekday: 0
      hour: 5
      minute: 30
    comment: |
      Ubuntu resolute with updates and universe.
      The local repo goes last because it holds our own builds.
  nodejs_all_versions:
    sources:
      - mirror: nodejs
        snapshots: "last"
        last: 5
    merge_rule: "no_remove"
    snapshot_retention:
      keep_last: 3
  ubuntu_resolute_hotfix_2026_11:
    sources:
      - mirror: resolute-main
        snapshots: "list"
        list:
          - "mirror~resolute-main~snapshot~scheduled~20261020061000"
      - mirror: resolute-updates
        snapshots: "list"
        list:
          - "mirror~resolute-updates~snapshot~scheduled~20261015061000"
      - mirror: resolute-universe
        snapshots: "list"
        list:
          - "mirror~resolute-universe~snapshot~scheduled~20261020061000"
      - mirror: resolute-updates-universe
        snapshots: "list"
        list:
          - "mirror~resolute-updates-universe~snapshot~scheduled~20261015061000"
      - local_repo: windmaker
        snapshots: "list"
        list:
          - "local_repo~windmaker~snapshot~scheduled~20261101071000"
    merge_rule: "latest"
    comment: |
      Replaces ubuntu_resolute while the faulty package from
      mirror~resolute-updates~snapshot~scheduled~20261022061000 is fixed.
```

### Publications

Publications are declared under `publications`, in a map keyed by a name that the user chooses. That name is only used inside the configuration; aptly identifies the publication by its prefix and distribution.

Each publication has these fields:

- `prefix` and `distribution`: they identify the publication in aptly (`REQ-061`). Both are required. The root prefix is written as `.`, as aptly does.
- `signing_key`: the name of one of the `signing_keys` from [GPG keys](#gpg-keys). Publications are signed by default (`REQ-063`), so it is required unless `sign: false` is set. `config check` reports as errors a publication without `signing_key` and without `sign: false`, and one with both.
- `update_trigger`: `update_on_new_snapshot`, so that each new snapshot of an origin updates the publication, or `update_on_schedule`, with the schedule in `update_schedule` (`REQ-065`). It follows the same pattern and the same errors as `snapshot_trigger` in [Local repos](#local-repos).
- `components`: a map keyed by the aptly component name, such as `main` or `contrib` (`REQ-062`). Each component is described below.
- `comment`: free text that belongs only to Apothikarios (`REQ-016`).

Each component gives its origin with exactly one of these fields:

- `mirror`, `local_repo` or `merge`: the resource whose snapshots are published (`REQ-060`). By default, the component publishes the latest snapshot of its origin (`REQ-064`).
- `promoted_from`: the name of another component of the same publication. At each update, the component takes what the other one had published, and Apothikarios switches both in a single operation (`REQ-067`). Chains are allowed, such as `latest`, then `pre`, then `main`. `config check` reports as errors a `promoted_from` that names a component the publication does not have, and a chain that loops back on itself. When the publication is created, nothing has been published yet, so a promoted component starts with what the component it is promoted from starts with.

A component whose origin is a mirror can also choose which of its snapshots it publishes, with `snapshots`, `last` and `list`, exactly as a merge source does, and how they are combined, with `merge_rule` (`REQ-049`, `REQ-050`). When it uses more than one snapshot, Apothikarios merges them into a new snapshot and publishes it (`REQ-052`). A component whose origin is a local repo or a merge always publishes its latest snapshot, so it does not accept these fields.

A component whose origin is a mirror, a local repo or a merge can be pinned with `pinned_snapshot`, the name of a snapshot that it publishes regardless of its origin (`REQ-066`). The origin stays in the configuration, so that removing the pin makes the component follow it again.

A component with `promoted_from` cannot be pinned: it always follows the component it is promoted from (`REQ-067`). `config check` reports a `pinned_snapshot` on it as an error. To keep a known good state, the user adds a safepoint.

A publication that exists in aptly with a different set of components from the configuration, or that publishes a local repo directly instead of snapshots (`REQ-064`), does not match the configuration: it is a discrepancy that Apothikarios reports as an error (`REQ-033`). Switching the snapshot of a component is not a discrepancy.

A component can also act as a safepoint: a component pinned to the snapshot that another one publishes, which keeps a known good state while promotions go on. `publication inspect` shows the state of a publication ready to copy into the configuration for that purpose (`REQ-102`).

```yaml
publications:
  ubuntu-resolute:
    prefix: "ubuntu"
    distribution: "resolute"
    signing_key: release
    update_trigger: "update_on_new_snapshot"
    components:
      latest:
        merge: ubuntu_resolute
      main:
        promoted_from: latest
      safepoint:
        merge: ubuntu_resolute
        pinned_snapshot: "merge~ubuntu_resolute~snapshot~managed~20261101060512"
    comment: |
      Clients choose their stage in their APT sources:
      latest for the newest content, main for what latest had before,
      safepoint for a known good state.
  nodejs:
    prefix: "nodejs"
    distribution: "nodistro"
    sign: false
    update_trigger: "update_on_new_snapshot"
    components:
      main:
        mirror: nodejs
        snapshots: "last"
        last: 3
        merge_rule: "no_remove"
      testing:
        mirror: nodejs
        pinned_snapshot: "mirror~nodejs~snapshot~scheduled~20261115071000"
```

### Webhooks

Webhooks are declared under `webhooks`. Since they are global (`REQ-080`), there is no field to choose which changes each one receives: every endpoint receives every change.

- `endpoints`: a map keyed by a name that the user chooses, used only in logs and messages. Each endpoint has a `url`, which is required, and an optional `comment` (`REQ-016`).
- `retries`: how many times a failed delivery is retried before it is given up and logged (`REQ-082`). It is optional and defaults to `0`, so a failed delivery is only logged.
- `notify_failed_executions`: whether a webhook is also sent when an execution fails (`REQ-081`). It is optional and defaults to `false`.

The webhook payload, the HTTP method, the timeouts and the spacing between retries are not part of the schema: they belong to the decision on webhooks. Webhooks are not signed for now, and they never carry the API credentials (`REQ-007`).

```yaml
webhooks:
  retries: 3 # Optional, 0 by default
  notify_failed_executions: true # Optional, false by default
  endpoints:
    package-alerts:
      url: "https://automation.example.com/hooks/apothikarios"
      comment: |
        Warns when a new version of a watched package arrives.
    chat:
      url: "https://chat.example.com/hooks/repo-team"
```

## Alternatives considered

- Resources as lists, each entry with a `name` field. Discarded in favour of maps keyed by name: a name is an identifier that must be unique, and a strict YAML decoder already rejects a duplicated map key (`REQ-010`). Lists are kept only where order matters, as in the sources of a merge.
- Merge sources as a map, or as separate blocks per kind of source, such as `included_mirrors`. Discarded because a YAML map does not keep the order of its keys, and mirrors and local repos have to share a single order (`REQ-055`).
- Mirror fields at a single level, as in the example of [0001](0001-configuration-file-format.md), with the fields that cannot change only marked in the documentation. Discarded in favour of grouping them in `original_repo`, so that both the user and the comparison with aptly (`REQ-033`, `REQ-048`) see at a glance which fields cannot change.
- Leaving `download_sources` and `verify_signatures` to the defaults of the aptly server when they are not set. Discarded because the same configuration would then give different mirrors on differently configured aptly servers.
- Extraordinary merges nested inside the merge they replace. Discarded: an extraordinary merge is a new merge of its own.
- An `extraordinary: true` field, with one `snapshot` per source. Discarded because an extraordinary merge is just a merge whose sources all fix their snapshots with `snapshots: "list"`, so the existing fields already express it.
- `latest` as the default `merge_rule`. Discarded because the requirements make aptly's own rule, where the later source wins, the default (`REQ-055`). A `merge update` command, to regenerate a merge that does not regenerate on its own, was not added either, to stay within the requirements.
- Promotion between publications, such as a PRE publication promoted into a PRO one, whether as two linked publications, as stages inside a publication or as an ordered list of stages, and later as a `promoted_from` field at the publication level. Discarded in favour of promotion between components of the same publication (`REQ-067`): aptly switches several components of one publication in a single operation, so the promoted component and its source never get out of step, while two publications need two separate operations. The cost is that the same files may be published twice (see [Considerations](#considerations)).
- A single block for every GPG key. Discarded because signing keys and verification keys are handled differently (`REQ-019` to `REQ-025`) and need different fields.
- 16-character long key IDs. Discarded in favour of full fingerprints, because long IDs can collide.
- A field on each webhook endpoint to choose which changes it receives. Discarded because webhooks are global and every endpoint receives every change (`REQ-080`).
- The API socket written as a `unix://` URL in `url`, the way aptly itself takes it in `-listen`. Discarded in favour of a separate `socket` field, so that `url` only ever holds an `http://` or `https://` URL (`REQ-004`).

## Consequences

- Positive: every reference between parts of the configuration is a name, so `config check` can check all of them before Apothikarios touches aptly (`REQ-028`).
- Positive: the fields that cannot change are grouped (`original_repo`), so finding a discrepancy in a mirror means comparing that block with aptly.
- Positive: Apothikarios always sends the mirror options it declares, so the result does not depend on how the aptly server is configured.
- Negative: many fields come in exclusive pairs or sets, such as `url` and `socket`, `mirror` and `local_repo`, `signing_key` and `sign: false`, `snapshot_trigger` and `snapshot_schedule`, or `snapshots` with `last` and `list`. YAML alone cannot express that exclusivity. The JSON Schema of [0004](0004-configuration-validation-with-json-schema.md) expresses it, and Apothikarios applies that schema every time it checks the configuration, reporting all the errors it finds (`REQ-013`, `REQ-014`).
- Negative: when credentials are set, the file holds a password in plain text (`REQ-006`), so who can read the file matters.
- Negative: promotion between components of the same publication may publish the same files twice (see [Considerations](#considerations)).
- Conditions: the webhook payload and the default paths are left to their own decisions. Snapshot names follow [0005](0005-snapshot-naming.md). Schedules follow [0003](0003-schedule-syntax.md). How this schema is written as a machine-readable schema, so that an editor can reject what does not exist in it while the user writes the file, is also its own decision ([0004](0004-configuration-validation-with-json-schema.md)); Apothikarios checks the whole configuration itself in any case (`REQ-027`).

## Considerations

- aptly stores the files of a publication by component (`pool/<component>/...` under the prefix). When `latest` and `main` publish the same packages, each file is published twice, once per component. On a local filesystem aptly can link the files, so the cost is small; on storage such as S3 they are real copies. Two separate publications under the same prefix with the same component names would share those files instead.
- Since `packages_folder` is read recursively, a repo whose directory contains the directory of another repo also picks up that repo's packages. `config check` does not report it, because it may be what the user wants; it is the user's responsibility. The example avoids it by giving each repo a directory of its own.
- Scheduled actions only run when Apothikarios is executed, so `execution_schedule` bounds how punctual they are. With executions every hour on the hour, a snapshot scheduled for 8:10 is created at 9:00 (`REQ-088`).
