# Merges

A merge combines snapshots of several mirrors and local repos, its sources, into a new snapshot. A typical merge puts together the main and updates repositories of a distribution, plus a local repo with your own builds, so that a single publication serves all of them.

In aptly, a merge is a snapshot. Each merge of the configuration is a series of snapshots named `merge~<name>~snapshot~managed~<date>`, and publications and other merges use its latest one.

Merges are declared under `merges`, in a map keyed by the name of each merge.

## Sources

`sources` is the ordered list of the sources of the merge, with at least one entry. Each entry names exactly one mirror, with `mirror`, or one local repo, with `local_repo`. The same mirror or local repo cannot appear twice in a merge.

The order matters. Sources are merged from the first to the last, and when two of them contain a package with the same name and architecture, `merge_rule` decides which one is kept:

- `source_order`: the package of the later source wins, as aptly does by default. It is the default.
- `latest`: the highest version wins, whatever its source.
- `no_remove`: every version is kept.

## Choosing the snapshots of a source

By default, each source contributes its latest snapshot. With `snapshots`, a source can contribute others:

- `snapshots: "latest"`: its latest snapshot, the default.
- `snapshots: "last"`, with a number in `last`: its N most recent snapshots. The set moves each time the source gets a new snapshot.
- `snapshots: "list"`, with snapshot names in `list`: those snapshots, which stay fixed when the source gets new ones. Each name has to be a snapshot of that same source following the [naming pattern](introduction.md#snapshot-names), and has to exist in aptly.

The snapshots of a source take its place in the order of `sources`, from the oldest to the newest. Using the last N snapshots of a mirror keeps the packages that the upstream repository removed in that time, since the newest snapshot only holds the current ones.

When a source contributes its N most recent snapshots, its retention has to keep at least N of them: its `keep_last` cannot be smaller than N. A retention with only `keep_days` is accepted.

The `last` field is only accepted with `snapshots: "last"`, and `list` only with `snapshots: "list"`.

## When a merge is generated

A merge is generated when it is created, as soon as all its sources have a snapshot. After that, `regenerate_on_new_snapshot` decides:

- `false`, the default: the merge is never generated again. Its content stays as it was.
- `true`: a new merge is generated each time one of its sources gets a new snapshot, whether that snapshot came from an update, a schedule or a new package in a local repo.

A merge also has `snapshot_retention` and `snapshot_clean_schedule`, with the same rules as mirrors and local repos (see [Schedules, snapshots and retention](schedules-and-retention.md#retention)), and an optional `comment`, useful to explain why the sources are in that order.

```yaml
api:
  url: "http://localhost:8080"
local_repos:
  internal:
    packages_folder: "/srv/packages/internal"
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 10
mirrors:
  resolute-main:
    original_repo:
      url: "http://archive.ubuntu.com/ubuntu"
      distribution: "resolute"
      components:
        - main
    verify_signatures: false
    update_schedule:
      weekday: "*"
      hour: 6
      minute: 10
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 10
  resolute-updates:
    original_repo:
      url: "http://archive.ubuntu.com/ubuntu"
      distribution: "resolute-updates"
      components:
        - main
    verify_signatures: false
    update_schedule:
      weekday: "*"
      hour: 6
      minute: 20
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 10
merges:
  resolute:
    sources:
      - mirror: resolute-main
      - mirror: resolute-updates
        snapshots: "last"
        last: 3
      - local_repo: internal
    merge_rule: "latest"
    regenerate_on_new_snapshot: true
    snapshot_retention:
      keep_last: 5
      keep_days: 30
    comment: |
      The local repo goes last, so that our own builds win.
```

## Extraordinary merges

Sometimes a merge has to be built from specific snapshots, for example to replace one that contains a faulty package while upstream fixes it. That is an extraordinary merge: an ordinary merge in which every source fixes its snapshots with `snapshots: "list"`. Its content never changes, and a publication component can publish it by naming it as its origin (see [Publications](publications.md#pinning-a-component)). `apothikarios mirror inspect` and `apothikarios local-repo inspect` list the snapshots of each source.

```yaml
api:
  url: "http://localhost:8080"
local_repos:
  internal:
    packages_folder: "/srv/packages/internal"
    snapshot_trigger: "snapshot_on_new_packages"
mirrors:
  resolute-main:
    original_repo:
      url: "http://archive.ubuntu.com/ubuntu"
      distribution: "resolute"
      components:
        - main
    verify_signatures: false
    update_schedule:
      weekday: "*"
      hour: 6
      minute: 10
    snapshot_trigger: "snapshot_on_new_packages"
merges:
  resolute-hotfix:
    sources:
      - mirror: resolute-main
        snapshots: "list"
        list:
          - "mirror~resolute-main~snapshot~managed~20261020061512"
      - local_repo: internal
        snapshots: "list"
        list:
          - "local_repo~internal~snapshot~managed~20261101071000"
    merge_rule: "latest"
    comment: |
      Replaces resolute while the faulty package of
      mirror~resolute-main~snapshot~managed~20261022061230 is fixed.
```

## Removing a merge

In aptly, a merge is only its snapshots. A merge that is no longer in the configuration is reported by `state check` and `state maintain` while aptly has snapshots of it, and its snapshots are removed only if you accept it (see [Commands](commands.md#resources-missing-from-the-configuration)). If a publication still publishes one of them, nothing of the merge is removed: remove that publication first, or make it publish something else.
