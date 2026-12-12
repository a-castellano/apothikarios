//go:build integration_tests || unit_tests || systemd_tests || systemd_unit_tests

package systemd

import (
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestSpanConventions checks the spans of the operations of the manager:
// one span each, from the tracer of the package, named after the
// operation, with the operation, the directory of the units and whether
// they are user units, and the outcome of an update; a failure has the
// error status and the error event, once.
//
// This test was written by an AI agent (Claude).
func TestSpanConventions(t *testing.T) {
	recorder := recordSpans(t)
	ctx, logs := captureLogs(t)
	manager, runner := testManager(t, false)
	runner.outputs["loginctl show-user builder --property=Linger --value"] = "yes"
	daily := &domain.Schedule{Weekday: "*", Hour: "3", Minute: "0"}
	_ = manager.Install(ctx, settings("/etc/apothikarios/config.yaml", daily))
	_, _ = manager.Update(ctx, settings("/etc/apothikarios/config.yaml", &domain.Schedule{Weekday: "*", Hour: "4", Minute: "0"}))
	_, _ = manager.LingeringEnabled(ctx)
	_ = manager.Install(ctx, settings("/etc/apothikarios/config.yaml", nil))

	wants := []struct {
		name   string
		failed bool
		extra  map[attribute.Key]attribute.Value
	}{
		{"Manager.Install", false, nil},
		{"Manager.Update", false, map[attribute.Key]attribute.Value{attributeUpdate: attribute.StringValue("rewritten")}},
		{"Manager.LingeringEnabled", false, map[attribute.Key]attribute.Value{attributeLingering: attribute.BoolValue(true)}},
		{"Manager.Install", true, nil},
	}
	spans := recorder.Ended()
	if len(spans) != len(wants) {
		t.Fatalf("got %d spans, want %d", len(spans), len(wants))
	}
	for i, want := range wants {
		span := spans[i]
		values := spanAttributes(span)
		if span.Name() != want.name || span.InstrumentationScope().Name != tracerName || values[attributeOperation].AsString() != want.name ||
			values[attributeDirectory].AsString() != manager.directory || !values[attributeUserUnits].AsBool() {
			t.Fatalf("span %d: %s, %v", i, span.Name(), values)
		}
		for key, value := range want.extra {
			if values[key] != value {
				t.Fatalf("span %s: %s is %v", want.name, key, values[key].Emit())
			}
		}
		failed := span.Status().Code == codes.Error
		if failed != want.failed || (failed && (len(span.Events()) != 1 || span.Status().Description != "timer cannot be installed")) || (!failed && len(span.Events()) != 0) {
			t.Fatalf("span %s: status %v, events %v", want.name, span.Status(), span.Events())
		}
	}
	for _, message := range []string{`"msg":"timer has been installed"`, `"msg":"timer has been rewritten with the new execution_schedule"`,
		`"msg":"timer cannot be installed"`, `"operation":"Manager.Update"`} {
		if !strings.Contains(logs.String(), message) {
			t.Fatalf("no %s in %s", message, logs)
		}
	}
}
