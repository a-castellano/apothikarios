# Installation

Apothikarios is distributed as a Debian package, `apothikarios`, for `amd64` and `arm64`. It installs:

- the executable at `/usr/bin/apothikarios`;
- the JSON Schema of the configuration at `/usr/share/apothikarios/config.schema.json`, for editors that check the file while you write it (see [Configuration](configuration.md#checking-the-file-in-your-editor));
- the completion scripts of bash, zsh and fish, which complete the commands when you press the tab key (see [Shell completion](#shell-completion));
- its changelog at `/usr/share/doc/apothikarios/changelog.Debian.gz`.

The package depends on `bash-completion`, which the completion of bash needs. `apt-get install` installs it too, but `dpkg --install` does not: install `bash-completion` first if you use `dpkg`.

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
apothikarios 0.1.1
```

### Upgrading from 0.1.0

Version `0.1.0` did not depend on `bash-completion`. `apt-get upgrade` never installs new packages, so on a machine without `bash-completion` it lists `apothikarios` among the packages that have been kept back, and leaves `0.1.0` installed. Upgrade it with either of these commands, as root:

```sh
apt-get install apothikarios
apt upgrade
```

## From the GitLab release

Since version `0.1.1`, each [release](https://git.windmaker.net/a-castellano/apothikarios/-/releases) has the packages of both architectures. Download the one of your machine and install it, as root, from the directory where you saved it:

```sh
apt-get install ./apothikarios_<version>_<architecture>.deb
```

A package installed this way is only upgraded when you install another one, unless the APT repository is configured too.

## From the source code

The package can also be built from the [repository](https://git.windmaker.net/a-castellano/apothikarios). The build runs in the development container of the project, which needs `podman` and `podman-compose`:

```sh
git clone https://git.windmaker.net/a-castellano/apothikarios.git
cd apothikarios
podman compose -f development/docker-compose.yml up -d
podman compose -f development/docker-compose.yml exec golang make package
```

`make package` writes one package per architecture, `build/package/apothikarios_<version>_amd64.deb` and `build/package/apothikarios_<version>_arm64.deb`. Install the one of your machine with `apt-get install ./build/package/apothikarios_<version>_<architecture>.deb`.

The version comes from the Git tags of the repository: `0.1.1` on the tag `v0.1.1`, `0.1.1+git3.abc1234` three commits after it, and `0.0.0~git<date>.<hash>` in a repository without tags. A working tree with uncommitted changes adds `.dirty` at the end.

## Shell completion

The package installs the completion for every user. Open a new shell after installing it, and the tab key completes the commands, their options and the names of the resources of your configuration (see [Commands](commands.md#shell-completion)).

If nothing happens, the completion of the shell itself may be turned off:

- bash: login shells load `bash-completion`, and so does the `.bashrc` that Ubuntu and Debian give to new users. The `.bashrc` of root has it commented out. Add this line to the `.bashrc` of any user who misses it:

  ```sh
  . /usr/share/bash-completion/bash_completion
  ```

- zsh: Ubuntu turns the completion on for every user. In other distributions, add this line to your `.zshrc`:

  ```sh
  autoload -Uz compinit && compinit
  ```

- fish: the completion is always on.

## Container images

A container image that runs Apothikarios installs it from the package too, as above. Inside a container there is no terminal and usually no systemd: run `apothikarios state maintain` from the scheduler of your platform instead (see [Running Apothikarios regularly](timer.md#without-systemd)), or from systemd on the host, as in [the example with Quadlet](quadlet.md).

## Next steps

1. Write the configuration file: [Configuration](configuration.md) explains where it is stored and how to create it.
2. Run `apothikarios state check` to check that Apothikarios reaches aptly and to see what it would create.
3. Run `apothikarios state maintain --dry-run`, then `apothikarios state maintain`.
4. Install the timer, so that `state maintain` runs regularly: see [Running Apothikarios regularly](timer.md).
