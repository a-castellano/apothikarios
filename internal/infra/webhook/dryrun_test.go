//go:build integration_tests || unit_tests || webhook_tests || webhook_unit_tests

package webhook

import (
	"errors"
	"strings"
	"testing"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestDryRun checks that a dry run sends no request, and that it reports
// the webhooks it would send, in order, following
// notify_failed_executions, as the notifier would.
//
// This test was written by an AI agent (Claude).
func TestDryRun(t *testing.T) {
	ctx, logs := captureLogs(t)
	endpoint := newTestEndpoint(t, nil)
	failed := change("broken")
	failed.Err = errors.New("aptly refused the operation")
	notifier := NewDryRunNotifier(domain.Webhooks{Endpoints: []domain.WebhookEndpoint{endpointOf("ops", endpoint), endpointOf("chat", endpoint)}}, nil)
	notifier.Notify(ctx, change("first"))
	notifier.Notify(ctx, failed)
	notifier.Notify(ctx, change("second"))
	if err := notifier.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if endpoint.count() != 0 {
		t.Fatalf("the dry run sent %d requests", endpoint.count())
	}
	webhooks := notifier.Webhooks()
	if len(webhooks) != 2 || webhooks[0].Resource.Name != "first" || webhooks[1].Resource.Name != "second" || webhooks[0].ID == webhooks[1].ID {
		t.Fatalf("webhooks %+v", webhooks)
	}
	reported := 0
	for _, record := range logRecords(t, logs) {
		if record["msg"] == "dry run would send a webhook" {
			reported++
			if record["level"] != "DEBUG" || record["event"] != "mirror.updated" || record["endpoints"] != float64(2) || record["operation"] != "DryRunNotifier.Notify" {
				t.Fatalf("record %v", record)
			}
		}
	}
	if reported != 2 || strings.Contains(logs.String(), endpoint.server.URL) {
		t.Fatalf("logs %s", logs)
	}
}

// TestDryRunWithoutEndpoints checks that a dry run without endpoints would
// send no webhook.
//
// This test was written by an AI agent (Claude).
func TestDryRunWithoutEndpoints(t *testing.T) {
	notifier := NewDryRunNotifier(domain.Webhooks{NotifyFailedExecutions: true}, nil)
	notifier.Notify(t.Context(), change("first"))
	if webhooks := notifier.Webhooks(); len(webhooks) != 0 {
		t.Fatalf("webhooks %+v", webhooks)
	}
}
