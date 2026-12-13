# Manual mirror update

- Order: 20
- Status: In progress

## Goal

Let the user update a mirror of the configuration at any time, outside its schedule, with the `mirror update` command, and have what depends on it follow as the configuration says (`REQ-105`, `REQ-106`), as [0008](../decisions/0008-command-line-interface.md) and [0007](../decisions/0007-state-file-and-lock.md) describe it.

## Scope

- The use case of `mirror update` in `internal/app`, on the ports of the domain ([0013](../decisions/0013-code-structure-and-tests.md)), and the command in `internal/cli`, which takes the name of one mirror of the configuration.
- What the command does ([0008](../decisions/0008-command-line-interface.md)):
  1. If aptly does not have the mirror yet, it creates it first, with the verification keys that the mirror needs, as `state maintain` would.
  2. It updates the mirror.
  3. It does what follows from the update as the configuration says: the snapshot of the mirror, if it takes one on new packages and the update brought changes; the merges regenerated on each new snapshot of a source; and the publications updated on each new snapshot of an origin, with their promotions. A merge or a publication of that chain that aptly does not have yet is created once its origins have a snapshot. A snapshot or a publication on a schedule waits for it.
- Nothing else is done: the scheduled actions of the other resources, the cleanings included, wait for the next `state maintain`.
- Like `state maintain`, the command holds the lock while it runs (`REQ-093`), sends the webhooks of each change ([0010](../decisions/0010-webhooks.md)), follows the failure policy (`REQ-098`, `REQ-099`), and ends with the exit codes of [0008](../decisions/0008-command-line-interface.md#exit-codes), `4` included when another execution holds the lock.
- The state file ([0007](../decisions/0007-state-file-and-lock.md)): a successful update writes the `last_success` of the `update_schedule` of the mirror, when it has one, and its `first_seen` if the entry does not exist yet. A failed update leaves the entry as it was. The command writes neither `last_execution` nor removes any entry.
- `--dry-run`, which reports what the command would do, and the webhooks that would be sent, without changing aptly or the state file (`REQ-103`).
- The manual: the command, its arguments, its options and an example in [the commands](../manual/commands.md), and the command in [the reference for AI agents](../manual/ai-agents.md).
- A check on the field test server ([the field test](../field-test/plan.md)): `mirror update` on a mirror that has not been updated yet, recorded in [the results](../field-test/results.md).

The developer settled these points, which the milestone leaves open:

- The check on the field test server runs once the milestone is merged into `develop`: the developer publishes the package in the Windmaker APT repository, and the server gets it as an upgrade of the installed package, which tests the upgrade too. The branch code is not run on the server before that.
- The mirror of the check is `docker-resolute`, whose first scheduled update is on 2026-12-14 at 11:20.

## Acceptance criteria

- [x] Tests check that `mirror update` takes exactly one mirror, and that a name that is not a mirror of the configuration is an error.
- [x] Tests check that a mirror that aptly does not have is created, with its verification keys, before it is updated.
- [x] Tests check the chain: the snapshot taken on new packages and not without changes, the merges regenerated and the publications updated with their promotions, the merges and publications of the chain created when aptly does not have them, and the snapshots and publications on a schedule left for it.
- [x] Tests check that nothing outside the chain is done: no scheduled action of another resource, and no cleaning.
- [x] Tests check the state file: `last_success` written after a successful update, `first_seen` when the entry is missing, nothing written after a failed update or for a mirror without `update_schedule`, and no `last_execution`.
- [x] Tests check the lock, with the exit codes `0` and `4`, the webhooks of each change, and the failure policy with the exit codes `2` and `3`.
- [x] Tests check that `--dry-run` changes neither aptly nor the state file, and reports the webhooks that would be sent.
- [x] An integration test against aptly updates a mirror with `mirror update` and checks its snapshot, a merge and a publication that follow from it.
- [x] The manual describes `mirror update`, with an example, and the reference for AI agents lists it.
- [ ] On the field test server, `mirror update` on a mirror that has not been updated yet does the update and its chain in a single execution, and its next scheduled update comes at the next occurrence of its schedule; the result is recorded in the results of the field test.
- [x] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [x] All tests pass.
- [x] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
