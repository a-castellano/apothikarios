# Test images

Images that the integration tests use, in the local environment and in the CI ([aptly container environment milestone](../../docs/milestones/aptly-containers.md)). The developer builds them from these directories and publishes them in the `apothikariosdev` project of the registry (`harbor.windmaker.net/apothikariosdev`).

- [`aptly-gpg-only/`](aptly-gpg-only/README.md): the aptly server with two GPG signing keys and nothing else.
- [`test-repository/`](test-repository/README.md): the original repository of the mirrors, signed, with two states of its content and its public key.
- [`aptly-proxy/`](aptly-proxy/README.md): a proxy in front of the aptly API that asks for basic authentication.

---

_Written by an AI agent (Claude) at the developer's request._
