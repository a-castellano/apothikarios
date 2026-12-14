# Field test on Ubuntu 26.04: plan

This document describes how Apothikarios is tested on a real machine before its first release. The machine runs a new aptly server, `repo.windmaker.net`, that copies what the Windmaker APT repository, `packages.windmaker.net`, publishes today. The same machine also mirrors the Ubuntu security updates and runs some resources made only to exercise Apothikarios. Apothikarios then manages that server on its own for several days, and every review is recorded in [the results](results.md).

`packages.windmaker.net` is managed by hand with the aptly command line. The field test replaces those commands with a single configuration file, so that both repositories can be compared.

## Goals

- Install the `apothikarios` package from the Windmaker APT repository on Ubuntu 26.04 and run it as a user other than root, with its systemd user timer.
- Reach aptly through a Unix socket, as a real deployment on the same machine would.
- Manage a local repo, mirrors of third-party repositories and of the Ubuntu security pocket, merges, signed and unsigned publications, promotions and retention, with schedules spread over the day.
- Check every change through the webhooks that Apothikarios sends, and through APT clients that use the publications.
- Leave the server running for several days, and check that mirrors are updated, snapshots are taken and removed, and publications follow them.

## How the test is documented

Everything done during the test is documented in this directory, in enough detail for a reader to repeat it on another machine: how each component is installed and configured, every command run with Apothikarios, how the repository is checked, and what each step gave.

| Document | Holds |
| -------- | ----- |
| `plan.md` | This plan: what is tested, how, and what counts as success. |
| [`setup.md`](setup.md) | The installation and configuration of each component, step by step, in the order they were done: aptly and its socket, the signing key and its passphrase, the verification keys and how their fingerprints were obtained and checked, Caddy and its certificate, the webhook recorder, and Apothikarios, from `config init` to the timer. Each step has the exact commands, the files written, and the relevant part of their output. |
| [`checks.md`](checks.md) | How the repository is checked from APT clients in containers: the image, the scripts, what each check verifies and how to run it. The scripts are stored in `checks/`. |
| [`review.md`](review.md) | How to review the test each time the developer asks for it: the steps, what to look for, and how to record it. |
| [`results.md`](results.md) | A dated log: the output of the first executions, of each run of the checks, of each scenario and of each review, every problem found, and what was done about it. |

Secrets are never written in them: not the passphrase of the signing key, nor the private key of the certificate. Where a file holds a secret, the documents say where it is stored, with which owner and mode, and how it was created.

## The machine

| Item | Value |
| ---- | ----- |
| Name | `repo.windmaker.net`, on a private network |
| System | Ubuntu 26.04.1 LTS, kernel 7.0, `amd64` |
| Resources | 4 CPUs, 3.8 GiB of memory, 145 GB of disk |
| Time zone | Europe/Madrid, the time zone in which every schedule below is written |
| User | `ventus`, which can use `sudo` and runs Apothikarios |
| APT sources | Ubuntu, plus the Windmaker repository (`any` and `resolute`) |
| Apothikarios | `0.0.0~git20261213104058.9dc8cde`, the package that the Windmaker repository publishes |
| TLS certificate | a `*.windmaker.net` wildcard certificate, valid until 2027-01-02 |

The certificate expires during the test or soon after it. Renewing it is part of running the machine, not of the test.

## Overview

```text
                    APT clients
                         |  http and https://repo.windmaker.net
                         v
   +--------------------------------------------------+
   | Caddy                                            |
   |  repo.windmaker.net  -> /var/lib/aptly/public    |
   |  127.0.0.1:8090      -> webhook recorder (200)   |
   +--------------------------------------------------+
            ^ reads public/              ^ webhooks
            |                            |
   +-----------------+   Unix socket   +----------------------------+
   | aptly-api       |<----------------| apothikarios (user ventus) |
   | (aptly 1.6.3)   | /run/aptly/     | systemd user timer, every  |
   | /var/lib/aptly  |  aptly.sock     | 15 minutes                 |
   +-----------------+                 +----------------------------+
            ^                                    |
            | mirrors                            | .deb files
   upstream repositories              /home/ventus/packages/
```

## Installation

Every step runs on the machine, as `ventus`, with `sudo` where it is needed. The steps below are a summary; [`setup.md`](setup.md) records each one as it is done, with its commands and their output.

### aptly

aptly 1.6.3 is installed from the official aptly repository, as in the aptly container image of Windmaker, and not from Ubuntu, which ships 1.6.2. Apothikarios needs at least 1.6.3.

