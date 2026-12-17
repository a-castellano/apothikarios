# 0006. Locations

- Status: Accepted
- Date: 2026-11-28

## Context

Apothikarios needs to know where its own files are: the executable, the schema that validates the configuration ([0004](0004-configuration-validation-with-json-schema.md)), the configuration file and the state file.

Several requirements constrain those locations:

- Apothikarios is installed following the Filesystem Hierarchy Standard (FHS), and the executable can create the configuration file (`REQ-104`).
- The configuration file has a default location, which an environment variable can change (`REQ-008`).
- The state file has a default location for root and another one for any other user, following the XDG Base Directory Specification, unless the configuration says otherwise (`REQ-036`).
- Apothikarios may be run by a user who is not an administrator, from a systemd user timer (`REQ-089`), and also from cron or from a container (`REQ-092`).
- The configuration file may hold the API credentials (`REQ-006`).

## Decision

Apothikarios is installed with a system package. A container image that includes Apothikarios installs it from that package too. The package installs:

- the executable at `/usr/bin/apothikarios`;
- the schema of the configuration at `/usr/share/apothikarios/config.schema.json`, the same file that is published at the versioned URL of [0004](0004-configuration-validation-with-json-schema.md);
- the completion scripts of bash, zsh and fish, at the locations that [0014](0014-shell-completion.md) gives.

The package does not create any configuration file or directory.

The configuration file is named `config.yaml`. Its default location depends on the user that runs Apothikarios, in the same way as the state file (`REQ-036`):

| User         | Configuration file                         | State file directory              |
| ------------ | ------------------------------------------ | --------------------------------- |
| root         | `/etc/apothikarios/config.yaml`            | `/var/lib/apothikarios/`          |
| any other    | `$XDG_CONFIG_HOME/apothikarios/config.yaml` | `$XDG_STATE_HOME/apothikarios/`   |

When `XDG_CONFIG_HOME` is not set, it is `~/.config`, as the XDG Base Directory Specification says, so the file is `~/.config/apothikarios/config.yaml`. A user other than root only uses their own location: Apothikarios never falls back to `/etc/apothikarios/` for them.

The environment variable `APOTHIKARIOS_CONFIG` holds the full path of the configuration file. When it is set, Apothikarios uses that path instead of the default location, whatever the user (`REQ-008`).

When the configuration file does not exist at the path that applies, the default one or the one in `APOTHIKARIOS_CONFIG`, Apothikarios checks whether it runs in a terminal:

- In a terminal, it offers the user to create the file at that path.
- Without a terminal, as when it runs from a timer, from cron or from a container, there is nobody to answer. Apothikarios reports the error and stops, without creating anything.

When the executable creates the configuration file, whether through `config init` or because the user accepted the offer, it also creates the directories of the path that do not exist. The file and those directories belong to the user that runs Apothikarios, and only that user can access them: the directories are created with mode `0700` and the file with mode `0600`.

The units of the systemd timer are not part of this decision: they belong to the decision on systemd integration. Apothikarios creates the timer only when the configuration asks for it (`REQ-090`).

## Alternatives considered

- Installing the executable at `/usr/local/bin/`, which the FHS keeps for software that the package manager does not install. Discarded because Apothikarios is installed with a package.
- A configuration file installed by the package, such as an example in `/etc/apothikarios/`. Discarded: the package creates no configuration, and the executable creates it when the user asks for it.
- Other names for the file, such as `apothikarios.yaml`, or the `.yml` extension. Discarded in favour of `config.yaml`: the directory already carries the name of the program.
- Several environment variables, for example one for the directory and one for the file. Discarded: one variable with the full path is enough.
- Looking for the file of a user other than root in their own location first and in `/etc/apothikarios/` next, as many programs do. Discarded because it is less predictable: a user without a file of their own would use the configuration of root without knowing it.
- Directories that everyone can read, with only the file restricted. Discarded: the directories only hold the configuration, so nobody else needs to enter them.

## Consequences

- Positive: the configuration file and the state file follow the same rule, so a user only has to learn where Apothikarios keeps its files once.
- Positive: the file that may hold the API credentials can only be read by its owner from the moment it is created.
- Positive: a run without a terminal never stops waiting for an answer.
- Negative: a user other than root cannot share the configuration of root. They have to copy it to their own location or point `APOTHIKARIOS_CONFIG` to it, if they are allowed to read it.
- Conditions: the units of the systemd timer belong to the decision on systemd integration. The name of the state file inside its directory belongs to the decision on the state file format.

## Considerations

- Root is recognized by the effective user ID, so `sudo apothikarios` uses `/etc/apothikarios/config.yaml`, not the file of the user who runs `sudo`.
- A container usually runs as root, so Apothikarios looks for `/etc/apothikarios/config.yaml` inside it. The file can be mounted there, or `APOTHIKARIOS_CONFIG` can point to wherever it is mounted.
- The modes only apply to what the executable creates. If the directory or the file already exist, for example because the user created them by hand, Apothikarios leaves their permissions as they are.
