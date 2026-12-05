# Failures and dependencies

- Order: 5
- Status: Not started

## Goal

Add to the domain the dependencies between resources, so that a failure only stops the work on the failed resource and on whatever depends on it (`REQ-098`).

## Scope

`REQ-098` is split in two. The execution policy, which stops the work on the failed resource, goes on with the others, logs every error and sends it as a webhook, belongs to `internal/app`. The domain provides, from the `Configuration` of the [configuration checks](configuration-checks.md) milestone:

- The dependencies between resources: a merge depends on its sources, each component of a publication on its origin, and a promoted component on the component it is promoted from.
- The order in which resources are processed: sources first, then merges, then publications (`REQ-065`).
- Given the resources that failed, which other resources are blocked, directly or through others.

The rules for what fails and what is blocked:

- The files of the directory of a local repo are handled as [0011](../decisions/0011-change-detection.md#the-directory-of-a-local-repo) says: a `.deb` file with an error is reported and not uploaded, and the rest of the directory is handled as usual.
- A local repo with a package that cannot be uploaded is a failed resource, as `REQ-098` says: whatever depends on it is not updated in that execution.
- A failed action blocks the resources that depend on it only when it changes what they use: a failed cleaning of snapshots does not block them.
- A publication with any blocked component is not touched.

## Acceptance criteria

- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
