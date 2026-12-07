# aptly-gpg-only test image

Image: `harbor.windmaker.net/apothikariosdev/aptly-gpg-only:1.6.3`.

The aptly server that the integration tests run against. It is the base aptly image, `harbor.windmaker.net/services/aptly:1.6.3`, plus two GPG signing keys with fixed fingerprints, so that the tests can sign publications (`REQ-019`). It has nothing else: no repositories, snapshots or publications, which the tests create themselves, and an empty `trustedkeys.gpg`, so that the tests check that Apothikarios adds the verification keys (`REQ-023`).

These keys are for tests only. Their private parts and the passphrase are stored in this directory on purpose: they must never sign anything outside the tests.

## What the base image provides

- aptly 1.6.3 and gnupg 2.4.8, running as the `aptly-api` user, whose home is `/var/lib/aptly-api`.
- `aptly api serve -no-lock` on `:8081` (`APTLY_API_LISTEN`) and `aptly serve` on `:8080` (`APTLY_SERVE_LISTEN`), in the same container.
- `root_dir` is `/var/lib/aptly`, with `gpg_provider: gpg`.

## Signing keys

Both are ed25519 keys that can only sign, with no expiry date, so that the tests never break because a key expired.

| Name | Key ID | Fingerprint | Passphrase |
| ---- | ------ | ----------- | ---------- |
| `signing-nopass` | `5B4B3A52E3AB63E5` | `8000717677FFA160656793D85B4B3A52E3AB63E5` | none |
| `signing-pass` | `5C967C80FED2AD34` | `5E1B982B40B1D3C47D8D4A5D5C967C80FED2AD34` | `apothikarios-test-passphrase` |

Where they are in the image:

- Both private keys, and their public keys, are in the default keyring of `aptly-api` (`/var/lib/aptly-api/.gnupg`). A publication signed with `signing-nopass` only needs its key ID.
- The public key of `signing-pass` is also in a keyring of its own, `/var/lib/aptly-api/keyrings/signing-pass.gpg`, to test the `Keyring` signing option against aptly.
- The passphrase of `signing-pass` is in `/var/lib/aptly-api/signing-pass.passphrase` (mode 600, no final newline), for the `PassphraseFile` signing option.
- There is no separate secret keyring. With gnupg 2, aptly's `SecretKeyring` option has no effect: gpg only looks for private keys in `private-keys-v1.d` of its home directory, so a key kept only in a separate secret keyring cannot sign.
- `/var/lib/aptly-api/.gnupg/gpg-agent.conf` turns off the passphrase cache. With the default cache, after a signature with the right passphrase, a signature with a wrong one also succeeds for about ten minutes, and the tests of a wrong passphrase would pass or fail depending on their order.

## Files in this directory

- `Dockerfile`: imports the keys into the base image.
- `gpg-agent.conf`: the gpg-agent configuration described above.
- `keys/`: the keys in armored form, `signing-nopass.private.asc`, `signing-nopass.public.asc`, `signing-pass.private.asc` (protected by its passphrase), `signing-pass.public.asc`, and the passphrase in `signing-pass.passphrase`.

## How the keys were generated

The keys were generated once, by hand, and are kept in `keys/`. They are not generated when the image is built, because each build would then give different fingerprints and the tests could not refer to them. Generating them again changes the fingerprints, and the table above and the tests have to be updated.

They were generated with the gpg of the base image, in a temporary container, into a temporary GnuPG home directory that was then thrown away:

```bash
mkdir -p work/keys work/gnupg && chmod 700 work/gnupg
podman run --rm -it --user root -v "$PWD/work:/work:Z" \
    harbor.windmaker.net/services/aptly:1.6.3 bash
```

Inside the container:

```bash
export GNUPGHOME=/work/gnupg

gpg --batch --pinentry-mode loopback --passphrase '' \
    --quick-gen-key 'Apothikarios test signing key without passphrase <signing-nopass@apothikarios.test>' \
    ed25519 sign never

printf 'apothikarios-test-passphrase' > /work/keys/signing-pass.passphrase
gpg --batch --pinentry-mode loopback --passphrase-file /work/keys/signing-pass.passphrase \
    --quick-gen-key 'Apothikarios test signing key with passphrase <signing-pass@apothikarios.test>' \
    ed25519 sign never

for k in signing-nopass signing-pass; do
    fpr=$(gpg --with-colons --list-keys "$k@apothikarios.test" | awk -F: '/^fpr/ {print $10; exit}')
    gpg --armor --export "$fpr" > "/work/keys/$k.public.asc"
    gpg --batch --pinentry-mode loopback --passphrase-file /work/keys/signing-pass.passphrase \
        --armor --export-secret-keys "$fpr" > "/work/keys/$k.private.asc"
    echo "$k $fpr"
done
gpgconf --kill gpg-agent
```

