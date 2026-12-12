//go:build integration_tests || unit_tests || aptly_tests || aptly_unit_tests

package aptly

import (
	"net/http"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestSpanConventions checks the tracing conventions of the project on the
// operations of the client: one span each, from the tracer of the package,
// named after the operation, with the operation attribute equal to the span
// name and the attributes of the operation; a failure has the error status
// and the error event recorded once, in the span of the operation, while
// the HTTP spans under it record no event.
//
// This test was written by an AI agent (Claude).
func TestSpanConventions(t *testing.T) {
	recorder := recordSpans(t)
	fake := &fakeAptly{
		routes: map[string]reply{"GET /api/version": {http.StatusOK, `{"Version":"1.6.3\n"}`}},
		finish: func(id int) (taskState, string) {
			if id == 1 {
				return taskFailed, "Task failed with error: local repo has snapshots"
			}
			return taskSucceeded, ""
		},
	}
	server := newTestServer(t, fake.handle)
	client, _ := testClient(t, server, nil)
	ctx := t.Context()
	publication := domain.Publication{Prefix: "debian", Distribution: "bookworm"}

	_ = client.CheckVersion(ctx)
	_ = client.DeleteLocalRepo(ctx, "tools")
	_ = client.CreateMirror(ctx, sampleMirror)
	_ = client.RemovePackages(ctx, "tools", []string{"Pamd64 a 1 x"})
	_ = client.CreatePublication(ctx, publication, nil, map[string]string{"main": "debian-1"})
	_ = client.AddVerificationKey(ctx, domain.VerificationKey{Name: "test", ArmoredKey: "key"})
	_ = client.CreateSnapshot(ctx, domain.ResourceRef{Kind: domain.KindMirror, Name: "debian"}, "debian-1")

	type expected struct {
		name   string
		failed bool
		extra  map[attribute.Key]attribute.Value
	}
	wants := []expected{
		{"Client.CheckVersion", false, map[attribute.Key]attribute.Value{attributeVersion: attribute.StringValue("1.6.3")}},
		{"Client.DeleteLocalRepo", true, map[attribute.Key]attribute.Value{attributeLocalRepo: attribute.StringValue("tools")}},
		{"Client.CreateMirror", false, map[attribute.Key]attribute.Value{attributeMirror: attribute.StringValue("debian")}},
		{"Client.RemovePackages", false, map[attribute.Key]attribute.Value{attributeLocalRepo: attribute.StringValue("tools"), attributeCount: attribute.IntValue(1)}},
		{"Client.CreatePublication", false, map[attribute.Key]attribute.Value{
			attributePublicationPrefix: attribute.StringValue("debian"), attributePublicationDistribution: attribute.StringValue("bookworm")}},
		{"Client.AddVerificationKey", false, map[attribute.Key]attribute.Value{attributeVerificationKey: attribute.StringValue("test")}},
		{"Client.CreateSnapshot", false, map[attribute.Key]attribute.Value{attributeSnapshot: attribute.StringValue("debian-1")}},
	}
	var operations []trace.SpanContext
	index := 0
	for _, span := range recorder.Ended() {
		if span.InstrumentationScope().Name != tracerName {
			if len(span.Events()) != 0 || span.SpanKind() != trace.SpanKindClient {
				t.Fatalf("HTTP span %s: kind %v, events %v", span.Name(), span.SpanKind(), span.Events())
			}
			continue
		}
		if index == len(wants) {
			t.Fatalf("unexpected span %s", span.Name())
		}
		want := wants[index]
		index++
		operations = append(operations, span.SpanContext())
		values := spanAttributes(span)
		if span.Name() != want.name || values[attributeOperation].AsString() != want.name || span.SpanKind() != trace.SpanKindInternal {
			t.Fatalf("span %s: attributes %v, kind %v", span.Name(), values, span.SpanKind())
		}
		for key, value := range want.extra {
			if values[key] != value {
				t.Fatalf("span %s: %s is %v, want %v", want.name, key, values[key].Emit(), value.Emit())
			}
		}
		failed := span.Status().Code == codes.Error
		if failed != want.failed || (failed && len(span.Events()) != 1) || (!failed && len(span.Events()) != 0) {
			t.Fatalf("span %s: status %v, %d events", want.name, span.Status(), len(span.Events()))
		}
		if failed && (span.Status().Description != "local repo cannot be deleted" || span.Events()[0].Name != "exception") {
			t.Fatalf("span %s: status %v, event %s", want.name, span.Status(), span.Events()[0].Name)
		}
	}
	if index != len(wants) {
		t.Fatalf("got %d spans of operations, want %d", index, len(wants))
	}
	for _, span := range recorder.Ended() {
		if span.InstrumentationScope().Name != tracerName && !isParent(operations, span.Parent()) {
			t.Fatalf("HTTP span %s is not under an operation", span.Name())
		}
	}
}

// isParent says whether a span context is among the given ones.
//
// This function was written by an AI agent (Claude).
func isParent(operations []trace.SpanContext, parent trace.SpanContext) bool {
	for _, operation := range operations {
		if operation.SpanID() == parent.SpanID() {
			return true
		}
	}
	return false
}

// TestLogConventions checks the logs of an operation: every record carries
// the operation, which is the name of its span; a failure is logged once at
// the Error level, with the description of the span status as its message
// and the error under the error key; an operation that changes aptly logs
// its outcome at the Info level and one that only reads it at the Debug
// level.
//
// This test was written by an AI agent (Claude).
func TestLogConventions(t *testing.T) {
	ctx, logs := captureLogs(t)
	fake := &fakeAptly{
		routes: map[string]reply{"GET /api/repos": {http.StatusOK, `[]`}, "POST /api/repos": {http.StatusBadRequest, `{"error":"local repo exists"}`}},
		finish: func(int) (taskState, string) { return taskSucceeded, "" },
	}
	server := newTestServer(t, fake.handle)
	client, _ := testClient(t, server, nil)
	_, _ = client.ListLocalRepos(ctx)
	_ = client.CreateLocalRepo(ctx, domain.LocalRepo{Name: "tools"})
	_ = client.DeleteLocalRepo(ctx, "tools")

	type expected struct {
		level, operation, message string
	}
	wants := map[expected]bool{
		{"DEBUG", "Client.ListLocalRepos", "local repos have been listed"}:  false,
		{"ERROR", "Client.CreateLocalRepo", "local repo cannot be created"}: false,
		{"DEBUG", "Client.DeleteLocalRepo", "aptly task has started"}:       false,
		{"INFO", "Client.DeleteLocalRepo", "local repo has been deleted"}:   false,
	}
	for _, record := range logRecords(t, logs) {
		operation, _ := record["operation"].(string)
		if operation == "" {
			t.Fatalf("record without operation: %v", record)
		}
		key := expected{record["level"].(string), operation, record["msg"].(string)}
		if _, ok := wants[key]; ok {
			wants[key] = true
		}
		if record["level"] == "ERROR" && record["error"] != "aptly refused or failed the operation: POST /repos answered 400: local repo exists" {
			t.Fatalf("error record %v", record)
		}
	}
	for want, found := range wants {
		if !found {
			t.Fatalf("no record %+v in %s", want, logs)
		}
	}
}
