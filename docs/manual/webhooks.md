# Webhooks

Apothikarios can tell other systems about every change it makes in aptly by sending webhooks: HTTP requests with a JSON document that describes the change. A receiver can, for example, post a message when a new version of a package reaches a mirror, or start a deployment when a publication changes.

## Configuration

Webhooks are declared under `webhooks`. They are global: every endpoint receives every webhook, and the receiver decides what to keep.

- `endpoints`: a map keyed by a name that you choose, with at least one endpoint. Each endpoint has a `url`, with `http://` or `https://`, which is required, and an optional `comment`.
- `retries`: how many times a failed delivery is retried. It is optional and `0` by default, so a failed delivery is only logged.
- `notify_failed_executions`: whether failures are sent too (see [Failures](#failures)). It is optional and `false` by default.

```yaml
api:
  url: "http://localhost:8080"
webhooks:
  retries: 3
  notify_failed_executions: true
  endpoints:
    package-alerts:
      url: "https://automation.example.com/hooks/apothikarios"
      comment: |
        Warns when a new version of a watched package arrives.
    chat:
      url: "https://chat.example.com/hooks/repo-team?token=abc123"
```

Webhook URLs often carry a token, so Apothikarios never writes them in its output or its logs: it names each endpoint by its key, such as `chat`. Webhooks are not signed, and they never carry the credentials of the aptly API.

## Requests

Each webhook is an HTTP `POST` request whose body is a JSON document (`Content-Type: application/json`). Every webhook has the same envelope:

- `id`: a unique identifier of the event. Every endpoint receives the same `id`, and so do the retries of a delivery, so a receiver can discard a webhook it already got.
- `event`: the kind of event, written as `<kind>.<action>`, such as `snapshot.created`.
- `timestamp`: when the change happened, in UTC, in RFC 3339 format.
- `resource`: the resource that changed, with its `type`, which is `mirror`, `local_repo`, `merge`, `publication` or `verification_key`, and its `name` in the configuration. It is `null` only in `execution.aborted`, which is about no resource.
- `details`: what Apothikarios knows about the change, which depends on the event.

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

The fields of `details` are:

- `snapshot`: the snapshot created or removed, or the snapshot of the merge generated.
- `origin`: why the snapshot was created: `scheduled`, `managed` or `custom` (see [Snapshot names](introduction.md#snapshot-names)).
- `packages`: the packages `added` and `removed`, each with its `name`, `version` and `architecture`. The list is always complete, whatever its size. For a new snapshot or merge, it compares it with the previous one of the same resource, and the first one lists every package it holds as `added`; for a mirror update or a local repo, it compares the packages before and after the change. A package that changed version is removed with its old version and added with the new one. When Apothikarios cannot compare them, the field is left out.
- `components`: for a publication, the snapshot that each component publishes after the change.
- `key_ids`: the fingerprints of a verification key.
- `error`: the error of a failed action or of an aborted execution.

A field that does not apply to an event is left out.

## Events

The events are the changes that Apothikarios makes in aptly:

| Event | When |
| ----- | ---- |
| `mirror.created`, `local_repo.created`, `publication.created` | A resource of the configuration is created in aptly. |
| `mirror.removed`, `local_repo.removed`, `publication.removed` | A resource missing from the configuration is removed from aptly, after you accept it in `state maintain`. A merge has no event of its own: removing it sends the `snapshot.removed` of each of its snapshots. |
| `mirror.updated` | A mirror is updated. |
| `local_repo.updated` | Packages are added to a local repo, or removed from it by a synchronization. |
| `snapshot.created`, `snapshot.removed` | A snapshot of a resource is created, or removed by a cleaning or with its resource. |
| `merge.created` | A merge is generated, or the snapshot that Apothikarios merges for a publication component that publishes several snapshots of a mirror; the `resource` of the latter is the publication. |
| `publication.updated` | A publication switches the snapshot of one or more components, promotions included. |
| `verification_key.added` | A GPG verification key is added to aptly. |

What a webhook can tell depends on what the configuration makes Apothikarios do. A `mirror.updated` webhook lists the packages that the update added and removed; when that update also takes a snapshot, the `snapshot.created` webhook lists the packages that differ from the previous snapshot. A dry run of a mirror update cannot know what the update would bring, so it lists no packages.

## Failures

When an action fails, its webhook replaces the past tense of the event with the action followed by `_failed`, such as `mirror.update_failed`, `snapshot.create_failed` or `verification_key.add_failed`, and its `details` carry the `error`. When an execution is aborted because aptly is not available, there is no action to blame, so a single `execution.aborted` webhook is sent, with `resource` set to `null`.

These webhooks are only sent when `notify_failed_executions` is `true`; otherwise failures are only logged. They are sent for scheduled and manual executions alike.

## Delivery

Webhooks are queued as changes happen and delivered while the execution goes on, so a slow receiver never delays the work on aptly. Each endpoint receives its webhooks in the order of the changes, and the execution waits for the queue to empty before it ends.

- Each request waits at most 10 seconds for an answer. Requests go through the proxy given by the environment variables `HTTP_PROXY`, `HTTPS_PROXY` and `NO_PROXY`, when they are set.
- A delivery succeeds when the endpoint answers with a `2xx` status. Any other answer, including a redirection, a timeout or a connection error, is a failed attempt.
- A failed attempt is retried as many times as `retries` says, waiting 1 second before the first retry and twice as long before each following one, up to 60 seconds.
- When every attempt fails, Apothikarios logs it and goes on: the webhook is lost.

A dry run sends no webhooks: it lists the webhooks it would send (see [Commands](commands.md#dry-runs)).
