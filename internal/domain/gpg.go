package domain

import (
	"context"
	"strings"

	"go.opentelemetry.io/otel/attribute"
)

// GPG holds the GPG keys of the configuration (decision 0002): the signing
// keys that sign publications, and the verification keys that aptly uses to
// verify the signatures of mirrored repositories.
//
// This type was written by an AI agent (Claude).
type GPG struct {
	// SigningKeys are the keys that sign publications, in the order of the
	// file's keys sorted by name.
	SigningKeys []SigningKey
	// Verification are the verification keys and how those missing from the
	// configuration are reported.
	Verification VerificationKeys
}

// SigningKey is a GPG key that signs publications (REQ-019, REQ-020). It is
// already on the aptly server: the configuration only names it, and gives
// aptly where to find it. Turning it into the Signing object of a publish
// request of the aptly API belongs to internal/infra/aptly.
//
// This type was written by an AI agent (Claude).
type SigningKey struct {
	// Name is the name of the key in the configuration, which publications
	// use to refer to it.
	Name string
	// KeyID is the full fingerprint of the key.
	KeyID string
	// PassphraseFile is the path, on the aptly server, of the file that
	// holds the passphrase of the key, or empty when the key has none. The
	// passphrase itself is never in the configuration (REQ-020).
	PassphraseFile string
	// Keyring is the keyring that holds the public key, or empty for the
	// default keyring of the aptly server.
	Keyring string
	// SecretKeyring is the keyring that holds the secret key, or empty for
	// the default one.
	SecretKeyring string
}

// PublicationSigning says how a publication is signed (REQ-063): with a
// signing key of the configuration, or not at all when the configuration says
// sign: false. Publications are signed by default, so an unsigned publication
// always has to say so.
//
// This type was written by an AI agent (Claude).
type PublicationSigning struct {
	// Key is the name of the signing key that signs the publication
	// (signing_key), empty when the publication is not signed.
	Key string
	// Unsigned says the publication is not signed (sign: false).
	Unsigned bool
}

// SigningKeyOf returns the signing key that signs a publication, or nil when
// the publication is not signed. It also returns nil when the publication
// names a key that the configuration does not have, which CheckConfiguration
// reports, so it is only called on a configuration that passed the checks.
//
// This function was written by an AI agent (Claude).
func (g GPG) SigningKeyOf(publication Publication) *SigningKey {
	if publication.Signing.Unsigned {
		return nil
	}
	for _, key := range g.SigningKeys {
		if key.Name == publication.Signing.Key {
			return &key
		}
	}
	return nil
}

// VerificationKeys are the GPG public keys that aptly uses to verify the
// signatures of mirrored repositories (REQ-021). They are global: every
// mirror uses all of them.
//
// This type was written by an AI agent (Claude).
type VerificationKeys struct {
	// Keys are the verification keys, in the order of the file's keys
	// sorted by name.
	Keys []VerificationKey
	// ReportUnmanaged says whether the keys in aptly that are missing from
	// the configuration are reported (report_unmanaged_keys, REQ-025). The
	// configuration defaults it to true when the file leaves it out.
	ReportUnmanaged bool
}

// VerificationKey is a verification key of the configuration (REQ-022),
// which Apothikarios adds to aptly through its API (REQ-023). It is given by
// its key IDs and either the keyserver to download them from or the
// ASCII-armored key itself; the schema makes sure exactly one of them is set.
//
// A verification key is not a resource: no resource depends on it, because
// aptly does not say which key verifies each mirror. So a key that fails to
// be added blocks no other resource; a mirror that needed it fails its own
// update instead.
//
// This type was written by an AI agent (Claude).
type VerificationKey struct {
	// Name is the name of the key in the configuration.
	Name string
	// KeyIDs are the full fingerprints of the primary keys. A key given as
	// an armored key needs them too, because aptly does not say which keys
	// an import added (decision 0002).
	KeyIDs []string
	// Keyserver is the keyserver to download the keys from, or empty when
	// the key is given as ArmoredKey.
	Keyserver string
	// ArmoredKey is the ASCII-armored public key, or empty when the key is
	// downloaded from Keyserver.
	ArmoredKey string
}

