//go:build integration_tests || unit_tests || webhook_tests || webhook_unit_tests

package webhook

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestEveryEndpoint checks that every endpoint receives the same request.
//
// This test was written by an AI agent (Claude).
func TestEveryEndpoint(t *testing.T) {
	first, second := newTestEndpoint(t, nil), newTestEndpoint(t, nil)
	notifier, _ := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("ops", first), endpointOf("chat", second)}})
	notifier.Notify(t.Context(), change("debian"))
	if err := notifier.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	if first.count() != 1 || second.count() != 1 || first.requests[0].body != second.requests[0].body {
		t.Fatalf("got %+v and %+v", first.requests, second.requests)
	}
}

// TestRetriesKeepTheIdentifier checks that the retries of a delivery carry
// the same body, and so the same id, and that a delivery that succeeds on a
// retry is not retried again.
//
// This test was written by an AI agent (Claude).
func TestRetriesKeepTheIdentifier(t *testing.T) {
	var calls atomic.Int32
	endpoint := newTestEndpoint(t, func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	notifier, clock := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("ops", endpoint)}, Retries: 5})
	notifier.Notify(t.Context(), change("debian"))
	if err := notifier.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	bodies := endpoint.bodies(t)
	if len(bodies) != 3 || bodies[0].ID != bodies[1].ID || bodies[1].ID != bodies[2].ID || endpoint.requests[0].body != endpoint.requests[2].body {
		t.Fatalf("got %+v", endpoint.requests)
	}
	if !reflect.DeepEqual(clock.recorded(), []time.Duration{time.Second, 2 * time.Second}) {
		t.Fatalf("waits %v", clock.recorded())
	}
}

// TestRetryWaits checks that the waits between retries start at 1 second,
// double up to 60 seconds and stay there, and that a webhook that uses up
// its retries is logged and dropped, while the next one is still delivered.
//
// This test was written by an AI agent (Claude).
func TestRetryWaits(t *testing.T) {
	ctx, logs := captureLogs(t)
	endpoint := newTestEndpoint(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) })
	notifier, clock := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("ops", endpoint)}, Retries: 8})
	notifier.Notify(ctx, change("debian"))
	if err := notifier.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 32 * time.Second, time.Minute, time.Minute}
	if !reflect.DeepEqual(clock.recorded(), want) || endpoint.count() != 9 {
		t.Fatalf("waits %v, %d requests", clock.recorded(), endpoint.count())
	}
	warnings, failures := 0, 0
	for _, record := range logRecords(t, logs) {
		switch record["msg"] {
		case "webhook delivery failed, retrying":
			warnings++
		case "webhook cannot be delivered":
			failures++
			if record["level"] != "ERROR" || record["endpoint"] != "ops" || !strings.Contains(record["error"].(string), "answered 500") {
				t.Fatalf("record %v", record)
			}
		}
	}
	if warnings != 8 || failures != 1 {
		t.Fatalf("%d warnings, %d failures in %s", warnings, failures, logs)
	}
}

