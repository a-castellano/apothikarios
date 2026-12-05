# Domain definition

- Order: 2
- Status: Not started

## Goal

The first code of the project is the domain (`internal/domain`, [0013](../decisions/0013-code-structure-and-tests.md)): the logic that manages repos, snapshots, merges and publications, as the requirements and the decisions describe it.

## Scope

- This code already carries traces and logs, using the [`go-types`](https://git.windmaker.net/a-castellano/go-types) and [`go-services`](https://git.windmaker.net/a-castellano/go-services) libraries. The code of the following milestones adds them by default.
- Tests are written to validate the behaviour that the code defines.
- Some parts of the domain have milestones of their own, which come after this one: [schedules](schedules.md), [configuration checks](configuration-checks.md), [failures and dependencies](failures-and-dependencies.md) and [GPG keys](gpg-keys.md).

### Requirements and decisions covered

> PENDING: list proposed by an AI agent (Claude), to be reviewed by the developer. It follows the split of [0013](../decisions/0013-code-structure-and-tests.md): the domain holds the rules and depends on no external system; whatever talks to aptly, the disk or the network belongs to `internal/infra`, and whatever carries out a command belongs to `internal/app`.

Included:

- Resource model: `REQ-016` (the comment is not a discrepancy), `REQ-037` (local repos cannot be modified), `REQ-044` (what a mirror declares), `REQ-047` (signature verification per mirror), `REQ-048` (mirrors cannot be modified), `REQ-069` (snapshots are not resources). Model: [0002](../decisions/0002-configuration-schema.md).
- Merges: `REQ-054` to `REQ-059`.
- Publications: `REQ-060` to `REQ-067`, including promotion and pinning.
- Choosing which snapshots are used: `REQ-049` to `REQ-053`.
- Creating snapshots: `REQ-043` (one snapshot per synchronization), `REQ-046` and `REQ-070` (only when it differs from the previous one, or when forced). Names: [0005](../decisions/0005-snapshot-naming.md). Change detection: [0011](../decisions/0011-change-detection.md).
- Removing snapshots: `REQ-071` to `REQ-073`.
- Retention and cleaning: `REQ-074` to `REQ-077`, and `REQ-079` (without a cleaning schedule, a resource is cleaned whenever its retention allows it).
- Packages of local repos, as a comparison between the directory and the repo: `REQ-038` (what has to be added), `REQ-039` (warning), `REQ-040` (what a one-to-one synchronization removes), `REQ-041` (same name, version and architecture with different content).
- Comparison between the configuration and aptly: `REQ-033` (discrepancies) and `REQ-034` (resources missing from the configuration).
- The package diff of the webhooks: which packages a change added and which it removed (`REQ-080`, [0011](../decisions/0011-change-detection.md#packages-in-webhooks)). How that information is sent, that is, the content and the delivery of the webhooks ([0010](../decisions/0010-webhooks.md)), belongs to `internal/infra`.
- The ports (interfaces) of the domain that the use cases depend on ([0013](../decisions/0013-code-structure-and-tests.md)).

Left to other milestones: the configuration and its validation (`REQ-001` to `REQ-009`, `REQ-011`, `REQ-012`, `REQ-015`, `REQ-017`, `REQ-018`, `REQ-026`, `REQ-027`, `REQ-029` to `REQ-032`, and `REQ-013` and `REQ-014` for the errors of the YAML and of the schema), the state file and the lock (`REQ-035`, `REQ-036`, `REQ-093` to `REQ-097`), commands and execution (the execution policy of `REQ-098`, `REQ-042`, `REQ-068`, `REQ-083` to `REQ-087`, `REQ-089` to `REQ-092`, `REQ-101` to `REQ-104`), the database cleanup of `REQ-078`, the content and the delivery of the webhooks (`REQ-081`, `REQ-082`, [0010](../decisions/0010-webhooks.md)) and the classification of aptly responses (`REQ-099`, `REQ-100`).

## Acceptance criteria

- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
