# Snapshots of removed resources

- Order: 21
- Status: In progress

## Goal

Let the user remove from aptly a resource that is no longer in the configuration, with the snapshots that Apothikarios made for it, when `state maintain` asks for it (`REQ-034`, `REQ-107`), as [0005](../decisions/0005-snapshot-naming.md), [0008](../decisions/0008-command-line-interface.md#questions-without-a-terminal) and [0010](../decisions/0010-webhooks.md) say. Until now, aptly refused to remove a mirror or a local repo that still had snapshots, and the snapshots of a removed merge or of the components of a removed publication stayed in aptly without anyone reporting them.

## Scope

- The snapshots of a resource missing from the configuration ([0005](../decisions/0005-snapshot-naming.md)): those whose name follows the pattern for a mirror, a local repo, a publication or a merge that the configuration does not have. A snapshot whose name does not follow the pattern is never touched.
- The comparison with aptly: a merge missing from the configuration, with snapshots in aptly, is reported like the other resources missing from the configuration, by `state check` and `state maintain`, in text and in JSON.
- The removal, when the user accepts it in a terminal ([0008](../decisions/0008-command-line-interface.md#questions-without-a-terminal)), in this order:
  1. a publication, and then the snapshots generated for its components;
  2. the snapshots of a merge;
  3. the snapshots of a mirror or a local repo, and then the resource itself.
- A snapshot that the snapshots of a merge were made from is removed with `force`; the aptly client gets the option to force the removal of a snapshot, which the cleanings still never use.
- A resource with a snapshot that a publication still publishes: nothing of it is removed, its removal fails naming the publication, it stays reported, and the execution ends with exit code `2` (`REQ-098`).
- The webhooks ([0010](../decisions/0010-webhooks.md)): a `snapshot.removed` for each snapshot removed, and the event of the resource removed, in the order of the removal. The cleanup of the database of aptly after removing anything.
- Without a terminal, and in a dry run, nothing is removed: the resources missing from the configuration, merges included, are only reported.
- The manual: what happens to the snapshots when a resource missing from the configuration is removed, in [the commands](../manual/commands.md#state-maintain), [mirrors](../manual/mirrors.md), [local repos](../manual/local-repos.md), [merges](../manual/merges.md) and [publications](../manual/publications.md), and in [the reference for AI agents](../manual/ai-agents.md); the manual stops saying that aptly refuses to remove a mirror or a local repo that has snapshots.
- A check on the field test server ([the field test](../field-test/plan.md)): removing a local repo missing from the configuration, with its snapshots, recorded in [the results](../field-test/results.md).

The developer settled these points, which the milestone leaves open:

- The check on the field test server runs once the milestone is merged into `develop`: the developer publishes the package in the Windmaker APT repository, and the server gets it as an upgrade of the installed package, as in the [manual mirror update milestone](manual-mirror-update.md).
- The resource of the check is the local repo `sandbox`. It is a source of the merge `lab`, whose snapshots the publication `lab` publishes, so its snapshots are sources of snapshots of a merge of the configuration. It is removed from the configuration, and from the sources of `lab`, and the removal is accepted in `state maintain` from a terminal.

## Acceptance criteria

- [x] Tests check which snapshots belong to a resource missing from the configuration: those of a mirror, a local repo, a merge and the components of a publication, and not those whose name does not follow the pattern, nor those of a resource of the configuration.
- [x] Tests check that a merge missing from the configuration, with snapshots in aptly, is reported by `state check` and `state maintain`, in text and in JSON.
- [x] Tests check the removal of each kind of resource when the user accepts it: a mirror and a local repo with their snapshots, a publication with the snapshots of its components, and a merge, in the order of [0008](../decisions/0008-command-line-interface.md#questions-without-a-terminal), with a `snapshot.removed` webhook for each snapshot and the cleanup of the database.
- [x] Tests check that a snapshot that the snapshots of a merge of the configuration were made from is removed with `force`, and that the cleanings never force a removal.
- [x] Tests check that a resource with a published snapshot is not touched: nothing of it is removed, its removal fails naming the publication, and the execution ends with exit code `2`.
- [x] Tests check that a declined question, an execution without a terminal and a dry run remove nothing.
- [x] An integration test against aptly removes a mirror missing from the configuration, with snapshots, one of them the source of a snapshot of a merge of the configuration, and checks that the mirror and its snapshots are gone and that the merge keeps its packages.
- [x] The manual describes what happens to the snapshots of a resource missing from the configuration, with an example, and the reference for AI agents says it.
- [ ] On the field test server, removing the local repo `sandbox` from the configuration and accepting its removal in `state maintain` removes its snapshots and the local repo in a single execution, while the snapshots of the merge `lab` keep their packages and the publication `lab` keeps serving them; the result is recorded in the results of the field test.
- [x] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
