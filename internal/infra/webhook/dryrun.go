package webhook

import (
	"context"
	"sync"

	logger "github.com/a-castellano/go-services/infra/logger"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// DryRunNotifier is the notifier of a dry run (REQ-103, decision 0010): it
// sends nothing, logs each webhook that it would send and keeps them, so
// that the command reports them.
//
// This type was written by an AI agent (Claude).
type DryRunNotifier struct {
	// builder turns changes into webhooks, as the notifier does.
	builder builder
	// endpoints is how many endpoints would receive each webhook. Without
	// endpoints, no webhook would be sent.
	endpoints int
	// mutex protects webhooks.
	mutex sync.Mutex
	// webhooks are the webhooks that would be sent, in order.
	webhooks []Webhook
}

// NewDryRunNotifier returns the notifier of a dry run with the webhooks of
// the configuration.
//
// This function was written by an AI agent (Claude).
func NewDryRunNotifier(webhooks domain.Webhooks, credentials *domain.Credentials) *DryRunNotifier {
	return &DryRunNotifier{builder: newBuilder(webhooks, credentials), endpoints: len(webhooks.Endpoints)}
}

// Notify keeps the webhook that a change would send, if the configuration
// would send one, and logs it. Nothing is sent.
//
// This function was written by an AI agent (Claude).
func (d *DryRunNotifier) Notify(ctx context.Context, change domain.Change) {
	log := logger.FromContext(ctx).With(logKeyOperation, "DryRunNotifier.Notify")
	if d.endpoints == 0 || !d.builder.sends(change) {
		log.DebugContext(ctx, "dry run would send no webhook", logKeyEvent, string(change.Event))
		return
	}
	webhook := d.builder.build(change)
	d.mutex.Lock()
	d.webhooks = append(d.webhooks, webhook)
	d.mutex.Unlock()
	log.DebugContext(ctx, "dry run would send a webhook", logKeyWebhookID, webhook.ID, logKeyEvent, webhook.Event, logKeyEndpoints, d.endpoints)
}

// Wait returns at once: a dry run has nothing to deliver.
//
// This function was written by an AI agent (Claude).
func (d *DryRunNotifier) Wait(context.Context) error {
	return nil
}

// Webhooks returns the webhooks that the dry run would send, in the order
// of the changes.
//
// This function was written by an AI agent (Claude).
func (d *DryRunNotifier) Webhooks() []Webhook {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return append([]Webhook(nil), d.webhooks...)
}
