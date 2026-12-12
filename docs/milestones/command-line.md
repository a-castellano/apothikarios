# Command line

- Order: 17
- Status: Not started

## Goal

Give access to every use case through the `apothikarios` executable, as [0008](../decisions/0008-command-line-interface.md) describes it (`internal/cli` and `cmd/apothikarios`, [0013](../decisions/0013-code-structure-and-tests.md)), so that every operation can be run from it (`REQ-083`).

## Scope

- The commands of [0008](../decisions/0008-command-line-interface.md), written as `<noun> <verb>` with `cobra`, with their arguments.
- The global options: `--config`, `--dry-run` on the commands that can change something, and `--output text|json` on the commands that report information; `--help` on every command and `--version` on the executable.
- Output: the result of a command at the `info` level, its errors at the `error` level, and everything else at the `debug` level. With `--output json`, warnings and errors go inside the JSON result, and standard output carries nothing else.
- Questions only in a terminal, such as the offer to create a missing configuration file; without a terminal, a missing answer is an error ([0006](../decisions/0006-locations.md)), except the question to remove the resources missing from the configuration, which without a terminal only warns ([0008](../decisions/0008-command-line-interface.md#questions-without-a-terminal)).
- An execution without a terminal counts as scheduled, and one with a terminal as manual.
- The exit codes `0` to `4` of [0008](../decisions/0008-command-line-interface.md), including `2` for `state check` when it finds resources that differ or are missing.
- `main` builds the logger and the telemetry as the conventions of the project say: `logger.NewLogger`, `logger.WithLogger`, `opentelemetry.SetupOpenTelemetry`, and a bounded shutdown; a telemetry failure is logged and never stops the process.
- The version that `--version` prints, and that the schema URL carries ([0004](../decisions/0004-configuration-validation-with-json-schema.md)), is injected at build time with `-ldflags "-X ..."`. The `Makefile` and the CI take it from the Git tag with `git describe`.

The developer settled these points, which the decisions leave open:

- The command line writes the result of a command to standard output itself: readable text by default, and a single JSON document with `--output json`. It is shown only when `SLOG_LEVEL` lets the `info` level through. In text, errors are logged at the `error` level. With `--output json`, the logger stops writing to standard output, while telemetry still receives its records, and the warnings and errors go inside the document.
- When `APP_NAME` is not set, `main` sets it to `apothikarios` before the configuration types of `go-types` read it, so that the executable starts from a terminal and from the systemd service. A value that the user sets is kept.
- The records that the use cases and the adapters wrote at the `info` and `warn` levels move to `debug`, so that the default level shows only the result and the errors. The warnings that the user has to see, such as resources missing from the configuration, packages missing from the directory of a local repo, lingering, snapshots kept because aptly does not allow removing them, or a scheduled execution rejected by the lock, are part of the result: `warning` lines in text, and a field of their own in JSON.
- When the user accepts the offer to create a missing configuration file, the command creates it, says where it is and that it has to be edited, and ends with `0`: the file only holds the example, commented out, so the command cannot go on with it. When the user declines, it is the error of a missing configuration file, which ends with `1`.
- The errors that the exit codes of [0008](../decisions/0008-command-line-interface.md#exit-codes) do not list end with `1` when they stop a command before it starts: a usage error, such as an unknown command, a missing argument or an option where it does not apply, a configuration file that is missing or that the user declines to create, and `config init` when the file already exists. They end with `2` when they happen once the command is running: a resource that the command names but that does not exist, and any other error, such as a state file that cannot be read, a lock that cannot be taken for a reason other than another execution, or a timer that cannot be installed.
- In a dry run, the use cases do not notify the changes. The command line gives the changes of the result to the dry-run notifier of [0010](../decisions/0010-webhooks.md#dry-runs), which reports the webhooks that would be sent.

## Acceptance criteria

- [ ] Tests check that every command of [0008](../decisions/0008-command-line-interface.md) exists with its arguments and options, and that `--dry-run` and `--output` are accepted only where they apply.
- [ ] Tests check each exit code, including `0` and `4` for a scheduled and a manual execution rejected by the lock.
- [ ] Tests check that, with `--output json`, standard output carries a single JSON document with the warnings and the errors inside it.
- [ ] Tests check that, with the default log level, a command prints only its result and its errors.
- [ ] A test checks that a question without a terminal ends with an error and changes nothing.
- [ ] A test checks that `--version` prints the version injected at build time, and the `Makefile` builds the executable with the version given by `git describe`.
- [ ] A test checks that the executable starts and runs a command when telemetry cannot be set up.
- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