The loop prints each fingerprint; the key ID is its last 16 characters. The export of `signing-pass.private.asc` keeps the key protected by its passphrase. After copying `work/keys/` into `keys/`, the `work/` directory is deleted.

## Building and publishing

From this directory:

```bash
podman build -t harbor.windmaker.net/apothikariosdev/aptly-gpg-only:1.6.3 .
podman login harbor.windmaker.net
podman push harbor.windmaker.net/apothikariosdev/aptly-gpg-only:1.6.3
```

The tag follows the aptly version of the base image.

With podman 6.2.1, `podman build` and `podman commit` on top of the base image fail with `unsupported MIME type for compression: "application/vnd.docker.image.rootfs.diff.tar.gzip"`, even with a freshly pulled base image. The cause is the manifest of the base image in the registry (`skopeo inspect --raw docker://harbor.windmaker.net/services/aptly:1.6.3`): it is an OCI manifest, but its last two layers, the ones added by the build of the base image, have the Docker media type, while the layers of `limani/base` have the OCI one. podman refuses to build on a manifest that mixes both.

Until the base image is published with consistent media types, a possible workaround is to copy the base image into the local storage as a Docker v2s2 image, under another name, and build from that copy (`--from` replaces the image of `FROM`):

```bash
skopeo copy --format v2s2 docker://harbor.windmaker.net/services/aptly:1.6.3 \
    containers-storage:localhost/aptly-base-v2s2:1.6.3
podman build --from localhost/aptly-base-v2s2:1.6.3 \
    -t harbor.windmaker.net/apothikariosdev/aptly-gpg-only:1.6.3 .
```

This workaround has not been tested yet.

## Checking the image

Start it with the API published on the local machine:

```bash
podman run -d --rm --name aptly-gpg-only -p 127.0.0.1:8081:8081 \
    harbor.windmaker.net/apothikariosdev/aptly-gpg-only:1.6.3
```

aptly answers with version 1.6.3, and there is no verification key:

```bash
curl -s localhost:8081/api/version   # {"Version":"1.6.3\n"}
curl -s localhost:8081/api/gpg/keys  # {"Keys":null}
```

Both private keys are in the default keyring:

```bash
podman exec aptly-gpg-only gpg -K --keyid-format long
```

Create an empty local repo and a snapshot of it, to publish:

```bash
H='Content-Type: application/json'
curl -s -X POST localhost:8081/api/repos -H "$H" -d '{"Name":"check"}'
curl -s -X POST localhost:8081/api/repos/check/snapshots -H "$H" -d '{"Name":"check"}'
```

Each of these publications answers `201`:

```bash
curl -s -o /dev/null -w '%{http_code}\n' -X POST localhost:8081/api/publish/nopass -H "$H" \
    -d '{"SourceKind":"snapshot","Sources":[{"Name":"check"}],"Distribution":"check","Architectures":["amd64"],
         "Signing":{"GpgKey":"5B4B3A52E3AB63E5","Batch":true}}'

curl -s -o /dev/null -w '%{http_code}\n' -X POST localhost:8081/api/publish/pass -H "$H" \
    -d '{"SourceKind":"snapshot","Sources":[{"Name":"check"}],"Distribution":"check","Architectures":["amd64"],
         "Signing":{"GpgKey":"5C967C80FED2AD34","Keyring":"/var/lib/aptly-api/keyrings/signing-pass.gpg",
                    "PassphraseFile":"/var/lib/aptly-api/signing-pass.passphrase","Batch":true}}'
```

A wrong passphrase answers `500` (`unable to detached sign file: exit status 2`), even right after the previous signature:

```bash
curl -s -w '\n%{http_code}\n' -X POST localhost:8081/api/publish/wrong -H "$H" \
    -d '{"SourceKind":"snapshot","Sources":[{"Name":"check"}],"Distribution":"check","Architectures":["amd64"],
         "Signing":{"GpgKey":"5C967C80FED2AD34","Passphrase":"wrong","Batch":true}}'
```

The signatures are valid and made with the expected keys:

```bash
for p in nopass pass; do
    podman exec aptly-gpg-only gpg --verify \
        /var/lib/aptly/public/$p/dists/check/Release.gpg /var/lib/aptly/public/$p/dists/check/Release
done
podman stop aptly-gpg-only
```

These checks were run on 2026-12-07 against a container of the base image with the same steps as the `Dockerfile`, not against the built image, because the build fails as described above.

---

_Written by an AI agent (Claude) at the developer's request. The keys, the `Dockerfile` and `gpg-agent.conf` were also generated and written by an AI agent (Claude)._
