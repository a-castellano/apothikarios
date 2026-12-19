# Apothikarios manual

This manual is for the people who install and use Apothikarios, and for the AI agents that operate it. It is meant to be read from top to bottom: each chapter only uses what the previous ones explain.

1. [Introduction](introduction.md): what Apothikarios does, how it runs, and how it names snapshots.
2. [Installation](installation.md): installing the package, from the APT repository or from the source code.
3. [Configuration](configuration.md): where the configuration file is stored, how to create and check it, its general rules, the aptly API and the state file.
4. [Schedules, snapshots and retention](schedules-and-retention.md): the schedule syntax, when snapshots are taken, which ones are kept and when the others are removed.
5. [GPG keys](gpg-keys.md): the keys that sign publications and those that verify mirrors.
6. [Local repos](local-repos.md): local repos and the directories of their packages.
7. [Mirrors](mirrors.md): mirrors of remote repositories.
8. [Merges](merges.md): merges of several mirrors and local repos, and extraordinary merges.
9. [Publications](publications.md): publications, their components, pinning and promotion.
10. [Webhooks](webhooks.md): the webhooks that report every change.
11. [Commands](commands.md): every command, its options, its output and its exit codes.
12. [Running Apothikarios regularly](timer.md): the systemd timer, cron and containers.
13. [Example: a security patch validated before production](security-patch.md): a mirror updated at once, a lab that validates, production switched by pinning, and how to go back.
14. [Example: aptly and Apothikarios with Quadlet](quadlet.md): both in containers that systemd manages, with their configuration, state and packages in files of the host.
15. [Reference for AI agents](ai-agents.md): what an AI agent needs to operate Apothikarios.

Every YAML example of this manual is a complete configuration file that passes `apothikarios config check`: a test of the project checks each of them against the schema and the checks of the configuration.

The requirements and the design decisions behind Apothikarios are in the [requirements](../requirements/) and the [design decisions](../decisions/).

---

_The documents in this directory were written by an AI agent (Claude), from the requirements, the design decisions and the milestones of the project, at the developer's request; the examples of a security patch and of Quadlet, from cases that the developer described. The example outputs come from running Apothikarios against the aptly of the development environment, except those of the Quadlet example, which come from running that example. They were later reviewed against the code by an AI agent (Claude), at the developer's request, which corrected what differed from it and added what a system administrator needs; the lines added to the examples in that review follow the formats of the code._
