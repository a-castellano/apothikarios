# Installation

Apothikarios is distributed as a Debian package, `apothikarios`, for `amd64` and `arm64`. It installs:

- the executable at `/usr/bin/apothikarios`;
- the JSON Schema of the configuration at `/usr/share/apothikarios/config.schema.json`, for editors that check the file while you write it (see [Configuration](configuration.md#checking-the-file-in-your-editor));
- its changelog at `/usr/share/doc/apothikarios/changelog.Debian.gz`.

The package does not create any configuration file or directory, and does not install any systemd unit. Apothikarios creates the configuration file when you ask for it, and writes the systemd units of its timer when you install the timer.

Apothikarios does not need to run on the aptly server: it only needs to reach the aptly API, and, for local repos, the directories that hold their packages.

## From the Windmaker APT repository

The package is published in the Windmaker APT repository, signed with the Windmaker key. As root, download the key and add the repository:

```sh
install -d -m 0755 /etc/apt/keyrings
wget -qO /etc/apt/keyrings/windmaker.gpg http://packages.windmaker.net/WINDMAKER-GPG-KEY.pub
cat > /etc/apt/sources.list.d/windmaker.sources <<'EOF'
Types: deb
URIs: http://packages.windmaker.net
Suites: any
Components: main
Architectures: amd64 arm64
Signed-By: /etc/apt/keyrings/windmaker.gpg
EOF
```

Then install the package:

```sh
apt-get update
apt-get install apothikarios
```

Check that it runs:

```console
$ apothikarios --version
apothikarios 0.1.0
```

## From the source code

The package can also be built from the [repository](https://git.windmaker.net/a-castellano/apothikarios). The build runs in the development container of the project, which needs `podman` and `podman-compose`:

```sh
git clone https://git.windmaker.net/a-castellano/apothikarios.git
cd apothikarios
podman compose -f development/docker-compose.yml up -d
podman compose -f development/docker-compose.yml exec golang make package
```

`make package` writes one package per architecture, `build/package/apothikarios_<version>_amd64.deb` and `build/package/apothikarios_<version>_arm64.deb`. Install the one of your machine with `apt-get install ./build/package/apothikarios_<version>_<architecture>.deb`.

The version comes from the Git tags of the repository: `0.1.0` on the tag `v0.1.0`, `0.1.0+git3.abc1234` three commits after it, and `0.0.0~git<date>.<hash>` in a repository without tags. A working tree with uncommitted changes adds `.dirty` at the end.

## Container images

A container image that runs Apothikarios installs it from the package too, as above. Inside a container there is no terminal and usually no systemd: run `apothikarios state maintain` from the scheduler of your platform instead (see [Running Apothikarios regularly](timer.md#without-systemd)).

## Next steps

1. Write the configuration file: [Configuration](configuration.md) explains where it is stored and how to create it.
2. Run `apothikarios state check` to check that Apothikarios reaches aptly and to see what it would create.
3. Run `apothikarios state maintain --dry-run`, then `apothikarios state maintain`.
4. Install the timer, so that `state maintain` runs regularly: see [Running Apothikarios regularly](timer.md).
