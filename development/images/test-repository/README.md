# test-repository test image

Image: `harbor.windmaker.net/apothikariosdev/test-repository:1.6.3`.

The original repository of the mirrors that the integration tests create, so that the tests never depend on the internet. It is the base aptly image, `harbor.windmaker.net/services/aptly:1.6.3`, with a signed APT repository already published, and the public key of that repository served next to it, both as a file and through a fake keyserver (`REQ-022`).

The repository has two states, "before" and "after", served one after the other at the same URL and in the same distribution, because a mirror cannot change either (`REQ-048`). The image starts with "before" published; a test switches to "after" through the aptly API of this container, then updates its mirror and finds a package with a new version, a package that disappeared and a new package.

The signing key is for tests only. Its private part is stored in this directory on purpose: it must never sign anything outside the tests.

## What the base image provides

- aptly 1.6.3 and gnupg 2.4.8, running as the `aptly-api` user, whose home is `/var/lib/aptly-api`.
- `aptly serve` on `:8080` (`APTLY_SERVE_LISTEN`), which serves `/var/lib/aptly/public`, and `aptly api serve -no-lock` on `:8081` (`APTLY_API_LISTEN`), in the same container.
- `root_dir` is `/var/lib/aptly`, with `gpg_provider: gpg`.

## What it serves

On `:8080`:

| Path | Content |
| ---- | ------- |
| `/` | The APT repository: the URL of the mirrors (`ArchiveURL`), for example `http://test-repository:8080/`. |
| `/dists/stable/` | Distribution `stable`, with the "before" state when the container starts. |
| `/dists/testing/` | Distribution `testing`, with a single state. |
| `/key.asc` | The public key of the repository, armored. |
| `/pks/lookup` | The same file. It works as a keyserver for `hkp://test-repository:8080`: `gpg --recv-keys` asks for `/pks/lookup?op=get&options=mr&search=0x<key ID>`, and `aptly serve` ignores the query string. It only knows this one key. |

Both distributions have the components `main` and `extra` and the architectures `amd64`, `arm64` and `source`.

The aptly API on `:8081` is used only to switch `stable` from one state to the other (see below).

## Signing key

An ed25519 primary key that can only certify, with an ed25519 subkey that signs, both without passphrase and without expiry date. The subkey is there on purpose: aptly 1.6.3 lists the fingerprint of the last subkey as the `Fingerprint` of a key, with the key ID of the primary key, and the tests must meet that case.

| Key | Key ID | Fingerprint |
| --- | ------ | ----------- |
| Primary (certify) | `3F4AEF2547056F49` | `EDD33E42C5BB182558923F493F4AEF2547056F49` |
| Subkey (sign) | `C4A1FC61344B3004` | `C7478C8B97C5623E6693A5A1C4A1FC61344B3004` |

User ID: `Apothikarios test repository key <test-repository@apothikarios.test>`.

The private key is in the default keyring of `aptly-api` (`/var/lib/aptly-api/.gnupg`). It is a different key from the keys of `aptly-gpg-only`.

## Content

| Package | Architecture | Component | `stable` before | `stable` after | `testing` | Case |
| ------- | ------------ | --------- | --------------- | -------------- | --------- | ---- |
| `nfpm` | `amd64`, `arm64` | `main` | 2.48.0 | 2.49.0 | — | New version, in both architectures |
| `hello` | `amd64`, and its source | `main` | 2.10-5build1 | 2.10-5build1 | 2.10-5build1 | Unchanged; the source package |
| `cowsay` | `all` | `extra` | 3.03+dfsg2-8build1 | — | 3.03+dfsg2-8build1 | Disappears |
| `fortunes-min` | `all` | `extra` | — | 1:1.99.1-9.2 | — | New |

Each component of each state is a local repo with a snapshot of the same name in this container's aptly: `stable-main-before`, `stable-main-after`, `stable-extra-before`, `stable-extra-after`, `testing-main` and `testing-extra`.

## Switching `stable` between states

To "after":

```bash
curl -s -X PUT http://test-repository:8081/api/publish/:./stable -H 'Content-Type: application/json' \
    -d '{"Snapshots":[{"Component":"main","Name":"stable-main-after"},{"Component":"extra","Name":"stable-extra-after"}],
         "Signing":{"GpgKey":"3F4AEF2547056F49","Batch":true}}'
```

Back to "before", the same call with `stable-main-before` and `stable-extra-before`. A new container always starts with "before".

## Files in this directory

- `Dockerfile`: runs `create-repository.sh` on top of the base image, with the build context mounted only during that step, so that the private key and the downloaded files are not left in a layer of their own.
- `create-repository.sh`: imports the key, creates the local repos, snapshots and publications described above and copies the public key to `key.asc` and `pks/lookup`.
- `download-packages.sh`: downloads the packages into `packages/` and checks their SHA-256 checksums.
- `keys/`: the key in armored form, `test-repository.private.asc` (without passphrase) and `test-repository.public.asc`.
- `packages/`: the downloaded packages. It is git-ignored: the packages are never added to the repository.

## Packages

`download-packages.sh` holds the URL and the SHA-256 checksum of each file. They come from the GitHub releases of nfpm and from the pool of Ubuntu 26.04 (`resolute`, the release of the base image):

