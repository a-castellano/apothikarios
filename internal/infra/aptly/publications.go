package aptly

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// rootPrefix is how the domain writes the root prefix of a publication.
const rootPrefix = "."

// apiPublication is a publication as GET /api/publish lists it.
//
// This type was written by an AI agent (Claude).
type apiPublication struct {
	// Storage is the storage of the publication, empty for the local file
	// system.
	Storage string `json:"Storage"`
	// Prefix is the prefix; the root is ".".
	Prefix string `json:"Prefix"`
	// Distribution is the distribution.
	Distribution string `json:"Distribution"`
	// SourceKind is snapshot or local.
	SourceKind string `json:"SourceKind"`
	// Sources are what each component publishes.
	Sources []apiSource `json:"Sources"`
}

// apiSource is what a component of a publication publishes.
//
// This type was written by an AI agent (Claude).
type apiSource struct {
	// Component is the component.
	Component string `json:"Component"`
	// Name is the snapshot, or the local repo.
	Name string `json:"Name"`
}

// apiSigning is how aptly signs a publication: with a key stored on the
// aptly server, or not at all.
//
// This type was written by an AI agent (Claude).
type apiSigning struct {
	// Skip turns signing off.
	Skip bool `json:"Skip,omitzero"`
	// GpgKey is the key that signs.
	GpgKey string `json:"GpgKey,omitempty"`
	// Keyring is the keyring of the public key.
	Keyring string `json:"Keyring,omitempty"`
	// SecretKeyring is the keyring of the secret key.
	SecretKeyring string `json:"SecretKeyring,omitempty"`
	// PassphraseFile is the file, on the aptly server, that holds the
	// passphrase of the key. The passphrase itself is never sent
	// (REQ-020).
	PassphraseFile string `json:"PassphraseFile,omitempty"`
}

// publicationCreation is the body of POST /api/publish/{prefix}.
//
// This type was written by an AI agent (Claude).
type publicationCreation struct {
	// SourceKind is always snapshot.
	SourceKind string `json:"SourceKind"`
	// Sources are the snapshots of the components.
	Sources []apiSource `json:"Sources"`
	// Distribution is the distribution.
	Distribution string `json:"Distribution"`
	// Signing says how it is signed.
	Signing apiSigning `json:"Signing"`
}

// publicationSwitch is the body of PUT /api/publish/{prefix}/{distribution},
// which switches every component in a single operation (REQ-067).
//
// This type was written by an AI agent (Claude).
type publicationSwitch struct {
	// Snapshots are the new snapshots of the components.
	Snapshots []apiSource `json:"Snapshots"`
	// Signing says how it is signed.
	Signing apiSigning `json:"Signing"`
}

// escapePublicationPart escapes a prefix or a distribution for the path of
// the API, as aptly reads it back: an underscore is written twice and a
// slash becomes an underscore. The root prefix is written ":.", which names
// the root of the local file system.
//
// This function was written by an AI agent (Claude).
func escapePublicationPart(part string) string {
	if part == rootPrefix {
		return ":."
	}
	return segment(strings.ReplaceAll(strings.ReplaceAll(part, "_", "__"), "/", "_"))
}

// publicationPath returns the path of a publication.
//
// This function was written by an AI agent (Claude).
func publicationPath(key domain.PublicationKey) string {
	return "/publish/" + escapePublicationPart(key.Prefix) + "/" + escapePublicationPart(key.Distribution)
}

// signingOf turns the signing of a publication into aptly's: with the key,
// its keyrings and the file of its passphrase, or not signed when it is nil
// (REQ-063).
//
// This function was written by an AI agent (Claude).
func signingOf(key *domain.SigningKey) apiSigning {
	if key == nil {
		return apiSigning{Skip: true}
	}
	return apiSigning{GpgKey: key.KeyID, Keyring: key.Keyring, SecretKeyring: key.SecretKeyring, PassphraseFile: key.PassphraseFile}
}

