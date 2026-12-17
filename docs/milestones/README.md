# Milestones

This directory records the milestones of Apothikarios, one milestone per file. Each milestone is a step of the implementation: it starts from the [requirements](../requirements/), which say what Apothikarios must do, and from the [design decisions](../decisions/), which say how it is built.

Each milestone has a goal, a scope, and acceptance criteria written as a checklist: a criterion is marked when it is met, and a milestone is finished only when all its criteria are marked.

## Index

Milestones are listed in the order in which they are carried out.

| Order | Milestone | Status |
| ----- | --------- | ------ |
| 1 | [CI and development environment setup](ci-and-development-environment.md) | Done |
| 2 | [Domain definition](domain.md) | Done |
| 3 | [aptly container environment](aptly-containers.md) | Done |
| 4 | [Schedules](schedules.md) | Done |
| 5 | [Configuration checks](configuration-checks.md) | Done |
| 6 | [Failures and dependencies](failures-and-dependencies.md) | Done |
| 7 | [GPG keys](gpg-keys.md) | Done |
| 8 | [Configuration schema](configuration-schema.md) | Done |
| 9 | [Schema publication](schema-publication.md) | Done |
| 10 | [Configuration infrastructure](configuration-infrastructure.md) | Done |
| 11 | [State file and lock](state-file-and-lock.md) | Done |
| 12 | [Reading .deb files](deb-files.md) | Done |
| 13 | [aptly API client](aptly-api-client.md) | Done |
| 14 | [Webhooks](webhooks.md) | Done |
| 15 | [systemd units](systemd-units.md) | Done |
| 16 | [Use cases](use-cases.md) | Done |
| 17 | [Command line](command-line.md) | Done |
| 18 | [Packaging](packaging.md) | Done |
| 19 | [Documentation](documentation.md) | Done |
| 20 | [Manual mirror update](manual-mirror-update.md) | Done |
| 21 | [Snapshots of removed resources](removed-resource-snapshots.md) | Done |
| 22 | [Shell completion](shell-completion.md) | Not started |

## Rules for every milestone

- `develop` is the default branch of the repository. Each milestone is developed on a branch of its own, which the developer creates. Claude works on that branch and commits and pushes often, so that the GitLab CI checks every step.
- The code is written for Go 1.27, the version of the `harbor.windmaker.net/limani/base_golang_1_27` image used in development, CI and production ([0013](../decisions/0013-code-structure-and-tests.md)).
- From the domain milestone on, all code carries logs and traces by default, using the developer's [`go-types`](https://git.windmaker.net/a-castellano/go-types) and [`go-services`](https://git.windmaker.net/a-castellano/go-services) libraries.
- Every operation that takes time is traced; a very simple function does not get a span of its own.
- On the branch of a milestone, Claude can add `rules:` to the GitLab CI pipeline so that only the jobs that the milestone needs run, and the pipeline gives its result sooner. Every job still runs on the other branches. Other conditions, such as building packages only for new versions, will be defined later.
- The developer provides the test data: test `.deb` packages, including duplicated, corrupt and broken ones, from a web resource, and the test repositories for functional tests, in the test images or as resources. Claude asks the developer for what each milestone needs as development reaches it. Test packages and mirrors that are needed are never added to this repository, so that it does not fill up with files: they are downloaded into a directory that Git ignores, every time the tests run, both locally and in the CI.
- Integration tests start from an aptly where nothing has been created: the test images come without aptly resources, and each test creates the ones it needs. Locally, the aptly container is recreated every time the integration tests run; in the CI, the services are new in every job.

---

_Milestones in this directory are defined by the developer and written down by an AI agent (Claude) from the developer's dictation. The acceptance criteria of the CI and aptly milestones, and the list of requirements of the domain milestone, were proposed by an AI agent (Claude) at the developer's request. The domain milestone was split into the schedules, configuration checks, failures and dependencies, and GPG keys milestones by an AI agent (Claude) at the developer's request, which also wrote their goals from their scope. Milestones 8, 10 to 18, 20 and 21 were written by an AI agent (Claude) at the developer's request, from the requirements and the decisions, and reviewed and approved by the developer. Milestone 22 was written by an AI agent (Claude) at the developer's request, from the requirements and the decisions. The recommendation of the schema line in the documentation, in the schema publication milestone, was written by an AI agent (Claude) at the developer's request. The rule on test data, its mention in the `.deb` files and aptly milestones, and the aptly repositories that a test image can come with, were written down by an AI agent (Claude) from the developer's words. The documentation milestone, and the rules on milestone branches and on the CI `rules:` of those branches, were written down by an AI agent (Claude) from the developer's words; the criteria and the manual location of the documentation milestone were proposed by an AI agent (Claude) and approved by the developer. The registry project of the aptly milestone images, `apothikariosdev`, was written down by an AI agent (Claude) from the developer's words, and the scope of that milestone was updated by an AI agent (Claude) at the developer's request to describe its three images and where their files are stored. The cases that the configuration checks report, what the configuration schema accepts where decision 0002 does not say it, and how the schema is published, were written down by an AI agent (Claude) from the developer's answers, and so were the rule on a clean aptly for integration tests, the aptly image without resources, and the developer's answers in the configuration infrastructure milestone (schema line of untagged builds, names with `~`, optional secret keyring, short example) in the state file and lock milestone (modes of what it creates) in the `.deb` files milestone (extension case, symbolic links, subdirectories that cannot be read) and in the aptly API client milestone (the username is not secret, first question about a task, no forced deletion of mirrors and local repos, retries of a database held by another process) in the webhooks milestone (`otelhttp` on the webhook client, `resource` of `execution.aborted`) in the systemd units milestone (units updated only with the configuration that the service names) in the use cases milestone (the reach of a dry run of `state maintain`, resources that differ from aptly, the reach of `local-repo sync` and `snapshot create`, no snapshot of an empty resource) and in the command line milestone (how the result is written, the default `APP_NAME`, the level of the records that are not results, how a command ends after creating a missing configuration file, the exit codes of other errors, the webhooks of a dry run) and in the packaging milestone (name, version and architectures of the package, the schema line of each version, the image of the installation test, the changelog) and in the documentation milestone (the files of the manual, complete configuration examples, the APT repository, what `AGENTS.md` and `CLAUDE.md` hold) and in the manual mirror update milestone (when and how the field test server runs the check, and its mirror), with their criteria. This index was written by an AI agent (Claude) at the developer's request, and the links to `go-types` and `go-services` were added by an AI agent (Claude) at the developer's request._
