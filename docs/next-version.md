# Pending for the next version

Topics left for the version after the first one: those that the developer set aside while defining the first version, and issues found while finishing it. None of them is a requirement or a decision yet: each one needs the developer to decide what to do before it becomes one.

## Warning levels

Users should be able to choose which warnings Apothikarios reports. For now this exists only for one warning: `report_unmanaged_keys` says whether `state check` reports the GPG verification keys that aptly has but the configuration does not declare ([GPG keys](manual/gpg-keys.md#verification-keys)). Other warnings, such as the resources of aptly that are missing from the configuration or the packages of a local repo that are no longer in its directory, are always reported. The next version extends the choice to them.

## Release pipeline

The CI builds the `.deb` packages of every branch and, on each tag, creates the GitLab release with them ([0013](decisions/0013-code-structure-and-tests.md#continuous-integration)). The rest of the release pipeline is still to be defined:

- How the packages reach the APT repository: for now the developer uploads them by hand ([documentation](milestones/documentation.md)).
- Which jobs run on each kind of branch ([rules for every milestone](milestones/README.md#rules-for-every-milestone)).
- Which events publish the Docker image of Apothikarios ([`docker/`](../docker/README.md)), and with which tag. For now the CI builds it in every pipeline and always pushes it with the tag `latest`. It waits for the rewrite of [docker-build](https://git.windmaker.net/a-castellano/DockerBuild), the tool that builds and pushes the image, which the developer plans for later.

## Error output for people

With `--output text`, the default, the errors of a command are written as log records at the `error` level. By default these records are JSON documents that include the place of the code that wrote them (`SLOG_FORMAT=JSON`, `SLOG_ADD_SOURCE=true`). The logging conventions also make every layer log the error it receives, so a single problem appears in several records. For example, a `config check` that finds three errors prints about five JSON lines.

That suits log collectors, but it is hard to read at a terminal. For now the manual tells users to set `SLOG_FORMAT=plain` or to use `--output json` ([Commands](manual/commands.md#output)). The next version could write the errors of a command as readable text when it runs in a terminal, as it already does with its result, while the log records keep going wherever the logs are collected.

## A blank line between the units of `timer show`

`apothikarios timer show` prints `apothikarios.service` and `apothikarios.timer` one right after the other, each preceded by a comment line with its path, with no blank line between the end of the service and the start of the timer. A blank line would make it clear where each unit ends ([Running Apothikarios regularly](manual/timer.md#timer-show)).

## Values of `SLOG_LEVEL` in decision 0008

[Decision 0008](decisions/0008-command-line-interface.md#output-and-logs) says that setting `SLOG_LEVEL` to `debug` shows everything. The `go-types` library only accepts `Debug`, `Info`, `Warn` and `Error`, with the first letter in capitals, and rejects `debug`. The manual uses the accepted values ([Logs and environment variables](manual/commands.md#logs-and-environment-variables)); the decision still has to be corrected.

## `arm64` in the APT repository

The manual tells users to install Apothikarios from `http://packages.windmaker.net` with `Architectures: amd64 arm64` ([Installation](manual/installation.md)), and the CI builds the packages of both architectures. The repository only publishes `amd64` for now, so `arm64` has to be added to its publication before users of that architecture can install the package with APT.

---

_Written by an AI agent (Claude) at the developer's request: the warning levels and the release pipeline from what the developer set aside for later, the Docker image from the developer's words, and the other sections from what the agent found while writing the documentation of the first version._
