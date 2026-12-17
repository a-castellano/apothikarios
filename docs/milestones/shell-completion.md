# Shell completion

- Order: 22
- Status: Not started

## Goal

Complete the commands of Apothikarios, their options and the names of the resources of the configuration when the user presses the tab key in bash, zsh or fish, with the scripts that the package installs for the whole system (`REQ-108`, `REQ-109`), as [0014](../decisions/0014-shell-completion.md) describes it.

## Scope

- The suggestions, in `internal/cli` ([0014](../decisions/0014-shell-completion.md#what-is-completed)): the commands and their options with their descriptions, the kind of resource in `snapshot create`, and the name of the resource in the `inspect` commands, `mirror update`, `local-repo packages`, `local-repo sync` and `snapshot create`. Nothing is suggested after `--output` or `--config`, nor once a command has all its arguments.
- The names ([0014](../decisions/0014-shell-completion.md#where-the-names-come-from)): read from the configuration file that the command itself would use, `--config` included, once it passes the checks of `config check`. Without a valid configuration no name is suggested, no error is shown, and the creation of the file is not offered.
- The executable answers the completion without logs and without telemetry, whatever the environment variables of both say ([0014](../decisions/0014-shell-completion.md#logs-and-telemetry)). `main` builds the logger and the telemetry before it runs the command line, so it has to recognize the completion before that.
- The program that writes the three scripts, which is not part of the package, and its run in `make package` ([0014](../decisions/0014-shell-completion.md#generating-the-scripts)). The `completion` command of cobra stays disabled.
- The package: the three scripts at the locations of [0014](../decisions/0014-shell-completion.md#installed-files), and its dependency on `bash-completion`.
- What installs the package with `dpkg --install`, which fails when `bash-completion` is missing: the installation test of the CI (`packaging/install-test.sh` and the job `install_package`) and the definition of the [Docker image](../../docker/README.md), with the files that karavomarangos generates from it.
- The manual: the installed files, the dependency and how to turn the completion on in each shell, in [Installation](../manual/installation.md), and what is completed, in [Commands](../manual/commands.md). `apt-get upgrade` never installs new packages, so on a machine without `bash-completion` it keeps `0.1.0` instead of upgrading it: [Installation](../manual/installation.md) says how to upgrade.

The `.deb` packages attached to the GitLab release, and the rest of the [release pipeline](../next-version.md#release-pipeline), are not part of this milestone.

## Acceptance criteria

- [ ] Tests check that the commands and their options are suggested, with the descriptions that `--help` shows.
- [ ] Tests check the names suggested by each command that takes one: only those of its kind, in `snapshot create` those of the kind already typed, and none once the command has all its arguments.
- [ ] Tests check that `snapshot create` suggests `mirror` and `local-repo`, and that nothing, not even files, is suggested after `--output` or `--config`.
- [ ] Tests check that the names come from the file of `--config`, then from that of `APOTHIKARIOS_CONFIG`, and then from the default one.
- [ ] Tests check that with a configuration file that does not exist, cannot be read, is not valid YAML, does not follow the schema or fails the semantic checks, no name is suggested, no error is shown, the creation of the file is not offered, and the commands and options are still suggested.
- [ ] Tests check that the completion prints nothing but the suggestions with `SLOG_LEVEL=Debug` and with a value of `SLOG_LEVEL` that is not valid, and that it does not start the telemetry when `ENABLE_TELEMETRY` is set.
- [ ] Tests check that the completion does not contact aptly, does not take the lock and does not write any file.
- [ ] Tests check that `apothikarios completion` is still a usage error, and that the help does not show any completion command.
- [ ] The contents of the `.deb` package of each architecture are exactly the files of the [packaging milestone](packaging.md) and the three scripts, which are the same in both, and the package depends on `bash-completion`.
- [ ] In a container of `harbor.windmaker.net/limani/base` with the package installed, the completion of a command, of an option and of the name of a resource works in bash, zsh and fish, also for names with spaces, quotes or colons.
- [ ] In that container, removing the package removes the three scripts.
- [ ] The Docker image is built with the package and runs `apothikarios --version`.
- [ ] The manual describes the completion, the dependency on `bash-completion`, how to turn the completion on in each shell, and how to upgrade from `0.1.0`.
- [ ] The CI pipeline passes, with the jobs `install_package` and `docker_image`.
- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
