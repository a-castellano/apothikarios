//go:build integration_tests || unit_tests || state_tests || state_unit_tests

package state

import (
	"context"
	"os"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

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

// attributes returns the attributes of a span as a map.
//
// This function was written by an AI agent (Claude).
func attributes(span sdktrace.ReadOnlySpan) map[attribute.Key]attribute.Value {
	values := make(map[attribute.Key]attribute.Value)
	for _, kv := range span.Attributes() {
		values[kv.Key] = kv.Value
	}
	return values
}

// TestSpanConventions checks the tracing conventions of the project on
// every operation of the package: one span each, from the tracer of the
// package, named after the operation, with the operation attribute equal to
// the span name and the path of the file; a failure has the error status
// and the error event recorded once, and a lock held by another execution
// is not a failure of the span.
//
// This test was written by an AI agent (Claude).
func TestSpanConventions(t *testing.T) {
	recorder := recordSpans(t)
	ctx := context.Background()
	path := statePath(t)
	lockFile := LockPath(path)
	store, lock, other := NewStore(path), NewLock(lockFile), NewLock(lockFile)

	_, _ = store.LoadState(ctx)
	_ = store.SaveState(ctx, sampleState())
	_, _ = store.LoadState(ctx)
	_ = lock.Acquire(ctx)
	_ = other.Acquire(ctx)
	_, _ = other.Holder(ctx)
	_ = lock.Release(ctx)
	_ = lock.Release(ctx)
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _ = store.LoadState(ctx)

	type expected struct {
		name   string
		file   string
		failed bool
		extra  map[attribute.Key]attribute.Value
	}
	wants := []expected{
		{"Store.LoadState", path, false, map[attribute.Key]attribute.Value{attributeStateFound: attribute.BoolValue(false)}},
		{"Store.SaveState", path, false, map[attribute.Key]attribute.Value{attributeStateActions: attribute.IntValue(2)}},
		{"Store.LoadState", path, false, map[attribute.Key]attribute.Value{attributeStateFound: attribute.BoolValue(true), attributeStateActions: attribute.IntValue(2)}},
		{"Lock.Acquire", lockFile, false, map[attribute.Key]attribute.Value{attributeLockHeld: attribute.BoolValue(false)}},
		{"Lock.Acquire", lockFile, false, map[attribute.Key]attribute.Value{attributeLockHeld: attribute.BoolValue(true)}},
		{"Lock.Holder", lockFile, false, map[attribute.Key]attribute.Value{attributeLockHeld: attribute.BoolValue(true)}},
		{"Lock.Release", lockFile, false, nil},
		{"Lock.Release", lockFile, true, nil},
		{"Store.LoadState", path, true, nil},
	}
	spans := recorder.Ended()
	if len(spans) != len(wants) {
		t.Fatalf("got %d spans, want %d", len(spans), len(wants))
	}
	for i, want := range wants {
		span := spans[i]
		values := attributes(span)
		if span.Name() != want.name || span.InstrumentationScope().Name != tracerName {
			t.Fatalf("span %d: got %s from %s", i, span.Name(), span.InstrumentationScope().Name)
		}
		if values[attributeOperation].AsString() != want.name || values[attributeFilePath].AsString() != want.file {
			t.Fatalf("span %d (%s): attributes %v", i, want.name, values)
		}
		for key, value := range want.extra {
			if values[key] != value {
				t.Fatalf("span %d (%s): %s is %v, want %v", i, want.name, key, values[key].Emit(), value.Emit())
			}
		}
		failed := span.Status().Code == codes.Error
		if failed != want.failed || (failed && len(span.Events()) != 1) || (!failed && len(span.Events()) != 0) {
			t.Fatalf("span %d (%s): status %v, %d events", i, want.name, span.Status(), len(span.Events()))
		}
		if failed && (span.Status().Description == "" || span.Events()[0].Name != "exception") {
			t.Fatalf("span %d (%s): status %v, event %s", i, want.name, span.Status(), span.Events()[0].Name)
		}
	}
}
