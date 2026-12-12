package aptly

import (
	"context"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// apiKeys is the answer of GET /api/gpg/keys; Keys is null when the keyring
// is empty.
//
// This type was written by an AI agent (Claude).
type apiKeys struct {
	// Keys are the keys of the keyring.
	Keys []apiKey `json:"Keys"`
}

// apiKey is a key of the keyring that aptly verifies mirrors with. Its
// Fingerprint is not read on purpose: for a key with subkeys, aptly 1.6.3
// gives that of its last subkey.
//
// This type was written by an AI agent (Claude).
type apiKey struct {
	// KeyID is the long ID of the primary key.
	KeyID string `json:"KeyID"`
	// UserIDs are the user IDs of the key.
	UserIDs []string `json:"UserIDs"`
}

// keyAddition is the body of POST /api/gpg/key: an armored key, or the key
// IDs to download from a keyserver, separated by spaces. The keyring is
// aptly's default, trustedkeys.gpg, which it verifies mirrors with.
//
// This type was written by an AI agent (Claude).
type keyAddition struct {
	// GpgKeyArmor is the armored key.
	GpgKeyArmor string `json:"GpgKeyArmor,omitempty"`
	// Keyserver is the keyserver.
	Keyserver string `json:"Keyserver,omitempty"`
	// GpgKeyID are the key IDs.
	GpgKeyID string `json:"GpgKeyID,omitempty"`
}

// ListVerificationKeys returns the keys of the keyring that aptly verifies
// mirrors with.
//
// This function was written by an AI agent (Claude).
func (c *Client) ListVerificationKeys(ctx context.Context) ([]domain.AptlyVerificationKey, error) {
	var keys []domain.AptlyVerificationKey
	err := traced(ctx, "Client.ListVerificationKeys", "verification keys cannot be listed",
		outcome{message: "verification keys have been listed"}, nil, func(ctx context.Context) error {
			answer, err := getJSON[apiKeys](ctx, c, "/gpg/keys")
			for _, key := range answer.Keys {
				keys = append(keys, domain.AptlyVerificationKey{KeyID: key.KeyID, UserIDs: key.UserIDs})
			}
			return err
		})
	return keys, err
}

// AddVerificationKey adds a verification key of the configuration to the
// keyring that aptly verifies mirrors with, from its armored key or from its
// keyserver (REQ-023). aptly answers the output of gpg, which says why when
// it fails.
//
// This function was written by an AI agent (Claude).
func (c *Client) AddVerificationKey(ctx context.Context, key domain.VerificationKey) error {
	return traced(ctx, "Client.AddVerificationKey", "verification key cannot be added",
		outcome{message: "verification key has been added", info: true},
		[]attribute.KeyValue{attribute.String(attributeVerificationKey, key.Name)}, func(ctx context.Context) error {
			body := keyAddition{GpgKeyArmor: key.ArmoredKey}
			if key.ArmoredKey == "" {
				body = keyAddition{Keyserver: key.Keyserver, GpgKeyID: strings.Join(key.KeyIDs, " ")}
			}
			_, err := c.do(ctx, request{method: http.MethodPost, path: "/gpg/key", body: body})
			return err
		})
}
