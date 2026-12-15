# Αποθηκάριος

[![pipeline status](https://git.windmaker.net/a-castellano/apothikarios/badges/main/pipeline.svg)](https://git.windmaker.net/a-castellano/apothikarios/-/commits/main) [![coverage report](https://git.windmaker.net/a-castellano/apothikarios/badges/main/coverage.svg)](https://git.windmaker.net/a-castellano/apothikarios/-/commits/main)

The development of this project (pipelines, issues, etc.) should be followed directly on the [actual repo site](https://git.windmaker.net/a-castellano/apothikarios) rather than on GitHub, which only hosts a mirror.

![The Go gopher in a lab coat stacking building blocks inside a vast warehouse of glass jars, each holding blocks under a clock and a date label, connected by brass pipes](docs/media/apothikarios.jpg)

Αποθηκάριος (apothikarios, Greek for "storekeeper") aims to be a utility for managing [aptly](https://www.aptly.info/) mirrors, local repos, snapshots and publications, with declarative config, update schedules, automatic publications and improved management of aptly resources.

## How it works

You describe in a single YAML file the mirrors, local repos, merges and publications that aptly must have, and how each one behaves: when a mirror is updated, when snapshots are taken and how many are kept, which snapshots a merge combines, and which components a publication serves. Apothikarios reads that file and talks to the aptly API to make aptly match it:

- It creates the resources of the configuration that aptly does not have, and reports those that aptly has but the configuration does not. When you accept it, it removes them, with the snapshots it made for them.
- It adds the packages of a directory to each local repo, updates mirrors on their schedules, or at once with `mirror update`, and takes a snapshot only when something changed.
- It regenerates merges when their sources get new snapshots, and switches publications to the new snapshots, with pinning to fixed snapshots and promotion between components, so that a `main` component only publishes what a `latest` component published before.
- It removes the old snapshots that the retention of each resource no longer keeps.
- It sends a webhook for every change, with the packages that each new snapshot adds and removes.

Apothikarios does not stay running: a systemd timer, or any other scheduler, runs `apothikarios state maintain` regularly, and each execution does whatever has become due since the previous one. Every command that changes something can show what it would do first, with `--dry-run`.

## Documentation

The [manual](docs/manual/) explains how to install, configure and use Apothikarios:

- [Installation](docs/manual/installation.md)
- [Configuration](docs/manual/configuration.md), with every kind of resource in the chapters that follow it
- [Commands](docs/manual/commands.md)
- [Running Apothikarios regularly](docs/manual/timer.md)
- [Webhooks](docs/manual/webhooks.md)
- [Reference for AI agents](docs/manual/ai-agents.md) that operate Apothikarios

## Development

Apothikarios is written in Go. Its design is written down before its code:

- [Requirements](docs/requirements/): what Apothikarios must do.
- [Design decisions](docs/decisions/): how it is built.
- [Milestones](docs/milestones/): the steps of the implementation, with their acceptance criteria.
- [Pending for the next version](docs/next-version.md): topics left for the version after the first one.
- [Field test](docs/field-test/plan.md): Apothikarios managing a real aptly server on Ubuntu 26.04 for several days, and [its results](docs/field-test/results.md).

[`AGENTS.md`](AGENTS.md) describes the structure of the code, how the tests run in the development container and the conventions of the project.

## Credits

The header image was generated with AI (ChatGPT). It features an adaptation of the Go gopher. The original Go gopher was designed by [Renée French](https://reneefrench.blogspot.com/) and is licensed under the [Creative Commons Attribution 4.0 International License](https://creativecommons.org/licenses/by/4.0/) (see [The Go Gopher](https://go.dev/blog/gopher)). The gopher in the header image has been modified from the original design.

---

_The structure, the badges and the How it works, Documentation, Development and Credits sections of this README were written by an AI agent (Claude); the description and the mirror notice were dictated by the developer and proofread by an AI agent (Claude). The Configuration schema section, written by an AI agent (Claude) from the developer's answers, was moved into the manual._
