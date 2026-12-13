# Field test on Ubuntu 26.04: results

What happened during the field test that [the plan](plan.md) describes. Each entry is dated, in the local time of the server (Europe/Madrid), and records what was done or checked, what was found, and what was done about it. How each component was installed is in [the setup](setup.md), how the repository is checked in [the checks](checks.md), and how each review is done in [the review procedure](review.md).

## Findings

Every problem found, and its state. Each one is described in the entry where it was found.

| # | Found | Finding | Kind | State |
| - | ----- | ------- | ---- | ----- |
| 1 | 2026-12-13 | `gpg` cannot reach `keyserver.ubuntu.com` when it picks an IPv6 address, since the machine has no IPv6 connectivity | server | Fixed: `disable-ipv6` in `dirmngr.conf` |
| 2 | 2026-12-13 | The keyserver failed once while aptly added the Caddy verification key; the mirror that needed it could not be created in that execution | upstream | Recovered by the next execution, as designed |
| 3 | 2026-12-13 | The systemd user manager of `ventus` did not have the `aptly-api` group, because it had started before `ventus` joined it | server | Fixed: the manager was restarted |
| 4 | 2026-12-13 | The webhook recorder listened on every interface: a Caddy site address does not limit the interface | server | Fixed: `bind 127.0.0.1` |
| 5 | 2026-12-13 | `review-server.sh` read the time of the previous review as UTC, so it left out the webhooks of the first hour, and sorted the executions by CPU time instead of their duration | review script | Fixed in `checks/review-server.sh` |
| 6 | 2026-12-13 | aptly could not create the publication `lab-security` twice, because `/tmp`, a 2 GB tmpfs where aptly writes the `Contents` index of a publication, ran out of space | server | Fixed: `TMPDIR` on disk for aptly; it had recovered by the execution of 19:15, as designed |

None of them is a problem of Apothikarios. Three observations about it, which do not break anything:

- After `config init`, the message says `edit it and run the command again`, which reads oddly when the command was `config init` itself, which has nothing to run again.
- aptly 1.6.3 answers `{"Version":"1.6.3\n"}`, with a newline in the version; Apothikarios accepts it.
- Every aptly task that does not end at once takes at least 10 seconds, the first interval at which Apothikarios asks for its state ([decision 0012](../decisions/0012-aptly-api-client.md)): a snapshot of 4 packages makes an execution of 13 seconds. With an execution every 15 minutes, it does not matter.

## 2026-12-13: setup and first checks

### Setup

Every component was installed and configured as [the setup](setup.md) describes, between 12:30 and 12:55:

- aptly 1.6.3 from the aptly repository, with its API on `/run/aptly/aptly.sock`;
- a new ed25519 signing key, `7552FA1679C2B8910D9F929BBF81DFBC6D48B571`, with its passphrase in a file that only `aptly-api` reads;
- Caddy 2.11.2, serving `/var/lib/aptly/public` as `repo.windmaker.net` over HTTP and HTTPS, and the webhook recorder on `127.0.0.1:8090`;
- Apothikarios `0.0.0~git20261213104058.9dc8cde`, from the Windmaker repository, with the configuration of the plan, its timer every 15 minutes, and lingering for `ventus`.

### First executions

| Execution | Exit code | Result |
| --------- | --------- | ------ |
| 12:52, by hand | `2` | 6 verification keys of 7 added; both local repos created and filled (35 and 4 packages); the first snapshot of `any`, and the publication `any`, signed; 8 mirrors of 9 created. The Caddy key could not be downloaded from the keyserver (finding 2), so the mirror `caddy` could not be created, and its publication was blocked. |
| 12:54, by hand | `0` | The Caddy key added and the mirror `caddy` created. |
| 13:00, timer | `0` | Nothing due: every mirror waits for the first time of its update schedule. |

Each change of both manual executions, the two failures included, reached the recorder as a webhook: 23 webhooks, `verification_key.added` (6), `verification_key.add_failed` (1), `local_repo.created` (2), `local_repo.updated` (2), `snapshot.created` (1), `mirror.created` (9), `mirror.create_failed` (1) and `publication.created` (1).

The publication `any` was signed with the key and its passphrase file, with `gpg-agent` holding no cached passphrase.

State at 13:05:

```console
$ apothikarios state check
to create: publication caddy
...
to create: publication ubuntu-security
aptly follows the configuration
$ apothikarios publication inspect any
publication: any  . any
publishes: snapshot
  main: local_repo~any~snapshot~managed~20261213115301
```

aptly used 456 MB of disk, nearly all of it the packages of `any`.

### First run of the checks

At 13:03, from a machine of the network. Only `any` was published; the checks of every other publication were skipped.

