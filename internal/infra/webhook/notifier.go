package webhook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// ErrDeliveryFailed is an attempt to deliver a webhook that failed: an
// answer other than 2xx, a redirection, a timeout or a connection error
// (decision 0010).
var ErrDeliveryFailed = errors.New("the webhook was not delivered")

// maxDrainedBody is how much of an answer is read, so that its connection
// can be used again; the rest is left unread.
const maxDrainedBody = 64 << 10

// timing holds the waits of decision 0010. Tests shorten them.
//
// This type was written by an AI agent (Claude).
type timing struct {
	// requestTimeout is how long a request waits for its answer.
	requestTimeout time.Duration
	// firstRetryWait is the wait before the first retry; each wait doubles
	// the one before up to maxRetryWait.
	firstRetryWait time.Duration
	// maxRetryWait is the longest wait between retries.
	maxRetryWait time.Duration
}

// defaultTiming is the timing of decision 0010.
var defaultTiming = timing{
	requestTimeout: 10 * time.Second,
	firstRetryWait: time.Second,
	maxRetryWait:   time.Minute,
}

// Notifier sends every change as a webhook to every endpoint (decision
// 0010). Notify queues a change and returns at once; one worker per endpoint
// delivers its queue in order; Wait waits for every queue before the
// execution ends.
//
// This type was written by an AI agent (Claude).
type Notifier struct {
	// builder turns changes into webhooks.
	builder builder
	// queues are the queues of the endpoints, in the order of the
	// configuration.
	queues []*endpointQueue
	// retries is how many times a failed attempt is retried (REQ-082).
	retries int
	// httpClient sends the webhooks, through a transport wrapped with
	// otelhttp, without following redirections.
	httpClient *http.Client
	// timing holds the waits of decision 0010.
	timing timing
	// sleep waits for the given time, or until the context ends. Tests
	// replace it to check the waits without waiting.
	sleep func(ctx context.Context, wait time.Duration) error
	// abort ends the deliveries still running when Wait gives up.
	abort context.Context
	// cancelAbort cancels abort.
	cancelAbort context.CancelFunc
	// workers counts the workers still running.
	workers sync.WaitGroup
	// start starts the workers once, on the first Notify or Wait.
	start sync.Once
}

// The notifiers implement the port of the domain.
var (
	_ domain.ChangeNotifier = (*Notifier)(nil)
	_ domain.ChangeNotifier = (*DryRunNotifier)(nil)
)

// NewNotifier returns the notifier of the webhooks of the configuration.
// The credentials of the API are only used to remove the password from the
// errors that webhooks carry (REQ-007).
//
// This function was written by an AI agent (Claude).
func NewNotifier(webhooks domain.Webhooks, credentials *domain.Credentials) *Notifier {
	return newNotifier(webhooks, credentials, defaultTiming)
}

// newNotifier returns a notifier with the given timing.
//
// This function was written by an AI agent (Claude).
func newNotifier(webhooks domain.Webhooks, credentials *domain.Credentials, waits timing) *Notifier {
	queues := make([]*endpointQueue, 0, len(webhooks.Endpoints))
	for _, endpoint := range webhooks.Endpoints {
		queues = append(queues, newEndpointQueue(endpoint))
	}
	abort, cancel := context.WithCancel(context.Background())
	transport := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxIdleConns:        len(queues) + 1,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: waits.requestTimeout,
	}
	return &Notifier{
		builder: newBuilder(webhooks, credentials),
		queues:  queues,
		retries: webhooks.Retries,
		httpClient: &http.Client{
			Transport: otelhttp.NewTransport(transport),
			Timeout:   waits.requestTimeout,
			// A redirection is a failed attempt: a webhook is never sent
			// somewhere the configuration does not name (decision 0010).
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		timing:      waits,
		sleep:       sleepContext,
		abort:       abort,
		cancelAbort: cancel,
	}
}

// startWorkers starts one worker per endpoint, once. They are started on
// the first use, so that the tests can replace the waits before.
//
// This function was written by an AI agent (Claude).
func (n *Notifier) startWorkers() {
	n.start.Do(func() {
		for _, queue := range n.queues {
			n.workers.Add(1)
			go n.work(queue)
		}
	})
}

// work delivers the webhooks of a queue, one after another, until the
// queue is closed and empty.
//
// This function was written by an AI agent (Claude).
func (n *Notifier) work(queue *endpointQueue) {
	defer n.workers.Done()
	for item, ok := queue.pop(); ok; item, ok = queue.pop() {
		n.deliver(item.ctx, queue.endpoint, item)
	}
}

