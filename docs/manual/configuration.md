# Configuration

The whole configuration of Apothikarios is a single YAML file. This chapter explains where that file is stored, how to create and check it, its general rules, and its first sections: how Apothikarios reaches aptly and where it keeps its state. The following chapters describe the schedules and every kind of resource.

Logs and telemetry are not part of the file: they are configured with environment variables (see [Commands](commands.md#logs-and-environment-variables)).

## Where the file is stored

The file is named `config.yaml`, and its default location depends on the user that runs Apothikarios:

| User | Configuration file |
| ---- | ------------------ |
| root | `/etc/apothikarios/config.yaml` |
| any other | `$XDG_CONFIG_HOME/apothikarios/config.yaml`, which is `~/.config/apothikarios/config.yaml` when `XDG_CONFIG_HOME` is not set |

A user other than root only uses their own location: Apothikarios never reads `/etc/apothikarios/` for them.

The user that runs Apothikarios has to be able to read and write the file, even though Apothikarios never changes it: a file that this user can only read is an error, and the command stops. Keep the file owned by that user, as `config init` creates it.

Another path can be given in two ways. The `--config` option of any command takes precedence over the environment variable `APOTHIKARIOS_CONFIG`, which takes precedence over the default location:

```sh
apothikarios --config /srv/aptly/apothikarios.yaml state check
APOTHIKARIOS_CONFIG=/srv/aptly/apothikarios.yaml apothikarios state check
```

## Creating the file

`apothikarios config init` creates the file at the path that applies. It also creates the missing directories of that path. The directories are created with mode `0700` and the file with mode `0600`, so that only your user can read them: the file may hold the password of the aptly API. Apothikarios never changes the permissions of a directory or a file that already exists, and `config init` refuses to overwrite an existing file.

When any other command runs in a terminal and the file does not exist, Apothikarios offers to create it:

```console
$ apothikarios state check
The configuration file /home/aptly/.config/apothikarios/config.yaml does not exist. Do you want to create it? [y/N] y
configuration file /home/aptly/.config/apothikarios/config.yaml has been created: edit it and run the command again
```

Without a terminal, as from a timer, a missing file is an error, and nothing is created.

The new file starts with the schema line described below, followed by an example configuration with one resource of each kind, entirely commented out, so that nothing happens in aptly until you edit it. Uncomment the parts you need and change their values.

Apothikarios only writes the file when it creates it. It never rewrites an existing configuration, so your comments and formatting are kept.

## Checking the file in your editor

The syntax of the configuration is described by a [JSON Schema](https://json-schema.org/), which Apothikarios applies every time it reads the file. The same schema is published for each version of Apothikarios at:

```text
https://apothikarios.windmaker.net/v<version>.schema.json
```

such as `https://apothikarios.windmaker.net/v0.1.0.schema.json`. The package also installs it at `/usr/share/apothikarios/config.schema.json`.

Editors that use [yaml-language-server](https://github.com/redhat-developer/yaml-language-server), such as Visual Studio Code with the YAML extension, or Neovim and Helix with that language server, check the file while you write it when its first line points to the schema. Keep this line at the start of the file, pointing to the schema of the version you use:

```text
# yaml-language-server: $schema=https://apothikarios.windmaker.net/v0.1.0.schema.json
```

`config init` writes the line with the version of the executable that creates the file. After an upgrade, change the version in the line yourself. Development builds point to `https://apothikarios.windmaker.net/dev.schema.json`, the schema of the development branch.

The line is only for editors: Apothikarios ignores it, and always checks the file against the schema embedded in its own executable.

## General rules

- The keys that Apothikarios defines, such as `snapshot_retention`, are written in `snake_case`. A key that Apothikarios does not know is an error.
- Resources, GPG keys and webhook endpoints are written as maps keyed by a name that you choose, such as `nodejs` or `internal`. That name identifies the entry: other parts of the configuration refer to it by name, and a reference to a name that does not exist is an error. Names cannot contain `~`, which separates the parts of snapshot names.
- Every resource and every webhook endpoint accepts a `comment` field, free text that belongs only to Apothikarios: it is never sent to aptly. YAML comments, which start with `#`, are allowed too and ignored.
- A value that starts with `*` has to be written between quotes, because YAML would read it as an alias: `hour: "*"`.
- Snapshot names are always written between quotes.

The top-level keys of the file are:

| Key | Required | Described in |
| --- | -------- | ------------ |
| `api` | yes | [The aptly API](#the-aptly-api) |
| `state_file` | no | [The state file](#the-state-file) |
| `execution_schedule` | no | [Running Apothikarios regularly](timer.md) |
| `gpg` | no | [GPG keys](gpg-keys.md) |
| `local_repos` | no | [Local repos](local-repos.md) |
| `mirrors` | no | [Mirrors](mirrors.md) |
| `merges` | no | [Merges](merges.md) |
| `publications` | no | [Publications](publications.md) |
| `webhooks` | no | [Webhooks](webhooks.md) |

## The aptly API

`api` says how Apothikarios reaches the aptly API, and it is the only required key. It takes exactly one of:

- `url`: the base URL of the aptly server, with `http://` or `https://`. It may include a path, when aptly is behind a reverse proxy under one; Apothikarios adds the API paths, such as `/api/version`, to it.
- `socket`: the absolute path of the Unix socket on which aptly serves its API, as started with `aptly api serve -listen=unix:///run/aptly/aptly.sock`.

`credentials` holds the `username` and the `password` for basic authentication, when aptly is behind a proxy that requires it. When it is present, both fields are required.

The smallest valid configuration only says where aptly is:

```yaml
api:
  url: "http://localhost:8080"
```

With HTTPS, a reverse proxy under a path and basic authentication:

```yaml
api:
  url: "https://repo.example.com/aptly"
  credentials:
    username: "apothikarios"
    password: "a-long-random-password"
```

Through a Unix socket:

```yaml
api:
  socket: "/run/aptly/aptly.sock"
```

Over HTTPS, Apothikarios trusts the certificate authorities that the system trusts. A certificate signed by an internal CA is accepted once that CA is installed in the system. Certificate verification cannot be disabled.

With `url`, Apothikarios uses the proxy given by the environment variables `HTTP_PROXY`, `HTTPS_PROXY` and `NO_PROXY`, when they are set; requests to `localhost` or to a loopback address never go through it. With `socket`, the user that runs Apothikarios needs permission to write to the socket.

Each request waits at most 30 seconds for an answer. Long operations, such as updating a mirror or publishing, run as aptly tasks, which Apothikarios follows until they end, however long they take. When the database of aptly is held by another process, such as an `aptly` command run by hand, Apothikarios retries the request up to 5 times, waiting 1 second before the first retry and twice as long before each following one, up to 30 seconds; after that, the step fails.

The password is stored in the file in plain text, so protect the file: `config init` already creates it readable only by your user. Apothikarios never shows the password: not in its output, its logs, its error messages or its webhooks.

## The state file

The state file records, for each resource and each of its schedules, the last time the scheduled action succeeded (see [Introduction](introduction.md#scheduled-actions-and-the-state-file)). It is a JSON file that Apothikarios manages by itself; you never need to edit it. The lock that keeps two executions from running at the same time is the file `state.lock`, in the same directory.

By default, the state file is `state.json` in a directory that depends on the user:

| User | State file |
| ---- | ---------- |
| root | `/var/lib/apothikarios/state.json` |
| any other | `$XDG_STATE_HOME/apothikarios/state.json`, which is `~/.local/state/apothikarios/state.json` when `XDG_STATE_HOME` is not set |

`state_file` gives another absolute path:

```yaml
api:
  url: "http://localhost:8080"
state_file: "/srv/apothikarios/state.json"
```

Apothikarios creates the file and its directory when they are missing, with modes `0600` and `0700`. A state file that cannot be read, or that is not valid, is an error: Apothikarios stops instead of guessing.

Keep the state file on a local filesystem. With NFS 4.2 the lock works between machines, but a network filesystem is not recommended.

When a resource or one of its schedules is removed from the configuration, its entries are removed from the state file too.

## Checking the configuration

`apothikarios config check` checks the configuration in three steps, and reports every error it finds, not just the first one:

1. The file has to exist, be readable and writable by the user that runs Apothikarios, and be valid YAML. Otherwise, that is the only error reported: for YAML, the error of the parser, with its line.
2. The file has to follow the schema: known keys, required fields, the type and range of every value, and fields that exclude or require each other.
3. The configuration has to be consistent: every reference names something that exists, schedules are valid, promotions do not loop, the retention of a mirror or a local repo keeps as many snapshots as its users need, and nothing is duplicated, such as two publications with the same prefix and distribution or two mirrors of the same repository.

Each error names the resource and the field where it is:

```console
$ apothikarios config check
configuration /etc/apothikarios/config.yaml is not valid
```

followed by one error record per problem, such as:

```text
local_repo internal: colour: is not a key of the configuration
local_repo internal: packages_folder: "relative/path" is not valid: it must be an absolute path
local_repo internal: snapshot_schedule is required with snapshot_on_schedule
```

Every other command runs the same check first, and does nothing else when the configuration has errors: it ends with exit code `1`. How errors are written, and how to read them as JSON, is described in [Commands](commands.md#output).

`config check` does not contact aptly. Some problems only show up against the server, such as missing credentials or a mirror that differs from the configuration; `apothikarios state check` finds them (see [Commands](commands.md#state-check)).