- `https://github.com/goreleaser/nfpm/releases/download/v2.48.0/nfpm_2.48.0_amd64.deb`
- `https://github.com/goreleaser/nfpm/releases/download/v2.48.0/nfpm_2.48.0_arm64.deb`
- `https://github.com/goreleaser/nfpm/releases/download/v2.49.0/nfpm_2.49.0_amd64.deb`
- `https://github.com/goreleaser/nfpm/releases/download/v2.49.0/nfpm_2.49.0_arm64.deb`
- `http://archive.ubuntu.com/ubuntu/pool/main/h/hello/hello_2.10-5build1_amd64.deb`
- `http://archive.ubuntu.com/ubuntu/pool/main/h/hello/hello_2.10-5build1.dsc`, with `hello_2.10.orig.tar.gz`, `hello_2.10.orig.tar.gz.asc` and `hello_2.10-5build1.debian.tar.xz` from the same directory
- `http://archive.ubuntu.com/ubuntu/pool/universe/c/cowsay/cowsay_3.03+dfsg2-8build1_all.deb`
- `http://archive.ubuntu.com/ubuntu/pool/universe/f/fortune-mod/fortunes-min_1.99.1-9.2_all.deb`

Together they take about 29 MB, almost all of it the four `nfpm` packages.

## How the key was generated

The key was generated once, by hand, and is kept in `keys/`. It is not generated when the image is built, because each build would then give different fingerprints and the tests could not refer to them. Generating it again changes the fingerprints, and the table above, `create-repository.sh` and the tests have to be updated.

It was generated with the gpg of the base image, in a temporary container, into a temporary GnuPG home directory that was then thrown away:

```bash
mkdir -p work/keys work/gnupg && chmod 700 work/gnupg
podman run --rm -it --user root -v "$PWD/work:/work:Z" \
    harbor.windmaker.net/services/aptly:1.6.3 bash
```

Inside the container:

```bash
export GNUPGHOME=/work/gnupg
uid='Apothikarios test repository key <test-repository@apothikarios.test>'

gpg --batch --pinentry-mode loopback --passphrase '' --quick-gen-key "$uid" ed25519 cert never
fpr=$(gpg --with-colons --list-keys "$uid" | awk -F: '/^fpr/ {print $10; exit}')
gpg --batch --pinentry-mode loopback --passphrase '' --quick-add-key "$fpr" ed25519 sign never

gpg --armor --export "$fpr" > /work/keys/test-repository.public.asc
gpg --batch --pinentry-mode loopback --passphrase '' \
    --armor --export-secret-keys "$fpr" > /work/keys/test-repository.private.asc
gpg --list-keys --with-subkey-fingerprints --keyid-format long
gpgconf --kill gpg-agent
```

After copying `work/keys/` into `keys/`, the `work/` directory is deleted.

## Building and publishing

From this directory:

```bash
./download-packages.sh
podman build -t harbor.windmaker.net/apothikariosdev/test-repository:1.6.3 .
podman login harbor.windmaker.net
podman push harbor.windmaker.net/apothikariosdev/test-repository:1.6.3
```

The tag follows the aptly version of the base image.

## Checking the image

The check mirrors this repository from the [`aptly-gpg-only`](../aptly-gpg-only/README.md) image, as the tests do. Start both in a network of their own, with their APIs published on the local machine:

```bash
podman network create test-repository-check
podman run -d --rm --name test-repository --network test-repository-check \
    -p 127.0.0.1:18080:8080 -p 127.0.0.1:18081:8081 \
    harbor.windmaker.net/apothikariosdev/test-repository:1.6.3
podman run -d --rm --name aptly --network test-repository-check -p 127.0.0.1:28081:8081 \
    harbor.windmaker.net/apothikariosdev/aptly-gpg-only:1.6.3
```

The repository is published and signed with the subkey:

```bash
curl -s localhost:18080/dists/stable/InRelease | head -12
curl -s localhost:18080/key.asc | head -1   # -----BEGIN PGP PUBLIC KEY BLOCK-----
```

aptly adds the key through the fake keyserver, and lists it with the key ID of the primary key and the fingerprint of the subkey:

```bash
H='Content-Type: application/json'
curl -s -X POST localhost:28081/api/gpg/key -H "$H" \
    -d '{"Keyserver":"hkp://test-repository:8080","GpgKeyID":"3F4AEF2547056F49"}'
curl -s localhost:28081/api/gpg/keys
```

A mirror of `stable` with sources gets the "before" state:

```bash
curl -s -X POST localhost:28081/api/mirrors -H "$H" \
    -d '{"Name":"stable","ArchiveURL":"http://test-repository:8080/","Distribution":"stable",
         "Components":["main","extra"],"Architectures":["amd64","arm64"],"DownloadSources":true}'
curl -s -X PUT localhost:28081/api/mirrors/stable -H "$H" -d '{}'
curl -s localhost:28081/api/mirrors/stable/packages
```

The list holds `cowsay` (`all`), `hello` (`amd64` and `source`) and `nfpm` 2.48.0 (`amd64` and `arm64`). After the switch to "after" (with port `18081` instead of `http://test-repository:8081`) and another update of the mirror, it holds `fortunes-min` instead of `cowsay`, `nfpm` 2.49.0 and the same `hello`:

```bash
curl -s -X PUT localhost:18081/api/publish/:./stable -H "$H" \
    -d '{"Snapshots":[{"Component":"main","Name":"stable-main-after"},{"Component":"extra","Name":"stable-extra-after"}],
         "Signing":{"GpgKey":"3F4AEF2547056F49","Batch":true}}'
curl -s -X PUT localhost:28081/api/mirrors/stable -H "$H" -d '{}'
curl -s localhost:28081/api/mirrors/stable/packages
podman stop test-repository aptly
podman network rm test-repository-check
```

These checks were run on 2026-12-07 against an image built from this directory, before it was published.

---

_Written by an AI agent (Claude) at the developer's request. The key, the `Dockerfile` and the scripts were also generated and written by an AI agent (Claude). The developer chose the `nfpm` packages; an AI agent (Claude) chose the Ubuntu ones._
