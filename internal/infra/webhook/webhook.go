package webhook

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json/v2"
	"fmt"
	"strings"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// redacted replaces the password of the API in the errors that webhooks
// carry (REQ-007).
const redacted = "***"

// Webhook is the body of a webhook (decision 0010): the same envelope for
// every event.
//
// This type was written by an AI agent (Claude).
type Webhook struct {
	// ID identifies the event. Every endpoint, and every retry, receives the
	// same one, so that a receiver can discard a webhook it already got.
	ID string `json:"id"`
	// Event is the kind of event, "<kind>.<action>", such as
	// snapshot.created or mirror.update_failed.
	Event string `json:"event"`
	// Timestamp is when the change happened, in UTC, in RFC 3339 format.
	Timestamp string `json:"timestamp"`
	// Resource is the resource of the change. It is null in
	// execution.aborted, which is about no resource (settled by the
	// developer for the webhooks milestone).
	Resource *Resource `json:"resource"`
	// Details is everything known about the change (REQ-080).
	Details Details `json:"details"`
}

// Resource is the resource of a webhook.
//
// This type was written by an AI agent (Claude).
type Resource struct {
	// Type is mirror, local_repo, merge, publication or verification_key.
	Type string `json:"type"`
	// Name is the name of the resource in the configuration.
	Name string `json:"name"`
}

// Details is what a webhook knows about its change. Each field is left out
// when the change does not have it.
//
// This type was written by an AI agent (Claude).
type Details struct {
	// Snapshot is the snapshot created or removed, or the merge generated.
	Snapshot string `json:"snapshot,omitempty"`
	// Origin is why the snapshot was created: scheduled, managed or manual.
	Origin string `json:"origin,omitempty"`
	// Packages are the packages added and removed, always complete.
	Packages *Packages `json:"packages,omitempty"`
	// Components holds, for a publication, the snapshot that each component
	// publishes after the change.
	Components map[string]string `json:"components,omitempty"`
	// KeyIDs are the key IDs of a verification key.
	KeyIDs []string `json:"key_ids,omitempty"`
	// Error is the error of a failed action or of an aborted execution,
	// without the password of the API.
	Error string `json:"error,omitempty"`
}

// Packages are the packages that a change added and removed.
//
// This type was written by an AI agent (Claude).
type Packages struct {
	// Added are the packages added; an empty list when there are none.
	Added []Package `json:"added"`
	// Removed are the packages removed; an empty list when there are none.
	Removed []Package `json:"removed"`
}

// Package is a package of a webhook.
//
// This type was written by an AI agent (Claude).
type Package struct {
	// Name is the package name.
	Name string `json:"name"`
	// Version is the package version.
	Version string `json:"version"`
	// Architecture is the package architecture.
	Architecture string `json:"architecture"`
}

// builder turns changes into webhooks. Notifier and DryRunNotifier share
// it.
//
// This type was written by an AI agent (Claude).
type builder struct {
	// notifyFailed says whether the webhooks of failures are sent
	// (notify_failed_executions, REQ-081).
	notifyFailed bool
	// redactor removes the password of the API from errors.
	redactor *strings.Replacer
	// now returns the current time, for a change without its time. Tests
	// replace it.
	now func() time.Time
	// newID returns a new identifier. Tests replace it.
	newID func() string
}

// newBuilder returns the builder of the webhooks of the configuration.
//
// This function was written by an AI agent (Claude).
func newBuilder(webhooks domain.Webhooks, credentials *domain.Credentials) builder {
	return builder{
		notifyFailed: webhooks.NotifyFailedExecutions,
		redactor:     newRedactor(credentials),
		now:          time.Now,
		newID:        newID,
	}
}

// isFailure says whether a change is a failure: a failed action or an
// aborted execution (decision 0010).
//
// This function was written by an AI agent (Claude).
func isFailure(change domain.Change) bool {
	return change.Err != nil || change.Event == domain.EventExecutionAborted
}

// sends says whether a change is sent: every change, except failures when
// notify_failed_executions is false.
//
// This function was written by an AI agent (Claude).
func (b builder) sends(change domain.Change) bool {
	return b.notifyFailed || !isFailure(change)
}

// build returns the webhook of a change, with a new identifier. A failed
// action takes the event of its failure, such as mirror.update_failed.
//
// This function was written by an AI agent (Claude).
func (b builder) build(change domain.Change) Webhook {
	event := change.Event
	if change.Err != nil {
		event = event.Failed()
	}
	at := change.At
	if at.IsZero() {
		at = b.now()
	}
	webhook := Webhook{
		ID:        b.newID(),
		Event:     string(event),
		Timestamp: at.UTC().Format(time.RFC3339),
		Details: Details{
			Snapshot:   change.Snapshot,
			Origin:     string(change.Origin),
			Packages:   packagesOf(change.Packages),
			Components: change.Components,
			KeyIDs:     change.KeyIDs,
		},
	}
	if change.Resource != (domain.ResourceRef{}) {
		webhook.Resource = &Resource{Type: string(change.Resource.Kind), Name: change.Resource.Name}
	}
	if change.Err != nil {
		webhook.Details.Error = b.redactor.Replace(change.Err.Error())
	}
	return webhook
}

// packagesOf returns the packages of a diff, or nil when the diff is not
// known.
//
// This function was written by an AI agent (Claude).
func packagesOf(diff *domain.PackageDiff) *Packages {
	if diff == nil {
		return nil
	}
	return &Packages{Added: packageList(diff.Added), Removed: packageList(diff.Removed)}
}

// packageList returns the packages of a list, never nil, so that an empty
// list is written as [].
//
// This function was written by an AI agent (Claude).
func packageList(refs []domain.PackageRef) []Package {
	packages := make([]Package, 0, len(refs))
	for _, ref := range refs {
		packages = append(packages, Package{Name: ref.Name, Version: ref.Version, Architecture: ref.Architecture})
	}
	return packages
}

// encode returns the JSON body of a webhook, with the components of a
// publication in a fixed order.
//
// This function was written by an AI agent (Claude).
func encode(webhook Webhook) []byte {
	// A Webhook holds only strings, slices and maps of strings, so it is
	// always encoded.
	body, _ := json.Marshal(webhook, json.Deterministic(true))
	return body
}

// newID returns a random UUID (version 4), the identifier of a webhook.
//
// This function was written by an AI agent (Claude).
func newID() string {
	random := make([]byte, 16)
	_, _ = rand.Read(random) // crypto/rand.Read never fails.
	random[6] = random[6]&0x0f | 0x40
	random[8] = random[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", random[0:4], random[4:6], random[6:8], random[8:10], random[10:16])
}

// newRedactor returns what removes the password of the API from a text: the
// password itself and the value of the basic authentication header, which
// encodes it with the username. Without a password, nothing is removed.
//
// This function was written by an AI agent (Claude).
func newRedactor(credentials *domain.Credentials) *strings.Replacer {
	if credentials == nil || credentials.Password == "" {
		return strings.NewReplacer()
	}
	token := base64.StdEncoding.EncodeToString([]byte(credentials.Username + ":" + credentials.Password))
	return strings.NewReplacer(token, redacted, credentials.Password, redacted)
}
