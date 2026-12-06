# Documentation

- Order: 19
- Status: Not started

> PENDING: written by an AI agent (Claude) from the developer's words, with acceptance criteria and a manual location proposed by an AI agent (Claude), to be reviewed by the developer.

## Goal

Document Apothikarios for the people who install and use it, and for the AI agents that use it or work on its code, and make the README introduce the tool and lead to that documentation.

## Scope

- The documentation is written as the milestones are carried out: each milestone adds what it brings. This milestone comes last in order because it completes and reviews the whole documentation once everything is implemented.
- A complete manual in `docs/`, written for people and readable from top to bottom: installation, usage, configuration with examples, and the commands with examples. It covers everything a user needs: where the files are installed and stored ([0006](../decisions/0006-locations.md)), every kind of resource of the configuration ([0002](../decisions/0002-configuration-schema.md)), the schedules ([0003](../decisions/0003-schedule-syntax.md)), the schema line that editors use, which the documentation recommends ([0004](../decisions/0004-configuration-validation-with-json-schema.md), [schema publication](schema-publication.md)), the commands, their options, their output and their exit codes ([0008](../decisions/0008-command-line-interface.md)), the systemd timer ([0009](../decisions/0009-systemd-integration.md)) and the webhooks ([0010](../decisions/0010-webhooks.md)).

> PENDING: Claude proposes `docs/manual/` for the manual, next to `docs/requirements/`, `docs/decisions/` and `docs/milestones/`.

- Documentation for AI agents, in two parts:
  - A reference for an agent that uses Apothikarios: how the configuration is written and checked against its schema, the commands, `--output json`, `--dry-run` to see what a command would do, and the exit codes. It is part of the manual.
  - An `AGENTS.md` file at the root of the repository, for an agent that works on the code: the structure of the code, how the tests run in the development container, and the conventions of the project. The conventions are written there only once: `CLAUDE.md` keeps what is specific to Claude and refers to `AGENTS.md` for everything else.
- The README of the repository: an introduction to what Apothikarios is and how it works, then links to the usage documentation, and then development notes with links to the [requirements](../requirements/), the [design decisions](../decisions/) and the [milestones](README.md).

## Acceptance criteria

- [ ] The manual covers installation, every kind of resource of the configuration with examples, every command and option with examples, the systemd timer and the webhooks.
- [ ] A test validates every configuration example of the manual against the embedded schema, and checks that it passes the semantic checks of the configuration.
- [ ] The manual can be read from top to bottom: every concept is explained before the sections that use it.
- [ ] The reference for AI agents documents the commands, `--output json`, `--dry-run`, the exit codes and how to check a configuration.
- [ ] `AGENTS.md` describes the structure of the code, how the tests run in the development container and the conventions of the project.
- [ ] `CLAUDE.md` refers to `AGENTS.md` for everything that is not specific to Claude, and no convention is written in both files.
- [ ] The README introduces Apothikarios and how it works, links to the usage documentation first and then to the requirements, the decisions and the milestones.
- [ ] Every link between documents is relative and works on GitLab and on GitHub.
- [ ] Every document carries the note that states what an AI agent did to it.
