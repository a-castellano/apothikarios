# Configuration checks

- Order: 5
- Status: Not started

## Goal

Add to the domain the semantic checks of the configuration, and the errors they report.

## Scope

The semantic checks of the configuration ([0004](../decisions/0004-configuration-validation-with-json-schema.md)) are domain rules: references between resources (`REQ-028`), retention against the largest N that uses it (`REQ-053`), promotion loops and pinned promoted components (`REQ-067`), and duplicated or conflicting content (`REQ-010`).

- The domain has a `Configuration` type that holds the whole configuration, and the checks run on it.
- Every error found is reported (`REQ-014`), both while building the domain model, such as an invalid schedule in two mirrors, and in the semantic checks.
- Errors have a type of their own, which carries where the error is, the resource and the property, and what it is (`REQ-013`).
- If building the domain model fails, the check ends there: the semantic checks do not run.

The developer settled which cases these checks report:

- Duplicated or conflicting content (`REQ-010`): two publications with the same prefix and distribution, the same mirror or local repo twice in the sources of a merge, two mirrors with the same `original_repo`, and two local repos with the same `packages_folder`.
- Retention (`REQ-053`): a `keep_last` smaller than the largest N that uses the mirror or local repo is an error. A retention with only `keep_days` is accepted.
- The names of a `list`, in a merge source or in a component whose origin is a mirror, have to be names of snapshots of that same source, following [0005](../decisions/0005-snapshot-naming.md).

## Acceptance criteria

- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
