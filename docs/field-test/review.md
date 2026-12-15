# Field test on Ubuntu 26.04: how to review it

While the field test runs, the developer asks, from time to time, for a review: a check that Apothikarios kept `repo.windmaker.net` as its configuration says since the previous review. This document is the procedure, written for whoever does it, an AI agent or a person. Follow it each time the developer asks for a review, and only then: the server works on its own between reviews.

## Before starting

1. Read [the plan](plan.md), to know what each resource should do and when, [the setup](setup.md), to know how the server is built, and [the checks](checks.md).
2. Read the last entries of [the results](results.md): the time of the previous review, which is where this one starts, the problems still open, and the scenarios already done.
3. Check access: `ssh ventus@repo.windmaker.net true` must work without a password, and `ventus` can use `sudo` without one. If it does not work, stop and tell the developer.

## Steps

### 1. The server

From the root of this repository, with the time of the previous review, in local time of the server (Europe/Madrid):

```sh
ssh ventus@repo.windmaker.net bash -s 2026-12-13 13:00 < docs/field-test/checks/review-server.sh
```

[`checks/review-server.sh`](checks/review-server.sh) changes nothing. It prints, since that time:

- the executions of the timer: how many started, finished and failed, and their report lines, failures and error records;
- the longest executions;
- `apothikarios state check`;
- the snapshots of every mirror and local repo, every merge, and what each publication publishes;
- the webhooks received, by event, with every failure, snapshot, merge, publication change and mirror update;
- the disk used by aptly.

Look for:

- One execution every 15 minutes, all with `Result=success`: a failed execution shows in `failed:` and `Main process exited` lines. Every `failed:`, `blocked:` and `warning:` line needs an explanation.
- `state check` ending with `aptly follows the configuration` and exit code `0`. Once every resource exists, it must not list anything to create.
- Every mirror updated at each time of its `update_schedule` since the previous review, from the `mirror.updated` webhooks. An update that brings changes gives a `snapshot.created` webhook, a new snapshot in `mirror inspect`, and then the merge and publication changes that follow from it, in the same execution.
- Snapshots kept as their retention says: after a cleaning time, no resource keeps more than its `keep_last` snapshots except those younger than its `keep_days` and those that cannot be removed (see [Retention](../manual/schedules-and-retention.md#retention)). Each removal has its `snapshot.removed` webhook, and each cleaning is followed by `aptly database has been cleaned up`.
- Every publication publishing what its rules say: the latest snapshot of its origin, or for `lab-security-daily`, the latest one at its last 21:30; for promoted components, see the stages check below.
- Every change of the reports (`done:` lines) with its webhook, and every webhook with its change.
- The disk: it grows with the mirrors and should stop growing once retention starts removing snapshots.

### 2. The clients

From the root of this repository, on a machine with `podman`:

```sh
docs/field-test/checks/run.sh
```

Every line must be `PASS`, `INFO`, or a `DIFF` that the times explain (see [the checks](checks.md#running-them)). Each `FAIL`, and each `DIFF` that the times do not explain, is a finding.

The stages check compares with its previous run, which is kept on the machine that ran it. If the previous run was made elsewhere, the first run only records the stages, and the promotions are checked through the `publication.updated` webhooks of step 1: in each change of `lab-security`, `pro` must take the snapshot that `pre` had before.

### 3. The record

Add an entry at the end of [the results](results.md), in the format of the previous ones:

- a heading with the date and time of the review, and the period it covers;
- the executions: how many, how many failed and why;
- what changed: mirror updates, snapshots taken and removed, merges, publication changes, with the counts of webhooks by event;
- the result of each check of `run.sh`;
- the disk used;
- every finding: what happened, its evidence (the lines of the log, the webhook, the output of a check), and whether it is a problem of Apothikarios, of the configuration, of the server or of an upstream repository.

Write commands and outputs as they are, shortened with `...` when they are long. Never copy a secret: the passphrase of the signing key, the private key of the certificate, or any password.

Then tell the developer the summary and the findings. A problem of Apothikarios is reported, not fixed on the server: do not change the server, its configuration or aptly by hand unless the developer asks for it, and record anything that is changed.

## Scenarios

The scenarios of [the plan](plan.md#scenarios) change the configuration on purpose and are run only when the developer asks for them, not as part of a review. Each one is recorded in the results like a review, with the change made, what was observed and how it was undone. The results say which ones are done.

## Changing the documents

The documents of this directory follow the rules of the repository (see [`AGENTS.md`](../../AGENTS.md)): they are in English, they never name directories of the machines of the developer, and an AI agent marks its work in the note at the end of each document. An agent does not commit on `develop`: it proposes a commit title to the developer instead.

---

_Written by an AI agent (Claude) at the developer's request._
