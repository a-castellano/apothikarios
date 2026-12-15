# Example: a security patch validated before production

This chapter puts the previous ones together in a case from start to end. A vendor is about to publish a security patch in a repository that Apothikarios mirrors. As soon as the patch is out:

1. the mirror is updated, and the component that the lab uses gets the patch at once;
2. the lab validates it;
3. production, which publishes the snapshot that the whole infrastructure runs, is switched to the validated snapshot;
4. the machines that use the repository are upgraded.

At any point, the repositories can be put back as they were before the patch.

## Pinning, not promotion

A promoted component (`promoted_from`) switches in the same operation as the component it follows, and takes what that one published before (see [Promotion](publications.md#promotion)). With production promoted from the lab, production would move as soon as the patch reaches the lab, to what the lab had before, without anyone validating anything, and the patch would only reach production at the next change of the lab. Promotion means "production is what the lab had before", not "production moves when someone says so".

A pinned component (`pinned_snapshot`) publishes its snapshot whatever new snapshots its origin gets, and only moves when its pin changes in the configuration. Changing a pin is not a discrepancy: it switches the snapshot that the component publishes (see [What cannot change](publications.md#what-cannot-change)).

## The configuration

One publication, `vendor`, with three components of the same mirror, so that each machine chooses its stage with the component of its APT source:

- `lab` follows the mirror: it publishes its latest snapshot.
- `production` is pinned to the snapshot that the infrastructure runs.
- `rollback` is pinned to the snapshot that production published before its last switch. It keeps that snapshot published, so the retention never removes it, and it is where production goes back to.

The three components are there from the start: adding a component to a publication that aptly already has makes the publication differ from the configuration, and Apothikarios stops touching it (see [Remove the publication and create it again](#remove-the-publication-and-create-it-again-with-other-components)).

```yaml
api:
  url: "http://localhost:8080"
gpg:
  signing_keys:
    release:
      key_id: 8000717677FFA160656793D85B4B3A52E3AB63E5
  verification_keys:
    keys:
      vendor:
        key_ids:
          - EDD33E42C5BB182558923F493F4AEF2547056F49
        keyserver: "hkp://test-repository:8080"
mirrors:
  vendor:
    original_repo:
      url: "http://test-repository:8080/"
      distribution: "stable"
      components:
        - main
      architectures:
        - amd64
    update_schedule:
      weekday: "*"
      hour: 6
      minute: 10
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 10
      keep_days: 30
    snapshot_clean_schedule:
      weekday: 0
      hour: 4
      minute: 0
publications:
  vendor:
    prefix: "vendor"
    distribution: "stable"
    signing_key: release
    update_trigger: "update_on_new_snapshot"
    components:
      lab:
        mirror: vendor
      production:
        mirror: vendor
        pinned_snapshot: "mirror~vendor~snapshot~managed~20261213190509"
      rollback:
        mirror: vendor
        pinned_snapshot: "mirror~vendor~snapshot~managed~20261213190509"
```

The update trigger is `update_on_new_snapshot`: with `update_on_schedule`, both the new snapshot of `lab` and a change of pin would wait for the schedule of the publication.

A pin names a snapshot that exists, so the publication is added once the mirror has its first snapshot. Without the publication in the configuration, `state maintain` creates the mirror, and `mirror update` fills it at once and takes that snapshot:

```console
$ apothikarios state maintain
to create: mirror vendor
done: verification_key.added  verification_key vendor  keys EDD33E42C5BB182558923F493F4AEF2547056F49
done: mirror.created  mirror vendor
timer: not installed
$ apothikarios mirror update vendor
done: mirror.updated  mirror vendor  packages +2 -0
done: snapshot.created  mirror vendor  snapshot mirror~vendor~snapshot~managed~20261213190509  packages +2 -0
```

Then the publication is added, with `production` and `rollback` both pinned to that snapshot, since production has not switched yet, and the next `state maintain` creates it. The lab machines use the component `lab` in their APT source, and the production machines the component `production`:

```text
deb [signed-by=/etc/apt/keyrings/vendor.gpg] http://repo.example.com/vendor stable lab
deb [signed-by=/etc/apt/keyrings/vendor.gpg] http://repo.example.com/vendor stable production
```

The outputs of this chapter come from the aptly of the development environment of Apothikarios, where the vendor is a test repository, and the patch is a new version of `nfpm`.

## Before the patch

```console
$ apothikarios publication inspect vendor
publication: vendor  vendor stable
publishes: snapshot
  lab: mirror~vendor~snapshot~managed~20261213190509
  production: mirror~vendor~snapshot~managed~20261213190509
  rollback: mirror~vendor~snapshot~managed~20261213190509
as configuration:
publications:
    vendor:
        prefix: vendor
        distribution: stable
        signing_key: release
        update_trigger: update_on_new_snapshot
        components:
            lab:
                mirror: vendor
                pinned_snapshot: mirror~vendor~snapshot~managed~20261213190509
            production:
                mirror: vendor
                pinned_snapshot: mirror~vendor~snapshot~managed~20261213190509
            rollback:
                mirror: vendor
                pinned_snapshot: mirror~vendor~snapshot~managed~20261213190509
```

The snapshot that the infrastructure runs, `...20261213190509`, is called `S1` from here on.

## Step 1: update the mirror

The patch is out. `mirror update` updates the mirror at once, without waiting for its `update_schedule` at 06:10 (see [Commands](commands.md#mirror-update)). A dry run first, then the update:

```console
$ apothikarios mirror update vendor --dry-run
dry run: nothing has been changed
would do: mirror.updated  mirror vendor
$ apothikarios mirror update vendor
done: mirror.updated  mirror vendor  packages +1 -1
done: snapshot.created  mirror vendor  snapshot mirror~vendor~snapshot~managed~20261213190600  packages +1 -1
done: publication.updated  publication vendor
```

The update brings the patched package, so the mirror takes a new snapshot, `S2` (`...20261213190600`), and `lab` switches to it in the same command. `production` and `rollback` stay where they were:

```console
$ apothikarios publication inspect vendor
publication: vendor  vendor stable
publishes: snapshot
  lab: mirror~vendor~snapshot~managed~20261213190600
  production: mirror~vendor~snapshot~managed~20261213190509
  rollback: mirror~vendor~snapshot~managed~20261213190509
...
```

The `snapshot.created` webhook lists every package that the patch added and removed, with its version, and the `publication.updated` webhook the snapshot of each component (see [Webhooks](webhooks.md)): the automation of the lab can start its tests from it.

If the update brings nothing, `packages +0 -0` and no snapshot, the patch is not in the repository yet: run the command again later.

## Step 2: validate in the lab

The lab machines run `apt update` and `apt upgrade`, and get the patched packages. Apothikarios takes no part in this step.

## Step 3: switch production to the validated snapshot

Copy the name of `S2` from the `lab` line of `publication inspect vendor`. In the configuration, move both pins in a single edit:

- `production`: to `S2`, the validated snapshot;
- `rollback`: to what `production` published until now.

The first time, `rollback` is already on `S1`, so only `production` changes:

```text
      production:
        mirror: vendor
        pinned_snapshot: "mirror~vendor~snapshot~managed~20261213190600"
```

Then check and apply:

```console
$ apothikarios config check
configuration /etc/apothikarios/config.yaml is valid
$ apothikarios state maintain --dry-run
dry run: nothing has been changed
would do: publication.updated  publication vendor
$ apothikarios state maintain
done: publication.updated  publication vendor
timer: not installed
$ apothikarios publication inspect vendor
publication: vendor  vendor stable
publishes: snapshot
  lab: mirror~vendor~snapshot~managed~20261213190600
  production: mirror~vendor~snapshot~managed~20261213190600
  rollback: mirror~vendor~snapshot~managed~20261213190509
...
```

Every component switches in a single aptly operation. `state maintain` also does whatever else is due at that moment; waiting for the next execution of the timer gives the same result.

With the next patch, both pins move: `production` to the new snapshot, and `rollback` to `S2`. The snapshot that `rollback` published until then is no longer published, and the retention of the mirror may remove it at its next cleaning.

## Step 4: upgrade the machines

The production machines run `apt update` and `apt upgrade`, by hand or from automation. The `publication.updated` webhook of step 3, whose `production` component is now `S2`, can start that automation.

## Putting the repositories back as they were

### The lab finds a problem, before step 3

Production never moved, so nothing changes for the infrastructure. To take the lab back to `S1` while the vendor fixes the patch, pin `lab` to `S1` in the configuration and run `state maintain`:

```console
$ apothikarios state maintain
done: publication.updated  publication vendor
timer: not installed
```

While `lab` is pinned, the new snapshots of the mirror do not reach it. Once the vendor publishes a fixed patch, remove the pin of `lab`, and go back to step 1.

### Production finds a problem, after step 3

Undo step 3 in the configuration:

- `production`: back to `S1`, which `rollback` kept published, so it still exists;
- `rollback`: back to the snapshot it had before, if it still exists (`mirror inspect vendor` lists the snapshots of the mirror); otherwise leave it on `S1`.

`state maintain` switches `production` back to `S1`, with a `publication.updated` like that of step 3.

APT does not downgrade packages on its own when the repository goes back: `apt upgrade` sees older versions and keeps the installed ones. The machines that already upgraded have to downgrade explicitly, for example with `apt install --allow-downgrades <package>=<version>` for each patched package. The `snapshot.created` webhook of step 1 lists exactly which packages and versions the patch changed.

### Back to the usual state

After step 3, the configuration is already in its usual state for the next patch: `lab` follows the mirror, `production` is pinned to what the infrastructure runs, and `rollback` to what it ran before. Nothing has to be undone.

## Other ways to do it

Each one changes something different: the APT sources of the machines, the publications, or the components of a publication.

### Point the machines at the lab component

Nothing changes in Apothikarios. The machines that need the patch at once change the component of their APT source from `production` to `lab`, and upgrade: they get `S2`.

- While they use `lab`, they follow the mirror: its next snapshot reaches them as soon as it is taken, validated or not.
- To put them back, they change their source back to `production` once step 3 has moved it to `S2`. Going back before that leaves them with newer packages than `production` offers: APT keeps them, and a downgrade has to be explicit, as above.

It suits a few machines that cannot wait for step 3, not the whole infrastructure.

### A publication for the patch

A new publication is not a discrepancy, so it can be added at any time. For example, `vendor-hotfix`, with its own prefix and a single component pinned to `S2`, added under `publications`:

```text
  vendor-hotfix:
    prefix: "vendor-hotfix"
    distribution: "stable"
    signing_key: release
    update_trigger: "update_on_new_snapshot"
    components:
      main:
        mirror: vendor
        pinned_snapshot: "mirror~vendor~snapshot~managed~20261213190600"
```

```console
$ apothikarios state maintain
to create: publication vendor-hotfix
done: publication.created  publication vendor-hotfix
timer: not installed
```

The machines that need the patch add its APT source, or use it instead of theirs, and upgrade. `vendor` does not change, so the rest of the infrastructure is not touched, and the pin keeps `S2` published.

To put everything back, the machines go back to their usual source, and `vendor-hotfix` is removed from the configuration. From then on, `state maintain` warns about it; run in a terminal, it asks whether to remove it from aptly (see [Commands](commands.md#state-maintain)):

```console
$ apothikarios state maintain
publication vendor-hotfix/stable is in aptly but not in the configuration. Remove it? [y/N] y
done: publication.removed  publication vendor-hotfix/stable
aptly database has been cleaned up
timer: not installed
```

It suits a patch that only some machines take, or one that must not change what `production` means.

### Remove the publication and create it again, with other components

The components of a publication that aptly already has cannot change. Adding one, such as a `rollback` that the configuration did not have, or a `safepoint`, makes the publication differ from the configuration, and `state maintain` does not touch it:

```console
$ apothikarios state check
differs: publication vendor: components is "lab,production,rollback,safepoint" in the configuration and "lab,production,rollback" in aptly
```

To change its components, the publication is removed and created again, in two executions:

1. Remove the publication from the configuration, and run `state maintain` in a terminal, accepting its removal:

   ```console
   $ apothikarios state maintain
   publication vendor/stable is in aptly but not in the configuration. Remove it? [y/N] y
   done: publication.removed  publication vendor/stable
   aptly database has been cleaned up
   timer: not installed
   ```

2. Add it back with its new components, and run `state maintain`, which creates it:

   ```console
   $ apothikarios state maintain
   to create: publication vendor
   done: publication.created  publication vendor
   timer: not installed
   ```

The snapshots of the mirror are not removed with the publication, so the pinned components publish the same snapshots as before, as long as the retention has not removed them in between. Between both executions, the machines that use the publication have no repository.
