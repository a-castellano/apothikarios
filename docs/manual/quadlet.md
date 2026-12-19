# Example: aptly and Apothikarios with Quadlet

This chapter installs a whole repository server on one machine, with aptly and Apothikarios in containers that systemd manages through [Quadlet](https://docs.podman.io/en/latest/markdown/podman-systemd.unit.5.html), the part of podman that turns `.container` and `.network` files into systemd units. At the end:

- aptly runs all the time, as `aptly.service`, and serves the published repositories on port 8080;
- Apothikarios runs every 15 minutes, as `apothikarios.service`, started by a timer: each execution is a new container that runs `state maintain` and ends;
- the configuration, the state, the keys and the packages of both are ordinary files and directories of the host, so containers can be removed and created again without losing anything.

Everything runs as an ordinary user, with rootless podman. The example was run with podman 6.2.1. The podman 5.7 of Ubuntu 26.04 also accepts its files, but the podman 4.9 of Ubuntu 24.04 is too old for them.

## The directories of the host

All the files are stored under `~/repository`:

| Host, under `~/repository` | Container | Content |
| -------------------------- | --------- | ------- |
| `aptly/aptly.conf` | aptly: `/etc/aptly.conf` | The configuration of aptly. |
| `aptly/data/` | aptly: `/var/lib/aptly` | The database, the package pool and the published repositories. It needs as much space as the repositories do. |
| `aptly/home/` | aptly: `/var/lib/aptly-api` | The home directory of the user that runs aptly: its GPG keyrings, in `.gnupg/`, and the passphrase of the signing key. |
| `apothikarios/config.yaml` | Apothikarios: `/etc/apothikarios/config.yaml` | The [configuration file](configuration.md). |
| `apothikarios/state/` | Apothikarios: `/var/lib/apothikarios` | The [state file](configuration.md#the-state-file) and its lock. |
| `packages/` | Apothikarios: `/srv/packages` | The `.deb` files of the [local repos](local-repos.md), one directory per repo. aptly does not need them: Apothikarios uploads them through the API. |

Create them before anything else, because podman does not start a container when a file or directory that it mounts is missing:

```sh
mkdir -p ~/repository/aptly/data/public ~/repository/aptly/home/.gnupg
mkdir -p ~/repository/apothikarios/state ~/repository/packages/internal
chmod 700 ~/repository/aptly/home ~/repository/aptly/home/.gnupg ~/repository/apothikarios
```

## The configuration of aptly

`~/repository/aptly/aptly.conf`:

```text
# The database, the package pool and the published repositories
root_dir: /var/lib/aptly

log_level: info
log_format: default

# Retry opening the database while another process holds it
database_open_attempts: 10

# The image publishes the repositories with aptly serve, not with the API
serve_in_api_mode: false

# Sign and verify with the gpg of the image
gpg_provider: gpg
```

## The signing key

[Signing keys](gpg-keys.md#signing-keys) have to be on the aptly server already: create a new one, or import one that you already have. Both ways use this function, which runs the `gpg` of the aptly image with the directory that aptly will use as its home:

```sh
aptly_gpg() {
  podman run --rm --interactive --env LANG=C.UTF-8 --userns keep-id:uid=999,gid=999 \
    -v ~/repository/aptly/home:/var/lib/aptly-api \
    harbor.windmaker.net/services/aptly:1.6.3 gpg "$@"
}
```

Without `LANG`, `gpg` would store a name with accents wrongly in the key.

### Creating a key

This creates a passphrase, and then a key protected by it:

```sh
(umask 077; head -c 32 /dev/urandom | base64 | tr -d '\n' > ~/repository/aptly/home/release.pass)

aptly_gpg --batch --pinentry-mode loopback --passphrase-file /var/lib/aptly-api/release.pass \
  --quick-gen-key 'Example repository <repo@example.com>' ed25519 sign never
```

### Importing a key

To use a key that you already have instead, export it on the machine that has it, with `gpg --armor --export-secret-keys <fingerprint> > release.key`, and copy `release.key` to the host of the containers. Import it there, and remove the file, which holds the private key:

```sh
aptly_gpg --batch --import < release.key
rm release.key
```

The imported key keeps its passphrase. Write it in the file that aptly reads:

```sh
(umask 077; printf 'Passphrase: '; stty -echo; IFS= read -r passphrase; stty echo
  printf '%s' "$passphrase" > ~/repository/aptly/home/release.pass)
```

If the key has no passphrase, skip this file and leave `passphrase_file` out of the configuration of Apothikarios.

### The fingerprint and the public key

The configuration of Apothikarios needs the fingerprint of the key:

```console
$ aptly_gpg --list-secret-keys
/var/lib/aptly-api/.gnupg/pubring.kbx
-------------------------------------
sec   ed25519 2026-12-18 [SC]
      00B06B1C8C57CC65C6986D983DB4DC1B22DDA16A
uid           [ultimate] Example repository <repo@example.com>
```

APT clients need its public part. Anything in `data/public/` is served next to the repositories, so export it there, with the fingerprint of your key:

```sh
aptly_gpg --armor --export 00B06B1C8C57CC65C6986D983DB4DC1B22DDA16A > ~/repository/aptly/data/public/release.asc
```

## The configuration of Apothikarios

`~/repository/apothikarios/config.yaml`, with a local repo for your own packages, a mirror of the repository of aptly, which is small, and a publication of each one:

```yaml
api:
  url: "http://aptly:8081"
gpg:
  signing_keys:
    release:
      key_id: 00B06B1C8C57CC65C6986D983DB4DC1B22DDA16A
      passphrase_file: "/var/lib/aptly-api/release.pass"
  verification_keys:
    keys:
      aptly:
        key_ids:
          - 78D6517AB92E22947F577996A0546A43624A8331
        keyserver: "hkps://keyserver.ubuntu.com"
local_repos:
  internal:
    packages_folder: "/srv/packages/internal"
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 10
mirrors:
  aptly:
    original_repo:
      url: "http://repo.aptly.info/release"
      distribution: "resolute"
      components:
        - main
      architectures:
        - amd64
    update_schedule:
      weekday: "*"
      hour: 6
      minute: 0
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 10
publications:
  internal:
    prefix: "internal"
    distribution: "resolute"
    signing_key: release
    update_trigger: "update_on_new_snapshot"
    components:
      main:
        local_repo: internal
  aptly:
    prefix: "aptly"
    distribution: "resolute"
    signing_key: release
    update_trigger: "update_on_new_snapshot"
    components:
      main:
        mirror: aptly
```

Replace the `key_id` of `release` with the fingerprint of your key. The paths and the address are those that the containers see, not those of the host:

- `api.url` names the container of aptly, which the network of the next section lets Apothikarios find by its name.
- `packages_folder` is a path inside the container of Apothikarios, and `passphrase_file` one inside the container of aptly, which is the one that reads it.

There is no `execution_schedule`: here the frequency is written in the timer.

Only your user should read the file:

```sh
chmod 600 ~/repository/apothikarios/config.yaml
```

## The units

The three Quadlet files go in `~/.config/containers/systemd/`, and the timer, which is an ordinary systemd unit, in `~/.config/systemd/user/`:

```sh
mkdir -p ~/.config/containers/systemd ~/.config/systemd/user
```

### The network

`~/.config/containers/systemd/aptly.network`:

```ini
[Unit]
Description=Network of aptly and Apothikarios

[Network]
NetworkName=aptly
```

### aptly

`~/.config/containers/systemd/aptly.container`:

```ini
[Unit]
Description=aptly: API and published repositories

[Container]
Image=harbor.windmaker.net/services/aptly:1.6.3
ContainerName=aptly
Network=aptly.network
PublishPort=8080:8080
UserNS=keep-id:uid=999,gid=999
Volume=%h/repository/aptly/aptly.conf:/etc/aptly.conf:ro
Volume=%h/repository/aptly/data:/var/lib/aptly
Volume=%h/repository/aptly/home:/var/lib/aptly-api
HealthCmd=bash -c "exec 3<>/dev/tcp/127.0.0.1/8081" || exit 1
HealthInterval=30s
Notify=healthy
StopTimeout=120

[Service]
Restart=on-failure
TimeoutStartSec=300
TimeoutStopSec=150

[Install]
WantedBy=default.target
```

- `PublishPort` only publishes port 8080, where aptly serves the repositories. The API listens on port 8081 without any authentication, so it is not published: only the containers of the network reach it.
- `UserNS` makes your user of the host the user `aptly-api` of the container, whose ID is 999. The files of `aptly/` therefore belong to you, and you can read them and copy them without being root.
- `HealthCmd` and `Notify=healthy` make systemd wait until the API accepts connections before it considers aptly started. Apothikarios does not wait for aptly: an execution that cannot reach it ends with exit code `3`.
- `StopTimeout` and `TimeoutStopSec` give aptly time to finish the task that it is running, such as a publication, before it is killed.
- `TimeoutStartSec` leaves time to download the image the first time.

### Apothikarios

`~/.config/containers/systemd/apothikarios.container`:

```ini
[Unit]
Description=Apothikarios: bring aptly to the state of its configuration
Requires=aptly.service
After=aptly.service

[Container]
Image=harbor.windmaker.net/services/apothikarios:v0.1.1
ContainerName=apothikarios
Network=aptly.network
Timezone=local
LogDriver=none
Volume=%h/repository/apothikarios/config.yaml:/etc/apothikarios/config.yaml
Volume=%h/repository/apothikarios/state:/var/lib/apothikarios
Volume=%h/repository/packages:/srv/packages:ro

[Service]
Type=oneshot
```

- `Type=oneshot` is for a command that does its work and ends. The image runs `apothikarios state maintain` by default, so there is no command to write.
- `Timezone=local` gives the container the time zone of the host. Without it the container uses UTC, and so would the schedules of the configuration.
- `config.yaml` is mounted with write permission, although Apothikarios never changes it, because a file that it cannot write is an error (see [Configuration](configuration.md#where-the-file-is-stored)). The packages are only read.
- `LogDriver=none` avoids duplicated lines: systemd already sends the output of the command to the journal, and podman would write it there again.
- Apothikarios runs as root inside the container, which with rootless podman is your user of the host. `state/` therefore belongs to you too.

To send logs, traces and metrics to an OpenTelemetry collector, add its address to `[Container]`. This one is for a collector that runs on the same host, which containers reach as `host.containers.internal`:

```ini
Environment=ENABLE_TELEMETRY=true
Environment=OTEL_EXPORTER_OTLP_ENDPOINT=http://host.containers.internal:4317
```

Telemetry is never configured in `config.yaml` (see [Logs and environment variables](commands.md#logs-and-environment-variables)). For the commands that you run by hand, add the same variables to the script below, with `--env`.

### The timer

`~/.config/systemd/user/apothikarios.timer`:

```ini
[Unit]
Description=Run Apothikarios every 15 minutes

[Timer]
OnCalendar=*:0/15
Persistent=true

[Install]
WantedBy=timers.target
```

Write this timer by hand, and do not use `timer install` as the same user: it writes units with these same names, which run the Apothikarios of the host instead of the container. Inside the container there is no systemd, so every execution reports `timer: not installed`, which is right here.

## A command to run Apothikarios by hand

The service covers the regular executions, but some commands are run by hand, and Apothikarios only asks whether to remove a resource in a terminal. This script runs any command in a container with the same files as the service. Create its directory if you do not have it, with `mkdir -p ~/.local/bin`, and then `~/.local/bin/apothikarios`:

```sh
#!/bin/sh
# Runs Apothikarios in a container, with the same files as apothikarios.service.
terminal=
if [ -t 0 ]; then terminal="--interactive --tty"; fi
exec podman run --rm $terminal --network aptly --tz local \
  -v "$HOME/repository/apothikarios/config.yaml:/etc/apothikarios/config.yaml" \
  -v "$HOME/repository/apothikarios/state:/var/lib/apothikarios" \
  -v "$HOME/repository/packages:/srv/packages:ro" \
  harbor.windmaker.net/services/apothikarios:v0.1.1 apothikarios "$@"
```

```sh
chmod 755 ~/.local/bin/apothikarios
```

`~/.local/bin` has to be in your `PATH`. Since the script and the service share the directory of the state file, they share the lock too, and never run at the same time.

## Starting everything

Copy some `.deb` files into `~/repository/packages/internal/`. Here there is one, `nfpm`. Then make systemd read the new files, and start aptly:

```sh
systemctl --user daemon-reload
systemctl --user start aptly.service
```

aptly starts with the machine because of its `[Install]` section, which Quadlet applies by itself: units written by Quadlet are never enabled with `systemctl enable`. Until something is published, the log of aptly repeats that `aptly serve` exited and is started again, which is normal.

Check the configuration, and what the first execution would do:

```console
$ apothikarios config check
configuration /etc/apothikarios/config.yaml is valid
$ apothikarios state maintain --dry-run
dry run: nothing has been changed
to create: mirror aptly
to create: local_repo internal
to create: publication aptly
to create: publication internal
would do: verification_key.added  verification_key aptly  keys 78D6517AB92E22947F577996A0546A43624A8331
would do: local_repo.created  local_repo internal
would do: local_repo.updated  local_repo internal  packages +1 -0
would do: snapshot.created  local_repo internal  snapshot local_repo~internal~snapshot~managed~20261218120757
would do: mirror.created  mirror aptly
would do: publication.created  publication internal
waiting: publication aptly for main
```

Run the service once, and read its output in the journal:

```console
$ systemctl --user start apothikarios.service
$ journalctl --user -t apothikarios -o cat
to create: mirror aptly
to create: local_repo internal
to create: publication aptly
to create: publication internal
done: verification_key.added  verification_key aptly  keys 78D6517AB92E22947F577996A0546A43624A8331
done: local_repo.created  local_repo internal
done: local_repo.updated  local_repo internal  packages +1 -0
done: snapshot.created  local_repo internal  snapshot local_repo~internal~snapshot~managed~20261218120808  packages +1 -0
done: mirror.created  mirror aptly
done: publication.created  publication internal
waiting: publication aptly for main
timer: not installed
```

The publication `aptly` waits for the first update of its mirror, which is due at 06:00. [`mirror update`](commands.md#mirror-update) does it at once:

```console
$ apothikarios mirror update aptly
to create: publication aptly
done: mirror.updated  mirror aptly  packages +3 -0
done: snapshot.created  mirror aptly  snapshot mirror~aptly~snapshot~managed~20261218120930  packages +3 -0
done: publication.created  publication aptly
```

Finally, start the timer, and let your user run services without a session open:

```sh
systemctl --user enable --now apothikarios.timer
sudo loginctl enable-linger "$USER"
```

Without lingering, both aptly and the timer stop when you log out, and do not start with the machine.

```console
$ systemctl --user list-timers apothikarios.timer
NEXT                            LEFT LAST PASSED UNIT               ACTIVATES
Fri 2026-12-18 13:15:00 CET 2min 30s -         - apothikarios.timer apothikarios.service
```

## Using the repositories

On a client, as root, with the name of your server instead of `repo.example.com`:

```sh
install -d /etc/apt/keyrings
curl -fsS http://repo.example.com:8080/release.asc -o /etc/apt/keyrings/repository.asc
cat > /etc/apt/sources.list.d/repository.list <<'END'
deb [signed-by=/etc/apt/keyrings/repository.asc] http://repo.example.com:8080/internal resolute main
deb [signed-by=/etc/apt/keyrings/repository.asc] http://repo.example.com:8080/aptly resolute main
END
apt-get update
```

aptly only serves HTTP. For HTTPS, put a reverse proxy in front of port 8080.

## Daily use

- Adding packages: copy them into `~/repository/packages/internal/`. The next execution adds them, takes a snapshot and updates the publication.
- Changing the configuration of Apothikarios: edit `config.yaml` and run `apothikarios config check`. The next execution applies it; nothing has to be restarted.
- Changing the configuration of aptly: edit `aptly.conf` and run `systemctl --user restart aptly.service`.
- Adding a mirror: declare it in `config.yaml`, with its verification key and its publication, and run `apothikarios config check`. Then run `apothikarios mirror update <name>`, which creates it and does its first update at once, instead of waiting for its schedule.
- Adding another local repo: create its directory under `~/repository/packages/`, which is already mounted, and declare it with its path under `/srv/packages/`.
- Removing a resource: remove it from the configuration, run `apothikarios state maintain` in a terminal and accept its removal (see [Commands](commands.md#resources-missing-from-the-configuration)).

Stop the timer before you stop aptly for maintenance: `apothikarios.service` requires `aptly.service`, so the next execution would start aptly again. Stopping or restarting aptly also interrupts an execution that is running.

### Upgrading

The units name a version of each image, so neither of them changes until you decide it.

For Apothikarios, change the version in `apothikarios.container` and in the script, then make systemd read the file again. The next execution uses the new image:

```sh
podman pull harbor.windmaker.net/services/apothikarios:<version>
systemctl --user daemon-reload
```

For aptly, change the version in `aptly.container`, then:

```sh
systemctl --user stop apothikarios.timer
systemctl --user daemon-reload
systemctl --user restart aptly.service
systemctl --user start apothikarios.timer
```

### Backups

Everything that cannot be downloaded again is under `~/repository`, together with the units and the script. Stop the timer and aptly first, so that the database does not change during the copy:

```sh
systemctl --user stop apothikarios.timer apothikarios.service aptly.service
tar -czf repository-backup.tar.gz -C ~ repository
systemctl --user start aptly.service apothikarios.timer
```

`tar` warns that it ignores the sockets of `.gnupg/`, which `gpg` creates again when it needs them. The copy holds the private signing key and its passphrase: protect it as you protect them.
