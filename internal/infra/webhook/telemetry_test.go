//go:build integration_tests || unit_tests || webhook_tests || webhook_unit_tests

package webhook

import (
	"net/http"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestNoURLInLogs checks that no log record contains the URL of an
// endpoint, or its token, whatever happens to its deliveries: delivered,
// retried, redirected, refused, unreachable or behind an invalid URL.
//
// This test was written by an AI agent (Claude).
func TestNoURLInLogs(t *testing.T) {
	ctx, logs := captureLogs(t)
	good := newTestEndpoint(t, nil)
	refused := newTestEndpoint(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) })
	redirected := newTestEndpoint(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, good.server.URL, http.StatusFound) })
	gone := newTestEndpoint(t, nil)
	gone.server.Close()
	endpoints := []domain.WebhookEndpoint{
		endpointOf("good", good), endpointOf("refused", refused), endpointOf("redirected", redirected), endpointOf("gone", gone),
		{Name: "invalid", URL: "http://[::1/hooks/invalid-secret-token"},
	}
	notifier, _ := testNotifier(domain.Webhooks{Endpoints: endpoints, Retries: 1})
	notifier.Notify(ctx, change("debian"))
	if err := notifier.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	text := logs.String()
	for _, endpoint := range endpoints {
		if strings.Contains(text, endpoint.URL) || strings.Contains(text, endpoint.Name+"-secret-token") {
			t.Fatalf("the logs show the URL of %s: %s", endpoint.Name, text)
		}
		if !strings.Contains(text, `"endpoint":"`+endpoint.Name+`"`) {
			t.Fatalf("the logs do not name %s: %s", endpoint.Name, text)
		}
	}
	if strings.Count(text, "webhook cannot be delivered") != 4 {
		t.Fatalf("logs %s", text)
	}
}

// TestSpanConventions checks the spans of the deliveries: one span per
// webhook and endpoint, from the tracer of the package, with the operation,
// the endpoint by its key, the event, the id and the attempts; under it,
// the HTTP span of otelhttp of each attempt, of kind CLIENT. A delivery that
// fails records the error event once, in its own span, and the HTTP spans
// record none. Wait has a span of its own.
//
// This test was written by an AI agent (Claude).
func TestSpanConventions(t *testing.T) {
	recorder := recordSpans(t)
	good := newTestEndpoint(t, nil)
	bad := newTestEndpoint(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) })
	notifier, _ := testNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("good", good), endpointOf("bad", bad)}, Retries: 2})
	notifier.Notify(t.Context(), change("debian"))
	if err := notifier.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}

	deliveries := map[string]trace.SpanContext{}
	httpSpans := map[trace.SpanID]int{}
	waits := 0
	for _, span := range recorder.Ended() {
		values := spanAttributes(span)
		switch {
		case span.InstrumentationScope().Name != tracerName:
			if span.SpanKind() != trace.SpanKindClient || len(span.Events()) != 0 {
				t.Fatalf("HTTP span %s: kind %v, events %v", span.Name(), span.SpanKind(), span.Events())
			}
			httpSpans[span.Parent().SpanID()]++
		case span.Name() == "Notifier.Wait":
			waits++
			if values[attributeOperation].AsString() != "Notifier.Wait" || values[attributeEndpoints].AsInt64() != 2 {
				t.Fatalf("wait span: %v", values)
			}
		case span.Name() == "Notifier.deliver":
			name := values[attributeEndpoint].AsString()
			deliveries[name] = span.SpanContext()
			if values[attributeOperation].AsString() != "Notifier.deliver" || values[attributeEvent].AsString() != "mirror.updated" || values[attributeID].AsString() == "" {
				t.Fatalf("delivery span: %v", values)
			}
			failed := span.Status().Code == codes.Error
			if (name == "bad") != failed || (failed && (len(span.Events()) != 1 || span.Status().Description != "webhook cannot be delivered")) || (!failed && len(span.Events()) != 0) {
				t.Fatalf("delivery span %s: status %v, events %v", name, span.Status(), span.Events())
			}
			if attempts := map[string]int64{"good": 1, "bad": 3}[name]; values[attributeAttempts].AsInt64() != attempts {
				t.Fatalf("delivery span %s: %d attempts", name, values[attributeAttempts].AsInt64())
			}
		default:
			t.Fatalf("unexpected span %s", span.Name())
		}
	}
	if waits != 1 || len(deliveries) != 2 || httpSpans[deliveries["good"].SpanID()] != 1 || httpSpans[deliveries["bad"].SpanID()] != 3 {
		t.Fatalf("%d waits, deliveries %v, HTTP spans %v", waits, deliveries, httpSpans)
	}
}
