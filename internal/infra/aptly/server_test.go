//go:build integration_tests || unit_tests || aptly_tests || aptly_unit_tests

package aptly

import (
	"errors"
	"net/http"
	"testing"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestCheckVersion checks that aptly is asked for its version with GET
// /api/version, that a version older than 1.6.3, or one that cannot be read,
// is refused, and that 1.6.3 and newer versions are accepted.
//
// This test was written by an AI agent (Claude).
func TestCheckVersion(t *testing.T) {
	cases := []struct {
		version string
		want    error
	}{
		{"1.6.3\n", nil},
		{"1.6.3+ds1-2", nil},
		{"1.6.4", nil},
		{"1.7.0", nil},
		{"2.0.0", nil},
		{"1.6.2", domain.ErrUnsupportedAptlyVersion},
		{"1.5.9", domain.ErrUnsupportedAptlyVersion},
		{"0.9.7", domain.ErrUnsupportedAptlyVersion},
		{"", domain.ErrUnsupportedAptlyVersion},
		{"dev", domain.ErrUnsupportedAptlyVersion},
		{"1.6", domain.ErrUnsupportedAptlyVersion},
		{"99999999999999999999.0.0", domain.ErrUnsupportedAptlyVersion},
	}
	for _, c := range cases {
		t.Run(c.version, func(t *testing.T) {
			fake := &fakeAptly{routes: map[string]reply{"GET /api/version": {http.StatusOK, `{"Version":"` + jsonEscape(c.version) + `"}`}}}
			server := newTestServer(t, fake.handle)
			client, _ := testClient(t, server, nil)
			err := client.CheckVersion(t.Context())
			if (c.want == nil && err != nil) || (c.want != nil && !errors.Is(err, c.want)) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
			if calls := server.apiCalls(); len(calls) != 1 || calls[0].method != http.MethodGet || calls[0].path != "/api/version" {
				t.Fatalf("calls %v", calls)
			}
		})
	}
}

// TestCheckVersionUnavailable checks that an aptly that does not answer is
// not available, rather than of an unsupported version.
//
// This test was written by an AI agent (Claude).
func TestCheckVersionUnavailable(t *testing.T) {
	fake := &fakeAptly{routes: map[string]reply{"GET /api/version": {http.StatusBadGateway, "bad gateway"}}}
	server := newTestServer(t, fake.handle)
	client, _ := testClient(t, server, nil)
	if err := client.CheckVersion(t.Context()); !errors.Is(err, domain.ErrAptlyUnavailable) || errors.Is(err, domain.ErrUnsupportedAptlyVersion) {
		t.Fatalf("got %v", err)
	}
}

// jsonEscape escapes the newline of a version for a JSON string.
//
// This function was written by an AI agent (Claude).
func jsonEscape(text string) string {
	if len(text) > 0 && text[len(text)-1] == '\n' {
		return text[:len(text)-1] + `\n`
	}
	return text
}
