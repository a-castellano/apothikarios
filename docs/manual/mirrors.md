# Mirrors

A mirror copies a remote APT repository into aptly. Apothikarios creates each mirror of the configuration, updates it on its schedule, and takes snapshots of it.

Mirrors are declared under `mirrors`, in a map keyed by the name of each mirror, which is also its name in aptly.

## What is mirrored

The fields that define what is mirrored are grouped in `original_repo`, because a mirror cannot be modified once it exists:

- `url`: the archive URL of the original repository, with `http://` or `https://`. It is required.
- `distribution`: the distribution to mirror. It is required.
- `components`: the components to mirror, at least one. It is required.
- `architectures`: the architectures to mirror. It is optional: without it, aptly uses the architectures of its own configuration or, if it has none, every architecture of the original repository.
- `download_sources`: whether source packages are downloaded too. It is optional and `false` by default.

Changing any field of `original_repo` for a mirror that already exists makes it differ from the configuration: `state check` reports the field and both values, and `state maintain` does not touch that mirror, nor what depends on it, until the configuration matches aptly again. To change what a mirror copies, declare a new mirror with another name.

Package filters, `udeb` packages, installer files and AppStream metadata are not supported.

## How the mirror is handled

The other fields of a mirror say how Apothikarios handles it, and they can change at any time:

- `verify_signatures`: whether the signatures of the original repository are verified, with the [verification keys](gpg-keys.md#verification-keys) of the configuration. It is optional and `true` by default, so turning verification off is always written on purpose.
- `update_schedule`: when the mirror is updated. It is optional: without it, Apothikarios never updates the mirror on its own, and the mirror only changes with [`mirror update`](commands.md#mirror-update).
- `snapshot_trigger`, and `snapshot_schedule` with `snapshot_on_schedule`: when its snapshots are taken. `snapshot_trigger` is required. With `snapshot_on_new_packages`, a snapshot is taken after each update that changes the packages of the mirror.
- `snapshot_retention` and `snapshot_clean_schedule`: which snapshots are kept, and when the others are removed. Both are optional.
- `comment`: free text for yourself. It is optional.

The snapshot fields are described in [Schedules, snapshots and retention](schedules-and-retention.md).

Apothikarios always sends `download_sources` and `verify_signatures` to aptly, with their defaults when they are not written, so that the same configuration gives the same mirror whatever the configuration of the aptly server.

```yaml
api:
  url: "http://localhost:8080"
gpg:
  verification_keys:
    keys:
      ubuntu-archive:
        key_ids:
          - F6ECB3762474EDA9D21B7022871920D1991BC93C
        keyserver: "hkps://keyserver.ubuntu.com"
mirrors:
  resolute-main:
    original_repo:
      url: "http://archive.ubuntu.com/ubuntu"
      distribution: "resolute"
      components:
        - main
        - restricted
      architectures:
        - amd64
    update_schedule:
      weekday: "*"
      hour: 6
      minute: 10
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 10
      keep_days: 180
    snapshot_clean_schedule:
      weekday: 0
      hour: 7
      minute: 10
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
    snapshot_schedule:
      weekday: "*"
      hour: 8
      minute: 10
    snapshot_retention:
      keep_last: 10
    comment: |
      Its key is not in the configuration yet.
```

## The first update

A new mirror is created on the next execution, but it is empty until its first update, which happens at the first occurrence of `update_schedule` after Apothikarios first saw the mirror. A mirror with `minute: 10` and `hour: 6` added at noon downloads its packages the next morning at 06:10. Until the mirror has packages, it has no snapshot, and the merges and publications that use it wait. To fill it at once, run `apothikarios mirror update <name>`, which also creates what was waiting for it (see [Commands](commands.md#mirror-update)).

When a mirror changes in the upstream repository, aptly replaces its package list with the new one: packages removed upstream disappear from the mirror, and only its older snapshots still hold them. A merge or a publication can keep them by using several snapshots of the mirror (see [Merges](merges.md#choosing-the-snapshots-of-a-source)).

## Removing a mirror

A mirror that is in aptly but no longer in the configuration is reported by `state check` and `state maintain`, and removed only if you accept it (see [Commands](commands.md#resources-missing-from-the-configuration)). Its snapshots are removed first, since aptly refuses to remove a mirror that still has snapshots, including those that the snapshots of a merge were made from: the merge keeps its packages. If a publication still publishes one of its snapshots, nothing of the mirror is removed.
