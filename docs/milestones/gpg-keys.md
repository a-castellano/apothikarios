# GPG keys

- Order: 7
- Status: Not started

## Goal

Add to the domain the GPG signing and verification keys, and the comparison of the verification keys of the configuration with those in aptly.

## Scope

- The domain models the signing keys (`REQ-019`, `REQ-020`), the verification keys (`REQ-021`, `REQ-022`) and the signing of each publication, which is either a signing key or no signing (`REQ-063`). Turning them into requests of the aptly API belongs to `internal/infra/aptly`.
- The domain compares the verification keys of the configuration with those in aptly: which keys have to be added (`REQ-023`), and which keys in aptly are missing from the configuration (`REQ-024`, `REQ-025`).
- Every verification key has its key IDs in the configuration, including one given as an ASCII-armored key ([0002](../decisions/0002-configuration-schema.md#gpg-keys)). They are compared by their last 16 characters with the `KeyID` that aptly lists, because the `Fingerprint` that aptly 1.6.3 lists for a key with subkeys is that of its last subkey, not of the key.
- A verification key that fails to be added blocks no other resource.

## Acceptance criteria

- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
