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
| 7 | 2026-12-15 | `run.sh` stopped at the first difference between the upgrades of `ubuntu-security` and those of `security.ubuntu.com`, without the checks that follow | review script | Fixed in `checks/run.sh` |
| 8 | 2026-12-15 | `security.ubuntu.com` gave aptly an index older than the latest one, so the update of 18:15 did not bring 6 packages that Ubuntu had already published | upstream | Open: the update of 00:15 on 2026-12-16 should bring them |

None of them is a problem of Apothikarios. Four observations about it, which do not break anything:

- After `config init`, the message says `edit it and run the command again`, which reads oddly when the command was `config init` itself, which has nothing to run again.
- aptly 1.6.3 answers `{"Version":"1.6.3\n"}`, with a newline in the version; Apothikarios accepts it.
- Every aptly task that does not end at once takes at least 10 seconds, the first interval at which Apothikarios asks for its state ([decision 0012](../decisions/0012-aptly-api-client.md)): a snapshot of 4 packages makes an execution of 13 seconds. With an execution every 15 minutes, it does not matter.
- When aptly stops being available in the middle of a change and completes it anyway, as when it is stopped during a publication, the execution sends `execution.aborted`, and the change never has its own webhook: the next execution finds it already done.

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

## 2026-12-14 19:00: review, from 2026-12-13 19:35

The second review, done as [the review procedure](review.md) says, covers the executions from 19:35 on 2026-12-13 to 19:00 on 2026-12-14. `review-server.sh` ran at 19:00 and `run.sh` at 19:01.

### Executions

94 executions of the timer, one every 15 minutes: 93 finished with `Result=success`, and the one of 19:00 was still running when the script read the log; it ended at 19:00:16 with `nothing to do`. No `failed:`, `blocked:` or `warning:` line, and no error record. Each execution reported `timer: unchanged`. Until 09:45, the publication `percona` was reported as `to create:`, waiting for its merge, and from 22:37 to 10:15 the merge `lab` as `waiting:` for `sandbox`.

The longest executions were the three updates of the security mirror that brought changes, about 5 minutes each:

```text
   293.254s  2026-12-14T06:20:13+01:00
   293.351s  2026-12-14T12:20:13+01:00
   313.296s  2026-12-14T18:20:33+01:00
```

### What changed