// TestFailedAttempts checks that a redirection, which is never followed, a
// timeout, a connection error and an answer other than 2xx are failed
// attempts, and that any 2xx answer is a success.
//
// This test was written by an AI agent (Claude).
func TestFailedAttempts(t *testing.T) {
	target := newTestEndpoint(t, nil)
	closed := newTestEndpoint(t, nil)
	closed.server.Close()
	cases := []struct {
		name      string
		handler   http.HandlerFunc
		url       func(*testEndpoint) string
		delivered bool
		text      string
	}{
		{"200", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }, nil, true, ""},
		{"202", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) }, nil, true, ""},
		{"redirection", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.server.URL, http.StatusFound) }, nil, false, "answered 302"},
		{"permanent redirection", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.server.URL, http.StatusPermanentRedirect)
		}, nil, false, "answered 308"},
		{"client error", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) }, nil, false, "answered 404"},
		{"server error", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }, nil, false, "answered 502"},
		{"not modified", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotModified) }, nil, false, "answered 304"},
		{"timeout", func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, nil, false, "no answer in time"},
		{"connection error", nil, func(*testEndpoint) string { return closed.server.URL + "/hooks/token" }, false, "no answer"},
		{"invalid URL", nil, func(*testEndpoint) string { return "http://[::1/hooks/token" }, false, "no answer"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx, logs := captureLogs(t)
			endpoint := newTestEndpoint(t, c.handler)
			configured := endpointOf("ops", endpoint)
			if c.url != nil {
				configured.URL = c.url(endpoint)
			}
			notifier, _ := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{configured}})
			notifier.Notify(ctx, change("debian"))
			if err := notifier.Wait(ctx); err != nil {
				t.Fatal(err)
			}
			failed := strings.Contains(logs.String(), "webhook cannot be delivered")
			if failed == c.delivered || (!c.delivered && !strings.Contains(logs.String(), c.text)) {
				t.Fatalf("logs %s", logs)
			}
		})
	}
	if target.count() != 0 {
		t.Fatalf("a redirection was followed: %d requests", target.count())
	}
}

// TestFailureWebhooks checks that the webhooks of failures, and
// execution.aborted when aptly is not available, are sent only with
// notify_failed_executions, while the other webhooks are always sent.
//
// This test was written by an AI agent (Claude).
func TestFailureWebhooks(t *testing.T) {
	failed := change("debian")
	failed.Err = errors.New("aptly refused the operation")
	aborted := domain.Change{Event: domain.EventExecutionAborted, Err: fmt.Errorf("%w: no answer", domain.ErrAptlyUnavailable)}
	for _, notify := range []bool{false, true} {
		t.Run(fmt.Sprint(notify), func(t *testing.T) {
			endpoint := newTestEndpoint(t, nil)
			notifier, _ := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("ops", endpoint)}, NotifyFailedExecutions: notify})
			notifier.Notify(t.Context(), change("debian"))
			notifier.Notify(t.Context(), failed)
			notifier.Notify(t.Context(), aborted)
			if err := notifier.Wait(t.Context()); err != nil {
				t.Fatal(err)
			}
			var events []string
			for _, webhook := range endpoint.bodies(t) {
				events = append(events, webhook.Event)
			}
			want := []string{"mirror.updated"}
			if notify {
				want = append(want, "mirror.update_failed", "execution.aborted")
			}
			if !reflect.DeepEqual(events, want) {
				t.Fatalf("events %v, want %v", events, want)
			}
		})
	}
}

// TestSlowEndpoint checks that a slow endpoint delays neither the other
// endpoints nor the work that queues webhooks, and that Wait waits for
// every delivery before it returns.
//
// This test was written by an AI agent (Claude).
func TestSlowEndpoint(t *testing.T) {
	release := make(chan struct{})
	slow := newTestEndpoint(t, func(w http.ResponseWriter, _ *http.Request) {
		<-release
		w.WriteHeader(http.StatusOK)
	})
	fast := newTestEndpoint(t, nil)
	notifier, _ := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("slow", slow), endpointOf("fast", fast)}})
	notifier.timing.requestTimeout = time.Minute
	notifier.httpClient.Timeout = time.Minute

	start := time.Now()
	for i := range 10 {
		notifier.Notify(t.Context(), change(fmt.Sprint("mirror-", i)))
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("queuing took %v", elapsed)
	}
	deadline := time.Now().Add(10 * time.Second)
	for fast.count() < 10 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if fast.count() != 10 {
		t.Fatalf("the fast endpoint received %d webhooks while the slow one waits", fast.count())
	}

	waited := make(chan error, 1)
	go func() { waited <- notifier.Wait(t.Context()) }()
	select {
	case err := <-waited:
		t.Fatalf("Wait returned before the slow endpoint answered: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	close(release)
	if err := <-waited; err != nil || slow.count() != 10 {
		t.Fatalf("got %v, %d webhooks", err, slow.count())
	}
}

// TestOrder checks that each endpoint receives its webhooks in the order of
// the changes, also when one of them needs retries.
//
// This test was written by an AI agent (Claude).
func TestOrder(t *testing.T) {
	var calls atomic.Int32
	endpoint := newTestEndpoint(t, func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) <= 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	notifier, _ := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("ops", endpoint)}, Retries: 3})
	var want []string
	for i := range 20 {
		name := fmt.Sprint("mirror-", i)
		want = append(want, name)
		notifier.Notify(t.Context(), change(name))
	}
	if err := notifier.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, webhook := range endpoint.bodies(t) {
		if len(got) == 0 || got[len(got)-1] != webhook.Resource.Name {
			got = append(got, webhook.Resource.Name)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("order %v", got)
	}
}