// sourcesOf turns the snapshot of each component into the sources of a
// request, sorted by component.
//
// This function was written by an AI agent (Claude).
func sourcesOf(snapshots map[string]string) []apiSource {
	sources := make([]apiSource, 0, len(snapshots))
	for component, snapshot := range snapshots {
		sources = append(sources, apiSource{Component: component, Name: snapshot})
	}
	slices.SortFunc(sources, func(a, b apiSource) int { return strings.Compare(a.Component, b.Component) })
	return sources
}

// publicationAttributes returns the span attributes of a publication.
//
// This function was written by an AI agent (Claude).
func publicationAttributes(key domain.PublicationKey) []attribute.KeyValue {
	return []attribute.KeyValue{
		attribute.String(attributePublicationPrefix, key.Prefix),
		attribute.String(attributePublicationDistribution, key.Distribution),
	}
}

// ListPublications returns every publication of aptly, with what each
// component publishes now. A publication on another storage than the local
// file system has the storage before its prefix, as in s3:bucket:prefix, so
// that it is never taken for one of the configuration.
//
// This function was written by an AI agent (Claude).
func (c *Client) ListPublications(ctx context.Context) ([]domain.AptlyPublication, error) {
	var publications []domain.AptlyPublication
	err := traced(ctx, "Client.ListPublications", "publications cannot be listed",
		outcome{message: "publications have been listed"}, nil, func(ctx context.Context) error {
			answer, err := getJSON[[]apiPublication](ctx, c, "/publish")
			for _, p := range answer {
				prefix := p.Prefix
				if p.Storage != "" {
					prefix = p.Storage + ":" + prefix
				}
				sources := make(map[string]string, len(p.Sources))
				for _, source := range p.Sources {
					sources[source.Component] = source.Name
				}
				publications = append(publications, domain.AptlyPublication{
					Prefix: prefix, Distribution: p.Distribution, SourceKind: p.SourceKind, Sources: sources,
				})
			}
			return err
		})
	return publications, err
}

// CreatePublication publishes a publication of the configuration, as a
// task, with the snapshot of each component, signed with the given signing
// key, or not signed when it is nil (REQ-063).
//
// This function was written by an AI agent (Claude).
func (c *Client) CreatePublication(ctx context.Context, publication domain.Publication, signing *domain.SigningKey, snapshots map[string]string) error {
	return traced(ctx, "Client.CreatePublication", "publication cannot be created",
		outcome{message: "publication has been created", info: true},
		publicationAttributes(publication.Key()), func(ctx context.Context) error {
			_, err := c.runTask(ctx, request{
				method: http.MethodPost,
				path:   "/publish/" + escapePublicationPart(publication.Prefix),
				body: publicationCreation{
					SourceKind:   "snapshot",
					Sources:      sourcesOf(snapshots),
					Distribution: publication.Distribution,
					Signing:      signingOf(signing),
				},
			}, false)
			return err
		})
}

// SwitchPublication switches the components of a publication to the given
// snapshots, all in a single operation (REQ-067), as a task, signed as
// CreatePublication says.
//
// This function was written by an AI agent (Claude).
func (c *Client) SwitchPublication(ctx context.Context, publication domain.Publication, signing *domain.SigningKey, snapshots map[string]string) error {
	return traced(ctx, "Client.SwitchPublication", "publication cannot be switched",
		outcome{message: "publication has been switched", info: true},
		publicationAttributes(publication.Key()), func(ctx context.Context) error {
			_, err := c.runTask(ctx, request{
				method: http.MethodPut,
				path:   publicationPath(publication.Key()),
				body:   publicationSwitch{Snapshots: sourcesOf(snapshots), Signing: signingOf(signing)},
			}, false)
			return err
		})
}

// DeletePublication removes a publication from aptly, as a task.
//
// This function was written by an AI agent (Claude).
func (c *Client) DeletePublication(ctx context.Context, key domain.PublicationKey) error {
	return traced(ctx, "Client.DeletePublication", "publication cannot be deleted",
		outcome{message: "publication has been deleted", info: true},
		publicationAttributes(key), func(ctx context.Context) error {
			_, err := c.runTask(ctx, request{method: http.MethodDelete, path: publicationPath(key)}, false)
			return err
		})
}
