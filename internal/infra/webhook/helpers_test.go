//go:build integration_tests || unit_tests || webhook_tests || webhook_unit_tests

package webhook

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// testTiming is the timing of the unit tests: the waits of decision 0010,
// which the fake clock only records, and a short time for an answer, so
// that the timeout test is quick.
var testTiming = timing{
	requestTimeout: 300 * time.Millisecond,
	firstRetryWait: time.Second,
	maxRetryWait:   time.Minute,
}

// fakeClock replaces the waits of the notifier: it records each wait
// without waiting.
//
// This type was written by an AI agent (Claude).
type fakeClock struct {
	// mutex protects waits.
	mutex sync.Mutex
	// waits are the waits, in order.
	waits []time.Duration
}

// sleep records a wait, unless the context has ended.
//
// This function was written by an AI agent (Claude).
func (f *fakeClock) sleep(ctx context.Context, wait time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.waits = append(f.waits, wait)
	return nil
}

// recorded returns the waits recorded so far.
//
// This function was written by an AI agent (Claude).
func (f *fakeClock) recorded() []time.Duration {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return append([]time.Duration(nil), f.waits...)
}

// received is a request that a test endpoint received.
//
// This type was written by an AI agent (Claude).
type received struct {
	// method is the HTTP method.
	method string
	// contentType is the Content-Type header.
	contentType string
	// body is the body.
	body string
}

// testEndpoint is a test HTTP server that records every request and
// answers it with a handler.
//
// This type was written by an AI agent (Claude).
type testEndpoint struct {
	// server is the HTTP server.
	server *httptest.Server
	// mutex protects requests.
	mutex sync.Mutex
	// requests are the requests received, in order.
	requests []received
}

// newTestEndpoint starts a test endpoint until the test ends. A nil
// handler answers 204.
//
// This function was written by an AI agent (Claude).
func newTestEndpoint(t *testing.T, handler http.HandlerFunc) *testEndpoint {
	t.Helper()
	endpoint := &testEndpoint{}
	endpoint.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		endpoint.mutex.Lock()
		endpoint.requests = append(endpoint.requests, received{method: r.Method, contentType: r.Header.Get("Content-Type"), body: string(body)})
		endpoint.mutex.Unlock()
		if handler == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		handler(w, r)
	}))
	t.Cleanup(endpoint.server.Close)
	return endpoint
}

// bodies returns the bodies received so far, decoded.
//
// This function was written by an AI agent (Claude).
func (e *testEndpoint) bodies(t *testing.T) []Webhook {
	t.Helper()
	e.mutex.Lock()
	defer e.mutex.Unlock()
	webhooks := make([]Webhook, 0, len(e.requests))
	for _, r := range e.requests {
		var webhook Webhook
		if err := json.Unmarshal([]byte(r.body), &webhook); err != nil {
			t.Fatalf("decoding %q: %v", r.body, err)
		}
		webhooks = append(webhooks, webhook)
	}
	return webhooks
}

// count returns how many requests were received.
//
// This function was written by an AI agent (Claude).
func (e *testEndpoint) count() int {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	return len(e.requests)
}

// testNotifier returns a notifier of the endpoints with the test timing
// and a fake clock.
//
// This function was written by an AI agent (Claude).
func testNotifier(webhooks domain.Webhooks) (*Notifier, *fakeClock) {
	notifier := newNotifier(webhooks, nil, testTiming)
	clock := &fakeClock{}
	notifier.sleep = clock.sleep
	return notifier, clock
}

// endpointOf returns the endpoint of the configuration of a test server.
//
// This function was written by an AI agent (Claude).
func endpointOf(name string, server *testEndpoint) domain.WebhookEndpoint {
	return domain.WebhookEndpoint{Name: name, URL: server.server.URL + "/hooks/" + name + "-secret-token"}
}

// testLogger is a logger.Client over a slog.Logger, so that tests read
// what the notifier logs.
//
// This type was written by an AI agent (Claude).
type testLogger struct {
	*slog.Logger
}

// With returns a logger that adds the attributes to every record.
//
// This function was written by an AI agent (Claude).
func (l testLogger) With(args ...any) logger.Client {
	return testLogger{l.Logger.With(args...)}
}

// syncBuffer is a buffer that several goroutines write to.
//
// This type was written by an AI agent (Claude).
type syncBuffer struct {
	// mutex protects buffer.
	mutex sync.Mutex
	// buffer holds what was written.
	buffer bytes.Buffer
}

// Write appends to the buffer.
//
// This function was written by an AI agent (Claude).
func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.Write(p)
}

// String returns what was written.
//
// This function was written by an AI agent (Claude).
func (b *syncBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.String()
}

// captureLogs returns a context whose logger writes every record, from the
// Debug level, as JSON to the returned buffer.
//
// This function was written by an AI agent (Claude).
func captureLogs(t *testing.T) (context.Context, *syncBuffer) {
	t.Helper()
	buffer := &syncBuffer{}
	handler := slog.NewJSONHandler(buffer, &slog.HandlerOptions{Level: slog.LevelDebug})
	return logger.WithLogger(t.Context(), testLogger{slog.New(handler)}), buffer
}

// logRecords decodes the JSON records of a buffer.
//
// This function was written by an AI agent (Claude).
func logRecords(t *testing.T, buffer *syncBuffer) []map[string]any {
	t.Helper()
	var records []map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(buffer.String()), "\n") {
		if line == "" {
			continue
		}
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("decoding %q: %v", line, err)
		}
		records = append(records, record)
	}
	return records
}

// recordSpans makes the global tracer provider record the spans, until the
// test ends.
//
// This function was written by an AI agent (Claude).
func recordSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })
	return recorder
}

// spanAttributes returns the attributes of a span as a map.
//
// This function was written by an AI agent (Claude).
func spanAttributes(span sdktrace.ReadOnlySpan) map[attribute.Key]attribute.Value {
	values := make(map[attribute.Key]attribute.Value)
	for _, kv := range span.Attributes() {
		values[kv.Key] = kv.Value
	}
	return values
}

// change returns a successful change of a mirror update.
//
// This function was written by an AI agent (Claude).
func change(name string) domain.Change {
	return domain.Change{
		Event:    domain.EventMirrorUpdated,
		At:       time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC),
		Resource: domain.ResourceRef{Kind: domain.KindMirror, Name: name},
	}
}
