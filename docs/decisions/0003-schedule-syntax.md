# 0003. Schedule syntax

- Status: Accepted
- Date: 2026-11-26

## Context

Several parts of the configuration specify when something happens:

- `update_schedule` of mirrors (`REQ-043`) and of publications (`REQ-065`);
- `snapshot_schedule` of mirrors and local repos (`REQ-045`);
- `snapshot_clean_schedule` of mirrors, local repos and merges (`REQ-078`);
- `execution_schedule`, how often Apothikarios itself is executed (`REQ-091`).

The [configuration schema](0002-configuration-schema.md) declares those fields but leaves their syntax to this decision.

Several requirements constrain that syntax:

- Apothikarios evaluates the schedules of the resources itself. Each execution runs every scheduled action that has become due since its last successful execution, recorded in the state file (`REQ-089`). Apothikarios therefore needs to know whether a schedule has an occurrence between two given moments.
- Apothikarios may run from a systemd user timer, but also from cron or from a container (`REQ-090`, `REQ-093`), so evaluating a schedule cannot depend on systemd.
- `execution_schedule` is turned into a systemd timer when the user asks for it (`REQ-091`, `REQ-092`).
- An impossible schedule is an inconsistency that the configuration check reports (`REQ-027`).
- The configuration is YAML ([0001](0001-configuration-file-format.md)), where a plain value that starts with `*` is read as an alias.

## Decision

A schedule is a map with three fields: `weekday`, `hour` and `minute`. All three are required. A schedule has an occurrence at every minute whose weekday, hour and minute match the three fields.

Each field takes the syntax of a cron field:

- `*`: any value.
- A number, such as `10`.
- A range, such as `1-5`.
- A step, such as `*/15` (every 15, starting at the lowest value) or `0-30/10` (0, 10, 20 and 30).
- A list of any of the above, separated by commas, such as `8,12,18` or `1-5,0`.

The values allowed in each field are:

- `weekday`: from `0` to `7`, where both `0` and `7` are Sunday, as in cron. Weekdays are written as numbers only; names such as `mon` are not accepted.
- `hour`: from `0` to `23`.
- `minute`: from `0` to `59`.

A field may be written as a YAML number or as a string. A value that starts with `*` has to be written between quotes, because YAML would read it as an alias; values such as `8,12,18` or `1-5` are read as strings without quotes.

`check-config` reports as errors a missing field, a value out of range, a range whose start is greater than its end, a step of `0`, and any value that does not follow this syntax. Since every schedule covers a whole week, any schedule that passes these checks has at least one occurrence each week: no valid schedule can be impossible (`REQ-027`).

Schedules are written in the time of the system that runs Apothikarios. Apothikarios converts each occurrence to UTC, using the time zone rules of the system for that date, and compares it in UTC with the marks of the state file, which are kept in UTC. Daylight saving changes follow the rule of cron:

- A local time that does not exist, because the clock jumps forward, runs right after the change.
- A local time that happens twice, because the clock goes back, runs only once, at its first occurrence.

`execution_schedule` uses the same syntax. How it is turned into a systemd timer belongs to the decision on systemd integration; any schedule in this syntax can be written as an `OnCalendar` expression, if need be by expanding its fields into explicit lists.

```yaml
# Every day at 07:10
update_schedule:
  weekday: "*"
  hour: 7
  minute: 10

# Monday to Friday at 08:10, 12:10 and 18:10
snapshot_schedule:
  weekday: 1-5
  hour: 8,12,18
  minute: 10

# Every Sunday at 05:30
snapshot_clean_schedule:
  weekday: 0
  hour: 5
  minute: 30

# Every 15 minutes
execution_schedule:
  weekday: "*"
  hour: "*"
  minute: "*/15"
```

## Alternatives considered

- A cron expression in a single string, such as `"10 8,12,18 * * *"`. Discarded because it is harder to read: the order of the fields has to be remembered, while the map names each one. The map keeps the syntax of cron inside each field, so nothing that cron users know is lost.
- A systemd `OnCalendar` expression. Discarded because Apothikarios also runs without systemd (`REQ-093`), so it would need its own parser for that syntax, and fewer users know it.
- Intervals, such as `6h`. Discarded because an interval cannot say at what time or on what weekday something happens.
- Schedules written in UTC, which would avoid any daylight saving case. Discarded because the user would have to think in UTC, and a schedule would move by one hour in local time with each change. Writing in system time and following the rule of cron keeps what the user expects.
- Optional fields that default to `*`. Discarded because a field left out by mistake would go unnoticed: a schedule with only `minute: 10` would run every hour.
- Weekday names, such as `mon` or `sun`, which cron also accepts. Not accepted: weekdays are numbers only.
- Requiring quotes around every value. Discarded: the schema accepts a number or a string, so `hour: 6` is valid as written.

## Consequences

- Positive: each field is named, so a schedule can be read without knowing the order of the cron fields.
- Positive: Apothikarios evaluates schedules by itself, in the same way whether it runs from systemd, cron or a container.
- Positive: the three fields correspond to a five-field cron expression with any day of the month and any month (`minute hour * * weekday`), so the syntax of each field is the well-known one.
- Negative: inside each field there is still the small language of cron. A machine-readable schema can only check its shape, and `check-config` has to parse it.
- Conditions: the decision on systemd integration turns `execution_schedule` into a timer, and the decision on validating the configuration with a schema ([0004](0004-configuration-validation-with-json-schema.md)) expresses these three fields.

## Considerations

- In a container, the system time is often UTC unless the `TZ` variable is set, so schedules are then read in UTC. The user documentation should say so.
- The daylight saving rule only affects the times that the change skips or repeats, usually one hour at night.
- Scheduled actions only run when Apothikarios is executed, so `execution_schedule` bounds how punctual the other schedules are (see [0002](0002-configuration-schema.md#considerations)).
- If a day of the month or a month is added later, the new fields would have to be optional, defaulting to `*`, or every existing configuration would become invalid. That would be the only exception to the rule that every field is required.
- A cron library may be used to evaluate schedules, but its handling of daylight saving changes has to be checked against the rule above, because cron implementations differ there.
