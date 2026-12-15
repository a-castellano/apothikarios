//go:build integration_tests || unit_tests || aptly_tests || aptly_unit_tests

package aptly

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestNewClientRejects checks that an API configuration that gives neither
// a URL nor a socket, both, or a URL that is not http:// or https:// with a
// host, gives no client.
//
// This test was written by an AI agent (Claude).
func TestNewClientRejects(t *testing.T) {
	for name, api := range map[string]domain.API{
		"nothing":   {},
		"both":      {URL: "http://aptly:8081", Socket: "/run/aptly.sock"},
		"ftp":       {URL: "ftp://aptly"},
		"no host":   {URL: "http://"},
		"bad URL":   {URL: "http://[::1"},
		"no scheme": {URL: "aptly:8081"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewClient(api); !errors.Is(err, ErrInvalidAPI) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

// TestNewClient checks the base URL of a client, without the trailing
// slash of the configuration, and that each client has its own upload
// directory.
//
// This test was written by an AI agent (Claude).
func TestNewClient(t *testing.T) {
	first, err := NewClient(domain.API{URL: "https://aptly.example.org/"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewClient(domain.API{URL: "http://aptly:8081"})
	if err != nil {
		t.Fatal(err)
	}
	if first.baseURL != "https://aptly.example.org" || second.baseURL != "http://aptly:8081" {
		t.Fatalf("got %q and %q", first.baseURL, second.baseURL)
	}
	pattern := regexp.MustCompile(`^apothikarios-[0-9a-f]{16}$`)
	if !pattern.MatchString(first.uploadDirectory) || first.uploadDirectory == second.uploadDirectory {
		t.Fatalf("got %q and %q", first.uploadDirectory, second.uploadDirectory)
	}
}

// TestSocket checks that a client configured with a Unix socket sends its
// requests through it.
//
// This test was written by an AI agent (Claude).
func TestSocket(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "aptly.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	host := ""
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host = r.Host
		answer(w, http.StatusOK, `{"Version":"1.6.3\n"}`)
	}))
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)

	client, err := NewClient(domain.API{Socket: socket})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.CheckVersion(t.Context()); err != nil || host != "aptly" {
		t.Fatalf("got %v, host %q", err, host)
	}
}

// TestSleepContext checks the real wait: it ends after its time, or as
// soon as the context ends.
//
// This test was written by an AI agent (Claude).
func TestSleepContext(t *testing.T) {
	if err := sleepContext(t.Context(), time.Millisecond); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	start := time.Now()
	if err := sleepContext(ctx, time.Hour); !errors.Is(err, context.Canceled) || time.Since(start) > time.Second {
		t.Fatalf("got %v", err)
	}
}
