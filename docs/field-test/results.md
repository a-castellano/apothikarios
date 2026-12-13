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

---

_Written by an AI agent (Claude) at the developer's request, while it carried out the plan._