Every change of the timeline that [the previous entry](#what-comes-next-2) expected happened at its time, in the first execution after it:

```text
2026-12-13T22:45:32+01:00 done: publication.created  publication lab-safepoint
2026-12-14T00:15:32+01:00 done: mirror.updated  mirror ubuntu-security-main  packages +0 -0
2026-12-14T03:30:33+01:00 done: mirror.updated  mirror nodejs  packages +0 -0
2026-12-14T06:20:13+01:00 done: mirror.updated  mirror ubuntu-security-main  packages +2 -2
2026-12-14T06:20:13+01:00 done: snapshot.created  mirror ubuntu-security-main  snapshot mirror~ubuntu-security-main~snapshot~managed~20261214051533  packages +2 -2
2026-12-14T06:20:13+01:00 done: publication.updated  publication lab-security
2026-12-14T06:20:13+01:00 done: publication.updated  publication ubuntu-security
2026-12-14T08:30:33+01:00 done: mirror.updated  mirror golang  packages +0 -0
2026-12-14T09:33:03+01:00 done: mirror.updated  mirror percona-mysql-resolute  packages +49 -0
2026-12-14T09:33:03+01:00 done: snapshot.created  mirror percona-mysql-resolute  snapshot mirror~percona-mysql-resolute~snapshot~managed~20261214083252  packages +49 -0
2026-12-14T09:46:23+01:00 done: mirror.updated  mirror percona-telemetry-resolute  packages +5 -0
2026-12-14T09:46:23+01:00 done: snapshot.created  mirror percona-telemetry-resolute  snapshot mirror~percona-telemetry-resolute~snapshot~managed~20261214084533  packages +5 -0
2026-12-14T09:46:23+01:00 done: merge.created  merge percona-resolute-final  snapshot merge~percona-resolute-final~snapshot~managed~20261214084543  packages +14 -0
2026-12-14T09:46:23+01:00 done: publication.created  publication percona
2026-12-14T10:16:03+01:00 done: snapshot.created  local_repo sandbox  snapshot local_repo~sandbox~snapshot~scheduled~20261214091522  packages +4 -0
2026-12-14T10:16:03+01:00 done: merge.created  merge lab  snapshot merge~lab~snapshot~managed~20261214091533  packages +0 -0
2026-12-14T10:16:03+01:00 done: publication.updated  publication lab
2026-12-14T10:16:03+01:00 done: publication.updated  publication lab-safepoint
2026-12-14T11:30:33+01:00 done: mirror.updated  mirror docker-resolute  packages +0 -0
2026-12-14T12:20:13+01:00 done: mirror.updated  mirror ubuntu-security-main  packages +2 -0
...
2026-12-14T13:30:33+01:00 done: mirror.updated  mirror caddy  packages +0 -0
2026-12-14T15:30:32+01:00 done: mirror.updated  mirror nodejs  packages +0 -0
2026-12-14T18:20:33+01:00 done: mirror.updated  mirror ubuntu-security-main  packages +62 -54
...
```

- `ubuntu-security-main` was updated four times. The update of 00:15 brought nothing, and no snapshot was taken. Each of the other three, with `+2 -2`, `+2 -0` and `+62 -54`, took a snapshot with the `managed` origin, switched `ubuntu-security` and the `pre` component of `lab-security` to it, and `pro` to the snapshot that `pre` had before, as the `publication.updated` webhooks show:

  ```text
  2026-12-14T05:18:43Z  publication.updated  publication lab-security  pre=...20261214051533 pro=...20261213173053
  2026-12-14T11:18:43Z  publication.updated  publication lab-security  pre=...20261214111533 pro=...20261214051533
  2026-12-14T17:19:03Z  publication.updated  publication lab-security  pre=...20261214171552 pro=...20261214111533
  ```

  These were the first updates of the security mirror with `TMPDIR` on disk: none failed, and at 19:00 `/var/lib/aptly/tmp` was empty and `/tmp` used 8 KB (finding 6).
- `percona-mysql-resolute` and `percona-telemetry-resolute` had their first updates at 09:30 and 09:45, each with its first snapshot. The second one completed the sources of the merge `percona-resolute-final`, whose first snapshot, with `merge_rule: latest`, keeps the newest version of each package, 14 of the 54; the publication `percona` was created with it. It was the last resource still to create: `state check` lists nothing to create.
- `sandbox` took its first scheduled snapshot at 10:15, with the same 4 packages as before its removal at 22:00. The merge `lab` was generated again, since one of its sources had a snapshot created after its latest merge ([decision 0011](../decisions/0011-change-detection.md)), with the same 20 packages as its previous snapshot, `+0 -0`: the only snapshot of `golang` and the same packages of `sandbox`. The publication `lab` moved `latest` to the new merge, `testing` to what `latest` had and `stable` to what `testing` had, and `lab-safepoint` moved `latest` to the new merge and `stable` to what `latest` had. Both components of `lab-safepoint` publish different snapshots now, as scenario 3 needs, but with the same packages.
- `golang` at 08:30, `docker-resolute` at 11:30, `caddy` at 13:30 and `nodejs` at 03:30 and 15:30 were updated without changes. `caddy` took no snapshot at 14:00, nor `sandbox` at 16:15, since their packages had not changed.
- `lab-security-daily` did not change at 21:30 on 2026-12-13: it already published the only snapshot of `ubuntu-security-main`. Its `Release` file is still that of its creation, `Sun, 13 Dec 2026 17:55:43 UTC`; it switches to the latest snapshot at 21:30 on 2026-12-14.
- No snapshot was removed. The cleanings of `lab` at 22:15 and of `ubuntu-security-main` at 23:30 had nothing to remove, and reported nothing: `lab` had a single snapshot, and the snapshots of the security mirror are younger than 7 days.

The recorder received 39 webhooks: `mirror.updated` (12), `snapshot.created` (7), `publication.updated` (8), `publication.created` (4), `merge.created` (2), and one each of `publication.removed`, `mirror.removed`, `snapshot.removed`, `local_repo.removed`, `local_repo.created` and `local_repo.updated`. 29 are those of the `done:` lines of the timer, one for each and none more, and the other 10 those of the executions run by hand, recorded in the entries of 19:35, 19:40, 22:00 and 22:37. No webhook reports a failure.

`state check` at 19:00 ended with `aptly follows the configuration` and exit code `0`, with nothing to create.

### Checks

`run.sh` at 19:01, from the same machine as the run of 22:46, so the stages were compared with that run. Every publication is published now, and no check was skipped except that of the safepoint:

```text
== signatures
PASS apt-get update accepts every signed publication with the key: any golang percona percona-valkey docker caddy nodejs ubuntu-security lab lab-security lab-security-daily lab-safepoint
PASS without the key, APT refuses any with NO_PUBKEY
PASS without trusted=yes, APT refuses the unsigned lab-nodejs
PASS with trusted=yes, APT accepts lab-nodejs
PASS over https://, with the certificate of repo.windmaker.net checked, APT accepts any
== mirrors
DIFF any: 35 packages here, 37 upstream
     only upstream (2):
       apothikarios 0.0.0~git20261213180851.922cd06 amd64
       apothikarios 0.0.0~git20261213202953.204e8ec amd64
PASS golang: the same 20 packages
PASS percona-valkey: the same 57 packages
PASS docker: the same 210 packages
PASS caddy: the same 41 packages
PASS nodejs: the same 26 packages
PASS percona (newest of each package of both upstream repositories): the same 14 packages
INFO percona: percona-server-server 8.4.13-13-1.resolute here, 8.4.13-13-1.resolute upstream
== security
PASS ubuntu-security main: the same 4296 packages
PASS ubuntu-security: the same 24 upgrades as with security.ubuntu.com
== install
PASS apothikarios 0.0.0~git20261213104058.9dc8cde from any installs; ...
PASS caddy 2.11.9 from caddy installs; ...
PASS nodejs 26.15.0-1nodesource1 from nodejs installs; node --version: v26.15.0
PASS golang-go 2:1.27~0longsleep1 from golang installs; go version: go version go1.27.5 linux/amd64
== stages
PASS lab: the versions of golang-go go from newest to oldest along latest, testing and stable
PASS lab-nodejs offers nodejs
RELEASE lab-security-daily Sun, 13 Dec 2026 17:55:43 UTC
INFO stage lab latest ccec979c1a5b372d 20
INFO stage lab testing ccec979c1a5b372d 20
INFO stage lab stable ccec979c1a5b372d 20
INFO stage lab-security pre 64f7f43946023b53 4296
INFO stage lab-security pro fd93557c52b66dfe 4288
INFO stage lab-nodejs main 4b34a6d2d7720575 26
INFO stage lab-security-daily main 50b7b839ce994ce4 4286
INFO stage lab-safepoint latest ccec979c1a5b372d 20
INFO stage lab-safepoint stable ccec979c1a5b372d 20
PASS lab: latest did not change, and neither did testing
PASS lab: testing did not change, and neither did stable
DIFF lab-security: pre changed, but pro does not offer what pre offered in the previous run; pre may have changed more than once since then: check the publication.updated webhooks
PASS lab-safepoint: latest did not change, and neither did stable
SKIP lab-safepoint: safepoint is not in both runs
```

Both `DIFF` lines are explained:

- `any` is a local repo that takes its packages from `/home/ventus/packages/any`, filled once during [the setup](setup.md) with the packages that `packages.windmaker.net` published then. The two versions of Apothikarios published since, those of the milestones 20 and 21, were not copied there. Both the folder and aptly are as the configuration says.
- `pre` of `lab-security` changed three times since the run of 22:46, so `pro` has what `pre` had after the update of 12:15, not what it had at 22:46. The `publication.updated` webhooks above show `pro` taking, each time, the snapshot that `pre` had before.

The stages of `lab` and `lab-safepoint` have the same packages in every component, `ccec979c1a5b372d`, since the merge of 10:15 has the same packages as the previous one: for the check, none of them changed.

### Disk

aptly used 58 GB, against 44 GB after the removal of `ubuntu-security-restricted` at 19:38 on 2026-12-13: the first updates of `docker-resolute`, 5.3 GB, and of the Percona mirrors, about 10 GB. 84 GB of the 145 GB disk are free. Every mirror has had its first update, so from now on the disk only grows with what the updates bring, until the cleanings start removing snapshots.

### Findings

None. Finding 6 did not happen again in the three updates of the security mirror that published changes.

### What comes next

The next review covers the period from 19:00 on 2026-12-14:

```sh
ssh ventus@repo.windmaker.net bash -s 2026-12-14 19:00 < docs/field-test/checks/review-server.sh
docs/field-test/checks/run.sh
```

Until about 19:00 on 2026-12-15, the review should find:

| Time | Expected |
| ---- | -------- |
| 2026-12-14 19:30 | The update of `percona-valkey-91-resolute`, and the publication `percona-valkey` switched to its new snapshot if it brought changes. |
| 2026-12-14 21:30 | `lab-security-daily` switches to `mirror~ubuntu-security-main~snapshot~managed~20261214171552`, the latest snapshot of the mirror, and the date of its `Release` file changes. Its first update on its schedule. |
| 2026-12-14 22:00, 22:15, 23:30 | The cleanings of `sandbox`, `lab` and `ubuntu-security-main`, with nothing to remove: 1, 2 and 4 snapshots, all within their `keep_last`, and those of the security mirror younger than 7 days. |
| 2026-12-15 00:15, 06:15, 12:15, 18:15 | The updates of `ubuntu-security-main`, with `ubuntu-security`, `pre` and `pro` of `lab-security` following each new snapshot, and `/var/lib/aptly/tmp` empty. |
| 2026-12-15 03:30, 15:30 | The updates of `nodejs`. A new snapshot would be the second one, and `lab-nodejs` would publish both together. |
| 2026-12-15 08:30 | The update of `golang`. If it brings changes: a snapshot, the publication `golang` switched to it, a new merge `lab` from both snapshots of `golang` and that of `sandbox`, and the promotions of `lab` and `lab-safepoint`. |
| 2026-12-15 09:30, 09:45 | The updates of the Percona mirrors, with a new merge `percona-resolute-final` and the publication `percona` following it if they bring changes. |
| 2026-12-15 10:15, 16:15 | No snapshot of `sandbox`, unless its folder changed. |
| 2026-12-15 11:30, 13:30, 14:00 | The updates of `docker-resolute` and `caddy`, and the snapshot of `caddy` only if its update brought changes. |

There are no cleanings on Sunday until 2026-12-20; that night, at 23:30, the first snapshot of `ubuntu-security-main` is older than 7 days, and it can be removed if the mirror has more than 8 by then.

The [scenarios](plan.md#scenarios) are still to do, when the developer asks for them. Scenario 3 can run on `lab-safepoint` now, although its components publish the same packages until `golang` or `sandbox` change.

## 2026-12-14 19:10: `security-history`, the versions that Ubuntu replaces

`ubuntu-security` publishes the latest snapshot of `ubuntu-security-main`. The security pocket of Ubuntu lists, for most packages, only their newest version, so each update that replaces a version, such as the `+62 -54` of 18:15, takes the old one out of the publication in the same execution, exactly as `security.ubuntu.com` does. At the developer's request, as an example, a new publication keeps the versions that Ubuntu replaces: its component publishes the last three snapshots of the mirror, merged with `no_remove`, as `lab-nodejs` does with `nodejs`.

### The change

The configuration was copied to `config.yaml.before-security-history`, which serves to remove the publication when it is no longer wanted, and the publication was added after `lab-security-daily`:

```yaml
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
```

`config check` accepted it. The `keep_last` of the mirror, 8, is above the 3 snapshots that the component uses, as [the retention](../manual/schedules-and-retention.md) requires. A dry run, and then `state maintain` without a terminal, at 19:09:29:

```text
$ apothikarios state maintain --dry-run
dry run: nothing has been changed
to create: publication security-history
would do: merge.created  publication security-history  snapshot publication~security-history~main~snapshot~managed~20261214180925
would do: publication.created  publication security-history
...
$ apothikarios state maintain
to create: publication security-history
done: merge.created  publication security-history  snapshot publication~security-history~main~snapshot~managed~20261214180932  packages +4350 -0
done: publication.created  publication security-history
timer: unchanged
```

It took 1 min 43 s, with exit code `0`, and the recorder got `merge.created` and `publication.created`. The merge of the three snapshots of 06:15, 12:15 and 18:15 has 4350 packages: the 4296 of the latest one, and the 54 versions that the update of 18:15 replaced. The snapshot of 06:15 adds nothing, since the update of 12:15 only added packages to it. After it, `state check` reported that aptly follows the configuration, and `/var/lib/aptly/tmp` was empty.

### What a client sees

Three `ubuntu:resolute` containers, each with the security source of the image pointing to one origin: `security.ubuntu.com`, `ubuntu-security` or `security-history`. The packages of the `main` component of each origin:

| Origin | Packages | Package names | Names with more than one version |
| ------ | -------- | ------------- | -------------------------------- |
| `security.ubuntu.com` | 4296 | 4234 | 7 |
| `ubuntu-security` | 4296 | 4234 | 7 |
| `security-history` | 4350 | 4234 | 61 |

`ubuntu-security` lists exactly the same packages as `security.ubuntu.com`. `security-history` has the same names, and 54 more versions: `1.28.3-2ubuntu1.14` of 8 packages of `nginx`, and `2.46-3ubuntu2.1` of 46 packages of `binutils`, the versions that Ubuntu replaced with `1.28.3-2ubuntu1.16` and `2.46-3ubuntu2.2` at 18:15. The 7 names with several versions upstream are 6 packages of the kernel, such as `linux-source-7.0.0`, and `openjdk-25-source`, which the security pocket lists with more than one version.

The versions replaced in the security pocket are also in `resolute-updates`, so a container with every source of the image can install them whatever its security source is. Without `resolute-updates` and `resolute-backports`, so that only the security source offers updates, `apt-cache madison` and a simulated install (`apt-get install -s nginx=<version> nginx-common=<version>`) give:

```text
== original
     nginx | 1.28.3-2ubuntu1.16 | http://security.ubuntu.com/ubuntu resolute-security/main amd64 Packages
     nginx | 1.28.3-2ubuntu1 | http://archive.ubuntu.com/ubuntu resolute/main amd64 Packages
  binutils | 2.46-3ubuntu2.2 | http://security.ubuntu.com/ubuntu resolute-security/main amd64 Packages
  binutils | 2.46-3ubuntu2 | http://archive.ubuntu.com/ubuntu resolute/main amd64 Packages
install nginx=1.28.3-2ubuntu1.16: OK (2 packages)
install nginx=1.28.3-2ubuntu1.14: FAILS: E: Version '1.28.3-2ubuntu1.14' for 'nginx' was not found
== ubuntu-security
     nginx | 1.28.3-2ubuntu1.16 | http://repo.windmaker.net/ubuntu resolute-security/main amd64 Packages
     nginx | 1.28.3-2ubuntu1 | http://archive.ubuntu.com/ubuntu resolute/main amd64 Packages
  binutils | 2.46-3ubuntu2.2 | http://repo.windmaker.net/ubuntu resolute-security/main amd64 Packages
  binutils | 2.46-3ubuntu2 | http://archive.ubuntu.com/ubuntu resolute/main amd64 Packages
install nginx=1.28.3-2ubuntu1.16: OK (2 packages)
install nginx=1.28.3-2ubuntu1.14: FAILS: E: Version '1.28.3-2ubuntu1.14' for 'nginx' was not found
== security-history
     nginx | 1.28.3-2ubuntu1.16 | http://repo.windmaker.net/security-history resolute-security/main amd64 Packages
     nginx | 1.28.3-2ubuntu1.14 | http://repo.windmaker.net/security-history resolute-security/main amd64 Packages
     nginx | 1.28.3-2ubuntu1 | http://archive.ubuntu.com/ubuntu resolute/main amd64 Packages
  binutils | 2.46-3ubuntu2.2 | http://repo.windmaker.net/security-history resolute-security/main amd64 Packages
  binutils | 2.46-3ubuntu2.1 | http://repo.windmaker.net/security-history resolute-security/main amd64 Packages
  binutils | 2.46-3ubuntu2 | http://archive.ubuntu.com/ubuntu resolute/main amd64 Packages
install nginx=1.28.3-2ubuntu1.16: OK (2 packages)
install nginx=1.28.3-2ubuntu1.14: OK (2 packages)
```

Only `security-history` offers the version that the last update replaced, and only from it can a client install it. APT still picks the newest version by default: an older one has to be asked for, or pinned.

### What comes next

At the developer's request, `security-history` was then added to [the plan](plan.md#resources-for-validation), and to the checks: `signatures`, and a new check, `history` ([the checks](checks.md#history)), which at 19:29 gave `PASS security-history: every package upstream, and 54 versions that upstream no longer lists`. The next reviews should find it following each update of `ubuntu-security-main` that brings changes: a new snapshot of the component, `publication~security-history~main~snapshot~managed~<date>`, from the three latest snapshots of the mirror, the publication switched to it, and the previous one removed, since it is no longer published ([Publications](../manual/publications.md)). The versions replaced at 18:15 stay in the publication until the snapshot of 12:15 leaves the last three, after two more updates with changes.


## 2026-12-14 19:30: the PHP repository of deb.sury.org

At the developer's request, a repository where replacing old versions is the usual case: the PHP repository of [deb.sury.org](https://deb.sury.org/), `https://packages.sury.org/php`, mirrored and published merging its last ten snapshots.

### The repository, from a container

Before adding it, the repository was checked from a `ubuntu:resolute` container, with the source and the key that its `README.txt` installs, written by hand instead of running the script:

- It serves `resolute`, with the component `main` and the architectures `amd64`, `arm64` and `armhf`. Its `amd64` index lists 2494 packages, a single version of each, about 1.7 GB in all.
- Its `InRelease` is signed by the primary key `15058500A0235D97F5D10063B188E2B695BD4743`, `DEB.SURY.ORG Automatic Signing Key <deb@sury.org>`, which expires on 2028-02-04 and is on `keyserver.ubuntu.com`.
- `apt-get update` accepts it, and it offers PHP from 5.6 to 8.6. A simulated install of `php8.4-cli`, `php8.5-fpm` and `php5.6-cli` works, taking 6 or 7 packages from it and the rest from Ubuntu:

  ```text
  php8.4-cli | 8.4.28-5+debsuryorg26.04.1+1 | https://packages.sury.org/php resolute/main amd64 Packages
  php8.5-cli | 8.5.13-5+debsuryorg26.04.1+1 | https://packages.sury.org/php resolute/main amd64 Packages
  php8.5-cli | 8.5.4-0ubuntu1.8 | http://security.ubuntu.com/ubuntu resolute-security/main amd64 Packages
  install -s php8.4-cli: OK, 41 packages, 6 from sury
  install -s php8.5-fpm: OK, 41 packages, 6 from sury
  install -s php5.6-cli: OK, 39 packages, 7 from sury
  ```

### The change

The configuration was copied to `config.yaml.before-sury-php`, and the key, the mirror and the publication were added, as [the plan](plan.md#resources-for-validation) now describes:

```yaml
      sury:
        key_ids:
          - 15058500A0235D97F5D10063B188E2B695BD4743
        keyserver: "hkps://keyserver.ubuntu.com"
...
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
...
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
```

`config check` accepted it, and the execution of the timer at 19:30 added the key and created the mirror, without packages until its first update:

```text
to create: mirror sury-php-resolute
to create: publication php
done: verification_key.added  verification_key sury  keys 15058500A0235D97F5D10063B188E2B695BD4743
done: mirror.updated  mirror percona-valkey-91-resolute  packages +0 -0
done: mirror.created  mirror sury-php-resolute
waiting: publication php for main
timer: unchanged
```

Instead of waiting for 04:40, the mirror was updated by hand at 19:30:59:

```text
$ apothikarios mirror update sury-php-resolute
to create: publication php
done: mirror.updated  mirror sury-php-resolute  packages +2494 -0
done: snapshot.created  mirror sury-php-resolute  snapshot mirror~sury-php-resolute~snapshot~managed~20261214183149  packages +2494 -0
done: publication.created  publication php
```

It took 1 min 10 s, with exit code `0`. With a single snapshot, the publication publishes the snapshot of the mirror itself, `mirror~sury-php-resolute~snapshot~managed~20261214183149`, with no merge, as `lab-nodejs` did on its first day; the merge `publication~php~main~snapshot~managed~<date>` comes with the second snapshot. The recorder got 6 webhooks since 19:29, one for each `done:` line: `verification_key.added`, `mirror.created`, `mirror.updated` (2), `snapshot.created` and `publication.created`. `state check` reports that aptly follows the configuration. The pool of aptly grew from 58 to 60 GB, and 82 GB are free.

### Checks

`php` was added to `run.sh` and to the new `history` check. At 19:32:

```text
== history
INFO security-history: 4350 packages here, 61 names with more than one version; 4296 upstream, 7 names with more than one version
PASS security-history: every package upstream, and 54 versions that upstream no longer lists
...
INFO php: 2494 packages here, 0 names with more than one version; 2494 upstream, 0 names with more than one version
PASS php: every package upstream, and 0 versions that upstream no longer lists
INFO php: php8.5-cli 8.5.13-5+debsuryorg26.04.1+1 here, 8.5.13-5+debsuryorg26.04.1+1 upstream
== signatures
PASS apt-get update accepts every signed publication with the key: any golang percona percona-valkey docker caddy nodejs ubuntu-security lab lab-security lab-security-daily lab-safepoint security-history php
...
```

### What comes next

The next reviews, besides the timeline of [the review of 19:00](#2026-12-14-1900-review-from-2026-12-13-1935), should find:

| Time | Expected |
| ---- | -------- |
| 04:40, 16:40 every day | The updates of `sury-php-resolute`, in the executions of 04:45 and 16:45. Each one that brings changes gives a snapshot and a new merge `publication~php~main~snapshot~managed~<date>` of the last ten, at most, with `no_remove`, the publication `php` switched to it, and the previous merge removed. From the second snapshot on, the `history` check gives `php` more packages than upstream, and names with more than one version. |
| 23:45 every day | The cleaning of `sury-php-resolute`, with nothing to remove until the mirror has more than 10 snapshots. From then on, each cleaning removes the oldest one, which no longer is among the last ten that the publication merges, with its `snapshot.removed` webhook. |

Each update of the mirror that brings changes adds to the pool the packages that it replaces, and those stay while one of the last ten snapshots has them: the disk is checked at each review.

## 2026-12-15 20:56: review, from 2026-12-14 19:00

The third review, done as [the review procedure](review.md) says, covers the executions from 19:00 on 2026-12-14 to 20:56 on 2026-12-15. `review-server.sh` and `run.sh` ran at 20:56, and at 20:59 the checks of `run.sh` that its first run did not reach (finding 7).

### Executions

104 executions of the timer, one every 15 minutes, all finished with `Result=success`. No `failed:`, `blocked:` or `warning:` line, and no error record. 88 had nothing to do, and each one reported `timer: unchanged`. The only `to create:` and `waiting:` lines are those of `sury-php-resolute` and `php` at 19:30, recorded in [the entry of that time](#2026-12-14-1930-the-php-repository-of-debsuryorg).

The longest executions were the three updates of the security mirror that brought changes. They take about 7 minutes now, 2 more than before, since they also merge and publish `security-history`:

```text
   413.451s  2026-12-15T00:22:13+01:00
   413.466s  2026-12-15T06:22:13+01:00
   423.491s  2026-12-15T18:22:23+01:00
```

### What changed

Every change of the timelines that [the review of 19:00](#2026-12-14-1900-review-from-2026-12-13-1935) and the two entries after it expected happened at its time, in the first execution after it:

```text
2026-12-14T19:30:32+01:00 done: mirror.updated  mirror percona-valkey-91-resolute  packages +0 -0
...
2026-12-14T21:31:53+01:00 done: publication.updated  publication lab-security-daily
2026-12-15T00:22:13+01:00 done: mirror.updated  mirror ubuntu-security-main  packages +1 -1
2026-12-15T00:22:13+01:00 done: snapshot.created  mirror ubuntu-security-main  snapshot mirror~ubuntu-security-main~snapshot~managed~20261214231533  packages +1 -1
2026-12-15T00:22:13+01:00 done: publication.updated  publication lab-security
2026-12-15T00:22:13+01:00 done: merge.created  publication security-history  snapshot publication~security-history~main~snapshot~managed~20261214231843  packages +1 -0
2026-12-15T00:22:13+01:00 done: publication.updated  publication security-history
2026-12-15T00:22:13+01:00 done: publication.updated  publication ubuntu-security
2026-12-15T00:22:13+01:00 done: snapshot.removed  publication security-history  snapshot publication~security-history~main~snapshot~managed~20261214180932
2026-12-15T03:30:32+01:00 done: mirror.updated  mirror nodejs  packages +0 -0
2026-12-15T04:45:32+01:00 done: mirror.updated  mirror sury-php-resolute  packages +0 -0
2026-12-15T06:22:13+01:00 done: mirror.updated  mirror ubuntu-security-main  packages +1 -1
2026-12-15T06:22:13+01:00 done: merge.created  publication security-history  snapshot publication~security-history~main~snapshot~managed~20261215051843  packages +1 -54
...
2026-12-15T08:30:32+01:00 done: mirror.updated  mirror golang  packages +0 -0
2026-12-15T09:30:33+01:00 done: mirror.updated  mirror percona-mysql-resolute  packages +0 -0
2026-12-15T09:45:33+01:00 done: mirror.updated  mirror percona-telemetry-resolute  packages +0 -0
2026-12-15T11:30:33+01:00 done: mirror.updated  mirror docker-resolute  packages +0 -0
2026-12-15T12:15:32+01:00 done: mirror.updated  mirror ubuntu-security-main  packages +0 -0
2026-12-15T13:30:33+01:00 done: mirror.updated  mirror caddy  packages +0 -0
2026-12-15T15:30:33+01:00 done: mirror.updated  mirror nodejs  packages +0 -0
2026-12-15T16:45:33+01:00 done: mirror.updated  mirror sury-php-resolute  packages +0 -0
2026-12-15T18:22:23+01:00 done: mirror.updated  mirror ubuntu-security-main  packages +5 -5
2026-12-15T18:22:23+01:00 done: merge.created  publication security-history  snapshot publication~security-history~main~snapshot~managed~20261215171853  packages +5 -1
...
2026-12-15T19:30:32+01:00 done: mirror.updated  mirror percona-valkey-91-resolute  packages +0 -0
```

- `ubuntu-security-main` was updated four times. The update of 12:15 brought nothing, and the other three replaced `rust-coreutils`, `sudo` and the 5 packages of `libgphoto2`. Each of the three took a snapshot, switched `ubuntu-security` and the `pre` component of `lab-security` to it, and `pro` to the snapshot that `pre` had before:

  ```text
  2026-12-14T23:18:43Z  publication.updated  publication lab-security  pre=...20261214231533 pro=...20261214171552
  2026-12-15T05:18:43Z  publication.updated  publication lab-security  pre=...20261215051533 pro=...20261214231533
  2026-12-15T17:18:53Z  publication.updated  publication lab-security  pre=...20261215171543 pro=...20261215051533
  ```

- `security-history` followed the same three updates, its first ones on its own: each time, a new merge of the last three snapshots of the mirror, the publication switched to it, and the previous merge removed, followed by a database cleanup. The 54 versions of `nginx` and `binutils` replaced at 18:15 on 2026-12-14 left it at 06:15, after two more updates with changes, as expected. The merge of 18:15 added the new `libgphoto2` and dropped the `rust-coreutils` that had been replaced at 00:15.
- `lab-security-daily` had its first update on its schedule, at 21:30: it switched to `mirror~ubuntu-security-main~snapshot~managed~20261214171552`, the latest snapshot at that time, and did not follow the three snapshots taken since. The date of its `Release` file is now `Mon, 14 Dec 2026 20:31:50 UTC`.
- The other mirrors were updated at their times without changes, so they took no snapshot, and neither did `caddy` at 14:00 nor `sandbox` at 10:15 and 16:15.
- The cleanings of `sandbox`, `lab`, `ubuntu-security-main` and `sury-php-resolute`, from 22:00 to 23:45, had nothing to remove. `ubuntu-security-main` has 7 snapshots, with a `keep_last` of 8.

The recorder received 41 webhooks: `mirror.updated` (16), `publication.updated` (10), `snapshot.created` (4), `merge.created` (4), `snapshot.removed` (3), `publication.created` (2), `mirror.created` (1) and `verification_key.added` (1). 36 are those of the `done:` lines of the timer, one for each, and the other 5 those of the two executions run by hand at 19:09 and 19:30 on 2026-12-14. No webhook reports a failure.

`state check` ended with `aptly follows the configuration` and exit code `0`, with nothing to create. `/var/lib/aptly/tmp` was empty.

### Checks

The first run stopped after the `security` check, and `history`, `install` and `stages` did not run: the script ended at the first difference between the lists of upgrades (finding 7). With the script fixed, `run.sh security history install stages` ran to the end. Both runs together:

```text
== signatures
PASS apt-get update accepts every signed publication with the key: any golang percona percona-valkey docker caddy nodejs ubuntu-security lab lab-security lab-security-daily lab-safepoint security-history php
PASS without the key, APT refuses any with NO_PUBKEY
PASS without trusted=yes, APT refuses the unsigned lab-nodejs
PASS with trusted=yes, APT accepts lab-nodejs
PASS over https://, with the certificate of repo.windmaker.net checked, APT accepts any
== mirrors
DIFF any: 35 packages here, 37 upstream
     only upstream (2):
       apothikarios 0.0.0~git20261213180851.922cd06 amd64
       apothikarios 0.0.0~git20261213202953.204e8ec amd64
PASS golang: the same 20 packages
PASS percona-valkey: the same 57 packages
DIFF docker: 210 packages here, 211 upstream
     only upstream (1):
       docker-offload-plugin 0.8.10-1~ubuntu.26.04~resolute amd64
PASS caddy: the same 41 packages
PASS nodejs: the same 26 packages
PASS percona (newest of each package of both upstream repositories): the same 14 packages
== security
DIFF ubuntu-security main: 4296 packages here, 4302 upstream
     only upstream (6):
       dpkg 1.23.7ubuntu1.1 amd64
       dpkg-dev 1.23.7ubuntu1.1 all
       dselect 1.23.7ubuntu1.1 amd64
       libdpkg-dev 1.23.7ubuntu1.1 amd64
       libdpkg-perl 1.23.7ubuntu1.1 all
       xdg-dbus-proxy 0.1.7-1ubuntu0.1 amd64
DIFF ubuntu-security: the upgrades differ from those with security.ubuntu.com
     3d2
     < dpkg 1.23.7ubuntu1.1
== history
INFO security-history: 4302 packages here, 13 names with more than one version; 4302 upstream, 7 names with more than one version
DIFF security-history: 6 packages upstream that it does not offer
...
INFO php: 2494 packages here, 0 names with more than one version; 2494 upstream, 0 names with more than one version
DIFF php: 34 packages upstream that it does not offer
       libapache2-mod-php 2:8.6+108+debsuryorg26.04.1+1 all
...
== install
PASS apothikarios 0.0.0~git20261213104058.9dc8cde from any installs; ...
PASS caddy 2.11.9 from caddy installs; ...
PASS nodejs 26.15.0-1nodesource1 from nodejs installs; node --version: v26.15.0
PASS golang-go 2:1.27~0longsleep1 from golang installs; go version: go version go1.27.5 linux/amd64
== stages
PASS lab: the versions of golang-go go from newest to oldest along latest, testing and stable
PASS lab-nodejs offers nodejs
RELEASE lab-security-daily Mon, 14 Dec 2026 20:31:50 UTC
INFO stage lab-security pre 627aa3409f8de314 4296
INFO stage lab-security pro f5a5be2735844c31 4296
INFO stage lab-security-daily main 64f7f43946023b53 4296
...
PASS lab: latest did not change, and neither did testing
PASS lab: testing did not change, and neither did stable
DIFF lab-security: pre changed, but pro does not offer what pre offered in the previous run; pre may have changed more than once since then: check the publication.updated webhooks
PASS lab-safepoint: latest did not change, and neither did stable
SKIP lab-safepoint: safepoint is not in both runs
```

Every `DIFF` is explained, though not all of them by the time of the latest update:

- `any`: the same two versions of Apothikarios as in the previous review, which were not copied to its folder.
- `docker`: `docker-offload-plugin` is dated 16:48 upstream, after the update of 11:30.
- `php`: the 34 packages replace 34 others of the publication, and the index that lists them is dated 20:19 upstream, after the update of 16:45.
- `ubuntu-security` and `security-history`: the 6 packages are in an index of Ubuntu dated 17:36, before the update of 18:15, which did not bring them (finding 8). Apart from them, `security-history` offers every package upstream and 6 versions that Ubuntu replaced, those of `libgphoto2` and `sudo`.
- `lab-security`: `pre` changed three times since the previous run, and the webhooks above show `pro` one step behind each time.

`lab-security-daily` has the same packages, `64f7f43946023b53`, as `pre` of `lab-security` had in the previous review, when both came from the same snapshot.

### Disk

aptly uses 60 GB, the same as after the first update of `sury-php-resolute`, and 82 GB of the 145 GB disk are free.

### Findings

- **Finding 7**, of the review script. `run.sh` runs with `set -euo pipefail`, and `diff` exits with `1` when its inputs differ, so the first difference between the upgrades of both containers ended the run with exit code `1`, without the checks that follow. It had not happened before because both lists had always been the same. Fixed in `checks/run.sh`.
- **Finding 8**, of the upstream repository. At 18:15:23 `security.ubuntu.com` gave aptly an index older than the one that Ubuntu had signed 39 minutes before. aptly recorded the date of the index that it downloaded, and its log, the signature:

  ```text
  $ curl -s --unix-socket /run/aptly/aptly.sock http://localhost/api/mirrors/ubuntu-security-main | jq .Meta.Date
  "Tue, 15 Dec 2026 13:09:26 UTC"
  2026-12-15T18:15:23+01:00 repo aptly[15865]: gpgv: Signature made Tue 15 Dec 2026 02:09:49 PM CET
  ```

  At 20:58 the 9 addresses of `security.ubuntu.com` served the index of `Tue, 15 Dec 2026 16:36:43 UTC`, so the likely cause is a server of Ubuntu that had not received it yet at 18:15; which one answered is not recorded. Apothikarios and aptly did what they should with the index they were given, and the update of 00:15 should bring the 6 packages.

The server ran `0.0.0~git20261213202953.204e8ec` during the whole period. `packages.windmaker.net` already had a newer version, `246d4bc`, installed right after this review: [the next entry](#2026-12-15-2107-the-upgrade-and-the-12-scenarios) has what comes next.

## 2026-12-15 21:07: the upgrade and the 12 scenarios

At the developer's request, the server was upgraded and the 12 [scenarios](plan.md#scenarios) were run, from 21:07 to 21:48.

### The upgrade

`0.0.0~git20261214203619.246d4bc` was installed with `apt-get update` and `apt-get install apothikarios` at 21:07, with no execution running. `config check` accepted the configuration, so its snapshot checks of this version do not reject anything the server uses, and `state check` reported that aptly follows the configuration.

### How they were run

The configuration was copied to `config.yaml.before-scenarios`, and each scenario changed it, checked the result and undid the change. The scenarios ran from scripts detached from the SSH session, so that a lost connection could not leave one half done, with a separate timer that would have started aptly again in scenario 9. The scheduled executions were those of the timer at 21:15, 21:30 and 21:45, and others started with `systemctl --user start apothikarios.service`, the same service that the timer starts. Those in a terminal used `script`, which gives the command one.

| # | Scenario | Result |
| - | -------- | ------ |
| 1 | A new package in `any` | As expected |
| 2 | Packages changed in `sandbox` | As expected |
| 3 | A safepoint in `lab-safepoint` | As expected |
| 4 | `snapshot create mirror golang` | As expected |
| 5 | A publication out of the configuration | As expected |
| 6 | Another architecture for a mirror | As expected |
| 7 | An endpoint that always answers `503` | As expected |
| 8 | A mirror whose URL does not exist | As expected |
| 9 | aptly stopped | As expected, in two parts, with an observation about the webhook of an interrupted change |
| 10 | Two executions at once | As expected, at the second attempt: the first one found no long execution to overlap |
| 11 | Another `execution_schedule` | As expected |
| 12 | Dry runs | As expected |

### 12 and 1: dry runs, and a new package in `any`

The three versions of Apothikarios published since the setup were downloaded from `packages.windmaker.net` into the folder of `any`. Before the next execution, the four commands that accept `--dry-run`:

```text
$ apothikarios state maintain --dry-run
dry run: nothing has been changed
would do: local_repo.updated  local_repo any  packages +3 -0
would do: snapshot.created  local_repo any  snapshot local_repo~any~snapshot~managed~20261215200828
would do: publication.updated  publication any
webhook that would be sent: local_repo.updated 26c00842-cf4c-4670-8e47-31360bdccc01
webhook that would be sent: snapshot.created d1be2f4d-595f-4fce-9f35-22667d40fac1
webhook that would be sent: publication.updated 76b3cce9-f955-4ea3-b9d2-5eacdd0144ac
$ apothikarios local-repo sync any --dry-run
...
would do: local_repo.updated  local_repo any  packages +3 -0
would do: snapshot.created  local_repo any  snapshot local_repo~any~snapshot~managed~20261215200831
...
$ apothikarios snapshot create mirror golang --dry-run
...
would do: snapshot.created  mirror golang  snapshot mirror~golang~snapshot~custom~20261215200831
...
$ apothikarios timer install --dry-run
...
dry run: the units have not been installed
```

All ended with exit code `0`. A digest of the snapshots, publications, mirrors and local repo packages of aptly, the state file, the units and the configuration was the same before and after them.

The execution of the timer at 21:15 did what the first dry run had said, in 34 seconds, with its three webhooks:

```text
done: local_repo.updated  local_repo any  packages +3 -0
done: snapshot.created  local_repo any  snapshot local_repo~any~snapshot~managed~20261215201533  packages +3 -0
done: publication.updated  publication any
```

A clean container then listed the four versions, with `246d4bc` first. This change was not undone: `any` is a copy of `packages.windmaker.net`, and now it has the same 38 packages again.

### 3: a safepoint in `lab-safepoint`

`stable` published `merge~lab~snapshot~managed~20261213170043`, and `latest` a later snapshot. A `safepoint` component pinned to the first one was added to the publication as it was. `state check` reported it, and a scheduled execution ended with exit code `2` without touching the publication:

```text
differs: publication lab-safepoint: components is "latest,safepoint,stable" in the configuration and "latest,stable" in aptly
```

Then the publication was removed from the configuration, its removal accepted in a terminal, and added back with the three components, as [the manual](../manual/security-patch.md#remove-the-publication-and-create-it-again-with-other-components) says:

```text
publication lab-safepoint/resolute is in aptly but not in the configuration. Remove it? [y/N] y
done: publication.removed  publication lab-safepoint/resolute
...
to create: publication lab-safepoint
done: publication.created  publication lab-safepoint
```

Its clients had no repository for less than half a minute. `safepoint` publishes the pinned snapshot, and `stable` starts on the same snapshot as `latest`, as in any new publication. While the merge `lab` moved twice, in the scenarios 4 and 2, `latest` and `stable` followed it and `safepoint` did not:

| After | `latest` | `stable` | `safepoint` |
| ----- | -------- | -------- | ----------- |
| creating it, 21:17 | `...20261214091533` | `...20261214091533` | `...20261213170043` |
| scenario 4, 21:21 | `...20261215202025` | `...20261214091533` | `...20261213170043` |
| scenario 2, 21:46 | `...20261215204535` | `...20261215202025` | `...20261213170043` |

### 4 and 7: a custom snapshot, and an endpoint that answers `503`

Both ran together, so that the failing endpoint got several webhooks while aptly worked. The endpoint was a small HTTP server on the loopback interface, added to the configuration as `failing`, which logged each request and answered `503`.

```text
$ apothikarios snapshot create mirror golang
done: snapshot.created  mirror golang  snapshot mirror~golang~snapshot~custom~20261215202004  packages +0 -0
```

The snapshot has the `custom` origin, and only the snapshot was taken. The next execution brought up to date what uses the mirror: a new merge `lab`, from both snapshots of `golang` and that of `sandbox`, and the publications `golang`, `lab` and `lab-safepoint`. The snapshot stays in aptly and counts for the retention of `golang`, which now has 2 of the 10 that it keeps.

Each of the 5 webhooks got 4 attempts at the failing endpoint, `retries` plus one, with the same `id`, after 1, 2 and 4 seconds:

```text
21:20:35.421 b3234c4a-746d-4ac2-8266-d49db844305d merge.created lab
21:20:36.422 b3234c4a-746d-4ac2-8266-d49db844305d merge.created lab
21:20:38.424 b3234c4a-746d-4ac2-8266-d49db844305d merge.created lab
21:20:42.428 b3234c4a-746d-4ac2-8266-d49db844305d merge.created lab
```

The recorder got the same 5, with the same `id`. The changes on aptly went on every 10 seconds, the interval at which Apothikarios asks for a task, while the retries were in progress; only the end of each execution waited for the last ones, 7 seconds. Each lost webhook was logged as `webhook cannot be delivered`, with the name of the endpoint and not its URL, and the executions ended with exit code `0`.

### 5: `lab-nodejs` out of the configuration

```text
$ apothikarios state check
not in the configuration: publication lab-nodejs/any
```

The scheduled execution only warned, with exit code `0`. The one in a terminal asked, and the answer was no:

```text
publication lab-nodejs/any is in aptly but not in the configuration. Remove it? [y/N] n
timer: unchanged
nothing to do
warning: publication lab-nodejs/any is in aptly but not in the configuration
```

With the configuration restored, `state check` reported that aptly follows it.

### 6: another architecture for `golang`

With `architectures: [amd64, arm64]`, `state check` gave the field and both values, and a scheduled execution ended with exit code `2`, blocking what depends on the mirror:

```text
differs: mirror golang: original_repo.architectures is "amd64,arm64" in the configuration and "amd64" in aptly
blocked: merge lab by mirror golang
blocked: publication golang by mirror golang
blocked: publication lab by mirror golang
blocked: publication lab-safepoint by mirror golang
```

With the change undone, the next execution had nothing to do.

### 11: another `execution_schedule`

With `minute: "*/10"`, the next execution reported `timer: rewritten`; the timer had `OnCalendar=... 00,10,20,30,40,50:00` and its next start at 21:20. Back to `*/15`, `timer: rewritten` again, and the next start at 21:30.

### 2 and 8: `sandbox` changed, with a mirror that does not exist

`sandbox` lost `docker-build 0.4-1` and gained `nfpm 2.49.0`. To avoid waiting until 10:10 the next day, its snapshot schedule was set to 21:40 for this scenario. The execution that followed, at 21:18, synchronized the repo and nothing else, `local_repo.updated` with `+1 -1`: no snapshot, and `lab` unchanged, until the schedule.

Before the execution of 21:45, a mirror `missing`, with the URL `http://repo.windmaker.net/does-not-exist`, was added. That execution failed to create it, did everything else, and ended with exit code `2`:

```text
to create: mirror missing
done: snapshot.created  local_repo sandbox  snapshot local_repo~sandbox~snapshot~scheduled~20261215204522  packages +1 -1
failed: mirror.created  mirror missing
done: merge.created  merge lab  snapshot merge~lab~snapshot~managed~20261215204535  packages +1 -2
done: publication.updated  publication lab
done: publication.updated  publication lab-safepoint
```

- The recorder got `mirror.create_failed`, with the error: `POST /mirrors answered 400: unable to fetch mirror: HTTP code 404 while fetching http://repo.windmaker.net/does-not-exist/dists/resolute/Release`. aptly kept nothing of the mirror.
- The merge `lab` has 19 packages instead of 20: `docker-build` left it, and `nfpm 2.49.0` replaced `2.41.1`, since its `merge_rule` is `latest`.
- `lab` moved `latest` to the new merge, `testing` to what `latest` had, and `stable` to what `testing` had.

`run.sh stages`, at 21:46, saw the same from a client:

```text
PASS lab: latest changed, and testing now offers what latest offered before
PASS lab-safepoint: latest changed, and stable now offers what latest offered before
INFO stage lab-safepoint latest e45c38f304d10e39 19
INFO stage lab-safepoint safepoint ccec979c1a5b372d 20
INFO stage lab-safepoint stable ccec979c1a5b372d 20
```

### 9: aptly stopped

**During an execution.** `systemctl stop aptly-api` ran at 21:30:39, while the timer's execution was updating `lab-security-daily`. The execution ended with exit code `3` and a single webhook, `execution.aborted`:

```text
aptly is not available: GET /tasks/90: no answer: Get "http://aptly/api/tasks/90": dial unix /run/aptly/aptly.sock: connect: no such file or directory
```

aptly took 67 seconds to stop, since it finished the publication first. So, once it was started again, `lab-security-daily` already published the latest snapshot, and the next execution had nothing to do. No `publication.updated` was ever sent for that change (see the observation below).

**Before an execution, with work pending.** At 21:46, the files of `sandbox` were put back with aptly stopped. The execution ended with exit code `3` and one `execution.aborted`; with aptly started again, the next one did what was pending, `local_repo.updated  local_repo sandbox  packages +1 -1`.

### 10: two executions at once

During the execution of the timer at 21:45, `state check` named its holder, the execution in a terminal was rejected with exit code `4`, and the one without a terminal with exit code `0`:

```text
lock is held by process 49036 on repo since 2026-12-15T20:45:20Z
manual execution is rejected because another execution holds the lock
warning: scheduled execution is rejected because another execution is running: another execution holds the lock: process 49036 on repo, since 2026-12-15T20:45:20Z
```

The other way round, the service started during a `state maintain` in a terminal, at 21:47, was rejected with the same warning and `Result=success`, and the manual execution was not affected.

### Undoing them

The files of `sandbox` are the 4 of before. `lab-safepoint` was removed and created again without `safepoint`, and the configuration was compared with its copy, byte by byte, before deleting the copy. `state check` reports that aptly follows the configuration, and `/var/lib/aptly/tmp` is empty. What stays in aptly: the custom snapshot of `golang`, the second scheduled snapshot of `sandbox`, two more snapshots of the merge `lab`, and the 3 packages of `any` with its second snapshot.

The recorder got 21 webhooks from 21:08 to 21:48: 16 for the `done:` and `failed:` lines of the service, and 5 for the commands run by hand.

A complete `run.sh` at 21:48 gave `PASS any: the same 38 packages` and `apothikarios 0.0.0~git20261214203619.246d4bc` installed from `any`. `docker`, `php`, `ubuntu-security` and `security-history` gave the same differences as at 20:56, since their mirrors have not been updated since then. Its only `FAIL` is an effect of undoing scenario 3: `lab-safepoint: stable changed while latest did not`, since a new publication starts with every component on the latest snapshot.

### Findings

No new finding. One observation about Apothikarios, added to [the list](#findings): when aptly stops being available in the middle of a change and completes it anyway, the change has no webhook. The receiver only knows that an execution was aborted. [Decision 0010](../decisions/0010-webhooks.md) sends a single `execution.aborted` in that case and does not mention changes already in progress, so whether it needs anything else is for the developer to decide.

### What comes next

The next review covers the period from 21:50 on 2026-12-15:

```sh
ssh ventus@repo.windmaker.net bash -s 2026-12-15 21:50 < docs/field-test/checks/review-server.sh
docs/field-test/checks/run.sh
```

Besides the updates of every day, it should find:

| Time | Expected |
| ---- | -------- |
| 2026-12-16 00:15 | `dpkg` and `xdg-dbus-proxy` in `ubuntu-security-main`, which closes finding 8, with the 8th snapshot of the mirror. |
| 2026-12-16 04:45 | The 34 new packages of `sury-php-resolute`, with its second snapshot and the first merge of `php`, `publication~php~main~snapshot~managed~<date>`. From then on, the `history` check gives `php` versions that upstream no longer lists. |
| 2026-12-16 10:15 | The snapshot of `sandbox` with its packages of before, its third one, and a new merge `lab`, its fifth one, with 20 packages again, followed by `lab` and `lab-safepoint`. |
| 2026-12-16 11:30 | `docker-offload-plugin` in `docker-resolute`, with its second snapshot, and the publication `docker` switched to it. |
| 2026-12-16 22:00, 22:15 | The cleanings of `sandbox` and `lab`, with nothing to remove: 3 and 5 snapshots, the numbers that they keep. |
| 2026-12-20 04:00, 04:30 | The first weekly cleanings of the other mirrors and of `any`, with nothing to remove: every snapshot of the mirrors is younger than 30 days, and `any` keeps 10. |
| 2026-12-20 23:30 | The first cleaning of `ubuntu-security-main` that can remove a snapshot: that of 2026-12-13 is older than 7 days by then, so it is removed if the mirror has more than 8. |

---

_Written by an AI agent (Claude) at the developer's request, while it carried out the plan._
