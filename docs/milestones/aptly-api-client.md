# aptly API client

- Order: 13
- Status: Not started

## Goal

Talk to the aptly API with the client of [0012](../decisions/0012-aptly-api-client.md) (`internal/infra/aptly`, [0013](../decisions/0013-code-structure-and-tests.md)), implementing the ports of the domain that need aptly.

## Scope

- An own client on `net/http`, with its transport wrapped with `otelhttp.NewTransport`, which reaches aptly through a URL, over `http://` or `https://`, or through a Unix socket, with optional basic authentication (`REQ-004` to `REQ-006`, [0012](../decisions/0012-aptly-api-client.md)). Requests are made one after another.
- The credentials never appear in logs, error messages or webhooks, also when an error comes from the API (`REQ-007`). The developer settled that the password, and the basic authentication header that carries it, are removed from every message; the username is not secret and is left as it is.
- The version check with `GET /api/version` before anything else, and the refusal of a version older than 1.6.3 (`REQ-003`).
- Asynchronous tasks: started with `?_async=true`, asked for every 10 seconds during their first 2 minutes and every 30 seconds after that, with no time limit, read when they fail, and deleted from aptly when they finish. The developer settled that the first question is asked as soon as aptly creates the task, so that short tasks do not wait 10 seconds each.
- The classification of answers of [0012](../decisions/0012-aptly-api-client.md): done, refused or failed by aptly, aptly not available, and `409 Aptly db locked` retried up to 5 times, from 1 second and doubling up to 30 seconds (`REQ-099`). Requests that are not tasks wait at most 30 seconds.
- aptly 1.6.3 never answers `409 Aptly db locked`: when another process holds its database, it tries to open it for about 100 seconds and then answers `500`, or ends the task in `FAILED`, with an error that contains `resource temporarily unavailable`; it uses `409` for refusals, such as deleting a local repo that has snapshots. The developer settled that the retries of [0012](../decisions/0012-aptly-api-client.md) apply to that error, in an answer or in a failed task, and also to a `409` with `Aptly db locked`, in case a version of aptly sends it.
- Every operation that the use cases need: mirrors, local repos, packages, snapshots (including the diff between two snapshots), merges, publications, GPG verification keys (`REQ-023`), and the database cleanup (`REQ-078`). The translation from the domain to the API requests, such as the signing of a publication, belongs here ([GPG keys](gpg-keys.md)).
- The developer settled that a mirror or a local repo is never deleted by force: when aptly refuses to delete one because it has snapshots, the step fails, as with snapshots in `REQ-073`.
- Uploading `.deb` files through the Files API to a temporary directory unique to the execution, adding them to the repo, and removing that directory when the execution finishes ([0012](../decisions/0012-aptly-api-client.md)).
- Integration tests run against the images of the [aptly container environment](aptly-containers.md) milestone, including the proxy with basic authentication and, in its own CI job, the Unix socket.

## Acceptance criteria

- [ ] Unit tests, against a test HTTP server, check every case of the classification of answers, including the retries of `409 Aptly db locked` and of `resource temporarily unavailable`, in an answer and in a failed task, and the timeout of 30 seconds.
- [ ] Unit tests check how tasks are followed: the intervals, a task that ends in `FAILED` with its output, and the deletion of finished tasks.
- [ ] A test checks that a version older than 1.6.3 is refused.
- [ ] Tests check that the password appears in no log record and in no error, also when aptly's answer contains it.
- [ ] Tests check that the first question about a task is asked as soon as aptly creates it, and that deleting a mirror or a local repo never forces it.
- [ ] Integration tests against aptly 1.6.3 create, list and delete mirrors, local repos, snapshots, merges and publications, upload `.deb` files, add a verification key, and run a database cleanup.
- [ ] An integration test reaches aptly through the proxy with basic authentication, and the socket CI job reaches it through the Unix socket.
- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
