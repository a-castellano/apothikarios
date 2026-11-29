# 0009. systemd integration

- Status: Proposed
- Date: 2026-11-29

## Context

Apothikarios has to be executed regularly (`REQ-087`), and each execution runs `state maintain` (`REQ-086`). A systemd timer is one way to do it, not the only one: cron and containers are valid too (`REQ-092`). This decision defines the systemd units that Apothikarios writes, where it writes them and how it keeps them up to date.

Several requirements and decisions constrain them:

- A user who is not an administrator may run Apothikarios from a systemd user timer (`REQ-089`).
- The configuration may define how often Apothikarios runs, with `execution_schedule` ([0002](0002-configuration-schema.md#execution-schedule), [0003](0003-schedule-syntax.md)). The user chooses between seeing the timer configuration, with `timer show`, and letting Apothikarios configure the timer, with `timer install` (`REQ-090`, [0008](0008-command-line-interface.md)).
- When the frequency changes, the next execution updates the timer (`REQ-091`).
- Each execution runs every scheduled action that has become due since its last successful execution (`REQ-088`).
- Executions never overlap: the lock rejects an execution while another one runs, whether it was started by the timer, by cron, from a container or by hand (`REQ-093`, `REQ-094`), and a scheduled execution rejected this way is not a failure (`REQ-097`).
- Root and the other users keep their files in different places ([0006](0006-locations.md)).

## Decision

### Units

Apothikarios writes two units:

- `apothikarios.service`, of type `oneshot`, which runs `/usr/bin/apothikarios state maintain`. It sets `APOTHIKARIOS_CONFIG` to the absolute path of the configuration file that was used when the timer was installed, so that the timer always uses that file, even if it is not in the default location.
- `apothikarios.timer`, which starts the service at the times of `execution_schedule`, written as an `OnCalendar` expression, with `Persistent=true`.

`OnCalendar` is read by systemd in local time, as `execution_schedule` is ([0003](0003-schedule-syntax.md)). With `Persistent=true`, an execution that the timer missed while the machine was off runs as soon as the machine starts. Even if several executions were missed, that single one runs everything that is pending, since each execution runs every scheduled action that has become due (`REQ-088`).

Apothikarios writes each field of `execution_schedule` in `OnCalendar` as an explicit list of values, for example `minute: "*/15"` as `00,15,30,45`, instead of translating ranges and steps into the syntax of systemd. The expression is longer, but its meaning is never in doubt.

When the state file is in its default location ([0006](0006-locations.md)), the service also sets `StateDirectory=apothikarios`, so that systemd creates that directory with the right owner. `StateDirectory` can only name directories inside that default location, so it is not set when the configuration puts the state file elsewhere. Wherever the state file is, Apothikarios creates it and its directory by itself whenever they are missing, since it does not always run from the timer.

### Where the units are written

The units follow the same split as the configuration file and the state file:

| User      | Units                                   | Managed with           |
| --------- | --------------------------------------- | ---------------------- |
| root      | `/etc/systemd/system/`                  | `systemctl`            |
| any other | `$XDG_CONFIG_HOME/systemd/user/`, which is `~/.config/systemd/user/` by default | `systemctl --user`     |

### `timer show` and `timer install`

- `timer show` prints both units, as Apothikarios would write them, and where they would go, so that the user sets up the timer by hand.
- `timer install` writes both units, reloads systemd and enables and starts the timer.
- Without `execution_schedule` in the configuration, both commands end with an error: there is no frequency to give the timer.

A user timer only runs while its user has a session open, unless lingering is enabled for that user. When `timer show` or `timer install` runs for a user other than root and lingering is not enabled, it warns that the timer will not run without a session and explains how to enable it (`loginctl enable-linger`). It does not enable it by itself.

### Keeping the timer up to date

On each execution, `state maintain` compares the units that Apothikarios installed with the configuration:

- If `execution_schedule` changed, it rewrites the timer and reloads systemd (`REQ-091`).
- If `execution_schedule` was removed from the configuration, it disables the timer and removes both units.

Apothikarios manages the units named `apothikarios.service` and `apothikarios.timer` in the directory of the table above, whoever wrote them, including units written by hand after `timer show`. Any other unit that runs Apothikarios is the responsibility of the user.

### No masking

The timer is never masked or stopped while a command runs by hand. The lock already keeps executions from overlapping: if the timer starts an execution while a manual one is running, the lock rejects it, Apothikarios logs a warning, and the next execution does whatever was pending (`REQ-093`, `REQ-097`).

## Alternatives considered

- Masking the timer while a command runs by hand, which the requirements asked for before the lock was decided. Discarded because the lock already prevents overlapping executions, and because masking is fragile: `systemctl mask` fails for units installed in `/etc/systemd/system/` or `~/.config/systemd/user/`, masking does not stop an active timer, and a command that dies halfway would leave the timer masked or stopped.
- Enabling lingering from `timer install`. Discarded because it changes the configuration of the system for that user; Apothikarios only warns and explains how to do it.
- A timer without `Persistent=true`. Discarded because the executions missed while the machine was off would wait until the next scheduled time.
- User units for root too. Discarded in favour of system units, the usual place for services that root runs, and consistent with the other files of root in [0006](0006-locations.md).
- Leaving the timer installed when `execution_schedule` is removed. Discarded because the timer would keep running at a frequency that the configuration no longer states.

## Consequences

- Positive: the frequency of the executions is written in one place, the configuration, and the timer follows it.
- Positive: nothing is left masked or stopped when a command fails.
- Negative: a user timer does not run without a session unless the user enables lingering, which Apothikarios only explains.
- Conditions: the service runs `state maintain` with the options of [0008](0008-command-line-interface.md). How a scheduled execution is told from a manual one, for its exit code, is also defined there.

## Considerations

- With `Persistent=true`, systemd remembers when the timer last ran, separately from the marks of the state file. Both agree in practice: the timer decides when Apothikarios starts, and the state file decides what it does ([0007](0007-state-file-and-lock.md)).
- A `oneshot` service is not started again while it is still running, so systemd itself does not start overlapping executions from the timer. The lock covers the other cases: cron, containers and commands run by hand.