1. Download the key of the aptly repository, `EE727D4449467F0E`, from `keyserver.ubuntu.com` into `/etc/apt/keyrings/aptly.gpg`, and add the repository:

   ```text
   Types: deb
   URIs: http://repo.aptly.info/release
   Suites: resolute
   Components: main
   Architectures: amd64
   Signed-By: /etc/apt/keyrings/aptly.gpg
   ```

2. Install `aptly` and `aptly-api` 1.6.3. The `aptly-api` package creates the `aptly-api` user, whose home is `/var/lib/aptly-api`, and the `aptly-api.service` unit, which runs `aptly api serve -no-lock` as that user.
3. Replace `/etc/aptly.conf` with the settings of the container image: `root_dir: /var/lib/aptly`, `database_open_attempts: 10`, `serve_in_api_mode: false`, the metrics and Swagger endpoints off, and `gpg_provider: gpg`. Create `/var/lib/aptly` owned by `aptly-api`, mode `0750`.
4. Make the API listen on a Unix socket. In `/etc/default/aptly-api`, set `LISTEN_ADDRESS='unix:///run/aptly/aptly.sock'`, and add a drop-in to the unit:

   ```ini
   [Service]
   RuntimeDirectory=aptly
   RuntimeDirectoryMode=0750
   UMask=0007
   ```

   systemd creates `/run/aptly` owned by `aptly-api`, and the umask makes the socket, and the files aptly writes, readable and writable by the `aptly-api` group.
5. Add `ventus` to the `aptly-api` group, so that Apothikarios can use the socket, and restart the service.

Published repositories are served by Caddy from `/var/lib/aptly/public`, so `aptly serve` is not used.

### The signing key

A new ed25519 key signs the publications, with the user ID `repo.windmaker.net test repository <alvaro@windmaker.net>` and a passphrase.

1. Generate the key as `aptly-api`, in its default keyring (`/var/lib/aptly-api/.gnupg`).
2. Store the passphrase in `/var/lib/aptly-api/signing.passphrase`, owned by `aptly-api`, mode `0600`, without a final newline. The configuration of Apothikarios names this file, and only aptly reads it.
3. Export the public key into `/var/lib/aptly/public/WINDMAKER-GPG-KEY.pub`, so that clients can download it from `https://repo.windmaker.net/WINDMAKER-GPG-KEY.pub`, as they do from `packages.windmaker.net`.

The passphrase is never written in this document, in the results or in the configuration.

### Caddy

Caddy 2.11.2 is installed from the Windmaker repository.

1. Copy the certificate and its key into `/etc/caddy/certs/`, owned by `caddy`, mode `0600`, and create `/var/log/caddy/`, owned by `caddy`.
2. Add `caddy` to the `aptly-api` group, so that it can read `/var/lib/aptly/public`.
3. Write `/etc/caddy/Caddyfile` with two sites:
   - `repo.windmaker.net`, over HTTPS with the wildcard certificate and over plain HTTP, without a redirection, since APT clients usually use `http://`. Both serve `/var/lib/aptly/public` with `file_server`, with the `Server: Windmaker` header and a JSON access log in `/var/log/caddy/repo.windmaker.net.access.log`.
   - The webhook recorder, `http://127.0.0.1:8090`, which only listens on the loopback interface. It answers `200` to every request, and its JSON access log, `/var/log/caddy/webhooks.log`, records each request with its body, through `log_append request_body {http.request.body}`. Each webhook can then be read back with `jq`.

The recorder is not reachable from the network, since Apothikarios runs on the same machine. A second recorder, which always answers `503`, is only added for one of the scenarios below.

### Apothikarios

