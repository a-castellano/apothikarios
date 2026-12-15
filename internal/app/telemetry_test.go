//go:build integration_tests || unit_tests || app_tests || app_unit_tests

package app

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/domain"
)

var (
	// spanName matches the name of a span of the package: Type.Method.
	spanName = regexp.MustCompile(`^(App|execution)\.[A-Za-z]+$`)
	// logKey matches a log attribute key: camelCase, starting in lowercase.
	logKey = regexp.MustCompile(`^[a-z][A-Za-z0-9]*$`)
)

// TestSpanConventions runs a state maintain whose mirror creation aptly
// refuses, and inspects a mirror that aptly does not have, and checks the
// telemetry conventions on what they emit. Every span of the package is
// internal, named Type.Method, and carries an operation attribute equal to
// its name. The span of a failed port call only sets the error status,
// since the port recorded the error event, while the span of an error the
// use case originates records it. Every log record has a static message
// that starts in lowercase and does not end with a period, camelCase keys,
// and an operation that names a span; an error record carries the error
// and its message is the status description of a failed span of its
// operation. The records of the spans of other packages, such as the
// domain, are checked by the tests of those packages.
//
// This test was written by an AI agent (Claude).
func TestSpanConventions(t *testing.T) {
	recorder := recordSpans(t)
	ctx, logs := captureLogs(t)

	configuration := testConfiguration()
	h := newHarness(t, configuration)
	h.maintaining(domain.State{})
	f := newFakeAptly()
	h.serve(f)
	h.keys.EXPECT().AddVerificationKey(gomock.Any(), gomock.Any()).Return(nil)
	h.localRepos.EXPECT().CreateLocalRepo(gomock.Any(), gomock.Any()).DoAndReturn(func(context.Context, domain.LocalRepo) error {
		f.localRepos = append(f.localRepos, domain.AptlyLocalRepo{Name: "internal"})
		return nil
	})
	h.mirrors.EXPECT().CreateMirror(gomock.Any(), gomock.Any()).Return(errRefused)
	if result, err := h.app().MaintainState(ctx, false); err != nil || !result.Failed() {
		t.Fatalf("maintaining the state: %v, %+v", err, result)
	}

	reading := newHarness(t, configuration)
	reading.inspecting(newFakeAptly())
	if _, err := reading.app().InspectMirror(ctx, "absent"); !errors.Is(err, ErrResourceNotFound) {
		t.Fatalf("inspecting an absent mirror: %v", err)
	}

	failed := make(map[string][]string)
	byName := make(map[string][]sdktrace.ReadOnlySpan)
	foreign := make(map[string]bool)
	for _, span := range recorder.Ended() {
		if span.InstrumentationScope().Name != tracerName {
			foreign[span.Name()] = true
			continue
		}
		values := spanAttributes(span)
		if !spanName.MatchString(span.Name()) || values[attributeOperation].AsString() != span.Name() || span.SpanKind() != trace.SpanKindInternal {
			t.Errorf("span %s: attributes %v, kind %v", span.Name(), values, span.SpanKind())
		}
		if span.Status().Code == codes.Error {
			failed[span.Name()] = append(failed[span.Name()], span.Status().Description)
		}
		byName[span.Name()] = append(byName[span.Name()], span)
	}

	var mirrorCreation sdktrace.ReadOnlySpan
	for _, span := range byName["execution.createResource"] {
		if spanAttributes(span)[attributeResourceKind] == attribute.StringValue(string(domain.KindMirror)) {
			mirrorCreation = span
		}
	}
	if mirrorCreation == nil || mirrorCreation.Status().Code != codes.Error || len(mirrorCreation.Events()) != 0 {
		t.Errorf("span of the refused mirror creation: %+v", mirrorCreation)
	}
	if spans := byName["App.MaintainState"]; len(spans) != 1 || spans[0].Status().Code != codes.Error || len(spans[0].Events()) != 0 {
		t.Errorf("span of state maintain: %+v", spans)
	}
	if spans := byName["App.InspectMirror"]; len(spans) != 1 || spans[0].Status().Code != codes.Error ||
		len(spans[0].Events()) != 1 || spans[0].Events()[0].Name != "exception" {
		t.Errorf("span of the inspection of an absent mirror: %+v", spans)
	}

	scanner := bufio.NewScanner(logs)
	records := 0
	for scanner.Scan() {
		records++
		var record map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			t.Fatalf("log record %s: %v", scanner.Text(), err)
		}
		if operation, _ := record[logKeyOperation].(string); foreign[operation] {
			// The domain checks the records of its own spans.
			continue
		}
		checkLogRecord(t, record, byName, failed)
	}
	if records == 0 {
		t.Fatal("no log record")
	}
}

// checkLogRecord checks one log record against the log conventions, given
// the spans of the run by name and the status descriptions of the failed
// ones.
//
// This function was written by an AI agent (Claude).
func checkLogRecord(t *testing.T, record map[string]any, spans map[string][]sdktrace.ReadOnlySpan, failed map[string][]string) {
	t.Helper()
	message, _ := record["msg"].(string)
	first, _, _ := strings.Cut(message, " ")
	if message == "" || strings.HasSuffix(message, ".") || (!unicode.IsLower(rune(message[0])) && strings.ToUpper(first) != first) {
		t.Errorf("log message %q", message)
	}
	for key := range record {
		if key != "time" && key != "level" && key != "msg" && !logKey.MatchString(key) {
			t.Errorf("log %q: key %q", message, key)
		}
	}
	operation, _ := record[logKeyOperation].(string)
	if !spanName.MatchString(operation) {
		t.Errorf("log %q: operation %q", message, operation)
	}
	if record["level"] != "ERROR" {
		return
	}
	if _, ok := record[logKeyError]; !ok {
		if _, ok := spans[operation]; !ok || len(failed[operation]) == 0 {
			t.Errorf("error log %q has no error and no failed span", message)
		}
	}
	if _, ok := spans[operation]; ok && !slices.Contains(failed[operation], message) {
		t.Errorf("error log %q: failed spans of %s are %v", message, operation, failed[operation])
	}
}
