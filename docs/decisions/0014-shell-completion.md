# 0014. Shell completion

- Status: Accepted
- Date: 2026-12-17

## Context

The shell can complete the commands of Apothikarios when the user presses the tab key. For that, each shell needs a completion script, which says how to complete the arguments of one program. This decision defines how those scripts are generated and installed, what they complete, and how the executable answers them.

Two requirements define the completion:

- The package installs the completion for the whole system, for bash, zsh and fish. The scripts are generated when the package is built, and no command of Apothikarios prints them (`REQ-108`).
- It completes the commands, their options and the names of the resources that the configuration declares. When the configuration cannot be read or is not valid, it suggests no resource name and shows no error (`REQ-109`).

Other decisions constrain it:

- The commands, their options and their arguments are those of [0008](0008-command-line-interface.md), written with cobra ([0013](0013-code-structure-and-tests.md)). cobra can generate the completion script of each shell.
- Logs go to standard output ([0008](0008-command-line-interface.md#output-and-logs)), which is also where the shell reads the suggestions from.
- The package is built for `amd64` and `arm64` on a single machine, which cannot run the executable of the other architecture.

## Decision

### How the completion works

The scripts that cobra generates hold no list of commands. Each time the user presses the tab key, the script runs `apothikarios __complete` with what has been typed so far, and the executable prints the suggestions. `__complete` is a hidden command that cobra adds to the executable: it is meant for the scripts, it does not appear in the help, and it does not print any script. The `completion` command of cobra, which does print them, stays disabled (`REQ-108`).

### Generating the scripts

A small Go program of the repository, which is not part of the package, writes the three scripts from the same command definitions as the executable. `make package` runs it once, on the machine that builds the packages, and adds its output to the package of every architecture, since the scripts do not depend on it.

### Installed files

The package installs each script in the directory where its shell looks for the completions of other packages:

| Shell | File |
| ----- | ---- |
| bash  | `/usr/share/bash-completion/completions/apothikarios` |
| zsh   | `/usr/share/zsh/vendor-completions/_apothikarios` |
| fish  | `/usr/share/fish/vendor_completions.d/apothikarios.fish` |

They are ordinary files of the package, so `dpkg` updates and removes them with it, and the package needs no maintainer scripts.

The package depends on `bash-completion` (`Depends`), because the bash script does not work without it. It does not depend on zsh or fish, whose completion needs nothing else.

### What is completed

- The commands and their options, each with its short description, the same text that `--help` shows.
- The kind of resource in `snapshot create`: `mirror` or `local-repo`.
- The name of the resource in every command that takes one: the `inspect` commands, `mirror update`, `local-repo packages`, `local-repo sync` and `snapshot create`. Only the names of the kind that the command works on are suggested; in `snapshot create`, those of the kind already typed.

The values of the options are not completed: nothing is suggested after `--output` or `--config`, not even files.

### Where the names come from

The names are read from the configuration file that the command itself would use: the one of `--config` if it has been typed, then the one of `APOTHIKARIOS_CONFIG`, then the default one ([0006](0006-locations.md)). The file has to pass the same checks as in `config check`; if it does not, or if it does not exist, no name is suggested. The completion never offers to create a missing file, even though it runs in a terminal.

The completion does not contact aptly, does not take the lock and does not write any file.

### Logs and telemetry

The completion writes no logs, whatever `SLOG_LEVEL` says, and does not start the telemetry, even when `ENABLE_TELEMETRY` is set. This is an exception to the conventions that every other command follows. Since it does not use the configuration of the logs, a value of `SLOG_LEVEL` that is not valid does not prevent it from working.

## Alternatives considered

- Generating the scripts in the `postinst` script of the package, by running the installed executable. Discarded: `dpkg` would not know the files, so a `postrm` script would have to remove them.
- Generating the scripts with a command of the executable, visible or hidden. Discarded because `REQ-108` rules it out: the package is the only way to install the completion.
- Suggestions without descriptions. Discarded: the descriptions are already written for `--help`, and they explain each command while the user types.
- Completing the values of `--output` and the files of `--config`. Discarded by the developer.
- Keeping the telemetry during the completion. Discarded because each press of the tab key could wait for the telemetry server, up to 5 seconds when it does not answer.
- Recommending or suggesting `bash-completion` instead of depending on it. Discarded: the completion of bash could be missing after installing the package, although `REQ-108` says that it is installed.

## Consequences

- Positive: the suggestions always match the installed version, because the executable itself gives them.
- Positive: a command or an option added later is completed without changing the scripts.
- Negative: the package is no longer free of dependencies. `dpkg --install` fails when `bash-completion` is missing, so the Docker image and the installation test of the CI, which install the package that way, have to install it first. `apt-get install` installs it by itself.
- Negative: servers and containers without interactive users also get `bash-completion`, about 2 MB.
- Negative: an error in the configuration makes the names disappear from the completion without saying why. `config check` gives the reason.
- Conditions: the list of installed files of [0006](0006-locations.md) includes the three scripts.

## Considerations

- A resource that is in aptly but not in the configuration is not suggested, although the `inspect` commands, which read from aptly, can show it when its name is typed.
- The configuration is checked as `config check` does, so a file that the user can read but not write is an error ([0004](0004-configuration-validation-with-json-schema.md)), and its names are not suggested either.
- Installing the scripts does not turn on the completion of the shell itself. In Ubuntu, `bash-completion` is loaded by login shells and by the `.bashrc` that new users get, but the `.bashrc` of root has those lines commented out. The completion of zsh is turned on by `compinit`, which Ubuntu runs for every user; in other distributions, the user may have to run it in their `.zshrc`.
