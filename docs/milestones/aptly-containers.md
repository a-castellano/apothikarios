# aptly container environment

- Order: 3
- Status: Done

## Goal

Create the aptly test containers, which the local environment and the project's CI/CD use to check how Apothikarios works with aptly.

## Scope

Three images, prepared by hand. Their files (`Dockerfile`, configuration, test keys and the scripts that create their content) are stored in this repository, in [`development/images/`](../../development/images/README.md), and the developer builds them and publishes them in `apothikariosdev` (`harbor.windmaker.net/apothikariosdev`) ([0013](../decisions/0013-code-structure-and-tests.md)):

- An aptly image with the service running (`aptly api serve`), against which the integration tests run.
- An image with the test repository, used as the original repository of the mirrors, so that the tests never depend on the internet.
- An image with the basic authentication proxy described below.

If the tests need it, which the developer expects, the aptly image, or another of the test images, can come with repositories already created in aptly. The developer later settled (2026-12-12) that the aptly image comes with nothing created: each test creates the aptly resources it needs, including a verification key that the configuration does not have (see [rules for every milestone](README.md#rules-for-every-milestone)).

Test packages and mirrors that the tests need besides the images are downloaded and never added to this repository ([rules for every milestone](README.md#rules-for-every-milestone)).

The environment also covers every way of reaching the aptly API:

- A proxy in front of aptly, to test basic authentication (`REQ-006`, `REQ-007`).
- A Unix socket, to test the connection through a socket ([0012](../decisions/0012-aptly-api-client.md)). Sharing a socket between containers is hard to set up in the local environment, so the socket is checked only in a CI job of its own.

Connections over `https://` (`REQ-004`, `REQ-005`) are not tested: Go's standard library makes them, not Apothikarios, and testing them would need a test CA and containers that trust it.

## Acceptance criteria

aptly image:

- [x] It has exactly aptly 1.6.3 (`REQ-003`) and starts `aptly api serve` listening over TCP.
- [x] It has a GPG signing key already on the server, so that publications can be signed (`REQ-019`).
- [x] It starts without the public key of the test repository in its `trustedkeys.gpg`, so that the tests check that Apothikarios adds it (`REQ-023`).
- [x] The Files API is available to upload `.deb` files ([0012](../decisions/0012-aptly-api-client.md)).
- [x] It is published in `apothikariosdev`.

Test repository image:

- [x] It serves a published and signed APT repository, and its public key is available to the tests (`REQ-022`).
- [x] It has few packages, with changes between versions (new packages and packages that disappear), to test updates, webhook diffs and retention ([0010](../decisions/0010-webhooks.md), [0011](../decisions/0011-change-detection.md)).
- [x] It is published in `apothikariosdev`.

Integration in the project:

- [x] `development/docker-compose.yml` starts both images next to the Go container; the aptly API can be reached from the Go container, and the test repository from aptly.
- [x] An integration test checks, from the Go container, that aptly answers on `/api/version` with version 1.6.3.
- [x] The CI runs the integration tests (`make test_integration`) with both images as services, and they pass.
- [x] `development/docker-compose.yml` starts a proxy in front of aptly that asks for basic authentication.
- [x] An integration test checks `/api/version` through the proxy, with valid credentials.
- [x] A CI job of its own checks that aptly answers on `/api/version` through a Unix socket.
