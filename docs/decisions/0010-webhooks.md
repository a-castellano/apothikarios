# 0010. Webhooks

- Status: Accepted
- Date: 2026-11-29

## Context

Apothikarios tells other systems about the changes it makes through webhooks. The [configuration schema](0002-configuration-schema.md#webhooks) already declares them: a map of `endpoints`, each with a `url`, how many times a failed delivery is retried (`retries`), and whether failures are notified (`notify_failed_executions`). It leaves to this decision the HTTP method, the content, the timeouts and the spacing between retries.

Several requirements constrain the webhooks:

- Webhooks are global: every endpoint receives a webhook for each change that Apothikarios makes, with all the information it has about that change, and the receiver decides what to do with it (`REQ-080`).
- If the user configures it, a webhook is also sent when an execution fails (`REQ-081`), and errors are sent as webhooks (`REQ-098`).
- A delivery that fails is retried as many times as the configuration says; when every attempt fails, it is logged and nothing else is done (`REQ-082`).
- Webhooks are not signed for now, and they never carry the API credentials (`REQ-007`).
- A dry run changes nothing (`REQ-103`).

## Decision

### Requests

Each webhook is an HTTP `POST` request whose body is a JSON document (`Content-Type: application/json`). Every endpoint receives the same request.

### Content

Every webhook has the same envelope:

- `id`: a unique identifier of the event. The retries of a delivery carry the same `id`, so that a receiver can discard a webhook it already got.
- `event`: the kind of event, written as `<kind>.<action>`.
- `timestamp`: when the change happened, in UTC, written in RFC 3339 format.
- `resource`: the `type` and the `name` of the resource, with the words of snapshot names ([0005](0005-snapshot-naming.md)): `mirror`, `local_repo`, `merge` or `publication`. The events of a GPG verification key, which is none of them, use the type `verification_key` and the name the key has in the configuration; its key IDs go in `details`.
- `details`: everything Apothikarios knows about the change (`REQ-080`). It depends on the event.

```json
{
  "id": "0b6f7c1e-3d0a-4c55-9a3e-6f1d2b8e4a71",
  "event": "snapshot.created",
  "timestamp": "2026-11-29T07:10:31Z",
  "resource": {
    "type": "mirror",
    "name": "nodejs"
  },
  "details": {
    "snapshot": "mirror~nodejs~snapshot~managed~20261129071031",
    "origin": "managed",
    "packages": {
      "added": [
        { "name": "nodejs", "version": "26.3.1-1nodesource1", "architecture": "amd64" }
      ],
      "removed": [
        { "name": "nodejs", "version": "26.3.0-1nodesource1", "architecture": "amd64" }
      ]
    }
  }
}
```

The events are the changes that Apothikarios makes in aptly:

| Event | When |
| ----- | ---- |
| `mirror.created`, `local_repo.created`, `publication.created` | A resource of the configuration is created in aptly. |
| `mirror.removed`, `local_repo.removed`, `publication.removed` | A resource missing from the configuration is removed from aptly, after the user accepts it in `state maintain` (`REQ-034`, [0008](0008-command-line-interface.md#questions-without-a-terminal)). |
| `mirror.updated` | A mirror is updated. |
| `local_repo.updated` | Packages are added to a local repo, or removed from it by a synchronization. |
| `snapshot.created`, `snapshot.removed` | A snapshot of a resource is created, or removed by a cleaning or together with a resource missing from the configuration (`REQ-107`). A merge missing from the configuration is removed through the `snapshot.removed` of each of its snapshots. |
| `merge.created` | A merge is generated. |
| `publication.updated` | A publication switches the snapshot of one or more components, promotions included. |
| `verification_key.added` | A GPG verification key is added to aptly (`REQ-023`). |

When a snapshot differs from the previous one of the same resource, `details` lists every package added and removed. The list is always complete, whatever its size: the receiver decides what to keep (`REQ-080`).

### Failures

Each action that fails has its own webhook, as each action that succeeds does. Its event replaces the past tense with the action and `_failed`, such as `mirror.update_failed` or `snapshot.create_failed`, and its `details` carry the error. `notify_failed_executions` decides whether these webhooks are sent: with `false`, the default, failures are only logged.

Failures are sent whether the execution is scheduled or manual, as the webhooks of the actions that succeed are (`REQ-081`).

When an execution is aborted because aptly is not available (`REQ-099`), there is no action to blame, so a single `execution.aborted` webhook is sent, with the error, when `notify_failed_executions` is `true`.

### Delivery

Webhooks go into a queue as changes happen, and are delivered from it while the execution goes on, so that a slow receiver never delays the work on aptly. Each endpoint receives its webhooks in the order of the changes. Before the execution ends, Apothikarios waits until every webhook in the queue has been delivered or has used up its retries.

- Each request waits at most 10 seconds for an answer.
- A delivery succeeds when the endpoint answers with a `2xx` status. Any other answer, including a redirection, a timeout or a connection error, is a failed attempt.
- A failed attempt is retried as many times as `retries` says (`REQ-082`), waiting 1 second before the first retry and twice as long before each following one, up to 60 seconds.
- When every attempt fails, Apothikarios logs it and goes on (`REQ-082`).

### Logs and secrets

Logs and messages name each endpoint by its key in the configuration, never by its URL: webhook URLs often carry a token. Webhooks never carry the API credentials (`REQ-007`), not even inside an error message that comes from the API.

### Dry runs

A dry run sends no webhooks. It reports which webhooks it would send.

## Alternatives considered

- A summary of the packages that changed, or a list cut at a maximum size, for large mirror updates. Discarded because the requirements ask for all the information about each change.
- Sending each webhook at the moment of the change and waiting for its answer. Discarded because a slow or failing receiver would delay the whole execution, all the more with retries.
- A single webhook at the end of the execution with every failure. Discarded in favour of one webhook per failed action, symmetric with the actions that succeed.
- A fixed spacing between retries. Discarded in favour of a growing one, which gives a failing receiver time to recover.
- Following redirections. Discarded: a redirection is treated as a failed attempt, so that a webhook is never sent somewhere the configuration does not name.

## Consequences

- Positive: a receiver can tell events apart by `event`, find the resource by `resource`, and discard duplicates by `id`.
- Positive: the work on aptly does not wait for the receivers.
- Negative: services that expect their own format, such as chat services, need an adapter between Apothikarios and them, since webhooks have a single generic format.
- Negative: a webhook for a large mirror update can be large.
- Conditions: the exact fields of `details` for each event follow from what Apothikarios knows at that point; they are documented with the program.

## Considerations

- The queue is kept in memory. If Apothikarios dies before delivering it, the webhooks still in it are lost; the changes they described remain visible in aptly and in the logs.
- With several endpoints, a slow one delays the end of the execution, since Apothikarios waits for every delivery, but it does not delay the others.
