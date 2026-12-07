# aptly container environment

- Order: 3
- Status: In progress

## Goal

Create the aptly test containers, which the local environment and the project's CI/CD use to check how Apothikarios works with aptly.

## Scope

Two images, which the developer builds in `apothikariosdev` (`harbor.windmaker.net/apothikariosdev`), outside this repository ([0013](../decisions/0013-code-structure-and-tests.md)):

- An aptly image with the service running (`aptly api serve`), against which the integration tests run.
- An image with the test repository, used as the original repository of the mirrors, so that the tests never depend on the internet.

If the tests need it, which the developer expects, the aptly image, or another of the test images, can come with repositories already created in aptly.

Test packages and mirrors that the tests need besides the images are downloaded and never added to this repository ([rules for every milestone](README.md#rules-for-every-milestone)).

The environment also covers every way of reaching the aptly API:

- A proxy in front of aptly, to test basic authentication (`REQ-006`, `REQ-007`).
- A Unix socket, to test the connection through a socket ([0012](../decisions/0012-aptly-api-client.md)). Sharing a socket between containers is hard to set up in the local environment, so the socket is checked only in a CI job of its own.

Connections over `https://` (`REQ-004`, `REQ-005`) are not tested: Go's standard library makes them, not Apothikarios, and testing them would need a test CA and containers that trust it.

## Acceptance criteria

aptly image:

- [ ] It has exactly aptly 1.6.3 (`REQ-003`) and starts `aptly api serve` listening over TCP.
- [ ] It has a GPG signing key already on the server, so that publications can be signed (`REQ-019`).
- [ ] It starts without the public key of the test repository in its `trustedkeys.gpg`, so that the tests check that Apothikarios adds it (`REQ-023`).
- [ ] The Files API is available to upload `.deb` files ([0012](../decisions/0012-aptly-api-client.md)).
- [ ] It is published in `apothikariosdev`.

Test repository image:

- [ ] It serves a published and signed APT repository, and its public key is available to the tests (`REQ-022`).
- [ ] It has few packages, with changes between versions (new packages and packages that disappear), to test updates, webhook diffs and retention ([0010](../decisions/0010-webhooks.md), [0011](../decisions/0011-change-detection.md)).
- [ ] It is published in `apothikariosdev`.

Integration in the project:

- [ ] `development/docker-compose.yml` starts both images next to the Go container; the aptly API can be reached from the Go container, and the test repository from aptly.
- [ ] An integration test checks, from the Go container, that aptly answers on `/api/version` with version 1.6.3.
- [ ] The CI runs the integration tests (`make test_integration`) with both images as services, and they pass.
- [ ] `development/docker-compose.yml` starts a proxy in front of aptly that asks for basic authentication.
- [ ] An integration test checks `/api/version` through the proxy, with valid credentials.
- [ ] A CI job of its own checks that aptly answers on `/api/version` through a Unix socket.
