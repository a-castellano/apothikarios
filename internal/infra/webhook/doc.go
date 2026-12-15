// Package webhook builds and delivers the webhooks of decision 0010: it
// implements domain.ChangeNotifier.
//
// A Notifier turns each change into a webhook (newWebhook) and puts it into
// one queue per endpoint, so that the work on aptly never waits for a
// receiver. A worker per endpoint delivers its queue in order, retrying each
// failed attempt with a growing wait, and Wait waits for every queue before
// the execution ends. A DryRunNotifier sends nothing and keeps the webhooks
// it would send (REQ-103). Logs name each endpoint by its key in the
// configuration, never by its URL, and webhooks never carry the password of
// the API (REQ-007).
//
// This package documentation was written by an AI agent (Claude).
package webhook