// Notify queues the webhook of a change for every endpoint and returns at
// once. A failure is only sent with notify_failed_executions (REQ-081); a
// change notified after Wait is dropped.
//
// This function was written by an AI agent (Claude).
func (n *Notifier) Notify(ctx context.Context, change domain.Change) {
	log := logger.FromContext(ctx).With(logKeyOperation, "Notifier.Notify", logKeyEvent, string(change.Event))
	if !n.builder.sends(change) {
		log.DebugContext(ctx, "failure webhook is not sent without notify_failed_executions")
		return
	}
	n.startWorkers()
	webhook := n.builder.build(change)
	item := queued{ctx: context.WithoutCancel(ctx), webhook: webhook, body: encode(webhook)}
	log = log.With(logKeyWebhookID, webhook.ID)
	for _, queue := range n.queues {
		if !queue.push(item) {
			log.DebugContext(ctx, "webhook is notified after the end of the execution and is not sent", logKeyEndpoint, queue.endpoint.Name)
			continue
		}
		log.DebugContext(ctx, "webhook has been queued", logKeyEndpoint, queue.endpoint.Name)
	}
}

// Wait closes the queues and waits until every webhook in them has been
// delivered or has used up its retries. When the context ends first, the
// deliveries still running are stopped, and the webhooks left are dropped.
//
// This function was written by an AI agent (Claude).
func (n *Notifier) Wait(ctx context.Context) error {
	ctx, span, log := startSpan(ctx, "Notifier.Wait", attribute.Int(attributeEndpoints, len(n.queues)))
	defer span.End()
	n.startWorkers()
	for _, queue := range n.queues {
		queue.close()
	}
	done := make(chan struct{})
	go func() {
		n.workers.Wait()
		close(done)
	}()
	select {
	case <-done:
		log.DebugContext(ctx, "webhooks have been delivered")
		return nil
	case <-ctx.Done():
		n.cancelAbort()
		<-done
		failSpan(ctx, span, log, "webhooks cannot be delivered before the execution ends", ctx.Err())
		return ctx.Err()
	}
}

// deliver delivers a webhook to an endpoint (decision 0010): a failed
// attempt is retried as many times as the configuration says, waiting
// timing.firstRetryWait before the first retry and twice as long before
// each following one, up to timing.maxRetryWait. A webhook that uses up its
// retries is logged and dropped (REQ-082).
//
// This function was written by an AI agent (Claude).
func (n *Notifier) deliver(ctx context.Context, endpoint domain.WebhookEndpoint, item queued) {
	// The delivery keeps the trace and the logger of the change, but ends
	// when Wait gives up.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(n.abort, cancel)()

	ctx, span, log := startSpan(ctx, "Notifier.deliver",
		attribute.String(attributeEndpoint, endpoint.Name),
		attribute.String(attributeEvent, item.webhook.Event),
		attribute.String(attributeID, item.webhook.ID))
	defer span.End()
	log = log.With(logKeyEndpoint, endpoint.Name, logKeyEvent, item.webhook.Event, logKeyWebhookID, item.webhook.ID)

	wait := n.timing.firstRetryWait
	for attempt := 1; ; attempt++ {
		err := n.post(ctx, endpoint, item.body)
		if err == nil {
			span.SetAttributes(attribute.Int(attributeAttempts, attempt))
			log.DebugContext(ctx, "webhook has been delivered")
			return
		}
		if attempt > n.retries || ctx.Err() != nil {
			span.SetAttributes(attribute.Int(attributeAttempts, attempt))
			failSpan(ctx, span, log, "webhook cannot be delivered", err)
			return
		}
		log.DebugContext(ctx, "webhook delivery failed, retrying", logKeyAttempt, attempt, logKeyWait, wait, logKeyError, err)
		if err := n.sleep(ctx, wait); err != nil {
			span.SetAttributes(attribute.Int(attributeAttempts, attempt))
			failSpan(ctx, span, log, "webhook cannot be delivered", err)
			return
		}
		wait = min(2*wait, n.timing.maxRetryWait)
	}
}

// post makes one attempt to deliver a webhook: a POST with its JSON body.
// Only a 2xx answer is a success.
//
// This function was written by an AI agent (Claude).
func (n *Notifier) post(ctx context.Context, endpoint domain.WebhookEndpoint, body []byte) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.URL, bytes.NewReader(body))
	if err != nil {
		return requestError(endpoint, err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := n.httpClient.Do(request)
	if err != nil {
		return requestError(endpoint, err)
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maxDrainedBody))
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("%w: the endpoint answered %d", ErrDeliveryFailed, response.StatusCode)
	}
	return nil
}

// requestError returns the error of a request that got no answer without
// the URL of the endpoint, which often carries a token (decision 0010):
// net/http puts the URL in its errors.
//
// This function was written by an AI agent (Claude).
func requestError(endpoint domain.WebhookEndpoint, err error) error {
	var urlError *url.Error
	what := "no answer"
	if errors.As(err, &urlError) {
		if urlError.Timeout() {
			what = "no answer in time"
		}
		err = urlError.Err
	}
	text := strings.ReplaceAll(err.Error(), endpoint.URL, "endpoint "+endpoint.Name)
	return fmt.Errorf("%w: %s: %s", ErrDeliveryFailed, what, text)
}

// sleepContext waits for the given time, or until the context ends.
//
// This function was written by an AI agent (Claude).
func sleepContext(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