1. Install the `apothikarios` package from the Windmaker repository, and check `apothikarios --version`.
2. Copy the packages that `packages.windmaker.net` publishes in `any` into `/home/ventus/packages/any`, and a few of them into `/home/ventus/packages/sandbox` (see [The configuration](#the-configuration)).
3. Write the configuration in `~/.config/apothikarios/config.yaml`, its default location for `ventus`, with `apothikarios config init` and then the content below.
4. Run `apothikarios config check`, `apothikarios state check` and `apothikarios state maintain --dry-run`, and keep their output for the results.
5. Run the first `apothikarios state maintain` by hand.
6. Enable lingering for `ventus` with `sudo loginctl enable-linger ventus`, so that its timer runs without an open session, and install the timer with `apothikarios timer install`.

The state file stays in its default location, `~/.local/state/apothikarios/state.json`.

## The configuration

### Publications copied from packages.windmaker.net

Each publication of `packages.windmaker.net` becomes a resource of the configuration, with the same prefix, distribution and component, so that a client only needs to change the host name to use `repo.windmaker.net`:

| Publication | Prefix | Distribution | Component | Origin |
| ----------- | ------ | ------------ | --------- | ------ |
| `any` | `.` | `any` | `main` | local repo `any`, the packages that Windmaker builds |
| `golang` | `golang` | `resolute` | `golang` | mirror of the PPA `longsleep/golang-backports` |
| `percona` | `percona` | `resolute` | `percona-mysql` | merge of the Percona Server 8.4 and Percona telemetry mirrors, with the newest version winning |
| `percona-valkey` | `percona-valkey` | `resolute` | `main` | mirror of Percona Valkey 9.1 |
| `docker` | `docker` | `resolute` | `main` | mirror of Docker CE, component `stable` |
| `caddy` | `caddy` | `any` | `main` | mirror of the Caddy stable repository |
| `nodejs` | `nodejs` | `any` | `main` | mirror of NodeSource Node.js 26 |

By hand, each mirror takes four commands, one of them different the first time, and a dated snapshot name. For example, for Docker:

```text
aptly mirror create docker-resolute http://download.docker.com/linux/ubuntu resolute stable
aptly mirror update docker-resolute
aptly snapshot create docker-resolute-$currdate from mirror docker-resolute
aptly publish snapshot -distribution=resolute --component=main docker-resolute-$currdate docker
aptly publish switch resolute docker docker-resolute-$currdate
```

In the configuration, the same mirror and its publication are declared once, and every later update, snapshot and switch follows from their schedules.

### The Ubuntu security pocket

`resolute-security`, components `main` and `restricted`, `amd64`, is mirrored from `security.ubuntu.com`. It is the largest mirror of the test and the one that changes most often.

Each component is a mirror of its own, `ubuntu-security-main` and `ubuntu-security-restricted`, so that the publication `ubuntu-security` (prefix `ubuntu`, distribution `resolute-security`) keeps the layout of the Ubuntu archive, with a `main` and a `restricted` component. A machine can then use it in place of `security.ubuntu.com`. A single mirror with both components would be published as a single component.

### Resources for validation

These resources do not exist in `packages.windmaker.net`. They exercise the features that the copied publications do not use:

- Local repo `sandbox`: a few packages, synchronized one to one with its directory (`maintain_sync_with_folder`), with snapshots on a schedule, twice a day, and a short retention cleaned every day. The scenarios add and remove packages in its directory.
- Merge `lab`: the last two snapshots of the `golang` mirror, then `sandbox`, with the newest version winning and a new merge for each new snapshot of a source.
- Publication `lab` (prefix `lab`, distribution `resolute`): component `latest` publishes the merge `lab`, `testing` is promoted from `latest`, and `stable` from `testing`.
- Publication `lab-safepoint` (prefix `lab-safepoint`, distribution `resolute`): component `latest` publishes the merge `lab`, and `stable` is promoted from `latest`. Scenario 3 adds a pinned safepoint to it. It was added to the configuration on 2026-12-13, after the setup, so that the scenario does not touch `lab`.
- Publication `lab-security` (prefix `lab-security`, distribution `resolute-security`): the two stages of a promotion on an origin that changes several times a day. Component `pre` publishes the latest snapshot of the `ubuntu-security-main` mirror, and `pro` is promoted from `pre`, so that `pro` always publishes what `pre` published before its last change. `lab` shows the same with three stages, but only moves when the Go PPA or `sandbox` change; `lab-security` moves without intervention.
- Publication `lab-nodejs` (prefix `lab-nodejs`, distribution `any`): the last three snapshots of the `nodejs` mirror, merged with `no_remove`, so that it keeps the Node.js versions that NodeSource drops. It is not signed, to test `sign: false`.
- Publication `lab-security-daily` (prefix `lab-security-daily`, distribution `resolute-security`): the `ubuntu-security-main` mirror, updated on a schedule once a day, while the mirror is updated four times a day. Its snapshots pile up and only the latest one is published.
- Publication `security-history` (prefix `security-history`, distribution `resolute-security`): the last three snapshots of the `ubuntu-security-main` mirror, merged with `no_remove`. The security pocket lists a single version of most packages, so `ubuntu-security` drops each version that an update replaces, as `security.ubuntu.com` does; `security-history` keeps it while one of the three snapshots has it. It was added to the configuration on 2026-12-14, at the developer's request, as an example.
- Mirror `sury-php-resolute` and publication `php` (prefix `php`, distribution `resolute`, component `main`): the PHP repository of [deb.sury.org](https://deb.sury.org/), `https://packages.sury.org/php`, `amd64` only, which lists a single version of each of its 2494 packages, about 1.7 GB, and replaces them often. The publication merges the last ten snapshots of the mirror with `no_remove`, so it keeps the versions that the repository replaces, and the mirror keeps its last 10 snapshots. Added on 2026-12-14, at the developer's request, after checking the repository from a container.

### Verification keys

The signatures of every upstream repository are verified. The keys were taken from the signatures of each repository's `InRelease` file, and are written with the fingerprint of their primary key:

| Name | Fingerprint | Signs | From |
| ---- | ----------- | ----- | ---- |
| `ubuntu-archive` | `F6ECB3762474EDA9D21B7022871920D1991BC93C` | Ubuntu security pocket | keyserver |
| `launchpad-golang-backports` | `876B22BA887CA91614B5323FC631127F87FA12D1`, `52B59B1571A79DBC054901C0F6BC817356A3D45E` | the Go PPA, which is signed with both | keyserver |
| `percona` | `4D1BB29D63D98E422B2113B19334A25F8507EFA5` | the three Percona repositories | keyserver |
| `docker` | `9DC858229FC7DD38854AE2D88D81803C0EBFCD88` | Docker CE, through its subkey `7EA0A9C3F273FCD8` | armored key, as Docker publishes it at `https://download.docker.com/linux/ubuntu/gpg` |
| `caddy` | `65760C51EDEA2017CEA2CA15155B6D79CA56EA34` | Caddy, through its subkey `ABA1F9B8875A6661` | keyserver |
| `nodesource` | `6F71F525282841EEDAF851B42F59B5F99B1BE0B4` | NodeSource | keyserver |
| `sury` | `15058500A0235D97F5D10063B188E2B695BD4743` | the PHP repository of deb.sury.org | keyserver |

The Docker key is given as an armored key, so that both ways of declaring a verification key are tested.

### Schedules

Apothikarios runs every 15 minutes. Every mirror is updated at least once a day, at different times, so that the work is spread over the day:

| Mirror | Updated at | Snapshots | Retention |
| ------ | ---------- | --------- | --------- |
| `ubuntu-security-main` | 00:05, 06:05, 12:05, 18:05 | on new packages | last 8, or younger than 7 days; cleaned every day at 23:30 |
| `ubuntu-security-restricted` | 00:07, 06:07, 12:07, 18:07 | on new packages | the same |
| `nodejs` | 03:20, 15:20 | on new packages | last 10, or younger than 30 days; cleaned on Sundays at 04:00 |
| `golang` | 08:20 | on new packages | the same |
| `percona-mysql-resolute` | 09:20 | on new packages | the same |
| `percona-telemetry-resolute` | 09:40 | on new packages | the same |
| `docker-resolute` | 11:20 | on new packages | the same |
| `caddy` | 13:20 | on a schedule, every day at 13:50 | the same |
| `percona-valkey-91-resolute` | 19:20 | on new packages | the same |
| `sury-php-resolute` | 04:40, 16:40 | on new packages | last 10; cleaned every day at 23:45 |

The local repo `any` takes a snapshot of each change and keeps the last 10, cleaned on Sundays at 04:30. `sandbox` takes its snapshots at 10:10 and 16:10, keeps the last 3, and is cleaned every day at 22:00. The merge `percona-resolute-final` keeps its last 5 snapshots; the merge `lab` keeps its last 5, or those younger than 3 days, and is cleaned every day at 22:15. Every publication follows the new snapshots of its origins, except `lab-security-daily`, which is updated every day at 21:30.

A mirror is created on the first execution, but only downloads its packages at the first occurrence of its update schedule, so the first day fills up as those times come. The first update of the security mirrors downloads several gigabytes, and its execution can take longer than 15 minutes: systemd does not start the timer's service again while it runs.

### Webhooks

Every webhook goes to the recorder, `http://127.0.0.1:8090/apothikarios`, with 3 retries and `notify_failed_executions: true`.

### The file

The configuration as it is installed. The fingerprint of the signing key is only known once the key is generated, and the armored Docker key is abbreviated here; the results record the final values.

```yaml
# yaml-language-server: $schema=https://apothikarios.windmaker.net/dev.schema.json
api:
  socket: "/run/aptly/aptly.sock"
execution_schedule:
  weekday: "*"
  hour: "*"
  minute: "*/15"

gpg:
  signing_keys:
    repo:
      key_id: SIGNING_KEY_FINGERPRINT
      passphrase_file: "/var/lib/aptly-api/signing.passphrase"
  verification_keys:
    keys:
      ubuntu-archive:
        key_ids:
          - F6ECB3762474EDA9D21B7022871920D1991BC93C
        keyserver: "hkps://keyserver.ubuntu.com"
      launchpad-golang-backports:
        key_ids:
          - 876B22BA887CA91614B5323FC631127F87FA12D1
          - 52B59B1571A79DBC054901C0F6BC817356A3D45E
        keyserver: "hkps://keyserver.ubuntu.com"
      percona:
        key_ids:
          - 4D1BB29D63D98E422B2113B19334A25F8507EFA5
        keyserver: "hkps://keyserver.ubuntu.com"
      docker:
        key_ids:
          - 9DC858229FC7DD38854AE2D88D81803C0EBFCD88
        armored_key: |
          -----BEGIN PGP PUBLIC KEY BLOCK-----

          mQINBFit2ioBEADhWpZ8/wvZ6hUTiXOwQHXMAlaFHcPH9hAtr4F1y2+OYdbtMuth
          (abbreviated)
          -----END PGP PUBLIC KEY BLOCK-----
      caddy:
        key_ids:
          - 65760C51EDEA2017CEA2CA15155B6D79CA56EA34
        keyserver: "hkps://keyserver.ubuntu.com"
      nodesource:
        key_ids:
          - 6F71F525282841EEDAF851B42F59B5F99B1BE0B4
        keyserver: "hkps://keyserver.ubuntu.com"
      sury:
        key_ids:
          - 15058500A0235D97F5D10063B188E2B695BD4743
        keyserver: "hkps://keyserver.ubuntu.com"

local_repos:
  any:
    packages_folder: "/home/ventus/packages/any"
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention:
      keep_last: 10
    snapshot_clean_schedule: { weekday: 0, hour: 4, minute: 30 }
    comment: The packages that packages.windmaker.net publishes in any.
  sandbox:
    packages_folder: "/home/ventus/packages/sandbox"
    maintain_sync_with_folder: true
    snapshot_trigger: "snapshot_on_schedule"
    snapshot_schedule: { weekday: "*", hour: "10,16", minute: 10 }
    snapshot_retention:
      keep_last: 3
    snapshot_clean_schedule: { weekday: "*", hour: 22, minute: 0 }
    comment: Packages added and removed by hand during the field test.

mirrors:
  ubuntu-security-main:
    original_repo:
      url: "http://security.ubuntu.com/ubuntu"
      distribution: "resolute-security"
      components: [main]
      architectures: [amd64]
    update_schedule: { weekday: "*", hour: "0,6,12,18", minute: 5 }
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention: { keep_last: 8, keep_days: 7 }
    snapshot_clean_schedule: { weekday: "*", hour: 23, minute: 30 }
  ubuntu-security-restricted:
    original_repo:
      url: "http://security.ubuntu.com/ubuntu"
      distribution: "resolute-security"
      components: [restricted]
      architectures: [amd64]
    update_schedule: { weekday: "*", hour: "0,6,12,18", minute: 7 }
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention: { keep_last: 8, keep_days: 7 }
    snapshot_clean_schedule: { weekday: "*", hour: 23, minute: 30 }
  golang:
    original_repo:
      url: "http://ppa.launchpad.net/longsleep/golang-backports/ubuntu"
      distribution: "resolute"
      components: [main]
      architectures: [amd64]
    update_schedule: { weekday: "*", hour: 8, minute: 20 }
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention: { keep_last: 10, keep_days: 30 }
    snapshot_clean_schedule: { weekday: 0, hour: 4, minute: 0 }
  percona-mysql-resolute:
    original_repo:
      url: "http://repo.percona.com/ps-84-lts/apt"
      distribution: "resolute"
      components: [main]
      architectures: [amd64]
    update_schedule: { weekday: "*", hour: 9, minute: 20 }
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention: { keep_last: 10, keep_days: 30 }
    snapshot_clean_schedule: { weekday: 0, hour: 4, minute: 0 }
  percona-telemetry-resolute:
    original_repo:
      url: "http://repo.percona.com/telemetry/apt"
      distribution: "resolute"
      components: [main]
      architectures: [amd64]
    update_schedule: { weekday: "*", hour: 9, minute: 40 }
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention: { keep_last: 10, keep_days: 30 }
    snapshot_clean_schedule: { weekday: 0, hour: 4, minute: 0 }
  docker-resolute:
    original_repo:
      url: "http://download.docker.com/linux/ubuntu"
      distribution: "resolute"
      components: [stable]
      architectures: [amd64]
    update_schedule: { weekday: "*", hour: 11, minute: 20 }
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention: { keep_last: 10, keep_days: 30 }
    snapshot_clean_schedule: { weekday: 0, hour: 4, minute: 0 }
  caddy:
    original_repo:
      url: "https://dl.cloudsmith.io/public/caddy/stable/deb/debian"
      distribution: "any-version"
      components: [main]
      architectures: [amd64]
    update_schedule: { weekday: "*", hour: 13, minute: 20 }
    snapshot_trigger: "snapshot_on_schedule"
    snapshot_schedule: { weekday: "*", hour: 13, minute: 50 }
    snapshot_retention: { keep_last: 10, keep_days: 30 }
    snapshot_clean_schedule: { weekday: 0, hour: 4, minute: 0 }
  nodejs:
    original_repo:
      url: "https://deb.nodesource.com/node_26.x"
      distribution: "nodistro"
      components: [main]
      architectures: [amd64]
    update_schedule: { weekday: "*", hour: "3,15", minute: 20 }
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention: { keep_last: 10, keep_days: 30 }
    snapshot_clean_schedule: { weekday: 0, hour: 4, minute: 0 }
  percona-valkey-91-resolute:
    original_repo:
      url: "http://repo.percona.com/valkey-91/apt"
      distribution: "resolute"
      components: [main]
      architectures: [amd64]
    update_schedule: { weekday: "*", hour: 19, minute: 20 }
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention: { keep_last: 10, keep_days: 30 }
    snapshot_clean_schedule: { weekday: 0, hour: 4, minute: 0 }
  sury-php-resolute:
    original_repo:
      url: "https://packages.sury.org/php"
      distribution: "resolute"
      components: [main]
      architectures: [amd64]
    update_schedule: { weekday: "*", hour: "4,16", minute: 40 }
    snapshot_trigger: "snapshot_on_new_packages"
    snapshot_retention: { keep_last: 10 }
    snapshot_clean_schedule: { weekday: "*", hour: 23, minute: 45 }

merges:
  percona-resolute-final:
    sources:
      - mirror: percona-mysql-resolute
      - mirror: percona-telemetry-resolute
    merge_rule: "latest"
    regenerate_on_new_snapshot: true
    snapshot_retention:
      keep_last: 5
  lab:
    sources:
      - mirror: golang
        snapshots: "last"
        last: 2
      - local_repo: sandbox
    merge_rule: "latest"
    regenerate_on_new_snapshot: true
    snapshot_retention: { keep_last: 5, keep_days: 3 }
    snapshot_clean_schedule: { weekday: "*", hour: 22, minute: 15 }

publications:
  any:
    prefix: "."
    distribution: "any"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      main: { local_repo: any }
  golang:
    prefix: "golang"
    distribution: "resolute"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      golang: { mirror: golang }
  percona:
    prefix: "percona"
    distribution: "resolute"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      percona-mysql: { merge: percona-resolute-final }
  percona-valkey:
    prefix: "percona-valkey"
    distribution: "resolute"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      main: { mirror: percona-valkey-91-resolute }
  docker:
    prefix: "docker"
    distribution: "resolute"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      main: { mirror: docker-resolute }
  caddy:
    prefix: "caddy"
    distribution: "any"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      main: { mirror: caddy }
  nodejs:
    prefix: "nodejs"
    distribution: "any"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      main: { mirror: nodejs }
  ubuntu-security:
    prefix: "ubuntu"
    distribution: "resolute-security"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      main: { mirror: ubuntu-security-main }
      restricted: { mirror: ubuntu-security-restricted }
  lab:
    prefix: "lab"
    distribution: "resolute"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      latest: { merge: lab }
      testing: { promoted_from: latest }
      stable: { promoted_from: testing }
  lab-safepoint:
    prefix: "lab-safepoint"
    distribution: "resolute"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      latest: { merge: lab }
      stable: { promoted_from: latest }
    comment: For scenario 3 of the field test, a safepoint added by removing the publication and creating it again.
  lab-security:
    prefix: "lab-security"
    distribution: "resolute-security"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      pre: { mirror: ubuntu-security-main }
      pro: { promoted_from: pre }
  lab-nodejs:
    prefix: "lab-nodejs"
    distribution: "any"
    sign: false
    update_trigger: "update_on_new_snapshot"
    components:
      main:
        mirror: nodejs
        snapshots: "last"
        last: 3
        merge_rule: "no_remove"
  lab-security-daily:
    prefix: "lab-security-daily"
    distribution: "resolute-security"
    signing_key: repo
    update_trigger: "update_on_schedule"
    update_schedule: { weekday: "*", hour: 21, minute: 30 }
    components:
      main: { mirror: ubuntu-security-main }
  security-history:
    prefix: "security-history"
    distribution: "resolute-security"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      main:
        mirror: ubuntu-security-main
        snapshots: "last"
        last: 3
        merge_rule: "no_remove"
    comment: Example for the field test, the last three snapshots of the security mirror, so that it keeps the versions that Ubuntu replaces.
  php:
    prefix: "php"
    distribution: "resolute"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      main:
        mirror: sury-php-resolute
        snapshots: "last"
        last: 10
        merge_rule: "no_remove"
    comment: The last ten snapshots of the PHP repository of deb.sury.org, which keeps a single version of each package, so that the versions it replaces stay.

webhooks:
  retries: 3
  notify_failed_executions: true
  endpoints:
    recorder:
      url: "http://127.0.0.1:8090/apothikarios"
      comment: Caddy on the loopback interface, which records every request.
```

## Validation

### Checking the repository from APT clients

The repository is checked as its clients see it: from containers that run on another machine of the network, with `podman` and the official Ubuntu 26.04 image, `docker.io/library/ubuntu:resolute`. Each check starts from a clean container, adds the publications of `repo.windmaker.net` to its APT sources with the public key of the repository, runs `apt-get update`, and checks the versions that APT offers. The image has no `curl`, `wget`, `gpg` or `ca-certificates`, so the public key is downloaded on the host and mounted into the container, and the publications are added over `http://`, as APT clients usually do; a separate check installs `ca-certificates` and uses `https://`.

Each component of the repository gets the check that suits it, and a check can use several containers, for example one with `repo.windmaker.net` and another one with the upstream repository, to compare what each offers. The checks are scripts stored in `checks/`, and [`checks.md`](checks.md) describes how to run them; every run is recorded in [the results](results.md), with its date and its output.

| Check | What it verifies |
| ----- | ---------------- |
| Signatures | `apt-get update` with every signed publication ends without errors or warnings. Without the key, APT refuses them with `NO_PUBKEY`. The unsigned `lab-nodejs` is only accepted with `trusted=yes`. |
| `any` | The publication has the same packages as `any` in `packages.windmaker.net`, compared through their `Packages` indexes; `apothikarios` installs and `apothikarios --version` prints the version of the repo. |
| `golang`, `percona`, `percona-valkey`, `docker`, `caddy`, `nodejs` | The publication has the same packages as the upstream repository, added to the same container with `Trusted: yes` and compared through their `Packages` indexes, once the mirror has been updated since the last upstream release; the highest version of the main package of each one (`golang-go`, `percona-server-server` and the telemetry agent, the Valkey server, `docker-ce`, `caddy`, `nodejs`) is printed for both. Some of them are installed, such as `caddy`, `nodejs` and `golang-go`, to check that the packages themselves are complete. |
| `ubuntu-security` | A container whose security source is `repo.windmaker.net/ubuntu` instead of `security.ubuntu.com` sees the same upgrades as one with the original source (`apt list --upgradable`), except those published upstream after the last snapshot. |
| `lab` | `latest`, `testing` and `stable` offer versions in that order, newest first, and after a change of `latest`, `testing` offers what `latest` offered before it. |
| `lab-security` | After a change, `pro` offers what `pre` offered before it, compared with the previous run of the check. |
| `lab-nodejs` | `apt-cache madison nodejs` lists every `nodejs` version of the last three snapshots of the mirror. |
| `lab-security-daily` | The date of its `Release` file changes once a day, after 21:30, and its packages are those of the latest snapshot of `ubuntu-security-main` at that time. |
| `security-history`, `php` | The publication offers every package of its upstream repository, `security.ubuntu.com` or `packages.sury.org/php`, and also the versions that the upstream repository no longer lists, those of the earlier snapshots of the mirror that it merges. |

When a check needs something that this table does not cover, a new check is added, described in [`checks.md`](checks.md) and recorded in the results like the others.

### Scenarios

Once the first day has filled the mirrors, each scenario makes a temporary change, checks what Apothikarios reports, logs and sends, and undoes the change:

| # | Scenario | Expected |
| - | -------- | -------- |
| 1 | A new package in the directory of `any`, such as an `apothikarios` package built from the current code | `local_repo.updated`, `snapshot.created`, `publication.updated` of `any` in the next execution, and the new version in the client |
| 2 | A package removed from the directory of `sandbox`, and another one added | the package removed from the repo by the synchronization, and a new snapshot only at the next snapshot schedule; the merge `lab` regenerated and `lab` updated, with `latest` moving and `testing` and `stable` following one step behind |
| 3 | A safepoint in `lab-safepoint`, once `latest` and `stable` publish different snapshots: a component `safepoint` pinned to the snapshot that `stable` publishes, copied from `apothikarios publication inspect lab-safepoint`. First added to the configuration as it is, then the publication removed from the configuration, its removal accepted in a terminal, and the publication added back with the three components (see [Remove the publication and create it again](../manual/security-patch.md#remove-the-publication-and-create-it-again-with-other-components)); then the merge `lab` moved, for example with scenario 2 | added as it is, the publication differs from the configuration: `state check` reports its components, and `state maintain` does not touch it. Created again, `safepoint` stays on its snapshot while `latest` and `stable` move |
| 4 | `apothikarios snapshot create mirror golang` | a snapshot with the `custom` origin, counted by the retention |
| 5 | A publication removed from the configuration | a warning in the scheduled executions, and the question in a manual one, answered no; then the publication restored |
| 6 | A field of `original_repo` changed for a mirror, such as its architectures | `state check` reports the field and both values, and `state maintain` blocks the mirror and what depends on it; then the change undone |
| 7 | A second webhook endpoint that always answers `503` | as many attempts per webhook as `retries` plus one, with the same `id`, and the work on aptly not delayed by them; then the endpoint removed |
| 8 | A mirror whose URL does not exist | `mirror.create_failed` with its error, sent because of `notify_failed_executions`, and the other resources not affected; then the mirror removed |
| 9 | `aptly-api` stopped during a scheduled execution | exit code `3` and a single `execution.aborted` webhook; then aptly started again, and the next execution doing what was pending |
| 10 | A manual `state maintain` while the timer runs one, for example during a security update | the manual execution rejected with exit code `4`, and a scheduled one rejected with exit code `0` |
| 11 | `execution_schedule` changed to every 10 minutes, then back to 15 | `timer: rewritten` in the report, and the new `OnCalendar` in `systemctl --user list-timers` |
| 12 | `--dry-run` of `state maintain`, `local-repo sync`, `snapshot create` and `timer install` | nothing changed, and the webhooks that would be sent listed |

### Reviews

During the following days, each review, whenever the developer asks for one, checks:

- the executions of the timer, with `systemctl --user list-timers` and `journalctl --user -u apothikarios.service`: one every 15 minutes, their exit codes, their warnings and errors;
- that every mirror was updated at its times, from the `mirror.updated` webhooks and `apothikarios mirror inspect`;
- the snapshots taken and removed by each resource against its retention, with the `list` and `inspect` commands;
- that each publication publishes the latest snapshot of its origin, or the snapshots that its rules give (`lab`, `lab-security`, `lab-nodejs`, `lab-security-daily`, `security-history`, `php`);
- that `pro` of `lab-security` publishes, after each change, the snapshot that `pre` published before it, from the `publication.updated` webhooks;
- every webhook recorded since the previous review, compared with the reports of the executions;
- `apothikarios state check`, which must report `aptly follows the configuration`;
- every check of [`checks.md`](checks.md);
- the disk used by `/var/lib/aptly`, before and after each cleaning.

## Success criteria

The field test passes when, after several days without manual intervention:

- every execution of the timer ended with exit code `0`, except those of the scenarios that expect another one;
- every mirror was updated every day, and each change upstream produced a snapshot, a new merge where one applies, and an updated publication, all within the same execution;
- the retention removed the snapshots it should, and only those, and the database cleanup freed their space;
- every change in aptly has its webhook, and every webhook its change;
- the APT clients see every publication signed, with the same packages as upstream or as `packages.windmaker.net`;
- each scenario behaved as expected.

Each problem found becomes an entry in [the results](results.md), with what happened and what was done about it.

---

_Written by an AI agent (Claude) at the developer's request, from the developer's instructions and the answers they gave to the agent's questions._
