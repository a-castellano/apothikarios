//go:build integration_tests || unit_tests || webhook_tests || webhook_unit_tests

package webhook

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestEnvelopes checks, against a test HTTP server, the body of the webhook
// of every event of decision 0010: the envelope, with id, event, timestamp,
// resource and details, and the details of each event, including a snapshot
// with packages added and removed, the components of a publication, the key
// IDs of a verification key, the error of a failure without the password of
// the API, and execution.aborted, whose resource is null.
//
// This test was written by an AI agent (Claude).
func TestEnvelopes(t *testing.T) {
	at := time.Date(2026, 11, 29, 8, 10, 31, 0, time.FixedZone("CET", 3600))
	mirror := domain.ResourceRef{Kind: domain.KindMirror, Name: "nodejs"}
	repo := domain.ResourceRef{Kind: domain.KindLocalRepo, Name: "tools"}
	merge := domain.ResourceRef{Kind: domain.KindMerge, Name: "all"}
	publication := domain.ResourceRef{Kind: domain.KindPublication, Name: "debian"}
	key := domain.ResourceRef{Kind: domain.KindVerificationKey, Name: "nodesource"}
	diff := &domain.PackageDiff{
		Added:   []domain.PackageRef{{Name: "nodejs", Version: "26.3.1-1nodesource1", Architecture: "amd64", Key: "Pamd64 nodejs 26.3.1-1nodesource1 abc"}},
		Removed: []domain.PackageRef{{Name: "nodejs", Version: "26.3.0-1nodesource1", Architecture: "amd64"}},
	}
	const envelope = `{"id":"0b6f7c1e-3d0a-4c55-9a3e-6f1d2b8e4a71","event":"%s","timestamp":"2026-11-29T07:10:31Z","resource":%s,"details":%s}`
	cases := []struct {
		name     string
		change   domain.Change
		event    string
		resource string
		details  string
	}{
		{"mirror created", domain.Change{Event: domain.EventMirrorCreated, Resource: mirror}, "mirror.created", `{"type":"mirror","name":"nodejs"}`, `{}`},
		{"local repo created", domain.Change{Event: domain.EventLocalRepoCreated, Resource: repo}, "local_repo.created", `{"type":"local_repo","name":"tools"}`, `{}`},
		{"publication created", domain.Change{Event: domain.EventPublicationCreated, Resource: publication, Components: map[string]string{"main": "m-1", "extra": "e-1"}},
			"publication.created", `{"type":"publication","name":"debian"}`, `{"components":{"extra":"e-1","main":"m-1"}}`},
		{"mirror removed", domain.Change{Event: domain.EventMirrorRemoved, Resource: mirror}, "mirror.removed", `{"type":"mirror","name":"nodejs"}`, `{}`},
		{"local repo removed", domain.Change{Event: domain.EventLocalRepoRemoved, Resource: repo}, "local_repo.removed", `{"type":"local_repo","name":"tools"}`, `{}`},
		{"publication removed", domain.Change{Event: domain.EventPublicationRemoved, Resource: publication}, "publication.removed", `{"type":"publication","name":"debian"}`, `{}`},
		{"mirror updated", domain.Change{Event: domain.EventMirrorUpdated, Resource: mirror}, "mirror.updated", `{"type":"mirror","name":"nodejs"}`, `{}`},
		{"local repo updated", domain.Change{Event: domain.EventLocalRepoUpdated, Resource: repo, Packages: diff}, "local_repo.updated", `{"type":"local_repo","name":"tools"}`,
			`{"packages":{"added":[{"name":"nodejs","version":"26.3.1-1nodesource1","architecture":"amd64"}],"removed":[{"name":"nodejs","version":"26.3.0-1nodesource1","architecture":"amd64"}]}}`},
		{"snapshot created", domain.Change{Event: domain.EventSnapshotCreated, Resource: mirror, Snapshot: "mirror~nodejs~snapshot~managed~20261129071031", Origin: domain.OriginManaged, Packages: diff},
			"snapshot.created", `{"type":"mirror","name":"nodejs"}`,
			`{"snapshot":"mirror~nodejs~snapshot~managed~20261129071031","origin":"managed","packages":{"added":[{"name":"nodejs","version":"26.3.1-1nodesource1","architecture":"amd64"}],"removed":[{"name":"nodejs","version":"26.3.0-1nodesource1","architecture":"amd64"}]}}`},
		{"first snapshot", domain.Change{Event: domain.EventSnapshotCreated, Resource: repo, Snapshot: "s-1", Origin: domain.OriginScheduled, Packages: &domain.PackageDiff{}},
			"snapshot.created", `{"type":"local_repo","name":"tools"}`, `{"snapshot":"s-1","origin":"scheduled","packages":{"added":[],"removed":[]}}`},
		{"snapshot removed", domain.Change{Event: domain.EventSnapshotRemoved, Resource: mirror, Snapshot: "s-0"}, "snapshot.removed", `{"type":"mirror","name":"nodejs"}`, `{"snapshot":"s-0"}`},
		{"merge created", domain.Change{Event: domain.EventMergeCreated, Resource: merge, Snapshot: "merge-1", Packages: diff}, "merge.created", `{"type":"merge","name":"all"}`,
			`{"snapshot":"merge-1","packages":{"added":[{"name":"nodejs","version":"26.3.1-1nodesource1","architecture":"amd64"}],"removed":[{"name":"nodejs","version":"26.3.0-1nodesource1","architecture":"amd64"}]}}`},
		{"publication updated", domain.Change{Event: domain.EventPublicationUpdated, Resource: publication, Components: map[string]string{"main": "m-2"}},
			"publication.updated", `{"type":"publication","name":"debian"}`, `{"components":{"main":"m-2"}}`},
		{"verification key added", domain.Change{Event: domain.EventVerificationKeyAdded, Resource: key, KeyIDs: []string{"2F59B5F99B1BE0B4", "6F71F525282841EE"}},
			"verification_key.added", `{"type":"verification_key","name":"nodesource"}`, `{"key_ids":["2F59B5F99B1BE0B4","6F71F525282841EE"]}`},
		{"mirror update failed", domain.Change{Event: domain.EventMirrorUpdated, Resource: mirror, Err: errors.New("aptly refused the operation: Basic YXBvdGhpa2FyaW9zOnMzY3JldA== s3cret")},
			"mirror.update_failed", `{"type":"mirror","name":"nodejs"}`, `{"error":"aptly refused the operation: Basic *** ***"}`},
		{"snapshot create failed", domain.Change{Event: domain.EventSnapshotCreated, Resource: repo, Snapshot: "s-2", Err: errors.New("no space")},
			"snapshot.create_failed", `{"type":"local_repo","name":"tools"}`, `{"snapshot":"s-2","error":"no space"}`},
		{"verification key add failed", domain.Change{Event: domain.EventVerificationKeyAdded, Resource: key, KeyIDs: []string{"2F59B5F99B1BE0B4"}, Err: errors.New("keyserver unreachable")},
			"verification_key.add_failed", `{"type":"verification_key","name":"nodesource"}`, `{"key_ids":["2F59B5F99B1BE0B4"],"error":"keyserver unreachable"}`},
		{"execution aborted", domain.Change{Event: domain.EventExecutionAborted, Err: errors.New("aptly is not available")}, "execution.aborted", `null`, `{"error":"aptly is not available"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			endpoint := newTestEndpoint(t, nil)
			notifier, _ := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("ops", endpoint)}, NotifyFailedExecutions: true})
			notifier.builder.redactor = newRedactor(&domain.Credentials{Username: "apothikarios", Password: "s3cret"})
			notifier.builder.newID = func() string { return "0b6f7c1e-3d0a-4c55-9a3e-6f1d2b8e4a71" }
			c.change.At = at
			notifier.Notify(t.Context(), c.change)
			if err := notifier.Wait(t.Context()); err != nil {
				t.Fatal(err)
			}
			want := fmt.Sprintf(envelope, c.event, c.resource, c.details)
			if len(endpoint.requests) != 1 || endpoint.requests[0].body != want {
				t.Fatalf("got %+v\nwant %s", endpoint.requests, want)
			}
			if r := endpoint.requests[0]; r.method != http.MethodPost || r.contentType != "application/json" {
				t.Fatalf("request %+v", r)
			}
		})
	}
}

// TestIdentifiersAndTimes checks that each webhook has a new random UUID
// as its identifier, and that a change without its time takes the current
// one, in UTC.
//
// This test was written by an AI agent (Claude).
func TestIdentifiersAndTimes(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := map[string]bool{}
	for range 100 {
		id := newID()
		if !pattern.MatchString(id) || seen[id] {
			t.Fatalf("identifier %q", id)
		}
		seen[id] = true
	}
	b := newBuilder(domain.Webhooks{}, nil)
	b.now = func() time.Time { return time.Date(2026, 12, 12, 11, 0, 0, 0, time.FixedZone("CET", 3600)) }
	if got := b.build(domain.Change{Event: domain.EventMirrorUpdated}).Timestamp; got != "2026-12-12T10:00:00Z" {
		t.Fatalf("timestamp %q", got)
	}
}

// TestRedactorWithoutPassword checks that nothing is removed from errors
// when the API has no password.
//
// This test was written by an AI agent (Claude).
func TestRedactorWithoutPassword(t *testing.T) {
	for _, credentials := range []*domain.Credentials{nil, {Username: "apothikarios"}} {
		if got := newRedactor(credentials).Replace("user apothikarios"); got != "user apothikarios" {
			t.Fatalf("got %q", got)
		}
	}
}
