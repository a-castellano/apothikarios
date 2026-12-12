# State file and lock

- Order: 11
- Status: Not started

## Goal

Keep the state file and the lock of [0007](../decisions/0007-state-file-and-lock.md) (`internal/infra/state`, [0013](../decisions/0013-code-structure-and-tests.md)).

## Scope

- Where the state file is: the `state_file` of the configuration or, without it, `state.json` in `/var/lib/apothikarios/` for root and in `$XDG_STATE_HOME/apothikarios/` for any other user, with `~/.local/state` when `XDG_STATE_HOME` is not set (`REQ-036`). The file and its directory are created when they are missing ([0009](../decisions/0009-systemd-integration.md)). The developer settled that, as with the configuration ([0006](../decisions/0006-locations.md)), missing directories are created with mode `0700`, and the state file and the lock file with mode `0600`; the permissions of a directory or file that already exists are never changed.
- The JSON format of [0007](../decisions/0007-state-file-and-lock.md): `version`, `last_execution` and, per kind of resource, resource and schedule field, `first_seen` and `last_success`, with dates in UTC and RFC 3339.
- A missing file is an empty state; a file that cannot be read or is not valid is an error.
- Every write is atomic: a temporary file in the same directory, renamed over the state file.
- Removing the entries of resources that are no longer in the configuration, and of schedules removed from a resource (`REQ-036`, [0007](../decisions/0007-state-file-and-lock.md)).
- The lock: a non-blocking exclusive `flock` on `state.lock`, in the directory of the state file, holding the process ID, the machine and the start time as JSON. The file is never removed. Asking whether the lock is held, and by whom, without keeping it (`REQ-093` to `REQ-096`).
- Deciding which actions are due belongs to the [schedules](schedules.md) milestone; this one only stores what that decision needs.

## Acceptance criteria

- [ ] Tests check the default location for root and for another user, with and without `XDG_STATE_HOME`, and that `state_file` replaces it.
- [ ] A test checks that the missing directories are created with mode `0700` and the state file and the lock file with mode `0600`, and that existing directories are left as they were.
- [ ] Tests check that a missing file gives an empty state, and that a file that is not valid JSON, or that cannot be read, is an error.
- [ ] A test checks that a write leaves either the previous file or the new one, never a partial one.
- [ ] Tests check that the entries of a removed resource and of a removed schedule are deleted.
- [ ] Tests check that a second lock request fails at once while the first one is held, and succeeds once it is released.
- [ ] A test checks that the lock is released when the process that holds it ends without releasing it.
- [ ] A test checks that asking whether the lock is held reports the process ID, the machine and the start time of its holder.
- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
