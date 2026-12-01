# Schedules

- Order: 3
- Status: Not started

## Goal

Add to the domain the schedules of [0003](../decisions/0003-schedule-syntax.md): parsing them, and deciding which scheduled actions are due.

## Scope

The domain handles the schedules of [0003](../decisions/0003-schedule-syntax.md):

- The domain parses the syntax of each field, such as `1-5,0`.
- It decides which scheduled actions are due (`REQ-088`), following [0007](../decisions/0007-state-file-and-lock.md).
- The current time is received as a parameter.
- Whether a schedule has an occurrence between two moments is found without walking through every minute between them.
- Schedules are evaluated by Apothikarios' own code, not by a cron library. It only covers what [0003](../decisions/0003-schedule-syntax.md) defines, weekday, hour and minute: the day of the month and the month are not handled.

## Acceptance criteria

- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
