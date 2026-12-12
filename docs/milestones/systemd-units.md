# systemd units

- Order: 15
- Status: Not started

## Goal

Write, install and keep up to date the systemd units of [0009](../decisions/0009-systemd-integration.md) (`internal/infra/systemd`, [0013](../decisions/0013-code-structure-and-tests.md)).

## Scope

- `apothikarios.service`, of type `oneshot`, which runs `/usr/bin/apothikarios state maintain` with `APOTHIKARIOS_CONFIG` set to the absolute path of the configuration used at installation, and with `StateDirectory=apothikarios` only when the state file is in its default location.
- `apothikarios.timer`, with `Persistent=true` and an `OnCalendar` expression built from `execution_schedule`, each field written as an explicit list of values.
- Where the units are written: `/etc/systemd/system/` for root, `$XDG_CONFIG_HOME/systemd/user/` for any other user, managed with `systemctl` or `systemctl --user`.
- Installing: writing both units, reloading systemd, and enabling and starting the timer (`REQ-090`). Without `execution_schedule`, there is nothing to install, which is an error.
- Lingering: for a user other than root, finding out whether lingering is enabled, so that the caller can warn and explain `loginctl enable-linger`.
- Keeping the units up to date: comparing the installed units with the configuration, rewriting the timer when `execution_schedule` changes, and removing both units when it is removed (`REQ-091`).
- The developer settled that `state maintain` only updates or removes the units when its configuration is the file that the installed service names in `APOTHIKARIOS_CONFIG`. With another file, such as one given with `--config` by hand, the units are left as they are, and that is logged.
- As [0013](../decisions/0013-code-structure-and-tests.md) says, tests check the units as text; they do not run systemd.

## Acceptance criteria

- [ ] Tests check the text of both units, with and without `StateDirectory`, and the absolute path of the configuration.
- [ ] Tests check the `OnCalendar` expression built from schedules with lists, ranges, steps and `*` in each field.
- [ ] Tests check where the units are written for root and for another user, with and without `XDG_CONFIG_HOME`.
- [ ] Tests check the commands that installing, updating and removing the units run, without running systemd.
- [ ] A test checks that a configuration without `execution_schedule` cannot be installed.
- [ ] Tests check that a changed `execution_schedule` rewrites the timer, that an unchanged one leaves it as it is, and that a removed one removes both units.
- [ ] A test checks that the units are left as they are when the configuration of the execution is not the one that the installed service names.
- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
