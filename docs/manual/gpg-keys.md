# GPG keys

aptly uses GPG keys for two different jobs: signing the publications it serves, and verifying the signatures of the repositories it mirrors. The `gpg` section declares both kinds separately, because Apothikarios handles them differently.

Every key is identified by its full fingerprint, 40 hexadecimal characters, never by a short or long key ID, which can collide.

## Signing keys

Signing keys sign publications. They have to be on the aptly server already: providing them is the job of the aptly deployment, and the configuration only names them, under `signing_keys`, so that publications can refer to them by that name.

Each signing key has:

- `key_id`: the fingerprint of the key. It is required.
- `passphrase_file`: the absolute path, on the aptly server, of the file that holds its passphrase, when the key has one. The configuration never holds the passphrase itself: aptly reads the file, and Apothikarios never sees its content. Protecting that file is the job of the aptly deployment.
- `keyring`: the keyring that holds the key, when it is not the default keyring of the aptly server.
- `secret_keyring`: the secret keyring, which only gpg1 uses. With gpg2, which aptly uses by default, it has no effect, so it is optional.

```yaml
api:
  url: "http://localhost:8080"
gpg:
  signing_keys:
    release:
      key_id: 0123456789ABCDEF0123456789ABCDEF01234567
      passphrase_file: "/etc/aptly/release.pass"
    archive:
      key_id: 89ABCDEF0123456789ABCDEF0123456789ABCDEF
      keyring: "archive.gpg"
```

How a publication uses a signing key, or is published without signature, is described in [Publications](publications.md#signing).

## Verification keys

Verification keys verify the signatures of the original repositories of mirrors. They are global: declared once, for every mirror. Apothikarios adds them to aptly through its API, to the default keyring that aptly verifies mirrors with, `trustedkeys.gpg` of the user that runs aptly, so that a mirror never needs a key to be added on the aptly server by hand.

They are declared under `verification_keys`, in `keys`, a map keyed by a name that you choose. Each key has:

- `key_ids`: the fingerprints of the key, at least one. It is required. Give the fingerprint of each primary key, not of a subkey: aptly lists the keys of its keyring by primary key, and Apothikarios compares them by the last 16 characters of the fingerprint, the long key ID.
- either `keyserver`, the keyserver to download the key from, with `hkp://`, `hkps://`, `http://` or `https://`;
- or `armored_key`, the ASCII-armored public key itself. An armored key also needs its `key_ids`, because aptly does not say which keys an import added, and Apothikarios needs them to compare the configuration with aptly.

Giving both a `keyserver` and an `armored_key`, or neither, is an error.

```yaml
api:
  url: "http://localhost:8080"
gpg:
  verification_keys:
    keys:
      ubuntu-archive:
        key_ids:
          - F6ECB3762474EDA9D21B7022871920D1991BC93C
        keyserver: "hkps://keyserver.ubuntu.com"
      internal-repo:
        key_ids:
          - 89ABCDEF0123456789ABCDEF0123456789ABCDEF
        armored_key: |
          -----BEGIN PGP PUBLIC KEY BLOCK-----

          mDMEZ0000BYJKwYBBAHaRw8BAQdA0000000000000000000000000000000000
          -----END PGP PUBLIC KEY BLOCK-----
```

`state maintain` adds to aptly the keys of the configuration that aptly does not have yet.

Apothikarios never removes a verification key from aptly, because aptly cannot tell which mirrors still need it. When aptly has a key that the configuration does not declare, `state check` reports it, and you decide whether to remove it from aptly by hand. To stop those reports, set `report_unmanaged_keys` to `false`; it is `true` by default:

```yaml
api:
  url: "http://localhost:8080"
gpg:
  verification_keys:
    report_unmanaged_keys: false
    keys:
      ubuntu-archive:
        key_ids:
          - F6ECB3762474EDA9D21B7022871920D1991BC93C
        keyserver: "hkps://keyserver.ubuntu.com"
```

Whether a mirror verifies the signatures of its repository is a setting of each mirror (see [Mirrors](mirrors.md)).
