# Requirements

The aim of this tool is to improve and automate the management of the repos and packages managed by [aptly](https://www.aptly.info/) itself.

In order to accomplish this objective, this tool will define an interface that reduces the complexity of aptly's daily usage and management by using simpler commands, and rely on scheduled automations over aptly itself.

## Concepts

### What a resource is

In this document and in the configuration files, a resource is anything that Apothikarios declares in its configuration and manages in aptly: local repos, mirrors, merges and publications. Snapshots are not resources (see Snapshots).

## Principles

### API usage

Apothikarios MUST interact with the aptly API instead of the aptly command directly.

Interacting with the API allows apothikarios to run remotely, and to be executed by a different user than the one running aptly. Also, as the API can handle asynchronous tasks, like long mirror updates, and the API itself facilitates following those tasks' status, the direct use of the aptly command is avoided.

### Configuration as the source of truth

#### Resources defined in configuration

All resources defined in config files MUST exist. If the user defines a new mirror, the next Apothikarios execution will create those resources, whether it is manual or scheduled.

Apothikarios MUST inform about what resources are created before a run.
Apothikarios MUST inform about what resources have been created after a run.

#### Resources missing from the configuration

If a repo, mirror or publication is not defined in the config files but remains in aptly's current resources, Apothikarios MUST mark it as a config warning. Apothikarios MAY ask to remove those missing resources or add them to the config files.

### aptly state

Apothikarios MUST be stateless; it won't track changes from previous executions or how many snapshots have been created or should exist.

## Configuration

### Configuration files location

Apothikarios MUST define a default config folder that can be changed using environment variables.

### Configuration files

Apothikarios config MUST be stored in one or more files. Those files MUST be inside the same configuration folder. Apothikarios will read all conf files; they will be separated in order to make the configuration more legible, if required.

Any duplication of content or conflict MUST be marked as an error and won't allow Apothikarios to start.

Apothikarios MUST mark as an error any unrecognized configuration parameter. Those errors won't allow Apothikarios to start.

All errors MUST be reported as legible text regarding where and what the configuration problem is.

Apothikarios SHALL NOT stop at the first reported error; it MUST report all the errors found.

Apothikarios MUST ignore comments in configuration files.

### What configuration files define

Those files MUST contain information about:

- the URL or socket path of the aptly API

Those files MAY contain information about:

- the auth credentials of the API, if required
- what local repos are declared
- what mirrors are managed
- the schedules that define how often mirrors are updated, if those schedules are defined
- the schedules that define how often snapshots are created for local repos and mirrors
- whether mirrors are snapshotted every time a mirror update comes with new packages, or those snapshots are scheduled
- whether local repos are snapshotted every time a new package is uploaded, or that snapshot is scheduled
- what merges are present and what snapshots are included in those merges
- whether those merges are updated every time a new snapshot is created, or that snapshot is scheduled. New merges can be set in the config file.
- what published repos are present from those previous merges
- for each published repo
  - what snapshots are included
  - what component published this repo itself
- for each mirror and local repo, how many snapshots should be kept
- for each mirror and local repo, the schedules for removing older and unused snapshots
- the schedule of how often Apothikarios is executed to manage snapshot and publication schedules

### Configuration check

Apothikarios must allow the user to check configuration issues.

Apothikarios must check the configuration before starting any action.

Inconsistency MUST NOT be allowed. For example, an impossible snapshot schedule, or a merge that requires a mirror that is not present in the configuration.

## Resources

### Local repos

Apothikarios MUST be able to create and manage local repos.

The repo settings, such as components and distributions, MUST be set when those repos are declared.

#### Manage packages in local repos

Apothikarios MUST allow the user to manage packages in local repos. It MUST let the user add new packages, list them, and remove required packages. A package cannot be substituted: if the user wants to update the same package, the package has to be removed first and uploaded later.

### Mirrors

TO DO

### Merges

TO DO

### Publications

TO DO

## Snapshots

Apothikarios MUST allow creating snapshots of mirrors and repos at any time.

Snapshots are not resources themselves; configuration files MUST define which resources have snapshots and their snapshot policy and retention.

A snapshot with a configured schedule MUST be created only when it differs from the previous snapshot of the same resource, for example because there are new packages. Apothikarios MUST allow the user to force the creation of a snapshot even when there is no difference.

When the config allows a snapshot to be removed, it will be removed if it is not published. An info message regarding that situation will be published.

## How Apothikarios is executed

Apothikarios is run through the `apothikarios` executable. The executable MUST allow the user to perform every operation listed in this section.

### Defining and modifying resources

The executable MUST allow the user to define and modify the same resources and settings that the configuration files allow, such as mirrors, snapshot schedules and publications. When the user defines or modifies a resource this way, Apothikarios MUST apply the change both to the configuration files and to aptly.

### Maintaining aptly's state

The `maintain-state` command MUST bring aptly to the state that the configuration defines: it creates everything that, according to the configuration, should exist.

`maintain-state` is meant to run frequently. On each execution, it MUST check both the configuration and the current state of aptly to find out whether something new has to be created. For example, a mirror has been updated and has new packages, and the configuration of that mirror says that snapshots are created every 12 hours: if a snapshot is due, `maintain-state` creates it.

Every scheduled execution MUST run `maintain-state`.

### Schedules

According to the configuration, Apothikarios MUST be executed regularly, as defined by its schedule. During that execution, Apothikarios will check the current snapshots and publications in order to find out whether there are new snapshots that must be created according to the snapshot policy of each resource, whether there are publications to be updated or changed, etc.

### Periodic execution

Apothikarios is intended to be run by a non-administrator user, from a systemd user timer (`systemd --user`).

The configuration MAY define how often Apothikarios is executed (see What configuration files define). Apothikarios MUST let the user choose between showing the timer configuration only, so that the user sets it up, and configuring the timer itself in the user's space.

If there is a timer that Apothikarios can configure and the configured frequency changes, for example from every hour to every two hours, the next execution MUST update that timer.

The systemd timer is an option, not an obligation: a user MAY run Apothikarios from a container, such as Docker, or from cron instead.

### Commands

Each command is followed, in brackets, by the sections of this document whose requirements it covers.

- `init`: prepares the configuration folder structure [Install process].
- `check`: checks the configuration and reports every issue found, including the resources present in aptly but missing from the configuration [Configuration check, Resources missing from the configuration].
- `repo`, `mirror`, `merge` and `publish`: define and modify each kind of resource, both in the configuration files and in aptly [Defining and modifying resources].
- `package add`, `package list` and `package remove`: manage the packages in a local repo [Manage packages in local repos].
- `snapshot create`: creates a snapshot of a mirror or a local repo at any time, even when nothing has changed [Snapshots].
- `maintain-state`: brings aptly to the state that the configuration defines; the scheduled executions run it, and it also creates the resources declared in the configuration but missing from aptly [Maintaining aptly's state, Resources defined in configuration].
- `timer`: shows the systemd user timer configuration, or configures the timer, as the user chooses [Periodic execution].

## Install process

Apothikarios MUST be installed as an executable following the Filesystem Hierarchy Standard (FHS). The Apothikarios executable MUST allow the user to prepare the configuration folder structure.

---

_Documents in this directory are written by the developer, and proofread and reorganized into sections by an AI agent (Claude). The "What a resource is" and "How Apothikarios is executed" sections, and the paragraph about scheduled snapshots in "Snapshots", were written down by an AI agent (Claude) from the developer's answers._
