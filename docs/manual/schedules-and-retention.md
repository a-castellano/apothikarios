# Schedules, snapshots and retention

Several kinds of resources share the same building blocks: schedules, which say when something happens, the snapshot policy of mirrors and local repos, which says when their snapshots are taken, and the retention, which says which snapshots are kept. This chapter describes them once; the chapters on each resource refer to them.

## Schedules

A schedule is a map with three fields, `weekday`, `hour` and `minute`, all of them required. It has an occurrence at every minute whose weekday, hour and minute match the three fields. Each field takes the syntax of a cron field:

| Syntax | Meaning | Example |
| ------ | ------- | ------- |
| `*` | any value | `"*"` |
| a number | that value | `10` |
| a range | every value from the first to the last | `1-5` |
| a step | every N values, from the lowest one or within a range | `"*/15"`, `0-30/10` (0, 10, 20 and 30) |
| a list | any of the above, separated by commas | `8,12,18`, `1-5,0` |

The values of each field are:

- `weekday`: from `0` to `7`, where both `0` and `7` are Sunday. Weekdays are written as numbers only: names such as `mon` are not accepted.
- `hour`: from `0` to `23`.
- `minute`: from `0` to `59`.

A value that starts with `*` has to be written between quotes, because YAML reads `*` as an alias. Values such as `8,12,18` or `1-5` need no quotes. Every schedule covers a whole week, so any valid schedule has at least one occurrence each week.

Some schedules, written as the three fields of each one:

| Schedule | `weekday` | `hour` | `minute` |
| -------- | --------- | ------ | -------- |
| Every day at 07:10 | `"*"` | `7` | `10` |
| Monday to Friday at 08:10, 12:10 and 18:10 | `1-5` | `8,12,18` | `10` |
| Every Sunday at 05:30 | `0` | `5` | `30` |
| Every 15 minutes | `"*"` | `"*"` | `"*/15"` |

Schedules are written in the local time of the system that runs Apothikarios. Daylight saving changes follow the rule of cron: a local time that does not exist, because the clock jumps forward, runs right after the change, and a local time that happens twice, because the clock goes back, runs only once.

A scheduled action runs on the first execution of Apothikarios after one of its occurrences, as the [introduction](introduction.md#scheduled-actions-and-the-state-file) explains. These are the schedules of the configuration:

| Field | Of | Says when |
| ----- | -- | --------- |
| `update_schedule` | mirrors | the mirror is updated |
| `snapshot_schedule` | mirrors and local repos | a snapshot is taken |
| `snapshot_clean_schedule` | mirrors, local repos and merges | old snapshots are removed |
| `update_schedule` | publications | the publication is updated |
| `execution_schedule` | the whole configuration | Apothikarios itself runs, from its systemd timer |

## When snapshots are taken

Each mirror and each local repo says when its snapshots are taken with `snapshot_trigger`, which is required:

- `snapshot_on_new_packages`: a snapshot is taken each time the resource changes. For a local repo, that is each time packages are added to it or removed from it; for a mirror, each update that brings new packages or loses some.
- `snapshot_on_schedule`: snapshots follow `snapshot_schedule`, which is then required.

`snapshot_schedule` is only accepted with `snapshot_on_schedule`.

Either way, a snapshot is only taken when the packages of the resource differ from those of its latest snapshot, or when it has no snapshot yet: a scheduled snapshot of a resource that did not change is skipped. A resource without packages and without snapshots gets its first snapshot once it has packages. To take a snapshot even when nothing changed, use `apothikarios snapshot create` (see [Commands](commands.md#snapshot-create)).

A local repo that takes a snapshot of each change, and one that takes it on weekdays at 08:10, 12:10 and 18:10:

```yaml
api:
  url: "http://localhost:8080"
local_repos:
  testing:
    packages_folder: "/srv/packages/testing"
    snapshot_trigger: "snapshot_on_new_packages"
  stable:
    packages_folder: "/srv/packages/stable"
    snapshot_trigger: "snapshot_on_schedule"
    snapshot_schedule:
      weekday: 1-5
      hour: 8,12,18
      minute: 10
```

A snapshot schedule more frequent than the updates of a mirror is useless: if the mirror is updated at 07:00, only its first snapshot after 07:00 finds anything new.

## Retention

The retention of a mirror, a local repo or a merge says which of its snapshots are kept. It is the `snapshot_retention` field, with one or both of:

- `keep_last`: keeps the given number of most recent snapshots.
- `keep_days`: keeps the snapshots younger than the given number of days.

With both, a snapshot is kept if either of them keeps it. Each takes a whole number greater than zero. Snapshots are ordered by the creation date that aptly records, and their age is measured from that date to the current time of the machine that runs Apothikarios.

Without `snapshot_retention`, every snapshot is kept: there is no default retention.

Some snapshots cannot be removed: those that a publication publishes, and those that aptly refuses to remove, for example because the snapshot of a merge that still exists was built from them. Merges are cleaned before mirrors and local repos, so when a cleaning removes the snapshot of a merge, the snapshots it was built from can be removed in the same execution. A cleaning never removes them, and they count within `keep_last`. Only removing their resource, when it is missing from the configuration and you accept it, removes those that no publication publishes (see [Commands](commands.md#resources-missing-from-the-configuration)). When there are as many of them as `keep_last`, or more, no other snapshot is kept by number, so even the newest snapshot that could be removed is removed unless `keep_days` keeps it.

Snapshots created with `snapshot create` count for the retention like any other. Snapshots whose names do not follow the pattern of Apothikarios are ignored (see [Snapshot names](introduction.md#snapshot-names)).

## Cleaning

Removing the snapshots that the retention no longer keeps is called cleaning. `snapshot_clean_schedule` says when a resource is cleaned. It is optional: without it, every execution of `state maintain` cleans the resource whenever its retention allows removing a snapshot.

After cleaning any resource, Apothikarios runs an aptly database cleanup, which removes the packages that nothing references any more and frees their disk space.

A local repo that keeps its 10 most recent snapshots and any snapshot younger than 90 days, cleaned every Sunday at 05:30:

```yaml
api:
  url: "http://localhost:8080"
local_repos:
  internal:
    packages_folder: "/srv/packages/internal"
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 10
      keep_days: 90
    snapshot_clean_schedule:
      weekday: 0
      hour: 5
      minute: 30
```

When a mirror or a local repo is used through its N most recent snapshots, by a merge or a publication, its `keep_last` has to be at least N (see [Merges](merges.md#choosing-the-snapshots-of-a-source)). A retention with only `keep_days` is accepted in that case.
