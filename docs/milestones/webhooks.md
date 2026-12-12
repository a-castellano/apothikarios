# Webhooks

- Order: 14
- Status: Not started

## Goal

Build and deliver the webhooks of [0010](../decisions/0010-webhooks.md) (`internal/infra/webhook`, [0013](../decisions/0013-code-structure-and-tests.md)).

## Scope

- The content: the envelope (`id`, `event`, `timestamp`, `resource`, `details`), the events of [0010](../decisions/0010-webhooks.md), including those of removed resources, the `_failed` events and `execution.aborted`. The package diff in `details` comes from the domain ([domain](domain.md)).
- Failure webhooks are sent only when `notify_failed_executions` is `true`, for scheduled and manual executions (`REQ-081`).
- Each webhook is a `POST` with a JSON body, sent to every endpoint.
- The queue: webhooks are queued as changes happen and delivered while the execution goes on; each endpoint receives them in order; the execution waits for the queue before it ends. The queue is kept in memory.
- Delivery: 10 seconds per request; only a `2xx` answer is a success, and a redirection is a failed attempt; retries as `retries` says, from 1 second and doubling up to 60 seconds; a webhook that uses up its retries is logged and dropped (`REQ-082`).
- Logs name each endpoint by its key in the configuration, never by its URL, and webhooks never carry the API credentials (`REQ-007`).
- The developer settled that the HTTP client of the webhooks is wrapped with `otelhttp.NewTransport`, like every outgoing HTTP client, even though its spans carry the full URL of each request: the rule on URLs applies to logs and messages.
- The developer settled that `resource` is `null` in `execution.aborted`, the only event that is about no resource; the field is always in the envelope.
- A dry run sends nothing and reports which webhooks it would send (`REQ-103`).

## Acceptance criteria

- [ ] Tests check the envelope and the `details` of every event against a test HTTP server, including a snapshot with packages added and removed.
- [ ] A test checks that the retries of a delivery carry the same `id`.
- [ ] Tests check that a failure webhook is sent only with `notify_failed_executions: true`, and that `execution.aborted` is sent when aptly is not available.
- [ ] Tests check that a redirection, a timeout, a connection error and an answer other than `2xx` are failed attempts, and that the waits between retries grow up to 60 seconds.
- [ ] A test checks that a slow endpoint delays neither the others nor the work that queues webhooks, and that the execution waits for every delivery before it ends.
- [ ] A test checks that each endpoint receives its webhooks in the order of the changes.
- [ ] A test checks that no log record contains the URL of an endpoint.
- [ ] Tests check that `execution.aborted` carries `resource: null`, and that each delivery attempt has the HTTP span of `otelhttp`.
- [ ] A test checks that a dry run sends no request.
- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
