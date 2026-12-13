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

None of them is a problem of Apothikarios. Two observations about it, which do not break anything:

- After `config init`, the message says `edit it and run the command again`, which reads oddly when the command was `config init` itself, which has nothing to run again.
- aptly 1.6.3 answers `{"Version":"1.6.3\n"}`, with a newline in the version; Apothikarios accepts it.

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

---

_Written by an AI agent (Claude) at the developer's request, while it carried out the plan._