// AptlyVerificationKey is a key of the keyring that aptly verifies mirrors
// with, as aptly lists it: one entry per primary key.
//
// aptly 1.6.3 also lists a Fingerprint, which is not here on purpose: for a
// key with subkeys it holds the fingerprint of the last subkey, not of the
// key, so it cannot identify the key.
//
// This type was written by an AI agent (Claude).
type AptlyVerificationKey struct {
	// KeyID is the 16-character long ID of the primary key, which aptly
	// takes from gpg and is reliable.
	KeyID string
	// UserIDs are the user IDs of the key, to show the user which key it
	// is.
	UserIDs []string
}

// VerificationKeyComparison is the result of comparing the verification keys
// of the configuration with those in aptly.
//
// This type was written by an AI agent (Claude).
type VerificationKeyComparison struct {
	// ToAdd are the keys of the configuration that aptly does not have yet,
	// all of them or some of their key IDs (REQ-023), in the order of the
	// configuration.
	ToAdd []VerificationKey
	// Unmanaged are the keys in aptly that the configuration does not have,
	// which state check warns about (REQ-024), in the order in which aptly
	// lists them. It is empty when the configuration says they are not
	// reported (REQ-025).
	Unmanaged []AptlyVerificationKey
}

// longKeyIDLength is the length of the long key ID that aptly lists: the
// last 16 hexadecimal characters of the fingerprint.
const longKeyIDLength = 16

// longKeyID returns the long key ID of a fingerprint, its last 16
// characters, in upper case as gpg writes it. An ID that is already shorter
// is only turned into upper case.
//
// This function was written by an AI agent (Claude).
func longKeyID(id string) string {
	id = strings.ToUpper(id)
	if len(id) > longKeyIDLength {
		return id[len(id)-longKeyIDLength:]
	}
	return id
}

// CompareVerificationKeys compares the verification keys of the
// configuration with the keys in aptly: which keys have to be added
// (REQ-023), and which keys in aptly are missing from the configuration
// (REQ-024), unless the configuration says they are not reported (REQ-025).
//
// Keys are compared by their long key ID: the configuration gives full
// fingerprints, and aptly lists the long ID of each primary key, which is
// the last 16 characters of its fingerprint. A key of the configuration has
// to be added when any of its key IDs is not in aptly; adding it again is
// harmless, because gpg leaves a key that it already has unchanged. A key in
// aptly is unmanaged when no key ID of the configuration matches it.
//
// This function was written by an AI agent (Claude).
func CompareVerificationKeys(ctx context.Context, keys VerificationKeys, actual []AptlyVerificationKey) VerificationKeyComparison {
	ctx, span, log := startSpan(ctx, "CompareVerificationKeys", attribute.Int(attributeVerificationKeysCount, len(keys.Keys)))
	defer span.End()

	inAptly := map[string]bool{}
	for _, key := range actual {
		inAptly[longKeyID(key.KeyID)] = true
	}

	var result VerificationKeyComparison
	configured := map[string]bool{}
	for _, key := range keys.Keys {
		missing := false
		for _, id := range key.KeyIDs {
			configured[longKeyID(id)] = true
			if !inAptly[longKeyID(id)] {
				missing = true
			}
		}
		if missing {
			log.DebugContext(ctx, "verification key is missing from aptly", logKeyVerificationKey, key.Name)
			result.ToAdd = append(result.ToAdd, key)
		}
	}

	if keys.ReportUnmanaged {
		for _, key := range actual {
			if !configured[longKeyID(key.KeyID)] {
				log.DebugContext(ctx, "verification key in aptly is not in the configuration", logKeyKeyID, key.KeyID)
				result.Unmanaged = append(result.Unmanaged, key)
			}
		}
	}

	span.SetAttributes(
		attribute.Int(attributeVerificationKeysToAdd, len(result.ToAdd)),
		attribute.Int(attributeVerificationKeysUnmanaged, len(result.Unmanaged)),
	)
	return result
}
