# Requirements

The aim of this tool is to improve and automate the management of the repos and packages managed by [aptly](https://www.aptly.info/) itself.

In order to accomplish this objective, this tool will define an interface that reduces the complexity of aptly's daily usage and management by using simpler commands, and rely on scheduled automations over aptly itself.

## API usage

Apothikarios MUST interact with the aptly API instead of the aptly command directly.

Interacting with the API allows apothikarios to run remotely, and to be executed by a different user than the one running aptly. Also, as the API can handle asynchronous tasks, like long mirror updates, and the API itself facilitates following those tasks' status, the direct use of the aptly command is avoided.

## Local repos

Apothikarios MUST be able to create and manage local repos.

The repo settings, such as components and distributions, MUST be set when those repos are declared.

## Manage packages in local repos

Apothikarios MUST allow the user to manage packages in local repos. It MUST let the user add new packages, list them, and remove required packages. A package cannot be substituted: if the user wants to update the same package, the package has to be removed first and uploaded later.

---

_Documents in this directory are written by the developer and proofread by an AI agent (Claude)._
