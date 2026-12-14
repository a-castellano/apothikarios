# Local repos

A local repo holds packages that you provide. Each local repo of the configuration is linked to a directory: you put `.deb` files in it, and Apothikarios adds them to the repo.

Local repos are declared under `local_repos`, in a map keyed by the name of each repo, which is also its name in aptly. Each local repo has:

- `packages_folder`: the absolute path of its directory. It is required.
- `maintain_sync_with_folder`: whether every execution synchronizes the repo one to one with its directory. It is optional and `false` by default.
- `snapshot_trigger`, and `snapshot_schedule` with `snapshot_on_schedule`: when its snapshots are taken. `snapshot_trigger` is required.
- `snapshot_retention` and `snapshot_clean_schedule`: which snapshots are kept, and when the others are removed. Both are optional.
- `comment`: free text for yourself. It is optional.

The snapshot fields are described in [Schedules, snapshots and retention](schedules-and-retention.md).

```yaml
api:
  url: "http://localhost:8080"
local_repos:
  internal:
    packages_folder: "/srv/packages/internal"
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 10
    comment: |
      Packages built by our CI.
  tools:
    packages_folder: "/srv/packages/tools"
    maintain_sync_with_folder: true
    snapshot_trigger: "snapshot_on_schedule"
    snapshot_schedule:
      weekday: "*"
      hour: 6
      minute: 0
    snapshot_retention:
      keep_days: 180
```

## The directory of a repo

Apothikarios uploads the packages to aptly through its API, which cannot use files that are already on the aptly server, so the directory has to be readable from the machine that runs Apothikarios. The directory is read at any depth, so packages in its subdirectories count too.

Only files whose names end in `.deb`, in lowercase, are packages. Any other file is ignored without a warning. A symbolic link to a file is read as that file, and a symbolic link to a directory is not followed. A file whose name ends in `.deb` but is not a valid package is an error, and so is a directory or a subdirectory that does not exist or cannot be read: in every case the repo is not updated in that execution, so that a missing file is never taken for a removed package.

Packages are identified by their content, never by their file name. Each execution reads every package and compares it with the packages of the repo:

- A package of the directory that the repo does not have is added. It is uploaded to a temporary directory of the aptly server, unique to the execution, which is removed afterwards.
- A package of the repo that is no longer in the directory is reported with a warning, and kept, unless the repo synchronizes one to one.
- A package with the same name, version and architecture as one of the repo, or as another file of the directory, but different content, is an error, and the repo is not updated in that execution. A package is never replaced: to change it, remove the old one first and add the new one in a later execution.

Give each repo a directory of its own. Since directories are read at any depth, a repo whose directory contains the directory of another repo also takes that repo's packages; two repos with the same `packages_folder` are an error.

## Removing packages

A package is removed from a repo through a one-to-one synchronization, in which the directory rules and the packages of the repo that are not in the directory are removed. To remove a package, delete its file from the directory and then either:

- run `apothikarios local-repo sync <repo>`, which synchronizes that repo once (see [Commands](commands.md#local-repo-sync)); or
- set `maintain_sync_with_folder: true`, so that every execution synchronizes the repo.

Each synchronization that changes the repo takes a single snapshot when the repo uses `snapshot_on_new_packages`, whether it added one package or seven.

## What cannot change

A local repo cannot be modified in aptly, not even renamed: renaming one in the configuration means deleting it and creating a new one, which loses its packages unless a snapshot still holds them. Changing `packages_folder` or any other field of a local repo is allowed, since Apothikarios does not store them in aptly.

A local repo that is in aptly but no longer in the configuration is reported by `state check` and `state maintain`, and removed only if you accept it (see [Commands](commands.md#resources-missing-from-the-configuration)). Its snapshots are removed first, since aptly refuses to remove a local repo that still has snapshots, including those that the snapshots of a merge were made from: the merge keeps its packages. If a publication still publishes one of its snapshots, nothing of the local repo is removed.
