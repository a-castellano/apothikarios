package domain

import (
	"log/slog"
	"strings"
)

// Configuration is the whole configuration file of decision 0002, as
// internal/infra/config turns it into the domain model once it has passed the
// schema.
//
// Resources come in the order of the file's keys sorted by name, so that the
// errors of the checks always come out in the same order.
//
// This type was written by an AI agent (Claude).
type Configuration struct {
	// API says how Apothikarios reaches aptly (REQ-017).
	API API
	// StateFile is the path of the state file, or empty for the default
	// location (REQ-036).
	StateFile string
	// ExecutionSchedule is how often Apothikarios is executed, or nil
	// (REQ-090).
	ExecutionSchedule *Schedule
	// Resources are the local repos, mirrors, merges and publications.
	Resources Resources
	// GPG are the signing keys and the verification keys (REQ-019 to
	// REQ-025).
	GPG GPG
	// Webhooks are the webhooks that receive every change (REQ-080).
	Webhooks Webhooks
}

// API says where the aptly API is served and how to authenticate to it
// (REQ-004 to REQ-007). Exactly one of URL and Socket is set.
//
// This type was written by an AI agent (Claude).
type API struct {
	// URL is the base URL of the aptly server, with http:// or https://.
	URL string
	// Socket is the path of the Unix socket of the aptly API.
	Socket string
	// Credentials are the credentials for basic authentication, or nil.
	Credentials *Credentials
}

// Credentials are the username and the password for basic authentication
// (REQ-006). They are never shown (REQ-007): logged as a whole, the password
// is masked.
//
// This type was written by an AI agent (Claude).
type Credentials struct {
	// Username is the user name.
	Username string
	// Password is the password, which is never logged nor shown.
	Password string
}

// LogValue logs the credentials with the password masked.
//
// This function was written by an AI agent (Claude).
func (c Credentials) LogValue() slog.Value {
	return slog.GroupValue(slog.String("username", c.Username), slog.String("password", "********"))
}

// Webhooks are the webhooks of the configuration (decision 0002).
//
// This type was written by an AI agent (Claude).
type Webhooks struct {
	// Endpoints are the endpoints that receive every change.
	Endpoints []WebhookEndpoint
	// Retries is how many times a failed delivery is retried (REQ-082).
	Retries int
	// NotifyFailedExecutions says whether a failed execution is sent too
	// (REQ-081).
	NotifyFailedExecutions bool
}

// WebhookEndpoint is an endpoint that receives the webhooks.
//
// This type was written by an AI agent (Claude).
type WebhookEndpoint struct {
	// Name is the name of the endpoint, used only in logs and messages.
	Name string
	// URL is where the webhooks are sent.
	URL string
	// Comment is free text that belongs only to Apothikarios (REQ-016).
	Comment string
}

// ConfigurationError reports a problem of the configuration as legible text
// (REQ-013): where it is, the resource and the property, and what it is.
//
// This type was written by an AI agent (Claude).
type ConfigurationError struct {
	// Resource is the resource where the problem is, or nil for a part of
	// the configuration outside the resources, such as execution_schedule.
	Resource *ResourceRef
	// Property is the path of the property inside the resource, or from the
	// top of the file when there is no resource, with the keys of the file
	// separated by dots and the positions of lists in brackets, counting
	// from 0: sources[1].mirror, components.main.promoted_from.
	Property string
	// Problem says what is wrong.
	Problem string
	// Err is the error that caused the problem, such as an
	// *InvalidScheduleError, or nil.
	Err error
}

// Error returns the message of the error: the resource, when there is one,
// the property, when there is one, and the problem. A problem of the whole
// resource, or of the whole file, has no property.
//
// This function was written by an AI agent (Claude). The case without a
// property was added by an AI agent (Claude) for the configuration
// infrastructure milestone.
func (e *ConfigurationError) Error() string {
	parts := make([]string, 0, 3)
	if e.Resource != nil {
		parts = append(parts, e.Resource.String())
	}
	if e.Property != "" {
		parts = append(parts, e.Property)
	}
	parts = append(parts, e.Problem)
	return strings.Join(parts, ": ")
}

// Unwrap returns the error that caused the problem, if any.
//
// This function was written by an AI agent (Claude).
func (e *ConfigurationError) Unwrap() error {
	return e.Err
}
