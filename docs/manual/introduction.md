# Introduction

Apothikarios manages an [aptly](https://www.aptly.info/) server from a declarative configuration file. You write in one YAML file the mirrors, local repos, merges and publications that aptly must have, how often each one is updated, when snapshots are taken and how many are kept. Apothikarios then makes aptly match that file, and keeps it that way every time it runs.

This manual assumes that you know aptly and its concepts: mirrors, local repos, snapshots, publications, prefixes, distributions and components. The [aptly documentation](https://www.aptly.info/doc/overview/) explains them.

## Resources

A resource is anything that Apothikarios declares in its configuration and manages in aptly. There are four kinds:

- Local repos, whose packages Apothikarios takes from a directory.
- Mirrors of remote APT repositories.
- Merges, which combine the snapshots of several mirrors and local repos into one snapshot.
- Publications, which publish snapshots of mirrors, local repos or merges, one per component.

Snapshots are not resources: the configuration says which resources have snapshots, when they are taken and how many are kept, and Apothikarios creates and removes them.

## The configuration is the source of truth

The configuration file says what aptly must have:

- A resource of the configuration that does not exist in aptly is created by the next execution.
- A resource that exists in aptly but not in the configuration is reported. Apothikarios removes it, with the snapshots it made for it, only if you accept it when it asks.
- A resource that exists in both, but with different settings, is a discrepancy. Apothikarios reports it as an error and does not touch the resource. Mirrors and local repos cannot be modified in aptly, so changing what defines an existing one, such as the URL of a mirror, makes it differ from the configuration.

Switching the snapshot that a publication publishes is not a discrepancy: that is how publications are updated.

Apothikarios talks to aptly only through its REST API, so it can run on another machine and as another user than aptly. It needs aptly 1.6.3 or later, and it manages a single aptly server.

## How Apothikarios runs

Apothikarios is not a service that stays running. Each execution of `apothikarios state maintain` reads the configuration, compares it with aptly, does whatever is pending and ends. Running it regularly, for example every 15 minutes from a systemd timer, is what keeps aptly up to date. The [timer chapter](timer.md) explains how to set that up.

On each execution, `state maintain`:

1. checks the configuration, and stops if it has errors;
2. takes the lock, loads the state file and keeps its systemd timer, if it has one, up to date with the configuration;
3. checks the version of aptly, compares aptly with the configuration, and adds the GPG verification keys that aptly is missing;
4. handles the resources that aptly has but the configuration does not: in a terminal it asks whether to remove each one, and otherwise it only warns about them;
5. works on each resource, local repos and mirrors first, then merges, then publications: it creates the resources that aptly does not have yet, adds to each local repo the new packages of its directory, updates the mirrors whose update has become due, creates the snapshots that are due, generates the merges whose sources changed, and updates the publications;
6. removes the old snapshots that the retention of each resource no longer keeps, and then cleans up the aptly database;
7. waits until the webhooks of its changes, sent while it works if webhooks are configured, have been delivered.

Updates chain within a single execution: a mirror update that brings new packages can create a snapshot, that snapshot can generate a new merge, and that merge can update a publication.

Every command that can change something also accepts `--dry-run`, which reports what it would do without changing anything.

### Scheduled actions and the state file

Most actions follow schedules written in the configuration, such as "update this mirror every day at 06:00". Apothikarios keeps a state file that records, for each resource and each of its schedules, the last time the action succeeded. On each execution, an action runs if an occurrence of its schedule has come since that last success. An action that became due several times since then runs only once: a mirror that missed seven updates is updated once.

A scheduled action that has never succeeded, such as the update of a mirror that has just been added, waits until the first occurrence of its schedule after Apothikarios first saw it. A new mirror with an update schedule at 06:00 is therefore created at once, but only downloads its packages at 06:00.

Because actions only run when Apothikarios runs, how often it runs bounds how punctual they are: with executions every hour on the hour, a snapshot scheduled for 08:10 is taken at 09:00.

A failed action is not recorded as a success, so the next execution tries it again.

### One execution at a time

Each execution that can change aptly takes a lock, a file next to the state file. If another execution holds it, the new one does not wait: it is rejected. A scheduled execution rejected this way is not a failure, since the next one does whatever was pending; a manual one ends with an error. The operating system releases the lock when the process ends, even if it crashes, so a lock is never left behind.

### Failures

An execution does everything it can. When a step fails for a resource, for example because aptly rejects a package, Apothikarios stops working on that resource and on everything that depends on it, such as a merge that uses it as a source and the publications of that merge, and goes on with the others. If aptly does not answer at all, the execution is aborted.

## Snapshot names

Every snapshot that Apothikarios creates is named after the resource it belongs to, why it was created and when:

```text
<type>~<name>~snapshot~<origin>~<date>
```

- `<type>` is `mirror`, `local_repo`, `merge` or `publication`.
- `<name>` is the name of the resource in the configuration. For the merge that Apothikarios generates for a publication component, it is the publication followed by the component: `<publication>~<component>`.
- `<origin>` is `scheduled` when a snapshot schedule came due, `managed` when Apothikarios created it as part of its work, for example because a mirror brought new packages, and `custom` when you asked for it with `snapshot create`.
- `<date>` is the moment of creation, in UTC, as `YYYYMMDDHHMMSS`.

For example:

```text
mirror~nodejs~snapshot~scheduled~20261115071000
local_repo~internal~snapshot~managed~20261128093012
merge~combined~snapshot~managed~20261101060512
publication~nodejs~main~snapshot~managed~20261128061530
```

Since `~` separates the parts, no name that you choose in the configuration may contain it.

Apothikarios ignores the snapshots whose names do not follow this pattern, such as those created by hand with the aptly command: they do not count in the retention of any resource and are never removed. Snapshots are always ordered by the creation date that aptly records, not by the date in their name.

