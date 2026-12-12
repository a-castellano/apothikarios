# 0012. aptly API client

- Status: Accepted
- Date: 2026-11-29

## Context

Apothikarios works on aptly only through its REST API (`REQ-001`), against a single server (`REQ-002`) running aptly 1.6.3 or later (`REQ-003`). The configuration gives the URL or the socket of the API and, optionally, the credentials of a basic authentication ([0002](0002-configuration-schema.md#api)). This decision defines how Apothikarios talks to that API.

Several requirements and decisions constrain the client:

- The API can be reached over `http://` or `https://` (`REQ-004`). Over `https://`, the certificates are checked against the authorities that the system trusts, and verification cannot be disabled (`REQ-005`).
- The API credentials never appear in logs, error messages or webhooks (`REQ-007`).
- An execution tells aptly refusing or failing an operation, which is a failed step like any other, from aptly not being available, which aborts the whole execution (`REQ-099`). An aborted execution exits with code `3` ([0008](0008-command-line-interface.md)).
- The packages of a local repo are uploaded through the API, since aptly cannot use files that are on another machine (`REQ-038`, [0011](0011-change-detection.md)).
- Outgoing HTTP clients wrap their transport with OpenTelemetry instrumentation, as in every project of the developer.

There is no Go library that can be imported as an aptly API client. The existing Go clients are internal packages of other projects, and the `api` package of aptly is the server.

## Decision

### An own client

Apothikarios has its own client for the aptly API, written on the standard `net/http` package, with only the endpoints that it uses. Its transport is wrapped with `otelhttp.NewTransport`.

- With `url`, the client sends its requests to that URL, over `http://` or `https://`. Over `https://` it uses the certificate authorities of the system and never skips verification (`REQ-005`).
- With `socket`, the client connects to that Unix socket and sends the same HTTP requests through it.
- With `credentials`, each request carries a basic authentication header. The credentials are never logged, and are removed from any error message before it is logged or sent in a webhook (`REQ-007`).

Requests are made one after another, never in parallel.

### Version check

Before anything else, every command that talks to aptly asks for its version with `GET /api/version`. If aptly does not answer, it is not available. If its version is older than 1.6.3 (`REQ-003`), Apothikarios reports it and stops without doing anything else. Both cases end the command with exit code `3`.

### Asynchronous tasks

Long operations, such as updating a mirror, creating a snapshot, merging, publishing or cleaning the database, are started with `?_async=true`, so that aptly answers at once with a task. Apothikarios then asks for the state of the task with `GET /api/tasks/{id}` at a regular interval until it is `SUCCEEDED` or `FAILED`. When it is `FAILED`, Apothikarios reads its output to report the error. Once the task has finished, Apothikarios deletes it from aptly, so that finished tasks do not pile up on the server.

Short operations, such as listing resources or packages, are made without `_async`.

There is no limit on how long a task may run: a mirror update can take hours.

The state of a task is asked for every 10 seconds during its first 2 minutes, and every 30 seconds after that, since a task that lasts longer is usually a long one.

### Refusals and unavailability

Each answer of the API falls in one of these cases (`REQ-099`):

| Answer | Meaning | What Apothikarios does |
| ------ | ------- | ---------------------- |
| `2xx` | The operation was done or accepted. | Goes on. |
| `409` with `Aptly db locked`, or an error from aptly that contains `resource temporarily unavailable`, in an answer or in the output of a task that ends in `FAILED` | Another process holds the database of aptly, such as the aptly command. | Retries the request, or starts the task again (see below). |
| Any other `4xx`, or `500` with an error from aptly | aptly refused or failed the operation. | The step fails; the execution goes on with the other resources (`REQ-098`). |
| A task that ends in `FAILED` for any other reason | aptly failed the operation. | Same as above. |
| A connection error, a timeout, or `502`, `503` or `504` | aptly is not available. These codes usually come from a proxy in front of aptly. | The execution is aborted, with exit code `3`. |

A request that meets the database held by another process is retried, and a task that fails because of it is started again, waiting a little longer before each attempt. If the database is still held after the last attempt, the operation counts as refused by aptly.

There are up to 5 retries, waiting 1 second before the first one and twice as long before each following one, up to 30 seconds.

Each request that is not a task waits at most 30 seconds for an answer; after that, it counts as a timeout.

### Uploading packages

The `.deb` files of a local repo are uploaded with the Files API of aptly to a temporary directory, whose name is unique to the execution. They are then added to the repo from that directory. aptly removes the files that it imports successfully. When the execution finishes, whether it succeeded or not, Apothikarios removes that temporary directory from aptly if anything is left in it.

## Alternatives considered

- Generating the client from the Swagger specification that aptly publishes. Discarded because Apothikarios uses a small part of the API, and the generated code would be larger and harder to follow than the client itself.
- Copying the internal client of another project. Discarded for the same reason, and because it would have to be kept up to date by hand anyway.
- Following tasks with `GET /api/tasks/{id}/wait`, which keeps the request open until the task ends. Discarded because a task of hours would run into the timeouts of any proxy between Apothikarios and aptly.
- Requests in parallel. Discarded for the first version: aptly locks its database for each operation, so little would be gained, and following errors would be harder.
- A limit on how long a task may run. Discarded: a mirror update can legitimately take hours.

## Consequences

- Positive: the client only covers what Apothikarios needs, and every request goes through one place, where credentials are handled and errors are classified.
- Positive: a busy aptly database does not fail an operation at once.
- Negative: each new endpoint that Apothikarios needs has to be added to the client by hand.
- Negative: a task that never ends keeps the execution waiting, since there is no limit.
- Conditions: the package where the client is kept belongs to the decision on the structure of the code.

## Considerations

- A `500` answer can come from aptly or from a proxy. Apothikarios tells them apart by the body: aptly answers its errors with a JSON object.
- aptly 1.6.3 never answers `409 Aptly db locked`, although its documentation mentions it. When another process holds its database, it tries to open it for about 100 seconds and then answers `500`, or ends the task in `FAILED`, with an error that contains `resource temporarily unavailable`. It uses `409` for refusals, such as deleting a local repo that has snapshots, which are refusals like any other `4xx`. The `409` with `Aptly db locked` is still retried, in case a version of aptly sends it.
