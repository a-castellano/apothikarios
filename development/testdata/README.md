# Test data

The tests of the `.deb` files (`internal/infra/debfile`) read real packages: valid ones whose `control` archive is compressed with gzip, xz and zstd, broken ones, and packages that conflict. Following the rules for every milestone ([`docs/milestones/README.md`](../../docs/milestones/README.md)), these files are not stored in this repository. The developer publishes them at `https://apothikarios.windmaker.net/testdata/`, and they are downloaded into `development/.testdata/`, which Git ignores, every time the tests run.

## Files

- `SHA256SUMS`: the SHA256 of every file of the set, in `sha256sum` format, with paths relative to the set. The download is checked against this copy, so a file that changes on the server makes the download fail.
- `download.sh`: empties `development/.testdata/v1/`, downloads every file listed in `SHA256SUMS` and checks it. It runs in the `harbor.windmaker.net/limani/base_curl` image.
- `build.sh`: builds the set from scratch in the `harbor.windmaker.net/limani/base_deb_builder` image. It is only needed to publish a new set.

## The set `v1`

| File | Case |
| ---- | ---- |
| `deb/valid-gzip.deb` | `apothikarios-test-gzip` 1.0.0 `amd64`, `control.tar.gz` |
| `deb/valid-xz.deb` | `apothikarios-test-xz` 1.0.0 `arm64`, `control.tar.xz` |
| `deb/valid-zstd.deb` | `apothikarios-test-zstd` 1.0.0 `all`, `control.tar.zst` |
| `deb/conflict-a.deb`, `deb/conflict-b.deb` | `apothikarios-test-conflict` 1.0.0 `amd64`, with different content (`REQ-041`) |
| `deb/hello-1.0.0.deb`, `deb/hello-1.1.0.deb` | `apothikarios-test-hello` `all`, two versions |
| `deb/not-a-package.deb` | a text file named `.deb` |
| `deb/no-control.deb` | a valid `ar` archive whose `control.tar.gz` has no `control` file |
| `deb/truncated.deb` | the first 160 bytes of `valid-gzip.deb`, cut inside `control.tar.gz` |
| `deb/real-ubuntu-hello.deb` | `hello` 2.10-5build1 `amd64` from the Ubuntu archive, `control.tar.zst` |

A set is never changed once published, so that older commits keep passing their tests: new files go into a new set (`v2`), with its own `SHA256SUMS`, and `download.sh` names the set it downloads.

## Downloading

Locally, the `testdata` service of `development/docker-compose.yml` runs `download.sh`. It runs when the development environment is brought up, since the `golang` service depends on it, and it can be run again at any time:

```bash
podman compose -f development/docker-compose.yml run --rm testdata
```

In the CI, the `testdata` job runs it and passes `development/.testdata/` to the test jobs as an artifact.

---

_This directory was written by an AI agent (Claude) at the developer's request: the test set was built by an AI agent (Claude) and published by the developer._
