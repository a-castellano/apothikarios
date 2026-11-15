# Requirements

The aim of this tool is to improve and automate the management of the repos and packages managed by [aptly](https://www.aptly.info/) itself.

In order to accomplish this objective, this tool will define an interface that reduces the complexity of aptly's daily usage and management by using simpler commands, and rely on scheduled automations over aptly itself.

## API usage

Apothikarios MUST interact with the aptly API instead of the aptly command directly.

Interacting with the API allows apothikarios to run remotely, and to be executed by a different user than the one running aptly. Also, as the API can handle asynchronous tasks, like long mirror updates, and the API itself facilitates following those tasks' status, the direct use of the aptly command is avoided.

## Configuration files

Apothikarios config MUST be stored in one or more files. Those files MUST be inside the same configuration folder. Apothikarios will read all conf files; they will be separated in order to make the configuration more legible, if required.

Any duplication of content or conflict MUST be marked as error and won't allow Apothikarios to start.

Apothikarios MUST mark as error any non recognized configuration parameter. Those errors won't allow Apothikarios to start.

All errors MUST be reported as legible text regargins about where and what the configuration problem is.

Apothikarios SHALL NOT stop at first error report, it must report all foun errors.

Apothikarios MUST ignore comments in configuration files.

## What configuration files define

Those files MUST contain information about:

- the URL or socket path of the aptly API

Those files MAY contain information about:

- the auth credentials of the API, if required
- what local repos are declared
- what mirrors are managed
- the schedules that define how often mirrors are updated, if those schedules are defined
- the schedules that define how often snapshots are created for local repos and mirrors
- whether mirrors are snapshotted every time a mirror update comes with new packages, or those snapshots are scheduled
- whether local packages are snapshotted every time a new package is uploaded, or that snapshot is scheduled
- what merges are present and what snapshots are included in those merges
- whether those merges are updated every time a new snapshot is created, or that snapshot is scheduled. New merges can be set in the config file.
- what published repos are present from those previous merges
- for each published repo
  - what snapshots are included
  - what component published this repo itself
- for each mirror and local repo, how many snapshots should be kept
- for each mirror and local repo, the schedules for removing older and unused snapshots

When the config allows a snapshot to be removed, it will be removed if it is not published. An info message regarding that situation will be published.

## Configuration check

Apothikarios must allow the user to check configuration issues.

Apothikarios must check the configuration before starting any action.

Inconsistency MUST NOT be allowed. For example, an impossible snapshot schedule, or a merge that requires a mirror that is not present in the configuration.

## Resources defined in configuration

All resources defined in config files MUST exist. If the user defines a new mirror, the next manual Apothikarios execution will create those resources.

A scheduled Apothikarios execution MUST NOT create new resources that are defined in config files but are not present in aptly.

Apothikarios MUST inform about what resources are created before a run.
Apothikarios MUST inform about what resources have been created before a run.

## Resources missing from the configuration

If some repo, mirror or publish is not defined in the config file but remains in aptly's current resources, Apothikarios MUST mark them as a config warning. Apothikarios MAY ask to remove those missing resources or add them to the config files.

## Configuration files location

Apothikarios MUST define a default config folder that could be changed using env variables.

## Local repos

Apothikarios MUST be able to create and manage local repos.

The repo settings, such as components and distributions, MUST be set when those repos are declared.

## Manage packages in local repos

Apothikarios MUST allow the user to manage packages in local repos. It MUST let the user add new packages, list them, and remove required packages. A package cannot be substituted: if the user wants to update the same package, the package has to be removed first and uploaded later.

## Snapshots

Apothikarios MUST allow creating snapshots of mirrors and repos at any time.

Snapshots are not resources themselves, configuration files MUST define which resources have snapshots and their snapshot policy and retention.

## aptly State

Apothikarios MUST be stateles, it won't track changes from previous executions or how many snapshots have been created or should existis.

## How Apothikarios is executed

TO Do

## How Apothikarios manage schedules

TO DO

## Install process

TO DO

---

_Documents in this directory are written by the developer, and proofread and reorganized into sections by an AI agent (Claude)._
