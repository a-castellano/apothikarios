# Milestones

This directory records the milestones of Apothikarios, one milestone per file. Each milestone is a step of the implementation: it starts from the [requirements](../requirements/), which say what Apothikarios must do, and from the [design decisions](../decisions/), which say how it is built.

Each milestone has a goal, a scope, and acceptance criteria written as a checklist: a criterion is marked when it is met, and a milestone is finished only when all its criteria are marked.

## Index

Milestones are listed in the order in which they are carried out.

| Order | Milestone | Status |
| ----- | --------- | ------ |
| 1 | [CI and development environment setup](ci-and-development-environment.md) | Not started |
| 2 | [Domain definition](domain.md) | Not started |
| 3 | [Schedules](schedules.md) | Not started |
| 4 | [Configuration checks](configuration-checks.md) | Not started |
| 5 | [Failures and dependencies](failures-and-dependencies.md) | Not started |
| 6 | [GPG keys](gpg-keys.md) | Not started |
| 7 | Configuration schema | To be written |
| 8 | Configuration infrastructure | To be written |
| To be decided | [aptly container environment](aptly-containers.md) | Not started |

## Rules for every milestone

- The code is written for Go 1.27, the version of the `harbor.windmaker.net/limani/base_golang_1_27` image used in development, CI and production ([0013](../decisions/0013-code-structure-and-tests.md)).
- From the domain milestone on, all code carries logs and traces by default, using the developer's [`go-types`](https://git.windmaker.net/a-castellano/go-types) and [`go-services`](https://git.windmaker.net/a-castellano/go-services) libraries.
- Every operation that takes time is traced; a very simple function does not get a span of its own.

---

_Milestones in this directory are defined by the developer and written down by an AI agent (Claude) from the developer's dictation. The acceptance criteria of the CI and aptly milestones, and the list of requirements of the domain milestone, were proposed by an AI agent (Claude) at the developer's request. The domain milestone was split into the schedules, configuration checks, failures and dependencies, and GPG keys milestones by an AI agent (Claude) at the developer's request, which also wrote their goals from their scope. This index was written by an AI agent (Claude) at the developer's request, and the links to `go-types` and `go-services` were added by an AI agent (Claude) at the developer's request._
