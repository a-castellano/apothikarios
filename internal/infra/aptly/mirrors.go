package aptly

import (
	"context"
	"errors"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// apiMirror is a mirror as GET /api/mirrors lists it, and as
// GET /api/mirrors/{name} shows it.
//
// This type was written by an AI agent (Claude).
type apiMirror struct {
	// Name is the name of the mirror.
	Name string `json:"Name"`
	// ArchiveRoot is the archive URL of the original repository.
	ArchiveRoot string `json:"ArchiveRoot"`
	// Distribution is the mirrored distribution.
	Distribution string `json:"Distribution"`
	// Components are the mirrored components.
	Components []string `json:"Components"`
	// Architectures are the mirrored architectures.
	Architectures []string `json:"Architectures"`
	// DownloadSources says whether source packages are downloaded.
	DownloadSources bool `json:"DownloadSources"`
	// LastDownloadDate is when the mirror was last downloaded: the zero
	// time when it has never been.
	LastDownloadDate time.Time `json:"LastDownloadDate"`
}

// mirrorCreation is the body of POST /api/mirrors. Every field that aptly
// would otherwise take from its own settings is sent, so that the mirror is
// the one of the configuration.
//
// This type was written by an AI agent (Claude).
type mirrorCreation struct {
	// Name is the name of the mirror.
	Name string `json:"Name"`
	// ArchiveURL is the archive URL of the original repository.
	ArchiveURL string `json:"ArchiveURL"`
	// Distribution is the mirrored distribution.
	Distribution string `json:"Distribution"`
	// Components are the mirrored components.
	Components []string `json:"Components"`
	// Architectures are the mirrored architectures; empty, aptly takes them
	// from its settings or from the Release file.
	Architectures []string `json:"Architectures"`
	// DownloadSources says whether source packages are downloaded.
	DownloadSources bool `json:"DownloadSources"`
	// IgnoreSignatures turns off the verification of signatures.
	IgnoreSignatures bool `json:"IgnoreSignatures"`
}

// mirrorUpdate is the body of PUT /api/mirrors/{name}. aptly does not keep
// whether a mirror is verified, so each update says it again (REQ-047).
//
// This type was written by an AI agent (Claude).
type mirrorUpdate struct {
	// IgnoreSignatures turns off the verification of signatures.
	IgnoreSignatures bool `json:"IgnoreSignatures"`
}

// mirrorPath returns the path of a mirror, or of one of its parts.
//
// This function was written by an AI agent (Claude).
func mirrorPath(name string, part ...string) string {
	path := "/mirrors/" + segment(name)
	for _, p := range part {
		path += "/" + p
	}
	return path
}

// ListMirrors returns every mirror of aptly.
//
// This function was written by an AI agent (Claude).
func (c *Client) ListMirrors(ctx context.Context) ([]domain.AptlyMirror, error) {
	var mirrors []domain.AptlyMirror
	err := traced(ctx, "Client.ListMirrors", "mirrors cannot be listed",
		outcome{message: "mirrors have been listed"}, nil, func(ctx context.Context) error {
			answer, err := getJSON[[]apiMirror](ctx, c, "/mirrors")
			for _, m := range answer {
				mirrors = append(mirrors, domain.AptlyMirror{
					Name: m.Name, ArchiveURL: m.ArchiveRoot, Distribution: m.Distribution,
					Components: m.Components, Architectures: m.Architectures, DownloadSources: m.DownloadSources,
				})
			}
			return err
		})
	return mirrors, err
}

// CreateMirror creates a mirror of the configuration in aptly, without
// downloading anything.
//
// This function was written by an AI agent (Claude).
func (c *Client) CreateMirror(ctx context.Context, mirror domain.Mirror) error {
	return traced(ctx, "Client.CreateMirror", "mirror cannot be created",
		outcome{message: "mirror has been created", info: true},
		[]attribute.KeyValue{attribute.String(attributeMirror, mirror.Name)}, func(ctx context.Context) error {
			_, err := c.do(ctx, request{method: http.MethodPost, path: "/mirrors", body: mirrorCreation{
				Name:             mirror.Name,
				ArchiveURL:       mirror.Original.URL,
				Distribution:     mirror.Original.Distribution,
				Components:       mirror.Original.Components,
				Architectures:    mirror.Original.Architectures,
				DownloadSources:  mirror.Original.DownloadSources,
				IgnoreSignatures: !mirror.VerifySignatures,
			}})
			return err
		})
}

// UpdateMirror downloads the packages of a mirror from its original
// repository, as a task, verifying signatures as the mirror says (REQ-047).
//
// This function was written by an AI agent (Claude).
func (c *Client) UpdateMirror(ctx context.Context, mirror domain.Mirror) error {
	return traced(ctx, "Client.UpdateMirror", "mirror cannot be updated",
		outcome{message: "mirror has been updated", info: true},
		[]attribute.KeyValue{attribute.String(attributeMirror, mirror.Name)}, func(ctx context.Context) error {
			_, err := c.runTask(ctx, request{method: http.MethodPut, path: mirrorPath(mirror.Name),
				body: mirrorUpdate{IgnoreSignatures: !mirror.VerifySignatures}}, false)
			return err
		})
}

// DeleteMirror removes a mirror from aptly, as a task. It never forces it:
// aptly refuses to delete a mirror that has snapshots (decided by the
// developer for the aptly API client milestone).
//
// This function was written by an AI agent (Claude).
func (c *Client) DeleteMirror(ctx context.Context, name string) error {
	return traced(ctx, "Client.DeleteMirror", "mirror cannot be deleted",
		outcome{message: "mirror has been deleted", info: true},
		[]attribute.KeyValue{attribute.String(attributeMirror, name)}, func(ctx context.Context) error {
			_, err := c.runTask(ctx, request{method: http.MethodDelete, path: mirrorPath(name)}, false)
			return err
		})
}

// MirrorPackageKeys returns the keys of the packages of a mirror. A mirror
// that has never been downloaded has no packages: aptly answers 404 for
// its packages, so when the packages cannot be listed, the mirror is shown
// and, if it exists and was never downloaded, the list is empty.
//
// This function was written by an AI agent (Claude).
func (c *Client) MirrorPackageKeys(ctx context.Context, name string) ([]string, error) {
	var keys []string
	err := traced(ctx, "Client.MirrorPackageKeys", "packages of the mirror cannot be listed",
		outcome{message: "packages of the mirror have been listed"},
		[]attribute.KeyValue{attribute.String(attributeMirror, name)}, func(ctx context.Context) error {
			var err error
			keys, err = getJSON[[]string](ctx, c, mirrorPath(name, "packages"))
			if errors.Is(err, domain.ErrAptlyRefused) {
				mirror, showErr := getJSON[apiMirror](ctx, c, mirrorPath(name))
				if showErr == nil && mirror.Name == name && mirror.LastDownloadDate.IsZero() {
					return nil
				}
			}
			return err
		})
	return keys, err
}
