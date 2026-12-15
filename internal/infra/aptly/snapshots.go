package aptly

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// apiSnapshot is a snapshot as GET /api/snapshots lists it.
//
// This type was written by an AI agent (Claude).
type apiSnapshot struct {
	// Name is the name of the snapshot.
	Name string `json:"Name"`
	// CreatedAt is when aptly created it, by the clock of the aptly server.
	CreatedAt time.Time `json:"CreatedAt"`
}

// snapshotCreation is the body of the requests that create a snapshot.
//
// This type was written by an AI agent (Claude).
type snapshotCreation struct {
	// Name is the name of the snapshot.
	Name string `json:"Name"`
}

// snapshotMerge is the body of POST /api/snapshots/{name}/merge.
//
// This type was written by an AI agent (Claude).
type snapshotMerge struct {
	// Sources are the snapshots to merge, in order.
	Sources []string `json:"Sources"`
}

// apiPackageDiff is a line of GET /api/snapshots/{a}/diff/{b}: the key of
// the package in each snapshot, or null where it is missing.
//
// This type was written by an AI agent (Claude).
type apiPackageDiff struct {
	// Left is the key in the first snapshot, or nil.
	Left *string `json:"Left"`
	// Right is the key in the second snapshot, or nil.
	Right *string `json:"Right"`
}

// ErrUnsupportedSource is a snapshot asked of something that is neither a
// mirror nor a local repo.
var ErrUnsupportedSource = fmt.Errorf("%w: only mirrors and local repos have snapshots of their own", domain.ErrAptlyRefused)

// snapshotPath returns the path of a snapshot, or of one of its parts.
//
// This function was written by an AI agent (Claude).
func snapshotPath(name string, part ...string) string {
	path := "/snapshots/" + segment(name)
	for _, p := range part {
		path += "/" + p
	}
	return path
}

// ListSnapshots returns every snapshot of aptly, with its creation date.
//
// This function was written by an AI agent (Claude).
func (c *Client) ListSnapshots(ctx context.Context) ([]domain.Snapshot, error) {
	var snapshots []domain.Snapshot
	err := traced(ctx, "Client.ListSnapshots", "snapshots cannot be listed",
		"snapshots have been listed", nil, func(ctx context.Context) error {
			answer, err := getJSON[[]apiSnapshot](ctx, c, "/snapshots")
			for _, s := range answer {
				snapshots = append(snapshots, domain.Snapshot{Name: s.Name, CreatedAt: s.CreatedAt})
			}
			return err
		})
	return snapshots, err
}

// CreateSnapshot creates a snapshot of a mirror or a local repo, as a task.
//
// This function was written by an AI agent (Claude).
func (c *Client) CreateSnapshot(ctx context.Context, source domain.ResourceRef, name string) error {
	return traced(ctx, "Client.CreateSnapshot", "snapshot cannot be created",
		"snapshot has been created",
		[]attribute.KeyValue{attribute.String(attributeSnapshot, name)}, func(ctx context.Context) error {
			var path string
			switch source.Kind {
			case domain.KindMirror:
				path = mirrorPath(source.Name, "snapshots")
			case domain.KindLocalRepo:
				path = repoPath(source.Name, "snapshots")
			default:
				return fmt.Errorf("%w: %s", ErrUnsupportedSource, source)
			}
			_, err := c.runTask(ctx, request{method: http.MethodPost, path: path, body: snapshotCreation{Name: name}}, false)
			return err
		})
}

