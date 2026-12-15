# Field test on Ubuntu 26.04: checks

How the repository of the field test that [the plan](plan.md) describes is checked from APT clients: each check runs in a clean container of the official Ubuntu 26.04 image, `docker.io/library/ubuntu:resolute`, started with `podman` on a machine of the network, and sees `repo.windmaker.net` as any client would.

The scripts are stored in [`checks/`](checks/):

| Script | Runs on | Does |
| ------ | ------- | -------- |
| `run.sh` | the machine that runs `podman` | Downloads the public key of the repository, finds which publications are served, starts a container per check, compares the results that need two containers or two runs, and keeps the output. |
| `container/common.sh` | the containers | Functions shared by the checks: APT sources, `apt-get update`, reading `Packages` indexes, comparing package lists. |
| `container/signatures.sh` | the containers | The signatures check. |
| `container/mirrors.sh` | the containers | The check of the publications copied from `packages.windmaker.net`. |
| `container/security.sh` | the containers | The check of `ubuntu-security`. |
| `container/history.sh` | the containers | The check of `security-history` and `php`. |
| `container/install.sh` | the containers | Installs packages from the publications and runs them. |
| `container/stages.sh` | the containers | What `lab`, `lab-security`, `lab-nodejs`, `lab-security-daily` and `lab-safepoint` offer. |

## Running them

`run.sh` needs `bash`, `curl` and `podman`, access to `repo.windmaker.net`, and access to the Internet, to reach the upstream repositories and the Ubuntu archive. From the root of the repository:

```sh
docs/field-test/checks/run.sh                     # every check
docs/field-test/checks/run.sh mirrors security    # some of them
```

| Variable | Default | Meaning |
| -------- | ------- | ------- |
| `REPO` | `repo.windmaker.net` | The repository to check. |
| `IMAGE` | `docker.io/library/ubuntu:resolute` | The image of the containers. |
| `STATE_DIR` | `~/.local/state/apothikarios-field-test` | Where the output of each run is kept: `run.<date>.log`, and what each stage offered, `stages.<date>` and `stages.last`, which the next run compares with. |

Each line of the output starts with its result:

| Result | Meaning |
| ------ | ------- |
| `PASS` | The check passed. |
| `FAIL` | The check failed: something is wrong in the repository, or in the check. |
| `DIFF` | The repository differs from what it copies, followed by the differences. Whether that is right depends on the times: a mirror only has what upstream had at its last update. Compare the differences with the time of the latest snapshot of the mirror (`apothikarios mirror inspect` on the server) before calling it a failure. |
| `SKIP` | The check could not run, usually because the publication is not served yet: a publication only exists once all its origins have a snapshot. |
| `INFO` | Information for the reviewer, such as the versions of the main packages. |

`apt-get update` lines starting with `W:` or `E:` are printed where they explain a result, such as the `NO_PUBKEY` of the check without the key.

## How the containers see the repository

- The image has no `curl`, `wget`, `gpg` or `ca-certificates`. `run.sh` downloads the public key on the host and mounts it, with the list of publications that are served, read-only on `/input`; the scripts are mounted on `/checks`.
- The publications are added over `http://`, as APT clients usually do. Without `ca-certificates`, APT cannot check the certificate of an `https://` source, so the checks that need `https://`, those of the upstream repositories that only use it and the `https` part of the signatures check, install `ca-certificates` from the Ubuntu archive first.
- Every source is written in the deb822 format, in `/etc/apt/sources.list.d/`, with `Architectures: amd64`. The publications of the repository use `Signed-By: /etc/apt/keyrings/repo-windmaker.gpg`, the key as it is downloaded.
- The upstream repositories are only used to compare package lists, so they are added with `Trusted: yes` and without their keys. APT warns about the missing keys, and those warnings are expected in that check.
- Package lists are read from the `Packages` indexes that APT downloaded, found with `apt-get indextargets` and read with `apt-helper cat-file`, as lines of name, version and architecture.

## The checks

### signatures

Four containers:

1. With the key: every signed publication that is served is added, and `apt-get update` must end without errors or warnings.
2. Without the key: `any` is added without `Signed-By`, and APT must refuse it with `NO_PUBKEY`.
3. Unsigned: `lab-nodejs` must be refused without `Trusted: yes` and accepted with it.
4. HTTPS: `any` over `https://`, with `ca-certificates` installed, must be accepted, which checks the certificate of the repository.

### mirrors

One container with every publication copied from `packages.windmaker.net` and its upstream repository. For each one, the list of packages of the publication must be the same as upstream: for `any`, the same as `any` of `packages.windmaker.net`. The highest version of its main packages, such as `docker-ce` or `nodejs`, is printed for both.

`percona` publishes a merge of the Percona Server 8.4 and Percona telemetry mirrors with `merge_rule: latest`, so it is compared with the highest version of each package of both upstream repositories together.

A mirror keeps every version that its upstream repository lists, so an upstream release after the latest snapshot gives a `DIFF` with the new versions as `only upstream`, until the next update of the mirror.

### security

1. `index`: one container compares the `main` component of `ubuntu-security` with that of `security.ubuntu.com`. Until 2026-12-13 it also compared `restricted`, which was removed from the test (see the results).
2. `upgradable`: two containers list the upgrades of the image, one with its own security source and one with `ubuntu-security` in its place, and `run.sh` compares both lists. Upgrades published after the latest snapshot of the security mirrors are the expected differences.

### history

One container with `security-history` and `php`, and their upstream repositories, `security.ubuntu.com`, already among the sources of the image, and `packages.sury.org/php`. Both publications merge several snapshots of their mirror with `no_remove`, so each one must offer every package that its upstream repository lists, and it may offer more: the versions that the upstream repository listed in the earlier snapshots of the mirror and no longer lists. For each one, the check prints how many packages and how many names with more than one version each side has, `PASS` with the number of versions that only the publication offers, the first 10 of them, and, for `php`, every version of `php8.5-cli` on each side.

A package that upstream lists and the publication does not offer gives a `DIFF`: an upstream release after the latest snapshot of the mirror, as in the mirrors check.

### install

One container installs, from the publications, `apothikarios`, `caddy`, `nodejs` and `golang-go`, each at the version that its publication offers, and runs it to print its version.

### stages

One container prints, for each component of `lab`, `lab-security`, `lab-nodejs`, `lab-security-daily` and `lab-safepoint`, a digest of its list of packages and the number of packages, and checks:

- `lab`: the highest version of `golang-go` goes from newest to oldest along `latest`, `testing` and `stable`;
- `lab-nodejs`: the `nodejs` versions it offers, which build up over the last three snapshots of the mirror;
- `lab-security-daily`: the `Date` of its `Release` file, which changes once a day, after 21:30.

`run.sh` then compares the digests with those of the previous run. When a component changed, the component promoted from it must now offer what it offered before: `testing` what `latest` offered, `stable` what `testing` offered, `pro` what `pre` offered, and in `lab-safepoint`, `stable` what `latest` offered. When it did not change, neither must the promoted one. The `safepoint` component of `lab-safepoint`, pinned during [scenario 3](plan.md#scenarios), must offer the same packages in every run. The components of `lab-safepoint` are read from its `Release` file, since that scenario changes them. A component that changed more than once between two runs gives a `DIFF`, since the run in between is missing: the `publication.updated` webhooks of the server then show each step.

---

_Written by an AI agent (Claude) at the developer's request, while it carried out the plan, as were the scripts of `checks/`._
