# 0011. Change detection

- Status: Accepted
- Date: 2026-11-29

## Context

Much of what Apothikarios does depends on knowing whether something changed: whether a mirror update brought anything new, which packages of a local repo's directory are not in aptly yet, whether a merge or a publication is behind its sources, and which packages a webhook has to list. aptly does not report any of it directly: a mirror update, for example, does not say whether it brought new packages.

Several requirements depend on it:

- A local repo snapshotted on new packages gets a single snapshot per synchronization that adds packages (`REQ-043`), and a mirror can get a snapshot after each update that brings new packages (`REQ-045`).
- A snapshot is created only when its packages differ from those of the previous snapshot of the same resource, or when there is none yet (`REQ-046`, `REQ-070`).
- A package of the directory that is not in the local repo is uploaded; a package of the repo that is no longer in the directory is warned about (`REQ-039`), unless a one-to-one synchronization removes it (`REQ-040`). A package with the same name, version and architecture as one in the repo but different content is an error (`REQ-041`).
- A merge may be generated again each time one of its sources gets a new snapshot (`REQ-057`), and a publication may be updated each time its origin does (`REQ-065`).
- Webhooks carry every package added and removed (`REQ-080`, [0010](0010-webhooks.md)).

The aptly API gives what is needed to compare. Each package has a key, `P<architecture> <name> <version> <hash>`, where the hash covers the names, sizes and checksums of its files, so two packages with the same name, version and architecture but different content have different keys. The packages of a local repo, a mirror or a snapshot can be listed as keys or, with their fields, including `SHA256`. Two snapshots can be compared with the diff endpoint. aptly does not record, however, which snapshots a merge was built from ([0005](0005-snapshot-naming.md)).

## Decision

### Mirrors and local repos

A mirror or a local repo has changed when the set of keys of its packages differs from the set of its latest snapshot, or when it has no snapshot yet. The same rule applies wherever a snapshot depends on a change: after an update or a synchronization (`REQ-043`, `REQ-045`), and when a snapshot schedule comes due (`REQ-046`, `REQ-070`).

Packages that disappear count as a change as much as new ones, as when the original repository of a mirror drops a package. A forced snapshot (`snapshot create`) is created whether or not there is a change (`REQ-070`).

### The directory of a local repo

Apothikarios only handles `.deb` files. It reads the directory of the repo recursively ([0002](0002-configuration-schema.md#local-repos)) and, for each `.deb` file, reads the name, the version and the architecture from the package itself and computes the SHA256 of the file. Then it compares it with the packages of the repo, listed with their fields:

- A package that is not in the repo is uploaded.
- A package that is in the repo with the same SHA256 is already there, and nothing is done.
- A package that is in the repo with the same name, version and architecture but a different SHA256 would replace a package, which is not allowed (`REQ-041`). It is reported as an error and not uploaded, and the local repo is not updated, as `REQ-098` says.
- Two files of the directory with the same name, version and architecture but different SHA256, when neither is in the repo, are a conflict: if either were uploaded, the other would replace it (`REQ-041`). The conflict is reported as an error, neither file is uploaded, and the local repo is not updated, as `REQ-098` says.

A package of the repo that does not match any file of the directory is warned about, or removed in a one-to-one synchronization (`REQ-039`, `REQ-040`).

The name of the file is never used to identify a package, since it can be anything. The SHA256 is computed for every file on every execution.

Files that are not `.deb` files are ignored, without a warning. A `.deb` file that cannot be read as a package is reported as an error, and the local repo is not updated, as `REQ-098` says.

### Merges

A merge with `regenerate_on_new_snapshot` is generated again when any of the snapshots it would use now, according to its sources ([0002](0002-configuration-schema.md#merges)), was created after its latest merge. The dates are the creation dates that aptly records (`REQ-075`). The same rule applies to the merges that Apothikarios generates for a publication component that publishes several snapshots of a mirror (`REQ-052`).

### Publications

aptly records which snapshot each component of a publication publishes. A publication with `update_on_new_snapshot` is updated when that snapshot is not the one that the component should publish now, according to its origin, its pin or its promotion ([0002](0002-configuration-schema.md#publications)).

### Packages in webhooks

- For a new snapshot, the packages added and removed come from the diff between that snapshot and the previous one of the same resource.
- For a mirror update that does not create a snapshot, Apothikarios lists the keys of the mirror before and after the update and compares them.

Both give package keys, from which Apothikarios takes the name, the version and the architecture of each package ([0010](0010-webhooks.md)).

## Alternatives considered

- Identifying the packages of the directory by their file names, such as `name_version_architecture.deb`. Discarded because a file can have any name.
- Keeping in the state file the size, the modification time and the SHA256 of each file, to compute the hash only when a file changes. Left for later: the SHA256 of every file is computed on every execution, which is simpler and always right, at the cost of reading every file each time.
- Counting only new packages as a change, as the name `snapshot_on_new_packages` suggests. Discarded because the requirements speak of packages that differ, and a package that disappears changes the content of a snapshot too.
- Working out which snapshots a merge was built from, to decide whether it is behind. Discarded because aptly does not record it; comparing creation dates gives the same answer.

## Consequences

- Positive: a single rule, comparing sets of keys, decides when mirrors and local repos have changed.
- Positive: a package rebuilt with the same name, version and architecture is detected, both as a change and as a forbidden replacement in a local repo.
- Negative: every execution reads every `.deb` file of every local repo directory, which takes longer as the directories grow.
- Negative: source packages and any other kind of file in a local repo directory are not handled.
- Conditions: how the packages are uploaded, through the Files API of aptly, belongs to the decision on the aptly API client.

## Considerations

- If computing every SHA256 on every execution turns out to be too slow, keeping the size and modification time of each file in the state file would avoid most of the reading. That would extend [0007](0007-state-file-and-lock.md).