// TestWaitGivesUp checks that Wait stops the deliveries still running when
// its context ends, drops the webhooks left, and reports it.
//
// This test was written by an AI agent (Claude).
func TestWaitGivesUp(t *testing.T) {
	ctx, logs := captureLogs(t)
	endpoint := newTestEndpoint(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	notifier, _ := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("ops", endpoint)}, Retries: 3})
	notifier.httpClient.Timeout = time.Minute
	notifier.Notify(ctx, change("first"))
	notifier.Notify(ctx, change("second"))
	waitCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	if err := notifier.Wait(waitCtx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v", err)
	}
	if endpoint.count() != 1 || !strings.Contains(logs.String(), "webhooks cannot be delivered before the execution ends") {
		t.Fatalf("%d requests, logs %s", endpoint.count(), logs)
	}
}

// TestNotifyAfterWait checks that a change notified after Wait is not sent,
// and that a notifier without endpoints and without changes waits for
// nothing.
//
// This test was written by an AI agent (Claude).
func TestNotifyAfterWait(t *testing.T) {
	ctx, logs := captureLogs(t)
	endpoint := newTestEndpoint(t, nil)
	notifier, _ := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("ops", endpoint)}})
	if err := notifier.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	notifier.Notify(ctx, change("late"))
	if endpoint.count() != 0 || !strings.Contains(logs.String(), "webhook is notified after the end of the execution and is not sent") {
		t.Fatalf("%d requests, logs %s", endpoint.count(), logs)
	}
	if err := NewNotifier(domain.Webhooks{}, nil).Wait(ctx); err != nil {
		t.Fatal(err)
	}
}

// TestDefaultTiming checks the waits of decision 0010.
//
// This test was written by an AI agent (Claude).
func TestDefaultTiming(t *testing.T) {
	if defaultTiming != (timing{10 * time.Second, time.Second, time.Minute}) {
		t.Fatalf("got %+v", defaultTiming)
	}
	notifier := NewNotifier(domain.Webhooks{}, nil)
	if notifier.timing != defaultTiming || notifier.httpClient.Timeout != 10*time.Second {
		t.Fatalf("got %+v", notifier.timing)
	}
}

// TestSleepContext checks the real wait: it ends after its time, or as
// soon as the context ends.
//
// This test was written by an AI agent (Claude).
func TestSleepContext(t *testing.T) {
	if err := sleepContext(t.Context(), time.Millisecond); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := sleepContext(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

// TestWaitGivesUpBetweenRetries checks that Wait also stops a delivery that
// is waiting before its next retry.
//
// This test was written by an AI agent (Claude).
func TestWaitGivesUpBetweenRetries(t *testing.T) {
	ctx, logs := captureLogs(t)
	endpoint := newTestEndpoint(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) })
	notifier, _ := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("ops", endpoint)}, Retries: 3})
	notifier.sleep = sleepContext
	notifier.timing.firstRetryWait = time.Hour
	notifier.Notify(ctx, change("debian"))
	waitCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	if err := notifier.Wait(waitCtx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v", err)
	}
	if endpoint.count() != 1 || strings.Count(logs.String(), "webhook cannot be delivered\"") != 1 {
		t.Fatalf("%d requests, logs %s", endpoint.count(), logs)
	}
}
