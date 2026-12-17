# Requirements

The aim of this tool is to improve and automate the management of the repos and packages managed by [aptly](https://www.aptly.info/) itself.

In order to accomplish this objective, this tool will define an interface that reduces the complexity of aptly's daily usage and management by using simpler commands, and rely on scheduled automations over aptly itself.

This document relies on aptly's own concepts, such as mirrors, local repos, snapshots, publications and components. The reader is expected to be familiar with them, both with the concepts and with how aptly works; the [aptly documentation](https://www.aptly.info/doc/overview/) explains them.

The key words MUST, MUST NOT, REQUIRED, SHALL, SHALL NOT, SHOULD, SHOULD NOT, RECOMMENDED, NOT RECOMMENDED, MAY and OPTIONAL in this document are to be interpreted as described in BCP 14 ([RFC 2119](https://www.rfc-editor.org/rfc/rfc2119), [RFC 8174](https://www.rfc-editor.org/rfc/rfc8174)) when, and only when, they appear in all capitals.

Each requirement is identified by `REQ-` followed by a number. An identifier never changes and is never reused: a new requirement takes the next free number, and a withdrawn requirement keeps its identifier and is marked as withdrawn.

## Concepts

### What a resource is

In this document and in the configuration file, a resource is anything that Apothikarios declares in its configuration and manages in aptly: local repos, mirrors, merges and publications. Snapshots are not resources (see [Snapshots](#snapshots)).

### Promotion

A component of a publication can be promoted from another component of the same publication: each time it is updated, it takes the snapshot that the other component had published until then. This way a component, such as `main`, only publishes snapshots that have already been published, and could be tested, in another one, such as `latest`. The rules are in [Publications](#publications).

## Principles

### API usage

`REQ-001` Apothikarios MUST interact with the aptly API instead of the aptly command directly.

Interacting with the API allows apothikarios to run remotely, and to be executed by a different user than the one running aptly. Also, as the API can handle asynchronous tasks, like long mirror updates, and the API itself facilitates following those tasks' status, the direct use of the aptly command is avoided.

`REQ-002` Apothikarios MUST manage a single aptly server.

`REQ-003` Apothikarios MUST require aptly 1.6.3 or later. Its development and these requirements take that version as their base.

### Connection security

`REQ-004` The user MAY reach the aptly API over `http://` or over `https://`: that choice is left to the user.

`REQ-005` Over `https://`, Apothikarios MUST trust the certificate authorities that the system trusts. A certificate signed by an internal CA is accepted when that CA is among the system's trusted certificates. Apothikarios MUST NOT allow disabling certificate verification: the certificate has to be valid, or accepted by the system.

`REQ-006` The API credentials MUST be stored in the configuration file. Connecting to secret managers such as Vault is out of scope for now.

`REQ-007` Apothikarios MUST NOT show the API credentials anywhere: not in logs, not in error messages, and not in webhooks.

## Configuration

### Configuration file location

`REQ-008` Apothikarios MUST define a default location for its configuration file, which can be changed using an environment variable.

### Configuration file

`REQ-009` Apothikarios configuration MUST be stored in a single file. Logs and telemetry are not part of that configuration: they are configured through environment variables.

`REQ-010` Any duplication of content or conflict MUST be marked as an error and MUST NOT allow Apothikarios to start.

`REQ-011` Apothikarios MUST mark as an error any unrecognized configuration parameter. Those errors MUST NOT allow Apothikarios to start.

`REQ-012` Apothikarios MUST use a JSON Schema to validate the configuration syntax. The schema URL MUST be provided in order to make it easier for users to write configuration files. As the file is checked using the schema, semantic checks become easier to perform and maintain.

`REQ-013` All errors MUST be reported as legible text regarding where and what the configuration problem is.

`REQ-014` Apothikarios SHALL NOT stop at the first reported error; it MUST report all the errors found.

`REQ-015` Apothikarios MUST ignore comments in the configuration file.

`REQ-016` Every resource MAY have a comment field in the configuration. The comment belongs only to Apothikarios: it is not sent to aptly, and changing it is not a discrepancy (see [Resources that differ from the configuration](#resources-that-differ-from-the-configuration)).

### What the configuration file defines

`REQ-017` The configuration file MUST contain the URL or socket path of the aptly API.

`REQ-018` The configuration file MAY contain information about:

- the auth credentials of the API, if required
- the location of the state file, if it is not the default one
- what local repos are declared, the directory linked to each one, and whether it always synchronizes one to one
- what mirrors are managed, and for each one whether its signatures are verified
- the schedules that define how often mirrors are updated, if those schedules are defined
- the schedules that define how often snapshots are created for local repos and mirrors
- whether mirrors are snapshotted every time a mirror update comes with new packages, or those snapshots are scheduled
- whether local repos are snapshotted every time a new package is uploaded, or that snapshot is scheduled
- what merges are present and which mirrors and/or local repos are included in those merges
- whether those merges are updated every time a new snapshot of one of their sources is created. New merges can be set in the configuration file.
- for each merge, whether it uses aptly's `latest` or `no-remove` merge option
- wherever a mirror is used, as a publication component or as a merge source, and wherever a local repo is used as a merge source, which of its snapshots are used: the latest one, its N most recent, or an explicit list; and, for a publication component, whether aptly's `latest` or `no-remove` option is used to combine them
- extraordinary merges, each built from specific snapshots of every source of a merge
- the GPG signing keys, each with the location of its passphrase file on the aptly server if it has one, and its keyrings if they are not the default ones
- the GPG public keys used to verify mirrored repositories, and whether keys in aptly that are missing from the configuration are reported
- what published repos are present
- for each published repo
  - its prefix and distribution
  - its aptly components and, for each one, its origin (mirror, local repo or merge)
  - whether it is updated each time an origin gets a new snapshot, or on a schedule
  - for each component, the specific snapshot it is pinned to, if any
  - for each component, the component of the same publication it is promoted from, if any
  - the GPG key it is signed with, or that it is not signed
- for each mirror and local repo, its retention: how many snapshots are kept, how old they can be, or both
- for each mirror and local repo, the schedules for removing older and unused snapshots
- for each merge, its retention policy, separate from that of mirrors and local repos
- the schedule of how often Apothikarios is executed to manage snapshot and publication schedules
- the webhooks, how many times a failed webhook is retried, and whether a webhook is sent when an execution fails
- for each resource, an optional comment

### GPG signing keys

`REQ-019` The GPG keys for signing publications MUST already be on the aptly server: providing them is the responsibility of the aptly deployment, and Apothikarios only uses them. The configuration MAY define one or more of those keys. Each key is given by its key ID and, if it has a passphrase, by the path of its passphrase file on the aptly server. When the key is not in the default keyring of the aptly server, the configuration MUST also give the keyring that holds it, and MAY give the secret keyring.

`REQ-020` The configuration MUST NOT contain passphrases, because aptly itself considers sending them in a request insecure. Apothikarios only needs to know where the passphrase file is, so that aptly can sign without Apothikarios ever seeing its content. Protecting that file is the responsibility of the aptly deployment, not of Apothikarios.

### GPG verification keys

`REQ-021` The configuration MAY define the GPG public keys that aptly uses to verify the signatures of mirrored repositories. These keys are global: they are defined once for all mirrors, not per mirror.

`REQ-022` Each key MAY be given either as the ASCII-armored public key itself, or as one or more key IDs together with the keyserver to download them from.

`REQ-023` Apothikarios MUST add those keys to aptly through its API, so that a mirror that needs a key never forces the user to add it on the aptly server by hand.

`REQ-024` Apothikarios MUST NOT remove verification keys from aptly on its own, because aptly cannot tell which mirrors still need a key. A key that is in aptly but not in the configuration is handled like a resource missing from the configuration: `state check` MUST warn about it, and the user decides whether to remove it (see [Resources missing from the configuration](#resources-missing-from-the-configuration)).

`REQ-025` Apothikarios MUST allow the user to ignore those warnings: the configuration can say that verification keys present in aptly but missing from the configuration are not reported when `state check` runs.

### Configuration check

`REQ-026` Apothikarios MUST allow the user to check configuration issues.

`REQ-027` Apothikarios MUST check the configuration before starting any action.

`REQ-028` Inconsistency MUST NOT be allowed. For example, an impossible snapshot schedule, or a merge that requires a mirror that is not present in the configuration.

`REQ-029` The configuration is checked by the `config check` command. Every other command MUST run `config check` internally before doing anything else.

`REQ-030` The `state check` command MUST check the communication with aptly. Some problems only show up there: for example, a configuration without the credentials that the aptly API requires passes the configuration check, but fails in `state check`, and also in `state maintain`.

## Configuration as the source of truth

### Resources defined in configuration

`REQ-031` All resources defined in the configuration file MUST exist. If the user defines a new mirror, the next Apothikarios execution MUST create those resources, whether it is manual or scheduled.

`REQ-032` Apothikarios MUST inform about what resources are created before a run.
Apothikarios MUST inform about what resources have been created after a run.

### Resources that differ from the configuration

`REQ-033` If a resource exists both in the configuration and in aptly, but with different settings, Apothikarios MUST report the discrepancy as an error. For example, mirrors cannot be modified: if the URL of an existing mirror is changed in the configuration, the configuration no longer matches aptly, and that is an error.

Changing the snapshot that a publication publishes is not a discrepancy, whether a component is pinned, promoted or follows a new snapshot of its origin: that is how publications are updated (see [Publications](#publications)).

### Resources missing from the configuration

`REQ-034` If a repo, mirror or publication is not defined in the configuration file but remains in aptly's current resources, Apothikarios MUST mark it as a config warning. Apothikarios MAY ask to remove those missing resources or add them to the configuration file.

`REQ-107` When the user accepts removing a mirror or a local repo that is missing from the configuration, Apothikarios MUST first remove the snapshots that it created for that resource, since aptly refuses to remove a mirror or a local repo that still has snapshots, and then the resource itself. That includes the snapshots that the snapshots of a merge were made from, which aptly only removes when forced: a snapshot of a merge keeps its packages without them. In the same way, when the user accepts removing a publication that is missing from the configuration, Apothikarios MUST also remove the snapshots that it generated for its components. A merge that is missing from the configuration leaves its snapshots in aptly: Apothikarios MUST report them like a missing resource, and remove them when the user accepts it. aptly refuses to remove a snapshot that a publication still publishes, so such a snapshot, and the resource it belongs to, stay in aptly.

## State file

`REQ-035` Apothikarios MUST keep a state file. For each resource, the state file records the last successful execution of each of its scheduled actions, such as a mirror update, a snapshot, a cleaning or a publication update, so that an execution knows which scheduled actions have become due since then. It also records the last execution of Apothikarios as a whole, only as information.

`REQ-036` The configuration MAY define where the state file is. If it does not, Apothikarios MUST keep it in the standard location for the user that runs it: under `/var/lib/apothikarios/` for root, and under `$XDG_STATE_HOME/apothikarios/`, which is `~/.local/state/apothikarios/` by default, for any other user, as the XDG Base Directory Specification says. When a resource is removed from the configuration, its entries in the state file MUST be removed too.

Apart from that, Apothikarios won't track how many snapshots have been created or should exist: that is read from aptly.

## Resources

### Local repos

`REQ-037` Apothikarios MUST allow the user to create and delete local repos. Local repos cannot be modified, not even renamed: renaming one would mean deleting it and creating another, which loses its packages unless aptly still keeps them, for example in a snapshot. Packages are added to and removed from local repos as described in [Manage packages in local repos](#manage-packages-in-local-repos).

The aptly components and the distribution under which a local repo is published, such as `main` or `contrib`, are not defined here: they are defined in [Publications](#publications).

When a local repo is a source of a merge, the merge can choose which of its snapshots it uses, as described in [Choosing which snapshots are used](#choosing-which-snapshots-are-used).

#### Manage packages in local repos

`REQ-038` Each local repo is linked to a directory, which the configuration declares. The directory MUST be in a location that Apothikarios can reach, because Apothikarios uploads the packages through the aptly API, which cannot use files that are already on the aptly server. Apothikarios MUST check every package in that directory and in its subdirectories, at any depth, and add to the local repo those that it does not have yet. As with any other resource, packages placed in the directory are added in the next `state maintain` execution. Adding `.changes` files is out of scope for the first version.

Only `.deb` files in the directory are handled. Source packages and any other kind of file are out of scope for the first version.

`REQ-039` If a package is in the local repo but no longer in its directory, Apothikarios MUST warn about it, and MUST NOT remove it unless a one-to-one synchronization applies (see below).

`REQ-040` Apothikarios MUST allow the user to force a one-to-one synchronization, in which the directory rules: the packages in the local repo that are not in the directory are removed. To remove a package, the user deletes it from the directory and forces that synchronization. The configuration MAY also set a local repo to always synchronize one to one, so that every execution applies it.

`REQ-041` A package MUST NOT be substituted: if the user wants to update the same package, the package has to be removed first and uploaded later. If the directory holds a package with the same name, version and architecture as one in the local repo but with different content, aptly rejects it, and Apothikarios MUST report it as an error.

`REQ-042` Apothikarios MUST let the user list the packages of a local repo.

`REQ-043` When a local repo is configured to be snapshotted every time new packages are uploaded, each synchronization MUST create a single snapshot, whether it added one package or seven.

### Mirrors

`REQ-044` Apothikarios MUST allow the user to define which mirrors aptly MUST maintain. It MUST let the user define a schedule for how often a mirror is updated.

For each mirror, the configuration declares its archive URL, its distribution, its components, its architectures, and whether source packages are downloaded. Package filters, and the download of `udeb` packages, installer files and AppStream metadata, are out of scope for the first version.

`REQ-045` Apothikarios MUST also let the user specify whether a new snapshot is generated after each update that brings new packages, or the schedule for the mirror's snapshots when there are new packages.

`REQ-046` A new snapshot MUST be generated only if its packages differ from those of the previous snapshot, or if there are no snapshots yet. A user MAY force a new snapshot at any time (see [Snapshots](#snapshots)).

`REQ-047` The signatures of a mirror are verified with the keys defined in [GPG verification keys](#gpg-verification-keys). A mirror MAY be configured not to verify signatures.

`REQ-048` Mirrors cannot be modified. If the configuration of an existing mirror changes, Apothikarios MUST report it as an error (see [Resources that differ from the configuration](#resources-that-differ-from-the-configuration)).

`REQ-105` Apothikarios MUST allow the user to update a mirror defined in the configuration at any time, outside its update schedule. If the mirror does not exist in aptly yet, Apothikarios MUST create it first. Such an update is a successful update like a scheduled one, so it is recorded in the [State file](#state-file) as the last successful update of the mirror: an update that was already due is not repeated by the next execution, and the schedule goes on from its next occurrence.

`REQ-106` When a mirror is updated by a command, Apothikarios MUST also update the resources that depend on it, as the configuration says: a new snapshot of the mirror, if it is snapshotted every time an update brings new packages; the merges that are regenerated on each new snapshot of one of their sources; and the publications that are updated each time one of their origins gets a new snapshot. A merge or a publication of that chain that does not exist in aptly yet MUST be created once its origins have a snapshot. A snapshot or a publication on a schedule waits for its schedule, and nothing else is done: the scheduled actions of other resources wait for the next `state maintain` execution.

#### Choosing which snapshots are used

When aptly updates a mirror, it replaces the mirror's package list with the one of the original repository: packages removed upstream disappear from the mirror, and only older snapshots of the mirror still hold them.

`REQ-049` Wherever a mirror is used, as the origin of a publication component or as a source of a merge, the configuration MUST let the user choose, at that point, which snapshots of the mirror are used: the latest one, which is the default, its N most recent snapshots, or an explicit list of snapshots. For simplicity, the same choice MUST be available for a local repo used as a source of a merge. As the origin of a publication component, a local repo always uses its latest snapshot: removing old packages from a local repo is always the explicit choice of the user.

`REQ-050` When several snapshots of a mirror are used, Apothikarios MUST combine them from the oldest to the newest. With aptly's default rule, the newest package wins when two snapshots contain one with the same name and architecture, so the result is the current state of the mirror plus the packages that the original repository has removed. For a publication component, the user MAY configure aptly's `latest` or `no-remove` option instead of the default rule; inside a merge, the merge's own option applies to all its sources (see [Merges](#merges)).

`REQ-051` With the N most recent snapshots, the set changes each time the mirror gets a new snapshot, and the merges and publications that use it are updated as usual. With an explicit list, the set is fixed and does not change when the mirror is updated; the user can list the existing snapshots beforehand (see [Inspecting resources](#inspecting-resources)). If the list names a snapshot that does not exist, Apothikarios MUST report it as an error.

`REQ-052` When a publication component uses several snapshots of a mirror, Apothikarios MUST merge them into a new snapshot and publish that snapshot, since aptly publishes one snapshot per component. Once that snapshot is no longer published, it MUST be removed like any other unused snapshot.

`REQ-053` The retention of a mirror or a local repo MUST keep at least as many snapshots as the largest N that uses it. A configuration where it keeps fewer is inconsistent (see [Configuration check](#configuration-check)).

### Merges

`REQ-054` Apothikarios MUST allow the user to define merges, if required. A merge combines several local repos or mirrors, which are its sources, as the configuration declares them. The configuration does not name specific snapshots: each merge is built from the latest snapshot of each of its sources, unless a source uses several snapshots or a fixed list (see [Choosing which snapshots are used](#choosing-which-snapshots-are-used)). In that case, those snapshots take the source's place in the order of the sources.

`REQ-055` The sources of a merge are ordered. Apothikarios MUST merge them in the order that the configuration gives, the same way aptly does: aptly merges the sources from left to right, and when two of them contain a package with the same name and architecture, the package from the later source wins.

`REQ-056` Apothikarios MUST let the user configure, for each merge, the two aptly options that change that rule: `latest`, which keeps the highest version of each package whatever its source, and `no-remove`, which keeps every version of the packages that clash. aptly does not allow using both in the same merge.

`REQ-057` As with snapshots, Apothikarios MUST let the user specify whether a new merge is generated each time a new snapshot of one of its sources is created, whether that snapshot was created after an update or by a schedule. If the user configures it, Apothikarios MUST generate that new merge.

`REQ-058` As with snapshots, the user MUST be able to configure a retention for each merge.

`REQ-059` As an extraordinary operation, Apothikarios MUST allow the user to generate a merge from specific snapshots of its sources, for example to replace a merge that contains a faulty package. In that case, the user MUST specify a snapshot for every source of the merge. The user MUST be able to request an extraordinary merge by declaring it in the configuration.

### Publications

`REQ-060` Apothikarios MUST allow the user to define which publications are managed and their origin (mirror, local repo or merge).

`REQ-061` Each publication MUST define its prefix and its distribution, which together identify it in aptly. The prefix can be the root.

`REQ-062` A publication MAY have several aptly components, such as `main` and `contrib`. Each component has its own origin, and everything that this section says about the origin, pins and promotion applies to each component separately. For example, one component of a publication can be pinned while another one follows its origin.

`REQ-063` Publications are signed by default: unless a publication is configured not to be signed, it MUST name one of the GPG keys defined in the configuration (see [GPG signing keys](#gpg-signing-keys)).

`REQ-064` Apothikarios MUST always publish snapshots, even when the origin is a local repo, which aptly could publish directly. Unless a component is pinned or promoted, or its origin is a mirror that uses several snapshots (see [Choosing which snapshots are used](#choosing-which-snapshots-are-used)), it publishes the latest snapshot of its origin.

`REQ-065` Apothikarios MUST let the user choose, for each publication, whether it is updated each time its origin gets a new snapshot, or on a schedule, for example weekly. In the first case, updates chain: a mirror is updated, a new snapshot of it is created, that snapshot generates a new merge, and the new merge updates the publication of that merge. All the components of a publication share its update trigger: a different schedule needs a separate publication whose components have the same origins.

`REQ-066` Apothikarios MUST allow the user to pin a publication to a specific snapshot in the configuration. A pinned publication MUST always publish that snapshot: Apothikarios MUST NOT switch it to another one, even though new merges of its origin keep being generated as usual.

`REQ-067` Apothikarios MUST allow a component of a publication to be promoted from another component of the same publication. When a promoted component is updated, it takes the snapshot that the other component has published at that moment. If both are updated at the same time, the promoted one goes first, so that it takes what the other had before its own update; since they belong to the same publication, Apothikarios switches both in a single operation. Promotions MAY be chained inside a publication, as long as they do not loop. For example, a `main` component promoted from a `latest` component receives, each time `latest` changes, what `latest` had published until then, so it only ever publishes snapshots that have already been published, and could be tested, in `latest`. A promoted component cannot be pinned: it always follows the component it is promoted from, so pinning it is an inconsistency (see [Configuration check](#configuration-check)). Clients choose the stage they want through the component in their APT sources.

## Snapshots

`REQ-068` Apothikarios MUST allow creating snapshots of mirrors and repos at any time.

`REQ-069` Snapshots are not resources themselves; the configuration file MUST define which resources have snapshots and their snapshot policy and retention.

`REQ-070` A snapshot with a configured schedule MUST be created only when it differs from the previous snapshot of the same resource, for example because there are new packages. Apothikarios MUST allow the user to force the creation of a snapshot even when there is no difference.

`REQ-071` When the config allows a snapshot to be removed, it MUST be removed if it is not published. An info message regarding that situation MUST be logged.

`REQ-072` A snapshot MUST NOT be removed while a published merge depends on it.

`REQ-073` If aptly does not allow a snapshot to be removed, for example because other snapshots use it as a source, Apothikarios MUST NOT remove it, not even by forcing the removal.

### Retention

The retention of a resource says which of its snapshots are kept when a cleaning removes the older ones. It applies to mirrors, local repos and merges.

`REQ-074` The configuration MUST let the user define the retention of each resource by number of snapshots, by age, or by both. With both, a snapshot is kept if it is among the most recent ones or if it is younger than the given age.

`REQ-075` Snapshots MUST be ordered by their creation date, as aptly records it, and not by their name.

`REQ-076` The snapshots that cannot be removed, because they are published, a published merge depends on them, or aptly does not allow it, MUST count within the number of snapshots that the retention keeps.

`REQ-077` There is no default retention: a resource without a configured retention MUST keep all its snapshots.

### Cleaning schedules

`REQ-078` The configuration defines cleaning schedules, which say when the older and unused snapshots of each resource are removed (see [What the configuration file defines](#what-the-configuration-file-defines)). Snapshots created by hand count for the retention of their resource like any other, so a scheduled cleaning can remove them. Each time Apothikarios cleans any resource defined in the configuration, it MUST then run an aptly database cleanup, which removes the packages that nothing references any more and frees their disk space.

`REQ-079` A cleaning schedule is optional. If a resource has none, every execution of `state maintain` MUST clean it whenever its retention says that some of its snapshots can be removed.

## Webhooks

`REQ-080` Apothikarios MUST allow the user to configure webhooks in the configuration file. Webhooks are global: Apothikarios MUST send every webhook for each change it makes, such as a mirror update, a new snapshot, a new merge or a new publication, with all the information that it has about that change. The receiver decides what to do with that information.

The information available depends on what the configuration makes Apothikarios do. For example, if a mirror is updated and its configuration does not ask for a snapshot after each update, the webhook can only say that the mirror has been updated. If a snapshot is generated, the webhook can also say which packages differ from the previous snapshot.

`REQ-081` If the user configures it, Apothikarios MUST also send a webhook when an execution fails.

`REQ-082` If a webhook cannot be delivered, Apothikarios MUST retry it as many times as the configuration says. If every attempt fails, Apothikarios MUST log the failure, and nothing else is done about it.

Signing webhooks is out of scope for now.

## How Apothikarios is executed

`REQ-083` Apothikarios is run through the `apothikarios` executable. The executable MUST allow the user to perform every operation listed in this section.

### Maintaining aptly's state

`REQ-084` The `state maintain` command MUST bring aptly to the state that the configuration defines: it creates everything that, according to the configuration, should exist, and runs every scheduled action that is due (see [Schedules](#schedules)).

`REQ-085` `state maintain` is meant to run frequently. On each execution, it MUST check both the configuration and the current state of aptly to find out whether something new has to be created. For example, a mirror has been updated and has new packages, and the configuration of that mirror says that snapshots are created every 12 hours: if a snapshot is due, `state maintain` creates it.

`REQ-086` Every scheduled execution MUST run `state maintain`.

### Schedules

`REQ-087` According to the configuration, Apothikarios MUST be executed regularly, as defined by its schedule. During that execution, Apothikarios MUST check the current snapshots and publications in order to find out whether there are new snapshots that must be created according to the snapshot policy of each resource, whether there are publications to be updated or changed, etc.

`REQ-088` Each execution MUST run every scheduled action that has become due since its last successful execution recorded in the [State file](#state-file). For example, if mirrors are updated at 12:00, their last successful update was at 11:00 and it is now 12:30, the execution runs those updates. Since only the last successful execution of each action is known, an action that became due several times since then runs only once: if a mirror should have been updated seven times since its last successful update, it is updated once. A scheduled action with no successful execution recorded yet, such as one of a newly created mirror, does not run until the first occurrence of its schedule.

### Periodic execution

`REQ-089` Apothikarios MAY be run by a non-administrator user, from a systemd user timer (`systemd --user`).

`REQ-090` The configuration MAY define how often Apothikarios is executed (see [What the configuration file defines](#what-the-configuration-file-defines)). Apothikarios MUST let the user choose between showing the timer configuration only, so that the user sets it up, and configuring the timer itself in the user's space.

`REQ-091` If there is a timer that Apothikarios can configure and the configured frequency changes, for example from every hour to every two hours, the next execution MUST update that timer.

`REQ-092` The systemd timer is an option, not an obligation: a user MAY run Apothikarios from a container, such as Docker, or from cron instead.

The systemd configuration avoids overlapping executions: systemd does not start a new execution while the previous one is still running. Whatever an execution misses is done by the next one that the timer starts (see [Schedules](#schedules)).

### Concurrent executions

`REQ-093` Apothikarios MUST check whether another execution of it is running. If one is, the operations that change aptly MUST NOT be carried out: Apothikarios rejects them and does not wait for the other execution to finish.

`REQ-094` To know whether another execution is running, Apothikarios MUST create a lock in the directory of the [State file](#state-file) while it runs. Since the lock does not depend on how Apothikarios is launched, it also protects executions started from cron, from a container or by hand.

`REQ-095` Apothikarios MUST release the lock when it finishes, also when it fails. The lock MUST be released by the operating system if Apothikarios stops without releasing it, so that no lock is ever left behind.

`REQ-096` `state check` MUST report whether the lock is held and, if it is, which execution holds it.

`REQ-097` A scheduled execution rejected because of the lock is not a failure: Apothikarios MUST log it as a warning, and the next execution does whatever was pending (see [Schedules](#schedules)).

### Failures

`REQ-098` An execution MUST do everything it can. If a step fails, for example a merge after its snapshot has been created, Apothikarios MUST stop only the work on that resource, leave it in aptly as it is at that moment, and go on with every other resource. For example, if aptly rejects a package from the directory of a local repo, that local repo is not updated, but the other resources are. Whatever depends on a failed resource MUST NOT be updated in that execution either: a merge with a failed source is not generated, and neither are the publications that come from it. Every error MUST be logged and, if configured, sent as a webhook (see [Webhooks](#webhooks)).

`REQ-099` Apothikarios MUST tell apart aptly refusing or failing an operation from aptly not being available. When aptly answers, but refuses an operation or an asynchronous task ends in `FAILED`, that is a failed step like any other, and Apothikarios goes on with the next one. When aptly cannot be relied on, because it does not respond at any point of the execution, Apothikarios MUST abort the whole execution.

`REQ-100` A scheduled action that fails MUST NOT update its last successful execution in the [State file](#state-file), so that the next execution tries it again. The actions that succeed in the same execution are recorded as usual.

### Inspecting resources

`REQ-101` The executable MUST let the user list resources and inspect each one, for example with a `list` command and an `inspect` command for each kind of resource, which show information such as the snapshots of a mirror or what a publication publishes. That information MUST be read from aptly, not from the state file.

`REQ-102` When inspecting a publication, including its promoted components, Apothikarios MUST be able to show its current state as a fragment of the configuration, with each component pinned to the snapshot that it publishes. The configuration does not store that state: the user copies it into the configuration when needed. For example, if something goes wrong in a `latest` component and is not going to be fixed soon, the user can copy the current state of `main` into a component of its own, such as `safepoint`, pinned to that snapshot, without stopping the promotions.

### Dry runs

`REQ-103` Apothikarios MUST allow dry runs: an execution that reports what it would do, without changing aptly or the configuration.

### Commands

Each command is followed, in parentheses, by links to the sections of this document whose requirements it covers.

- `config init`: creates the configuration file ([Install process](#install-process)).
- `config check`: checks the configuration and reports every issue found; every other command runs it first ([Configuration check](#configuration-check)).
- `state check`: checks the communication with aptly and compares aptly with the configuration, reporting the resources that differ from it or are missing from it and the listed mirror snapshots that do not exist, warns about verification keys in aptly that are missing from the configuration, and reports whether the lock is held and by which execution ([Configuration check](#configuration-check), [Resources that differ from the configuration](#resources-that-differ-from-the-configuration), [Resources missing from the configuration](#resources-missing-from-the-configuration), [Concurrent executions](#concurrent-executions), [GPG verification keys](#gpg-verification-keys)).
- `mirror list`, `local-repo list`, `merge list` and `publication list`: list the resources of each kind, read from aptly ([Inspecting resources](#inspecting-resources)).
- `mirror inspect`, `local-repo inspect`, `merge inspect` and `publication inspect`: show the information of a resource, read from aptly; `publication inspect` also shows the state of the publication as a fragment of the configuration ([Inspecting resources](#inspecting-resources)).
- `local-repo packages`: lists the packages of a local repo ([Manage packages in local repos](#manage-packages-in-local-repos)).
- `local-repo sync`: forces a one-to-one synchronization of a local repo with its directory, removing from the repo the packages that are no longer in the directory ([Manage packages in local repos](#manage-packages-in-local-repos)).
- `snapshot create`: creates a snapshot of a mirror or a local repo at any time, even when nothing has changed ([Snapshots](#snapshots)).
- `mirror update`: updates a mirror of the configuration at any time, outside its schedule, creating it first if aptly does not have it, and then updates what depends on it as the configuration says ([Mirrors](#mirrors)).
- `state maintain`: brings aptly to the state that the configuration defines; the scheduled executions run it, and it also creates the resources declared in the configuration but missing from aptly ([Maintaining aptly's state](#maintaining-aptlys-state), [Resources defined in configuration](#resources-defined-in-configuration)).
- `timer show` and `timer install`: show the systemd user timer configuration, or configure the timer, as the user chooses ([Periodic execution](#periodic-execution)).

## Install process

`REQ-104` Apothikarios MUST be installed as an executable following the Filesystem Hierarchy Standard (FHS). The Apothikarios executable MUST allow the user to create the configuration file.

`REQ-108` When Apothikarios is installed, its shell completion MUST be installed for the whole system, for bash, zsh and fish. The completion scripts MUST be generated when the package is built, and installed as files of the package. No command of Apothikarios prints them.

`REQ-109` The shell completion MUST complete the commands, their options and the names of the resources that the configuration declares, such as the mirrors in `mirror update`. When the configuration cannot be read or is not valid, the completion MUST NOT suggest any resource name and MUST NOT show any error; commands and options are still completed.

---

_Documents in this directory are written by the developer, and proofread and reorganized into sections by an AI agent (Claude), who also added the requirement identifiers, renamed the commands and removed the requirements on defining resources from the executable and on masking the timer at the developer's request, and wrote the two paragraphs on keywords and identifiers in the introduction. The last paragraph of the introduction, the "What a resource is", "Promotion", "How Apothikarios is executed" and "Merges" sections, every paragraph of "Publications" but the first, the first paragraph of "Local repos", every paragraph of "Manage packages in local repos" but the one about substitution, the second, the third, the fifth and the sixth paragraphs of "Mirrors", the paragraphs about single server and minimum version in "API usage", the last paragraph of "Configuration check" and of "Schedules", the sentence about logs and telemetry in "Configuration file", the paragraphs about scheduled snapshots and snapshot removal in "Snapshots", and the "Connection security", "Resources that differ from the configuration", "State file", "GPG signing keys", "GPG verification keys", "Retention", "Cleaning schedules", "Choosing which snapshots are used", "Webhooks", "Failures", "Concurrent executions", "Inspecting resources" and "Dry runs" sections, and the sentence about `.deb` files in "Manage packages in local repos", were written down by an AI agent (Claude) from the developer's answers, and so was the change of `REQ-019` that makes the secret keyring optional. The last two paragraphs of "Mirrors", on updating a mirror by a command, the `mirror update` line of "Commands", and `REQ-107` in "Resources missing from the configuration", on the snapshots of a removed resource, were written down by an AI agent (Claude) from the developer's dictation and answers, and so were `REQ-108` and `REQ-109` in "Install process", on the shell completion._
