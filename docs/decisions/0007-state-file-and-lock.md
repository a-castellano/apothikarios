# 0007. State file and lock

- Status: Accepted
- Date: 2026-11-28

## Context

Apothikarios keeps a state file and takes a lock while it runs. Their locations are already decided: the state file goes where the configuration says (`state_file`, [0002](0002-configuration-schema.md#state-file)) or, by default, in the directory for the user that runs Apothikarios ([0006](0006-locations.md)), and the lock goes in the same directory as the state file (`REQ-094`). This decision defines what both files hold and how they are used.

Several requirements constrain the state file:

- For each resource, it records the last successful execution of each of its scheduled actions, such as a mirror update, a snapshot, a cleaning or a publication update. It also records the last execution of Apothikarios as a whole, only as information (`REQ-035`).
- Each execution runs every scheduled action that has become due since its last successful execution. An action with no successful execution recorded yet does not run until the first occurrence of its schedule (`REQ-088`).
- A scheduled action that fails does not update its last successful execution (`REQ-100`).
- When a resource is removed from the configuration, its entries are removed too (`REQ-036`).
- Resources of different kinds may share a name, such as a mirror and a local repo both called `windmaker` ([0005](0005-snapshot-naming.md)).

And several constrain the lock:

- An execution that finds another one running does not change aptly, and does not wait for the other one to finish (`REQ-093`). A scheduled execution rejected this way logs a warning (`REQ-097`).
- The lock is released when Apothikarios finishes, also when it fails, and the operating system releases it if Apothikarios stops without releasing it, so that no lock is ever left behind (`REQ-095`).
- `state check` reports whether the lock is held and which execution holds it (`REQ-096`).

## Decision

### State file

The state file is a JSON file. In its default directory it is named `state.json`. When the configuration gives `state_file`, that path is the state file itself.

It holds the version of its format, the last execution of Apothikarios and, for each resource, an entry per scheduled action:

```json
{
  "version": 1,
  "last_execution": {
    "started_at": "2026-11-28T09:30:00Z",
    "finished_at": "2026-11-28T09:31:12Z",
    "result": "success"
  },
  "resources": {
    "mirror": {
      "nodejs": {
        "update_schedule": {
          "first_seen": "2026-11-20T10:15:00Z",
          "last_success": "2026-11-28T07:10:04Z"
        },
        "snapshot_schedule": {
          "first_seen": "2026-11-20T10:15:00Z",
          "last_success": "2026-11-28T08:10:02Z"
        }
      }
    },
    "local_repo": {
      "windmaker": {
        "snapshot_schedule": {
          "first_seen": "2026-11-27T16:00:00Z"
        }
      }
    }
  }
}
```

- `last_execution` records when the last execution started and finished, and its `result`: `success` or `failure`. It is only information: no scheduled action depends on it.
- `resources` is keyed by the kind of resource, with the same words as snapshot names ([0005](0005-snapshot-naming.md)): `mirror`, `local_repo`, `merge` and `publication`. Inside each kind, it is keyed by the name of the resource, and inside each resource by the configuration field of the schedule, such as `update_schedule`, `snapshot_schedule` or `snapshot_clean_schedule`.
- `first_seen` is the moment an execution found that scheduled action in the configuration for the first time.
- `last_success` is the moment of its last successful execution. It is missing until the action succeeds for the first time.

Every date is in UTC, written in RFC 3339 format.

An action is due when its schedule ([0003](0003-schedule-syntax.md)) has an occurrence after `last_success` and not later than the current time. When there is no `last_success` yet, the occurrence has to come after `first_seen`. This is how an action with no successful execution waits for the first occurrence of its schedule (`REQ-088`): an execution that finds a new action records its `first_seen`, and the action runs at the first occurrence after that moment.

Only the execution that holds the lock writes the state file. It writes it after each scheduled action that succeeds, not only at the end, so that the actions already done are not repeated if the execution stops halfway. An action that fails leaves its entry as it was (`REQ-100`). Each write is atomic: Apothikarios writes a temporary file in the same directory and renames it over the state file, so that the file is never left half written and a command that reads it never sees it half written.

A mirror updated with `mirror update` ([0008](0008-command-line-interface.md)) is recorded as a successful execution of its `update_schedule`, when it has one (`REQ-105`): `last_success` takes the moment of the update, and so does `first_seen` if the entry does not exist yet, as with a mirror that the command has just created. The schedule then goes on from its first occurrence after the update, and an update that was already due is not repeated. A failed update leaves the entry as it was, as a failed scheduled one does. The command makes no other change to the state file: no other resource has a scheduled action that it runs, `last_execution` records only the executions of `state maintain`, and the removal of the entries described below is also left to `state maintain`.

Each execution that holds the lock removes the entries of the resources that are no longer in the configuration (`REQ-036`).

The entry of an action whose schedule is removed from a resource that is still in the configuration, such as a local repo that loses its `snapshot_schedule`, is removed too, so that adding the schedule again later starts from a new `first_seen`.

A missing state file is not an error: it is the situation of the first execution, and Apothikarios starts with an empty state. A state file that exists but cannot be read or is not valid is an error: Apothikarios reports it and stops, without changing aptly.

`last_execution` is written once, when the execution finishes, with its start, its end and its result. An execution that stops before it can finish leaves the `last_execution` of the previous one.

The state file holds a `version` field with the version of its format, starting at `1`, so that a later version of Apothikarios can tell an old file from a new one and convert it.

### Lock

The lock is a lock of the operating system (`flock`) on a file named `state.lock`, in the same directory as the state file.

- To start an execution that may change aptly, Apothikarios opens the file, creating it if it does not exist, and asks for an exclusive lock without waiting. If another execution holds the lock, the request fails at once, and Apothikarios rejects the operation (`REQ-093`), with a warning if it was a scheduled execution (`REQ-097`).
- Once it holds the lock, Apothikarios writes into the file its process ID, the name of the machine and the time it started, as JSON. This content is only information: it lets `state check` and the warning of a rejected execution say which execution holds the lock and since when.
- When it finishes, also when it fails, Apothikarios releases the lock and closes the file. If it stops without doing so, the operating system releases the lock when the process ends (`REQ-095`).
- The file is never removed. Removing it while another execution has just opened it would let two executions each hold a lock on a different file, and run at the same time.

`state check` asks for the lock without waiting. If it gets it, no execution holds it, and it releases it right away. If it does not, it reports that the lock is held, with the content of the file (`REQ-096`).

## Alternatives considered

- A YAML state file, consistent with the configuration and easier to read by hand. Discarded because only the program writes and reads it; JSON is in the Go standard library and has no ambiguity in its types.
- An embedded database, such as SQLite or bbolt. Discarded as too much for a few dates per resource.
- Writing the current time as the last successful execution of a new action, instead of a separate `first_seen`. Discarded because the entry would then claim a successful execution that never happened.
- Writing the state file only when the execution finishes. Discarded because an execution that stops halfway would repeat the actions it had already done.
- Treating a state file that cannot be read as empty. Discarded because the marks would be lost without notice, hiding the problem.
- A lock whose existence as a file is the lock, created atomically and removed when the execution finishes. Discarded because a process that dies leaves the file behind, and someone has to remove it by hand before Apothikarios can run again. With `flock`, the operating system releases the lock when the process ends.

## Consequences

- Positive: no lock is ever left behind, so a crash never blocks the following executions.
- Positive: an execution that stops halfway only repeats the action it was carrying out.
- Positive: the state file can be read by hand to see when each action last ran.
- Negative: a damaged state file stops every execution until someone fixes or removes it. Removing it is safe: every action starts again from a new `first_seen` and waits for its next occurrence, so nothing runs twice.
- Negative: the directory of the state file should not be on a network file system (see [Considerations](#considerations)).
- Conditions: how `state check` presents what it reports belongs to the decision on the command line interface.

## Considerations

- `flock` works among processes of the same machine, including containers that share a volume of the same host. On NFS version 4, including 4.2, Linux turns it into a lock that the server knows about, so it also works between machines; with older versions or other network file systems it may not. In any case, keeping the state file and the lock on a network file system is not recommended.
- While `state check` holds the lock for an instant to test it, an execution that starts at that same moment is rejected. It is harmless: a rejected scheduled execution is not a failure, and the next one does what was pending (`REQ-097`).
- When the lock is not held, the content of its file describes the last execution that held it.
- When the schedule of an action changes, its entry stays: the action is due at the first occurrence of the new schedule after `last_success`, or after `first_seen` if it never succeeded.
