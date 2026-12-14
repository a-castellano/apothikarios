# Publications

A publication is what APT clients see: aptly serves it under a prefix and a distribution, with one or more components. Apothikarios always publishes snapshots, never a local repo or a mirror directly, so that what clients get is always a fixed, known set of packages.

Publications are declared under `publications`, in a map keyed by a name that you choose. That name is only used inside Apothikarios, in its commands and messages; aptly identifies the publication by its prefix and distribution.

Each publication has:

- `prefix` and `distribution`: they identify the publication in aptly, and are required. The root prefix is written as `.`, as in aptly.
- `signing_key`, or `sign: false`: how it is signed (see [Signing](#signing)).
- `update_trigger`, and `update_schedule` with `update_on_schedule`: when it is updated (see [When a publication is updated](#when-a-publication-is-updated)). `update_trigger` is required.
- `components`: its aptly components, such as `main` or `contrib`, at least one. It is required.
- `comment`: free text for yourself. It is optional.

Two publications with the same prefix and distribution are an error.

## Components and their origin

`components` is a map keyed by the aptly name of each component. Each component gives its origin with exactly one of:

- `mirror`, `local_repo` or `merge`: the resource whose snapshots it publishes. By default, the component publishes the latest snapshot of its origin.
- `promoted_from`: another component of the same publication (see [Promotion](#promotion)).

```yaml
api:
  url: "http://localhost:8080"
gpg:
  signing_keys:
    release:
      key_id: 0123456789ABCDEF0123456789ABCDEF01234567
local_repos:
  internal:
    packages_folder: "/srv/packages/internal"
    snapshot_trigger: "snapshot_on_new_packages"
  contrib:
    packages_folder: "/srv/packages/contrib"
    snapshot_trigger: "snapshot_on_new_packages"
publications:
  internal:
    prefix: "internal"
    distribution: "resolute"
    signing_key: release
    update_trigger: "update_on_new_snapshot"
    components:
      main:
        local_repo: internal
      contrib:
        local_repo: contrib
```

Clients then use the publication with a line such as `deb http://repo.example.com/internal resolute main contrib`.

### Several snapshots of a mirror

A component whose origin is a mirror can publish several of its snapshots, chosen with `snapshots`, `last` and `list` exactly as a merge source chooses them (see [Merges](merges.md#choosing-the-snapshots-of-a-source)), and combined with `merge_rule`, which takes the same values as in a merge. aptly publishes a single snapshot per component, so Apothikarios merges them into a new snapshot, named `publication~<publication>~<component>~snapshot~managed~<date>`, and publishes it. Its generation is reported as a `merge.created` change of the publication. That snapshot is removed once it is no longer published.

A component whose origin is a local repo or a merge always publishes its latest snapshot, and does not accept these fields.

```yaml
api:
  url: "http://localhost:8080"
mirrors:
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
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 5
publications:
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
```

With `no_remove`, this publication keeps the Node.js versions that the upstream repository published in its last three snapshots, even after it drops them.

## Signing

Publications are signed by default. `signing_key` names one of the [signing keys](gpg-keys.md#signing-keys) of the configuration. To publish without signature, write `sign: false` instead. A publication without `signing_key` and without `sign: false` is an error, and so is one with both.

## When a publication is updated

`update_trigger` says when a publication switches to new snapshots, for all its components:

- `update_on_new_snapshot`: each time the origin of a component gets a new snapshot. Updates chain within an execution: a mirror is updated, a snapshot of it is taken, that snapshot generates a new merge, and the new merge updates the publication.
- `update_on_schedule`: on `update_schedule`, which is then required. A publication updated weekly lets the snapshots of its origins pile up during the week and publishes the latest ones on its schedule.

All the components of a publication share its trigger. Components that need different triggers go in separate publications.

A publication is created once every one of its components has something to publish. Until then, `state maintain` reports that it is waiting.

## Pinning a component

A component whose origin is a mirror, a local repo or a merge can be pinned with `pinned_snapshot`: the name of a snapshot of its origin, which it publishes whatever new snapshots the origin gets. The origin stays in the configuration, so removing `pinned_snapshot` makes the component follow its origin again. The snapshot has to follow the [naming pattern](introduction.md#snapshot-names) and belong to that origin. When the origin is a mirror, it can also be one of the merges that Apothikarios generated for a component of the same publication, `publication~<publication>~<component>~snapshot~…`: that is what a component that publishes several snapshots of the mirror publishes, and what `publication inspect` pins it to. `config check` reports any other snapshot as an error, and `state check` reports a pinned snapshot that aptly does not have.

To publish an [extraordinary merge](merges.md#extraordinary-merges) instead of a regular one, make it the origin of the component, with `merge: <name>`: since its content never changes, the component keeps publishing the same packages. Put the regular merge back as the origin once the problem is fixed.

```yaml
api:
  url: "http://localhost:8080"
mirrors:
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
    snapshot_trigger: "snapshot_on_new_packages"
publications:
  nodejs-frozen:
    prefix: "nodejs-frozen"
    distribution: "nodistro"
    sign: false
    update_trigger: "update_on_new_snapshot"
    components:
      main:
        mirror: nodejs
        pinned_snapshot: "mirror~nodejs~snapshot~managed~20261115071012"
```

## Promotion

A component can be promoted from another component of the same publication with `promoted_from`. Each time the other component changes, the promoted one takes what the other had published until then. A `main` component promoted from a `latest` component therefore only ever publishes snapshots that `latest` has published before, and that could be tested there. Clients choose their stage through the component in their APT sources.

Promotions can be chained, such as `latest`, then `testing`, then `main`, as long as they do not loop. Apothikarios switches every component of a publication in a single aptly operation, so the stages never get out of step. When the publication is created, nothing has been published yet, so a promoted component starts with what the component it is promoted from starts with.

A promoted component cannot be pinned: it always follows the component it is promoted from. To keep a known good state while promotions go on, add a safepoint: another component, with the same origin, pinned to the snapshot that a stage publishes.

```yaml
api:
  url: "http://localhost:8080"
gpg:
  signing_keys:
    release:
      key_id: 0123456789ABCDEF0123456789ABCDEF01234567
local_repos:
  internal:
    packages_folder: "/srv/packages/internal"
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 10
merges:
  combined:
    sources:
      - local_repo: internal
    regenerate_on_new_snapshot: true
    snapshot_retention:
      keep_last: 10
publications:
  combined:
    prefix: "combined"
    distribution: "resolute"
    signing_key: release
    update_trigger: "update_on_new_snapshot"
    components:
      latest:
        merge: combined
      main:
        promoted_from: latest
      safepoint:
        merge: combined
        pinned_snapshot: "merge~combined~snapshot~managed~20261101060512"
    comment: |
      latest has the newest content, main what latest had before,
      and safepoint a known good state.
```

`apothikarios publication inspect` shows what each component publishes, and the current state of the publication as a fragment of the configuration, with every component pinned to the snapshot it publishes. Copy the pin of the component you want to keep from that fragment to create a safepoint (see [Commands](commands.md#list-and-inspect)). A safepoint is a component like any other, so it is written in the configuration when the publication is created: adding a component to a publication that aptly already has makes it differ (see [What cannot change](#what-cannot-change)). To add one later, remove the publication and create it again with its new components, in two executions (see [the example of a security patch](security-patch.md#remove-the-publication-and-create-it-again-with-other-components)).

aptly stores the files of a publication by component, so when two components publish the same packages, each file is published twice. On a local filesystem aptly links them and the cost is small; on storage such as S3, they are real copies.

## What cannot change

A publication whose components in aptly differ from those of the configuration, or that publishes a local repo or a mirror directly instead of snapshots, differs from the configuration: `state check` reports it, and `state maintain` does not touch it. Switching the snapshot of a component, by pinning, promotion or a new snapshot of its origin, is how publications are updated, and never a discrepancy.

A publication that is in aptly but not in the configuration is reported by `state check` and `state maintain`, and removed only if you accept it (see [Commands](commands.md#resources-missing-from-the-configuration)). The snapshots that Apothikarios generated for its components are removed with it.
