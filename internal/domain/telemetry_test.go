//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// recordSpans installs a tracer provider that records every span until the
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

// TestSpanConventions checks the tracing conventions of the project on a
// failed merge plan: span names, the operation attribute equal to the span
// name, the tracer named after the package, and the error event recorded
// once, in the deepest span, with only the error status in its parent.
//
// This test was written by an AI agent (Claude).
func TestSpanConventions(t *testing.T) {
	recorder := recordSpans(t)
	merge := Merge{Name: "m", Sources: []MergeSource{{Origin: mirrorRef, Selection: SnapshotSelection{Mode: SelectList, List: []string{"missing"}}}}}
	if _, err := PlanMerge(context.Background(), merge, NewSnapshotIndex(nil)); err == nil {
		t.Fatal("expected an error")
	}

	spans := recorder.Ended()
	if len(spans) != 2 {
		t.Fatalf("got %d spans, want 2", len(spans))
	}
	events := map[string]int{}
	for _, span := range spans {
		if span.InstrumentationScope().Name != tracerName {
			t.Fatalf("span %q comes from tracer %q", span.Name(), span.InstrumentationScope().Name)
		}
		operation := ""
		for _, attribute := range span.Attributes() {
			if string(attribute.Key) == attributeOperation {
				operation = attribute.Value.AsString()
			}
		}
		if operation != span.Name() {
			t.Fatalf("span %q has operation %q", span.Name(), operation)
		}
		if span.Status().Code != codes.Error {
			t.Fatalf("span %q is not marked as failed", span.Name())
		}
		events[span.Name()] = len(span.Events())
	}
	if events["SelectSnapshots"] != 1 || events["PlanMerge"] != 0 {
		t.Fatalf("error events per span: %v", events)
	}
}