// MergeSnapshots creates a snapshot that merges the given snapshots, in
// order, with the given rule, as a task: aptly's default rule, latest or
// no-remove (REQ-056).
//
// This function was written by an AI agent (Claude).
func (c *Client) MergeSnapshots(ctx context.Context, name string, sources []string, rule domain.MergeRule) error {
	return traced(ctx, "Client.MergeSnapshots", "snapshots cannot be merged",
		"snapshots have been merged",
		[]attribute.KeyValue{attribute.String(attributeSnapshot, name), attribute.Int(attributeCount, len(sources))},
		func(ctx context.Context) error {
			query := url.Values{}
			switch rule {
			case domain.MergeRuleSourceOrder, "":
			case domain.MergeRuleLatest:
				query.Set("latest", "1")
			case domain.MergeRuleNoRemove:
				query.Set("no-remove", "1")
			default:
				return fmt.Errorf("%w: %q is not a merge rule", domain.ErrAptlyRefused, rule)
			}
			_, err := c.runTask(ctx, request{method: http.MethodPost, path: snapshotPath(name, "merge"), query: query,
				body: snapshotMerge{Sources: sources}}, false)
			return err
		})
}

// SnapshotPackageKeys returns the keys of the packages of a snapshot.
//
// This function was written by an AI agent (Claude).
func (c *Client) SnapshotPackageKeys(ctx context.Context, name string) ([]string, error) {
	var keys []string
	err := traced(ctx, "Client.SnapshotPackageKeys", "packages of the snapshot cannot be listed",
		"packages of the snapshot have been listed",
		[]attribute.KeyValue{attribute.String(attributeSnapshot, name)}, func(ctx context.Context) error {
			var err error
			keys, err = getJSON[[]string](ctx, c, snapshotPath(name, "packages"))
			return err
		})
	return keys, err
}

// DiffSnapshots returns aptly's diff between an older and a newer snapshot:
// for each package that differs, its key in the older one (Left) and in the
// newer one (Right), empty where it is missing.
//
// This function was written by an AI agent (Claude).
func (c *Client) DiffSnapshots(ctx context.Context, older, newer string) ([]domain.PackageKeyPair, error) {
	var pairs []domain.PackageKeyPair
	err := traced(ctx, "Client.DiffSnapshots", "snapshots cannot be compared",
		"snapshots have been compared",
		[]attribute.KeyValue{attribute.String(attributeSnapshot, newer)}, func(ctx context.Context) error {
			answer, err := getJSON[[]apiPackageDiff](ctx, c, snapshotPath(older, "diff", segment(newer)))
			for _, line := range answer {
				pairs = append(pairs, domain.PackageKeyPair{Left: valueOf(line.Left), Right: valueOf(line.Right)})
			}
			return err
		})
	return pairs, err
}

// valueOf returns the string a pointer points to, or an empty string.
//
// This function was written by an AI agent (Claude).
func valueOf(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

// DeleteSnapshot removes a snapshot from aptly, as a task, never forcing it
// (REQ-073).
//
// This function was written by an AI agent (Claude).
func (c *Client) DeleteSnapshot(ctx context.Context, name string) error {
	return traced(ctx, "Client.DeleteSnapshot", "snapshot cannot be deleted",
		"snapshot has been deleted",
		[]attribute.KeyValue{attribute.String(attributeSnapshot, name)}, func(ctx context.Context) error {
			_, err := c.runTask(ctx, request{method: http.MethodDelete, path: snapshotPath(name)}, false)
			return err
		})
}

// ForceDeleteSnapshot removes a snapshot from aptly, as a task, with
// force=1, which aptly requires for a snapshot that the snapshots of a merge
// were made from (REQ-107). aptly still refuses to remove a published
// snapshot.
//
// This function was written by an AI agent (Claude).
func (c *Client) ForceDeleteSnapshot(ctx context.Context, name string) error {
	return traced(ctx, "Client.ForceDeleteSnapshot", "snapshot cannot be deleted",
		"snapshot has been deleted",
		[]attribute.KeyValue{attribute.String(attributeSnapshot, name)}, func(ctx context.Context) error {
			force := url.Values{"force": {"1"}}
			_, err := c.runTask(ctx, request{method: http.MethodDelete, path: snapshotPath(name), query: force}, false)
			return err
		})
}
