//go:build integration_tests || aptly_tests || app_tests

package aptly

import (
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// integrationTiming is the timing of decision 0012 with a short interval
// between the questions about a task: the unit tests check the intervals,
// and most tasks of the integration tests end in less than a second.
var integrationTiming = func() timing {
	waits := defaultTiming
	waits.fastPollInterval = 250 * time.Millisecond
	return waits
}()

// NewIntegrationClient returns a client of the aptly API that asks for the
// state of a task every 250 milliseconds instead of every 10 seconds, for
// the integration tests of this and other packages. This file is only
// built with the tags of the integration tests, so the client is never in
// the program.
//
// This function was written by an AI agent (Claude).
func NewIntegrationClient(api domain.API) (*Client, error) {
	return newClient(api, integrationTiming)
}
