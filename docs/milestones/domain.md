# Domain definition

- Order: 2
- Status: Not started

## Goal

The first code of the project is the domain (`internal/domain`, [0013](../decisions/0013-code-structure-and-tests.md)): the logic that manages repos, snapshots, merges and publications, as the requirements and the decisions describe it.

## Scope

- This code already carries traces and logs, using the [`go-types`](https://git.windmaker.net/a-castellano/go-types) and [`go-services`](https://git.windmaker.net/a-castellano/go-services) libraries. The code of the following milestones adds them by default.
- Tests are written to validate the behaviour that the code defines.

### Schedules

The domain handles the schedules of [0003](../decisions/0003-schedule-syntax.md):

- The domain parses the syntax of each field, such as `1-5,0`.
- It decides which scheduled actions are due (`REQ-088`), following [0007](../decisions/0007-state-file-and-lock.md).
- The current time is received as a parameter.
- Whether a schedule has an occurrence between two moments is found without walking through every minute between them.
- Schedules are evaluated by Apothikarios' own code, not by a cron library. It only covers what [0003](../decisions/0003-schedule-syntax.md) defines, weekday, hour and minute: the day of the month and the month are not handled.

### Configuration checks

The semantic checks of the configuration ([0004](../decisions/0004-configuration-validation-with-json-schema.md)) are domain rules: references between resources (`REQ-028`), retention against the largest N that uses it (`REQ-053`), promotion loops and pinned promoted components (`REQ-067`), and duplicated or conflicting content (`REQ-010`).

- The domain has a `Configuration` type that holds the whole configuration, and the checks run on it.
- Every error found is reported (`REQ-014`), both while building the domain model, such as an invalid schedule in two mirrors, and in the semantic checks.
- Errors have a type of their own, which carries where the error is, the resource and the property, and what it is (`REQ-013`).
- If building the domain model fails, the check ends there: the semantic checks do not run.

### Failures and dependencies

`REQ-098` is split in two. The execution policy, which stops the work on the failed resource, goes on with the others, logs every error and sends it as a webhook, belongs to `internal/app`. The domain provides, from the `Configuration`:

- The dependencies between resources: a merge depends on its sources, each component of a publication on its origin, and a promoted component on the component it is promoted from.
- The order in which resources are processed: sources first, then merges, then publications (`REQ-065`).
- Given the resources that failed, which other resources are blocked, directly or through others.

The rules for what fails and what is blocked:

- The files of the directory of a local repo are handled as [0011](../decisions/0011-change-detection.md#the-directory-of-a-local-repo) says: a `.deb` file with an error is reported and not uploaded, and the rest of the directory is handled as usual.
- A failed action blocks the resources that depend on it only when it changes what they use: a failed cleaning of snapshots does not block them.
- A publication with any blocked component is not touched.

### GPG keys

- The domain models the signing keys (`REQ-019`, `REQ-020`), the verification keys (`REQ-021`, `REQ-022`) and the signing of each publication, which is either a signing key or no signing (`REQ-063`). Turning them into requests of the aptly API belongs to `internal/infra/aptly`.
- The domain compares the verification keys of the configuration with those in aptly: which keys have to be added (`REQ-023`), and which keys in aptly are missing from the configuration (`REQ-024`, `REQ-025`).
- Every verification key has its key IDs in the configuration, including one given as an ASCII-armored key ([0002](../decisions/0002-configuration-schema.md#gpg-keys)). They are compared by their last 16 characters with the `KeyID` that aptly lists, because the `Fingerprint` that aptly 1.6.3 lists for a key with subkeys is that of its last subkey, not of the key.
- A verification key that fails to be added blocks no other resource.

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
- Schedules: which actions are due (`REQ-088`), as described in [Schedules](#schedules).
- Semantic checks of the configuration and their errors: `REQ-010`, `REQ-013`, `REQ-014`, `REQ-028`, `REQ-053` and `REQ-067`, as described in [Configuration checks](#configuration-checks).
- Dependencies between resources when something fails (`REQ-098`), as described in [Failures and dependencies](#failures-and-dependencies).
- GPG signing and verification keys: `REQ-019` to `REQ-025` and `REQ-063`, as described in [GPG keys](#gpg-keys).

To be decided by the developer:

- Content of the webhooks: which change is notified and with which package diff (`REQ-080`, [0010](../decisions/0010-webhooks.md)).
- The ports (interfaces) of the domain used by the use cases ([0013](../decisions/0013-code-structure-and-tests.md)): defined in this milestone, or with each infrastructure package?

Left to other milestones: the configuration and its validation (`REQ-001` to `REQ-009`, `REQ-011`, `REQ-012`, `REQ-015`, `REQ-017`, `REQ-018`, `REQ-026`, `REQ-027`, `REQ-029` to `REQ-032`, and `REQ-013` and `REQ-014` for the errors of the YAML and of the schema), the state file and the lock (`REQ-035`, `REQ-036`, `REQ-093` to `REQ-097`), commands and execution (the execution policy of `REQ-098`, `REQ-042`, `REQ-068`, `REQ-083` to `REQ-087`, `REQ-089` to `REQ-092`, `REQ-101` to `REQ-104`), the database cleanup of `REQ-078`, webhook delivery (`REQ-081`, `REQ-082`) and the classification of aptly responses (`REQ-099`, `REQ-100`).

## Acceptance criteria

- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
