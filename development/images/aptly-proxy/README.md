# aptly-proxy test image

Image: `harbor.windmaker.net/apothikariosdev/aptly-proxy:1.6.3`.

A proxy in front of the aptly API that asks for basic authentication, so that the integration tests can check that Apothikarios sends the credentials of the configuration (`REQ-006`, `REQ-007`). aptly has no authentication of its own; this proxy adds it.

It is `harbor.windmaker.net/limani/base_caddy` (caddy 2.11.9) with its own `Caddyfile`. The configuration is inside the image, not mounted, because CI services cannot mount files from the job.

The credentials are for tests only and are written in this directory on purpose.

## What it does

- Listens on `:8080`, plain HTTP only.
- Asks for basic authentication with a fixed user and password:

  | User | Password |
  | ---- | -------- |
  | `apothikarios` | `apothikarios-test-password` |

  Without credentials, or with wrong ones, it answers `401`.
- With the right credentials, it passes every request to the aptly API at `APTLY_UPSTREAM`, `aptly:8081` by default (the name of the aptly service in compose and in the CI).
- It limits neither the size of request bodies nor the time it waits for aptly's answer, so uploads of `.deb` files to the Files API and long requests pass through untouched.
- It runs as the `caddy` user, without caddy's admin API.

## Files in this directory

- `Dockerfile`: copies the `Caddyfile` over the one of the base image, sets the default upstream and starts caddy.
- `Caddyfile`: the configuration described above. The password is stored as a bcrypt hash.

## How the password hash was generated

With the caddy of the base image:

```bash
podman run --rm harbor.windmaker.net/limani/base_caddy \
    caddy hash-password --plaintext apothikarios-test-password
```

Each run gives a different hash for the same password; any of them works. Changing the password means generating a new hash, writing it in the `Caddyfile` and updating the table above and the tests.

## Building and publishing

From this directory:

```bash
podman build -t harbor.windmaker.net/apothikariosdev/aptly-proxy:1.6.3 .
podman login harbor.windmaker.net
podman push harbor.windmaker.net/apothikariosdev/aptly-proxy:1.6.3
```

The tag follows the aptly version of the image it is tested with, [`aptly-gpg-only`](../aptly-gpg-only/README.md).

## Checking the image

Start it in a network of its own with `aptly-gpg-only` named `aptly`, with the proxy published on the local machine:

```bash
podman network create aptly-proxy-check
podman run -d --rm --name aptly --network aptly-proxy-check \
    harbor.windmaker.net/apothikariosdev/aptly-gpg-only:1.6.3
podman run -d --rm --name aptly-proxy --network aptly-proxy-check -p 127.0.0.1:38080:8080 \
    harbor.windmaker.net/apothikariosdev/aptly-proxy:1.6.3
```

Without credentials and with a wrong password it answers `401`; with the right credentials, aptly answers:

```bash
curl -s -o /dev/null -w '%{http_code}\n' localhost:38080/api/version                          # 401
curl -s -o /dev/null -w '%{http_code}\n' -u apothikarios:wrong localhost:38080/api/version    # 401
curl -s -u apothikarios:apothikarios-test-password localhost:38080/api/version                # {"Version":"1.6.3\n"}
```

An upload to the Files API passes through the proxy. Any `.deb` file of a few megabytes will do, for example one downloaded for the [`test-repository`](../test-repository/README.md) image:

```bash
curl -s -u apothikarios:apothikarios-test-password \
    -F "file=@../test-repository/packages/nfpm_2.49.0_amd64.deb" localhost:38080/api/files/check
# ["check/nfpm_2.49.0_amd64.deb"]
podman stop aptly-proxy aptly
podman network rm aptly-proxy-check
```

These checks were run on 2026-12-07 against an image built from this directory, before it was published.

---

_Written by an AI agent (Claude) at the developer's request. The `Dockerfile` and the `Caddyfile` were also written by an AI agent (Claude); the developer chose caddy and `limani/base_caddy`._
