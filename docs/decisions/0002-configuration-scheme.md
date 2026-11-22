# 0002. Configuration scheme

- Status: Proposed
- Date: 2026-11-22

## Context

This decision defines how Apothikarios is written.

Several requirements constrain that format:

To do

## Decision

### General rules

- Every key that the schema defines, such as `signing_keys` or `passphrase_file`, is written in `snake_case`. The names that the user chooses for their own entries, such as `debian-archive`, are not bound by this rule.
- The names used as map keys, such as the name of a GPG key or of a mirror, are identifiers. Other parts of the configuration refer to them by that name, and a reference to a name that does not exist is an error that `check-config` reports.

### API and global settings

### GPG keys

Signing keys and verification keys are declared in separate blocks, because the requirements treat them differently and they need different fields.

Signing keys (`REQ-018`, `REQ-019`) are already on the aptly server; the configuration only names them. Each one has a single key ID, the path of its passphrase file on the aptly server if it has a passphrase, and its keyring and secret keyring when they are not the default ones. Publications refer to a signing key by its name.

Verification keys (`REQ-020` to `REQ-024`) are global and Apothikarios adds them to aptly. Each one is given either by one or more key IDs plus the keyserver to download them from, or by the ASCII-armored key itself; giving both, or neither, is an error. The `report_unmanaged_keys` setting says whether `check-state` warns about keys in aptly that are not in the configuration.

Key IDs are full fingerprints (40 hexadecimal characters), not 16-character long IDs, because long IDs can collide.

```yaml
gpg:
  signing_keys:
    release:
      key_id: 0123456789ABCDEF0123456789ABCDEF01234567
      passphrase_file: /etc/aptly/release.pass # on the aptly server
      keyring: release.gpg # only if not the default
      secret_keyring: release-secret.gpg

  verification_keys:
    report_unmanaged_keys: true
    keys:
      debian-archive:
        key_ids:
          - 4CB50190207B4758A3F73A2C6ED0E7B82643E131
        keyserver: hkp://keyserver.ubuntu.com:80
      internal-repo:
        armored_key: |
          -----BEGIN PGP PUBLIC KEY BLOCK-----
          ...
          -----END PGP PUBLIC KEY BLOCK-----
```

### Local repos

Local repos are declared under `local_repos`, in a map keyed by the name of each repo. Each repo has these fields:

- `packages_folder`: the directory linked to the repo, whose packages Apothikarios adds to it (`REQ-037`). It is required.
- `maintain_sync_with_folder`: when `true`, every execution synchronizes the repo one to one with its directory, removing the packages that are no longer there (`REQ-039`). It is optional and defaults to `false`, in which case missing packages only raise a warning (`REQ-038`).
- `snapshot_trigger`: when a snapshot of the repo is created. With `snapshot_on_new_packages`, each synchronization that adds packages creates a single snapshot (`REQ-042`). With `snapshot_on_schedule`, snapshots follow `snapshot_schedule`. The two options are exclusive: `check-config` reports as an error a `snapshot_on_schedule` without `snapshot_schedule`, and a `snapshot_on_new_packages` with one.
- `snapshot_retention`: which snapshots are kept (`REQ-073`). `keep_last` keeps the given number of most recent snapshots, and `keep_days` keeps those younger than the given number of days. With both, a snapshot is kept if either keeps it. Without `snapshot_retention`, every snapshot is kept (`REQ-076`).
- `snapshot_clean_schedule`: when the repo is cleaned. It is optional: without it, every execution of `maintain-state` cleans the repo whenever its retention allows it (`REQ-078`).
- `comment`: free text that belongs only to Apothikarios (`REQ-015`). It is optional.

The format of `snapshot_schedule` and `snapshot_clean_schedule` is the one decided for schedules.

```yaml
local_repos:
  windmaker: # the name of the local repo
    packages_folder: "/path/local/folder/with/deb/files"
    maintain_sync_with_folder: false # default option
    snapshot_trigger: "snapshot_on_schedule"
    snapshot_schedule: # follow cron format
      weekday: "*"
      hour: 8,12,18
      minute: 10
    snapshot_retention:
      keep_last: 10
  windmaker2:
    packages_folder: "/path/local/folder/with/deb/files/2"
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_days: 180
  windmaker3:
    packages_folder: "/path/local/folder/with/deb/files/3"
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

### Publications

### Webhooks

## Alternatives considered

## Consequences