```text
== signatures
PASS apt-get update accepts every signed publication with the key: any
W: OpenPGP signature verification failed: http://repo.windmaker.net any InRelease: The following signatures couldn't be verified because the public key is not available: NO_PUBKEY BF81DFBC6D48B571
E: The repository 'http://repo.windmaker.net any InRelease' is not signed.
PASS without the key, APT refuses any with NO_PUBKEY
SKIP lab-nodejs is not published yet
PASS over https://, with the certificate of repo.windmaker.net checked, APT accepts any
== mirrors
PASS any: the same 35 packages
INFO any: apothikarios 0.0.0~git20261213104058.9dc8cde here, 0.0.0~git20261213104058.9dc8cde upstream
INFO any: caddy 2.11.2 here, 2.11.2 upstream
INFO any: nfpm 2.49.0 here, 2.49.0 upstream
== install
PASS apothikarios 0.0.0~git20261213104058.9dc8cde from any installs; apothikarios --version: apothikarios 0.0.0~git20261213104058.9dc8cde
```

`any` on `repo.windmaker.net` has the same packages as `any` on `packages.windmaker.net`, and a client installs Apothikarios from it.

While the checks were written, two properties of the image showed up: it has no `ca-certificates`, so APT cannot check an `https://` source until it is installed, and APT warns about the missing keys of sources added with `Trusted: yes`. The checks take both into account (see [the checks](checks.md#how-the-containers-see-the-repository)).

### The first mirror update

The execution of the timer at 13:30, the first after the update time of `caddy` (13:20), updated it, in 12.8 seconds and with exit code `0`:

```text
done: mirror.updated  mirror caddy  packages +41 -0
timer: unchanged
```

`caddy` takes its snapshots on a schedule, at 13:50, so its first snapshot, and its publication, are due at the execution of 14:00.

### What comes next

The setup is finished. The first review, done as [the review procedure](review.md) says, covers the period from 13:00 on 2026-12-13, and checks that the first day went as follows:

| Time (2026-12-13) | Expected |
| ----------------- | -------- |
| 14:00 | The first snapshot of `caddy`, with the `scheduled` origin, and the publication `caddy` created. |
| 15:30 | The first update of `nodejs`, its snapshot, and the publications `nodejs` and `lab-nodejs` created. |
| 16:15 | The first snapshot of `sandbox`, with the `scheduled` origin. The merge `lab` still waits for `golang`. |
| 18:15 | The first update of both security mirrors, several gigabytes, which may take longer than 15 minutes; then `ubuntu-security` and `lab-security` created. |
| 19:30 | The first update of `percona-valkey-91-resolute` and its publication. |
| 21:30 | `lab-security-daily` created. |
| 22:00, 22:15, 23:30 | The first cleanings of `sandbox`, `lab` and the security mirrors, with nothing to remove yet. |
| 00:15 | The second update of the security mirrors, and the first promotion of `lab-security`, if they bring changes: `pro` takes what `pre` had. |

On 2026-12-14, the other mirrors get their first update: `nodejs` again at 03:20, `golang` at 08:20, which also creates the merge `lab` and the publications `golang` and `lab`, the Percona mirrors at 09:20 and 09:40, with the merge `percona-resolute-final` and the publication `percona`, and `docker-resolute` at 11:20. From then on, every publication exists, and every check of `run.sh` runs.

The scenarios of the plan are still to do, when the developer asks for them.

## 2026-12-13 17:45: first review, from 13:00

The first review, done as [the review procedure](review.md) says, covers the executions from 13:00 to 17:30.

### Executions

19 executions of the timer, one every 15 minutes, all of them ended with `Result=success` and exit code `0`. No `failed:`, `blocked:` or `warning:` line, and no error record. Each execution reported `timer: unchanged`, and the merges and publications whose origins have no snapshot yet as `waiting:`: both merges in each execution, and the publications, 11 until 13:45, 10 until 15:15 and 8 since 15:30.

The longest executions were those that made changes, since each aptly task takes at least 10 seconds (see the observations above):

```text
    13.192s  2026-12-13T16:15:33+01:00
    32.734s  2026-12-13T14:00:52+01:00
    52.863s  2026-12-13T15:31:12+01:00
```

### What changed

Every change of the timeline that [the previous entry](#what-comes-next) expected up to 16:15 happened at its time, in the first execution after it:

```text
2026-12-13T13:30:32+01:00 done: mirror.updated  mirror caddy  packages +41 -0
2026-12-13T14:00:52+01:00 done: snapshot.created  mirror caddy  snapshot mirror~caddy~snapshot~scheduled~20261213130022  packages +41 -0
2026-12-13T14:00:52+01:00 done: publication.created  publication caddy
2026-12-13T15:31:12+01:00 done: mirror.updated  mirror nodejs  packages +26 -0
2026-12-13T15:31:12+01:00 done: snapshot.created  mirror nodejs  snapshot mirror~nodejs~snapshot~managed~20261213143032  packages +26 -0
2026-12-13T15:31:12+01:00 done: publication.created  publication lab-nodejs
2026-12-13T15:31:12+01:00 done: publication.created  publication nodejs
2026-12-13T16:15:33+01:00 done: snapshot.created  local_repo sandbox  snapshot local_repo~sandbox~snapshot~scheduled~20261213151522  packages +4 -0
```

- `caddy` took its snapshot at 14:00 with the `scheduled` origin, and its publication was created with it.
- `nodejs`, updated at 15:30, took a snapshot with the `managed` origin in the same execution, since it takes them on new packages, and both publications that use it, `nodejs` and `lab-nodejs`, were created with it.
- `sandbox` took its first snapshot at 16:15, with the `scheduled` origin. The merge `lab` still waits for `golang`, which is first updated tomorrow at 08:20.
- No snapshot was removed: no cleaning time has come yet.

The recorder received 8 webhooks, one for each `done:` line and none more: `mirror.updated` (2), `snapshot.created` (3) and `publication.created` (3). Each publication was created with the snapshot that its webhook names.

`state check` at 17:43 ended with `aptly follows the configuration` and exit code `0`, with the 8 publications whose origins have no snapshot yet as `to create:`: `docker`, `golang`, `lab`, `lab-security`, `lab-security-daily`, `percona`, `percona-valkey` and `ubuntu-security`.

### Checks

`run.sh` at 17:43, from a machine of the network. `any`, `caddy`, `nodejs` and `lab-nodejs` were published; the checks of the other 8 publications were skipped. Every check that ran passed:

```text
== signatures
PASS apt-get update accepts every signed publication with the key: any caddy nodejs
PASS without the key, APT refuses any with NO_PUBKEY
E: The repository 'http://repo.windmaker.net/lab-nodejs any Release' is not signed.
PASS without trusted=yes, APT refuses the unsigned lab-nodejs
PASS with trusted=yes, APT accepts lab-nodejs
PASS over https://, with the certificate of repo.windmaker.net checked, APT accepts any
== mirrors
PASS any: the same 35 packages
...
PASS caddy: the same 41 packages
INFO caddy: caddy 2.11.9 here, 2.11.9 upstream
PASS nodejs: the same 26 packages
INFO nodejs: nodejs 26.15.0-1nodesource1 here, 26.15.0-1nodesource1 upstream
== install
PASS apothikarios 0.0.0~git20261213104058.9dc8cde from any installs; apothikarios --version: apothikarios 0.0.0~git20261213104058.9dc8cde
PASS caddy 2.11.9 from caddy installs; caddy version: v2.11.9 h1:...
PASS nodejs 26.15.0-1nodesource1 from nodejs installs; node --version: v26.15.0
== stages
INFO lab-nodejs: nodejs versions offered: 26.0.0-1nodesource1 ... 26.15.0-1nodesource1
PASS lab-nodejs offers nodejs
INFO stage lab-nodejs main 4b34a6d2d7720575 26
INFO stages: no previous run to compare the promotions with
```

`caddy` and `nodejs` have the same packages as their upstream repositories, and their main packages install and run. `lab-nodejs` publishes a single snapshot of `nodejs` so far, so it offers the 23 `nodejs` versions that the mirror has; the versions that NodeSource drops will only show once the mirror has three snapshots. This run recorded the stages, which the next one compares with.

### Disk

aptly used 2.0 GB, against 456 MB at 13:05: the packages of `caddy` and `nodejs` in its pool. `du` gives 2.0 GB for `pool` and for `public` alike, and 2.0 GB for both together, since the published files are hard links to those of the pool.

### Findings

The first run of `review-server.sh` gave one `mirror.updated` webhook against two `mirror.updated` lines in the reports: the update of `caddy` at 13:30 had no webhook. Its webhook was in the log of the recorder:

```text
["2026-12-13T12:30:32Z","mirror.updated","caddy","8674001f-295e-4306-b430-d5882e96fa67"]
```

The script turned the time of the previous review into UTC with `date -u -d "2026-12-13 13:00"`, which also reads the time it is given as UTC, so it only looked at the webhooks from 14:00 on. The same run listed executions of about 3 seconds as the longest ones, since it sorted the `Consumed` lines of systemd by their fifth word, `over`, instead of by their duration. Both are fixed in the script, and its second run gave the results above (finding 5). Neither is a problem of Apothikarios.

### What comes next

The rest of the timeline of the first day, from 18:15 on: the first update of the security mirrors, with `ubuntu-security` and `lab-security` created, `percona-valkey` at 19:30, `lab-security-daily` at 21:30, the first cleanings of `sandbox`, `lab` and the security mirrors, and at 00:15 the first promotion of `lab-security`. The next review starts at 17:45.

## 2026-12-13 17:50: the first update of golang brought forward

At the developer's request, the first update of the mirror `golang`, due on 2026-12-14 at 08:20, was brought forward to the execution of 18:00, so that the merge `lab` and the publications `golang` and `lab` could be seen the same day.

Apothikarios has no command to update a mirror outside its schedule: the commands of [decision 0008](../decisions/0008-command-line-interface.md) only force a snapshot (`snapshot create`) or the synchronization of a local repo (`local-repo sync`), and `REQ-088` says that the scheduled action of a new resource does not run before the first time of its schedule. `snapshot create mirror golang` does not help either, since Apothikarios does not take a snapshot of an empty mirror. The way to do it is to change the schedule of the mirror in the configuration, as a user would, and to restore it afterwards.

### The change

At 17:50, with a copy of the configuration kept aside, the `update_schedule` of `golang` was moved to 17:55, the first time before the execution of 18:00 that does not fall on the update of the security mirrors at 18:15:

```text
149c149
<     update_schedule: { weekday: "*", hour: 8, minute: 20 }
---
>     update_schedule: { weekday: "*", hour: 17, minute: 55 }
```

`apothikarios config check` found it valid, and `state check` still ended with `aptly follows the configuration`: a schedule is not a field that aptly holds, so changing it is not a difference with aptly.

### The execution of 18:00

It ran in 53.2 seconds, with exit code `0`, and did in a single execution every step that follows from the update:

```text
to create: publication docker
to create: publication golang
to create: publication lab
...
done: mirror.updated  mirror golang  packages +20 -0
done: snapshot.created  mirror golang  snapshot mirror~golang~snapshot~managed~20261213170032  packages +20 -0
done: merge.created  merge lab  snapshot merge~lab~snapshot~managed~20261213170043  packages +20 -0
done: publication.created  publication golang
done: publication.created  publication lab
timer: unchanged
```

The `to create:` lines list what aptly lacked when the execution started, before its work, as [the manual](../manual/commands.md#state-maintain) says, so `golang` and `lab` are listed and then created.

The recorder received 5 webhooks, one for each `done:` line:

```text
2026-12-13T17:00:32Z  mirror.updated       mirror golang                                                 +20 -0
2026-12-13T17:00:42Z  snapshot.created     mirror golang   mirror~golang~snapshot~managed~20261213170032 +20 -0
2026-12-13T17:00:53Z  merge.created        merge lab       merge~lab~snapshot~managed~20261213170043     +20 -0
2026-12-13T17:01:03Z  publication.created  publication golang  golang=mirror~golang~snapshot~managed~20261213170032
2026-12-13T17:01:13Z  publication.created  publication lab     latest=merge~lab~... stable=merge~lab~... testing=merge~lab~...
```

What aptly holds afterwards, read through its API:

- The snapshot of `golang` has the 20 packages of the PPA, among them two versions of `golang-1.25`, `golang-1.25-doc` and `golang-1.25-src` (`1.25.7` and `1.25.8`).
- The merge `lab` was made from that snapshot and the one of `sandbox`, in the order of the configuration (`Merged from sources: 'mirror~golang~snapshot~managed~20261213170032', 'local_repo~sandbox~snapshot~scheduled~20261213151522'`). With `merge_rule: latest`, it keeps only the newest version of each package: 17 packages of `golang`, without the three `1.25.7` ones, and 3 of `sandbox`, without `nfpm` `2.32.0`, which `nfpm` `2.41.1` replaces. That makes the 20 packages of its webhook.
- `golang` only has one snapshot, so the merge uses one of the two that `last: 2` asks for; the second one comes with the next update that brings changes.
- The three components of `lab`, `latest`, `testing` and `stable`, publish the same snapshot. That is what [the manual](../manual/publications.md#promotion) says of a new publication: nothing was published before, so a promoted component starts with what its origin starts with. The stages will part from the next change of the merge on.

### Undoing it

At 18:02, the copy of the configuration was put back, the same as before the change (`cmp` found no difference), and `config check` and `state check` ended as before. The state file records the update of 17:00:32Z, so the next update of `golang` is the one of its schedule, on 2026-12-14 at 08:20:

```text
[["resources","mirror","golang","update_schedule"],{"first_seen":"2026-12-13T11:52:34Z","last_success":"2026-12-13T17:00:32Z"}]
```

## 2026-12-13 18:50: the disk that the mirrors need

While the first update of the security mirrors ran, the execution of 18:15, aptly already used 93 GB of the 145 GB disk, with 48 GB free. The size of each mirror, added up from the `Size` fields of the `amd64` `Packages` index of its original repository:

| Mirror | Packages | Size |
| ------ | -------- | ---- |
| `ubuntu-security-main` | 4286 | 43.9 GB |
| `ubuntu-security-restricted` | 3791 | 61.1 GB |
| `percona-mysql-resolute` | 49 | 9.9 GB |
| `docker-resolute` | 210 | 5.3 GB |
| `nodejs` | 26 | 1.1 GB |
| `golang` | 20 | 0.2 GB |
| `percona-valkey-91-resolute` and `percona-telemetry-resolute` | 62 | 0.1 GB |

Once every mirror has its first update, on 2026-12-14, aptly needs about 120 GB, which leaves about 20 GB free. The security pocket changes several times a day, and the snapshots that its retention keeps, the last 8 or those younger than 7 days, hold the packages that each change replaces; a single kernel update can bring several gigabytes, mostly in `restricted`, with the NVIDIA modules and drivers of each kernel. Within a week, the disk could fill up. The publications take no space of their own: their files are hard links to those of the pool.

The developer decided to remove `ubuntu-security-restricted` from the configuration, and from aptly, which frees about 61 GB, once the manual mirror update milestone is validated and before the package of Apothikarios is upgraded on the server. Since the components of a publication cannot change, the publication `ubuntu-security` has to be removed and created again with `main` only, and the snapshots of the mirror have to be gone before aptly allows removing it. The change will be recorded here as an example of removing a mirror. Until then, each review checks the free disk.

## 2026-12-13 19:35: the executions since 17:45

`review-server.sh` from 17:45, run at 19:43: six executions of the timer, four ended with exit code `0` and two with `2`. Only the executions of the timer are counted, not those run by hand in the next entries.

| Execution | Exit code | Duration | Result |
| --------- | --------- | -------- | ------ |
| 17:45 | `0` | 3 s | Nothing due. |
| 18:00 | `0` | 53 s | The first update of `golang`, brought forward ([its entry](#2026-12-13-1750-the-first-update-of-golang-brought-forward)). |
| 18:15 | `2` | 46 min 55 s | The first update of both security mirrors: `ubuntu-security-main` +4286 packages and `ubuntu-security-restricted` +3791, each with its first snapshot; then `lab-security-daily` and `ubuntu-security` created. `lab-security` failed, at 18:54 (finding 6). |
| 19:02 | `2` | 3 min 3 s | The times of 18:30 and 18:45 came while the execution of 18:15 was still running, so systemd started the service once, as soon as it ended. `lab-security` failed again (finding 6). |
| 19:15 | `0` | 3 min 33 s | `lab-security` created. |
| 19:30 | `0` | 33 s | The first update of `percona-valkey-91-resolute`, +57 packages, its snapshot, and the publication `percona-valkey`. |

Finding 6: twice, aptly could not create `lab-security`, with the error of its task:

```text
unable to publish: unable to generate contents index: write /tmp/aptly1343812683/Contents-amd64: no space left on device
```

`/tmp` is a tmpfs of 2 GB, and aptly writes there the `Contents` index of a publication while it generates it. `lab-security` has two components, `pre` and `pro`, with the same snapshot of the 4286 packages of `ubuntu-security-main`. The publications `ubuntu-security` and `lab-security-daily`, with the same snapshot, were created by the same execution of 18:15, and `lab-security` itself was created at 19:15 without any change, so the cause of the intermittence is not known; at 19:35, `/tmp` used 8 KB. Apothikarios did what the failure policy says: it recorded the failure, sent its `publication.create_failed` webhook, went on with the rest, ended with exit code `2`, and the next executions tried again. At the developer's request, aptly got a temporary directory on disk at 19:55 ([its entry](#2026-12-13-1955-a-temporary-directory-on-disk-for-aptly)).

The first-day timeline of the first review expected `lab-security-daily` at 21:30, its update schedule; it was created by the execution of 18:15, as soon as its snapshot existed: a publication on a schedule that aptly does not have yet is created at once, and only its later updates wait for the schedule.

## 2026-12-13 19:35: removing the restricted security mirror

As the developer decided at [18:50](#2026-12-13-1850-the-disk-that-the-mirrors-need), `ubuntu-security-restricted` was removed from the configuration and from aptly, before the upgrade of Apothikarios. The free disk had gone from 48 GB at 18:50 to 41 GB.

The components of an existing publication cannot change: removing `restricted` from `ubuntu-security` would make it differ from aptly. And aptly refuses to remove a mirror that still has snapshots, which Apothikarios never removes for a resource that is not in the configuration. So it took three steps, with a copy of the configuration kept as `config.yaml.before-restricted-removal` until the change was checked, and then deleted.

1. The mirror and the publication `ubuntu-security` removed from the configuration, `config check` passed, and `state maintain` run in a terminal (`ssh -t`), which asked about both, publications first. The publication was accepted and the mirror declined, since aptly would refuse it while it still had its snapshot:

   ```text
   publication ubuntu/resolute-security is in aptly but not in the configuration. Remove it? [y/N] y
   mirror ubuntu-security-restricted is in aptly but not in the configuration. Remove it? [y/N] n
   done: publication.removed  publication ubuntu/resolute-security
   aptly database has been cleaned up
   warning: mirror ubuntu-security-restricted is in aptly but not in the configuration
   ```

2. Its only snapshot removed with the aptly API, since nothing published it any more:

   ```text
   curl --unix-socket /run/aptly/aptly.sock -X DELETE \
     http://localhost/api/snapshots/mirror~ubuntu-security-restricted~snapshot~managed~20261213174934
   ```

3. The publication `ubuntu-security` added back to the configuration, at the same place, with `main` only, and `state maintain` run in a terminal again, accepting the removal of the mirror:

   ```text
   mirror ubuntu-security-restricted is in aptly but not in the configuration. Remove it? [y/N] y
   to create: publication ubuntu-security
   done: mirror.removed  mirror ubuntu-security-restricted
   done: publication.created  publication ubuntu-security
   aptly database has been cleaned up
   ```

   The execution took 1 min 53 s, most of it the cleanup of the database, which removed the files of the mirror from the pool.

Both executions ended with exit code `0`. Between them, from 19:35 to 19:38, the clients of `ubuntu-security` had no repository. The webhook recorder got `publication.removed`, `mirror.removed` and `publication.created`, and the state file has no entry of `ubuntu-security-restricted` left. The publication `ubuntu` has the component `main` only, with the same snapshot as before, and `state check` says that aptly follows the configuration.

| | Before | After |
| - | ------ | ----- |
| Pool of aptly | 93 GB (18:50) | 44 GB |
| Free disk | 41 GB | 98 GB |

The checks expected `ubuntu-security` with `main` and `restricted`: `run.sh` and `container/security.sh` now check `main` only. `run.sh signatures security` passed: every signed publication accepted with the key, and `ubuntu-security main: the same 4286 packages` as `security.ubuntu.com`, with the same 24 upgrades.

## 2026-12-13 19:40: the upgrade and the first manual mirror update

The package of the [manual mirror update milestone](../milestones/manual-mirror-update.md), `0.0.0~git20261213180851.922cd06`, was published in the Windmaker repository, and the server was upgraded with `apt-get install apothikarios` at 19:39, with no execution running. `apothikarios --version` gives the new version, and `mirror --help` lists `update`.

The milestone checks `mirror update` on `docker-resolute`, a mirror that had not been updated yet: its update schedule is every day at 11:20, so its first update was due on 2026-12-14. The dry run:

```text
$ apothikarios mirror update docker-resolute --dry-run
dry run: nothing has been changed
to create: publication docker
would do: mirror.updated  mirror docker-resolute
waiting: publication docker for main
webhook that would be sent: mirror.updated c4358db4-4676-45ad-b595-c687d71dd825
```

The publication `docker` waits in the dry run, since what the update would bring cannot be known without running it. The update, at 19:39:46:

```text
$ apothikarios mirror update docker-resolute
to create: publication docker
done: mirror.updated  mirror docker-resolute  packages +210 -0
done: snapshot.created  mirror docker-resolute  snapshot mirror~docker-resolute~snapshot~managed~20261213184046  packages +210 -0
done: publication.created  publication docker
```

It took 3 minutes, with exit code `0`: the mirror, its first snapshot and the publication `docker`, in a single execution. The webhook recorder got `mirror.updated`, `snapshot.created` and `publication.created`. The state file records the update as the last success of the update schedule, keeps its `first_seen`, and leaves the last execution as it was, the `state maintain` of 19:36:

```text
"docker-resolute": {"update_schedule": {"first_seen": "2026-12-13T11:52:34Z", "last_success": "2026-12-13T18:40:46Z"}, ...}
"last_execution": {"started_at": "2026-12-13T18:36:00Z", "finished_at": "2026-12-13T18:37:53Z", "result": "success"}
```

So the next scheduled update of `docker-resolute` is the next occurrence of its schedule, 2026-12-14 11:20. The execution of the timer at 19:45 took 3 s, with exit code `0`: it did not update `docker-resolute`, whose `last_success` stayed at 18:40:46Z, and it only reported the publication `percona` still to create, waiting for its mirrors.

`run.sh mirrors` passed: `docker: the same 210 packages` as `download.docker.com`, with `docker-ce 5:29.10.2-1~ubuntu.26.04~resolute` and `containerd.io 2.4.3-1~ubuntu.26.04~resolute` on both sides.

## 2026-12-13 19:55: a temporary directory on disk for aptly

At the developer's request, after finding 6, aptly writes its temporary files to `/var/lib/aptly/tmp`, on the disk of its pool, instead of the 2 GB tmpfs of `/tmp`: `TMPDIR` in `/etc/default/aptly-api`, as [the setup](setup.md#the-temporary-directory-of-aptly) describes. aptly was restarted at 19:55, between two executions of the timer, and its API answered at once. The next reviews check that the publications of the security mirror are created and updated without errors, and that `/var/lib/aptly/tmp` does not keep what aptly leaves behind.

## 2026-12-13 22:00: removing the local repo `sandbox` with its snapshots

The package of the [milestone of the snapshots of removed resources](../milestones/removed-resource-snapshots.md), `0.0.0~git20261213202953.204e8ec`, was installed with `apt-get install apothikarios` at 21:56, with no execution running. Since this version, accepting the removal of a resource missing from the configuration also removes the snapshots that Apothikarios made for it, which the removal of `ubuntu-security-restricted` at 19:35 still had to do by hand.

The milestone checks it on the local repo `sandbox`, whose only snapshot, `local_repo~sandbox~snapshot~scheduled~20261213151522`, is a source of the snapshot of the merge `lab` that the three components of the publication `lab` publish. No publication publishes the snapshot of `sandbox` itself. Before the change, the snapshot of `lab`, `merge~lab~snapshot~managed~20261213170043`, had 20 packages, three of them from `sandbox`: `docker-build`, `nfpm 2.41.1` and `windmaker-infiniterecorder`.

The configuration was copied to `config.yaml.before-sandbox-removal`, and `sandbox` was removed from it, both the local repo and its line in the sources of `lab`. The new configuration was installed after the execution of the timer at 22:00 had finished. `state check` reported only `sandbox`:

```text
$ apothikarios state check
to create: publication percona
not in the configuration: local_repo sandbox, with 1 snapshot
```

`state maintain`, run in a terminal at 22:00:39, asked whether to remove it, and the removal was accepted:

```text
$ apothikarios state maintain
local repo sandbox is in aptly but not in the configuration, with 1 snapshot. Remove it? [y/N] y
to create: publication percona
done: snapshot.removed  local_repo sandbox  snapshot local_repo~sandbox~snapshot~scheduled~20261213151522
done: local_repo.removed  local_repo sandbox
waiting: merge percona-resolute-final for mirror percona-mysql-resolute, mirror percona-telemetry-resolute
waiting: publication percona for percona-mysql
aptly database has been cleaned up
timer: unchanged
```

A single execution of 23 seconds, with exit code `0`, removed the snapshot, forced since a merge was made from it, and then the local repo, and cleaned up the database. Afterwards:

- aptly has no local repo `sandbox` and no snapshot of it; the only local repo left is `any`;
- the snapshot of `lab` has the same 20 packages as before, read with the aptly API, and the three components of the publication `lab` still publish it;
- `state check` reports that aptly follows the configuration, apart from the publication `percona` still to create;
- the webhook recorder got `snapshot.removed` and `local_repo.removed`, one for each `done` line;
- `run.sh stages` passed: each component of `lab` offers the same 20 packages, and `golang-go` goes from newest to oldest along `latest`, `testing` and `stable`.

The packages of `sandbox` are still in `/home/ventus/packages/sandbox`, which Apothikarios never changes. The scenarios of [the plan](plan.md) that add and remove packages in `sandbox` cannot run on this server any more, unless `sandbox` goes back into the configuration.

## 2026-12-13 22:37: `sandbox` back in the configuration

At the developer's request, so that every scenario of [the plan](plan.md#scenarios) can run, `sandbox` went back into the configuration, both the local repo and its line in the sources of `lab`: the copy made at 22:00 was restored, after checking that it differed from the configuration only in those lines, and then removed. A `state maintain`, run without a terminal at 22:37, created it again:

```text
$ apothikarios state maintain
to create: local_repo sandbox
to create: publication percona
done: local_repo.created  local_repo sandbox
done: local_repo.updated  local_repo sandbox  packages +4 -0
waiting: merge lab for local_repo sandbox
waiting: merge percona-resolute-final for mirror percona-mysql-resolute, mirror percona-telemetry-resolute
waiting: publication percona for percona-mysql
timer: unchanged
```

`sandbox` has its 4 packages again, and no snapshot: it takes them on its schedule, at 10:10 and 16:10. Until then, the merge `lab` waits for it, and the publication `lab` keeps publishing `merge~lab~snapshot~managed~20261213170043`. `state check` reports that aptly follows the configuration, apart from the publication `percona` still to create.

## 2026-12-13 22:45: `lab-safepoint`, for scenario 3

[Scenario 3](plan.md#scenarios) adds a pinned safepoint. A component cannot be added to a publication that aptly already has (see [What cannot change](../manual/publications.md#what-cannot-change)): the publication has to be removed and created again. At the developer's request, so that the scenario does not touch `lab`, it runs on a publication of its own, `lab-safepoint`, added to [the plan](plan.md#resources-for-validation): `latest` publishes the merge `lab`, and `stable` is promoted from `latest`. The configuration was copied to `config.yaml.before-lab-safepoint`, which serves to remove the publication when the scenario is over, and the publication was added after `lab`:

```yaml
  lab-safepoint:
    prefix: "lab-safepoint"
    distribution: "resolute"
    signing_key: repo
    update_trigger: "update_on_new_snapshot"
    components:
      latest: { merge: lab }
      stable: { promoted_from: latest }
    comment: For scenario 3 of the field test, a safepoint added by removing the publication and creating it again.
```

The execution of the timer at 22:45 created it, with both components on the snapshot that `lab` publishes:

```text
to create: publication lab-safepoint
to create: publication percona
done: publication.created  publication lab-safepoint
waiting: merge lab for local_repo sandbox
...
```

The checks of `run.sh` include it now: `stages` prints its components, read from its `Release` file since the scenario changes them, checks that `stable` follows `latest`, and, once it has a `safepoint`, that the safepoint does not change ([the checks](checks.md#stages)). At 22:46, `signatures` passed with `lab-safepoint` among the signed publications, and `stages` showed its two components with the same 20 packages as `lab`.

### What comes next

The next review covers the period from 19:35 on 2026-12-13, the end of [the previous one](#2026-12-13-1935-the-executions-since-1745), and follows [the review procedure](review.md):

```sh
ssh ventus@repo.windmaker.net bash -s 2026-12-13 19:35 < docs/field-test/checks/review-server.sh
docs/field-test/checks/run.sh
```

The configuration of the server is the one of [the plan](plan.md), without `ubuntu-security-restricted`, which was removed at 19:35. `sandbox` was removed at 22:00 and created again at 22:37, and `lab-safepoint` was added at 22:45, so the period has the `done` lines and webhooks of all three. Each scheduled action happens in the first execution of the timer after its time, so an update at 00:05 shows up in the execution of 00:15. Every execution reports `waiting: merge lab for local_repo sandbox` until the first snapshot of `sandbox`. Until about 19:00 on 2026-12-14, the review should find:

| Time | Expected |
| ---- | -------- |
| 2026-12-13 21:30 | `lab-security-daily` switches to the latest snapshot of `ubuntu-security-main`, if it does not publish it yet. |
| 2026-12-13 22:15 | The cleaning of `lab`, with nothing to remove: the merge has a single snapshot. |
| 2026-12-13 23:30 | The cleaning of `ubuntu-security-main`, with nothing to remove: its snapshots are younger than 7 days. |
| 2026-12-14 00:15, 06:15, 12:15, 18:15 | The updates of `ubuntu-security-main`. Each one that brings changes gives a snapshot, `ubuntu-security` and the `pre` component of `lab-security` switched to it, and `pro` switched to what `pre` had before. These are the first updates of the security mirror with `TMPDIR` on disk: they must end without errors (finding 6), and `sudo ls -A /var/lib/aptly/tmp` must be empty between executions. |
| 2026-12-14 03:30, 15:30 | The updates of `nodejs`, with `nodejs` and `lab-nodejs` following each new snapshot. |
| 2026-12-14 08:30 | The second update of `golang`. If it brings changes: a snapshot and the publication `golang` switched to it. The merge `lab` still waits for `sandbox`. |
| 2026-12-14 09:30, 09:45 | The first updates of `percona-mysql-resolute` and `percona-telemetry-resolute`; then the merge `percona-resolute-final` and the publication `percona`, the last resources still to create. From then on, `state check` lists nothing to create, and the `percona` check of `run.sh` runs instead of being skipped. |
| 2026-12-14 10:15 | The first snapshot of `sandbox`, with the `scheduled` origin; then a new snapshot of the merge `lab`, from the last two snapshots of `golang`, or its only one if the update of 08:30 brought nothing, and that of `sandbox`, and the publication `lab` with `latest` on the new merge, `testing` on what `latest` had and `stable` on what `testing` had. `lab-safepoint` too: `latest` on the new merge, and `stable` on what `latest` had. From then on, its two components differ, as scenario 3 needs. |
| 2026-12-14 11:30 | The first scheduled update of `docker-resolute`, which was updated by hand at 19:39 on 2026-12-13. |
| 2026-12-14 13:30, 14:00 | The update of `caddy`, and its scheduled snapshot, taken only if the update changed its packages. |
| 2026-12-14 16:15 | No new snapshot of `sandbox`, unless its directory changed: a scheduled snapshot of a resource that did not change is skipped. |

There are no cleanings on Sunday until 2026-12-20. The update of `percona-valkey-91-resolute`, at 19:30, and the cleaning of `sandbox`, at 22:00, come after the review.

The [scenarios](plan.md#scenarios) are still to do, when the developer asks for them. Scenario 3 runs on `lab-safepoint` once `latest` and `stable` publish different snapshots, after 10:15; moving the merge `lab` afterwards, as scenario 2 does, shows the safepoint staying while the others move. When it is over, the developer decides whether `lab-safepoint` stays; `config.yaml.before-lab-safepoint` is the configuration without it.

---

_Written by an AI agent (Claude) at the developer's request, while it carried out the plan._
