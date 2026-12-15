package webhook

import (
	"context"
	"sync"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// queued is a webhook waiting in the queue of an endpoint.
//
// This type was written by an AI agent (Claude).
type queued struct {
	// ctx is the context of the change, without its cancellation, so that
	// the delivery keeps its trace and its logger after the work that
	// queued it has moved on.
	ctx context.Context
	// webhook is the webhook.
	webhook Webhook
	// body is the JSON body of the webhook.
	body []byte
}

// endpointQueue is the queue of an endpoint: a list without a size limit,
// in the order of the changes, that its worker empties.
//
// This type was written by an AI agent (Claude).
type endpointQueue struct {
	// endpoint is the endpoint of the queue.
	endpoint domain.WebhookEndpoint
	// mutex protects items and closed.
	mutex sync.Mutex
	// ready wakes up the worker when a webhook arrives or the queue closes.
	ready *sync.Cond
	// items are the webhooks waiting, oldest first.
	items []queued
	// closed says that no webhook will arrive any more.
	closed bool
}

// newEndpointQueue returns an empty queue of the endpoint.
//
// This function was written by an AI agent (Claude).
func newEndpointQueue(endpoint domain.WebhookEndpoint) *endpointQueue {
	queue := &endpointQueue{endpoint: endpoint}
	queue.ready = sync.NewCond(&queue.mutex)
	return queue
}

// push adds a webhook at the end of the queue, without waiting. It reports
// false, and drops the webhook, when the queue is closed.
//
// This function was written by an AI agent (Claude).
func (q *endpointQueue) push(item queued) bool {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	if q.closed {
		return false
	}
	q.items = append(q.items, item)
	q.ready.Signal()
	return true
}

// pop takes the oldest webhook of the queue, waiting for one when it is
// empty. It reports false when the queue is closed and empty.
//
// This function was written by an AI agent (Claude).
func (q *endpointQueue) pop() (queued, bool) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	for len(q.items) == 0 && !q.closed {
		q.ready.Wait()
	}
	if len(q.items) == 0 {
		return queued{}, false
	}
	item := q.items[0]
	q.items[0] = queued{}
	q.items = q.items[1:]
	return item, true
}

// close closes the queue: the webhooks already in it are still delivered,
// and its worker stops once it is empty.
//
// This function was written by an AI agent (Claude).
func (q *endpointQueue) close() {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.closed = true
	q.ready.Broadcast()
}
