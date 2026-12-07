//go:build integration_tests || aptly_tests

package aptly

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// Environment variables with the addresses and credentials of the test
// environment, set by development/docker-compose.yml in the golang container
// and by the CI jobs.
const (
	envAptlyURL           = "APOTHIKARIOS_TEST_APTLY_URL"
	envAptlyProxyURL      = "APOTHIKARIOS_TEST_APTLY_PROXY_URL"
	envAptlyProxyUsername = "APOTHIKARIOS_TEST_APTLY_PROXY_USERNAME"
	envAptlyProxyPassword = "APOTHIKARIOS_TEST_APTLY_PROXY_PASSWORD"
	envAptlySocket        = "APOTHIKARIOS_TEST_APTLY_SOCKET"
	envTestRepositoryURL  = "APOTHIKARIOS_TEST_REPOSITORY_URL"
)

const (
	// expectedAptlyVersion is the only aptly version Apothikarios supports (REQ-003).
	expectedAptlyVersion = "1.6.3"
	// readyTimeout is how long the tests wait for a service that is still
	// starting, as the CI services may be.
	readyTimeout = 30 * time.Second
	// requestTimeout bounds every request of these tests.
	requestTimeout = 10 * time.Second
)

// requireEnv returns the value of the environment variable name, and fails
// the test when it is not set.
//
// This function was written by an AI agent (Claude).
func requireEnv(t *testing.T, name string) string {
	t.Helper()
	value := os.Getenv(name)
	if value == "" {
		t.Fatalf("%s is not set: run the integration tests in the development container or in the CI", name)
	}
	return value
}

// do sends a request with an optional JSON body and returns the status code
// and the body of the answer. prepare, when not nil, changes the request
// before it is sent.
//
// This function was written by an AI agent (Claude).
func do(ctx context.Context, client *http.Client, method, url string, body any, prepare func(*http.Request)) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if prepare != nil {
		prepare(request)
	}
	response, err := client.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(response.Body)
	return response.StatusCode, answer, err
}

// waitForAptlyVersion asks baseURL/api/version until it answers 200, or fails
// the test after readyTimeout, and returns the version without its trailing
// newline (aptly 1.6.3 answers "1.6.3\n").
//
// This function was written by an AI agent (Claude).
func waitForAptlyVersion(t *testing.T, client *http.Client, baseURL string, prepare func(*http.Request)) string {
	t.Helper()
	deadline := time.Now().Add(readyTimeout)
	for {
		status, body, err := do(t.Context(), client, http.MethodGet, baseURL+"/api/version", nil, prepare)
		if err == nil && status == http.StatusOK {
			var answer struct {
				Version string
			}
			if err := json.Unmarshal(body, &answer); err != nil {
				t.Fatalf("decoding the answer of /api/version %q: %v", body, err)
			}
			return strings.TrimSpace(answer.Version)
		}
		if time.Now().After(deadline) {
			t.Fatalf("aptly did not answer on %s/api/version: status %d, error %v, body %q", baseURL, status, err, body)
		}
		time.Sleep(time.Second)
	}
}

// TestAptlyVersion checks, from the Go container, that aptly answers on
// /api/version over TCP with the supported version.
//
// This test was written by an AI agent (Claude).
func TestAptlyVersion(t *testing.T) {
	baseURL := requireEnv(t, envAptlyURL)
	client := &http.Client{Timeout: requestTimeout}

	if version := waitForAptlyVersion(t, client, baseURL, nil); version != expectedAptlyVersion {
		t.Fatalf("aptly version: got %q, want %q", version, expectedAptlyVersion)
	}
}

// TestAptlyVersionThroughProxy checks /api/version through the proxy that
// asks for basic authentication: aptly answers with valid credentials, and
// the proxy answers 401 without credentials and with a wrong password.
//
// This test was written by an AI agent (Claude).
func TestAptlyVersionThroughProxy(t *testing.T) {
	baseURL := requireEnv(t, envAptlyProxyURL)
	username := requireEnv(t, envAptlyProxyUsername)
	password := requireEnv(t, envAptlyProxyPassword)
	client := &http.Client{Timeout: requestTimeout}

	withCredentials := func(request *http.Request) { request.SetBasicAuth(username, password) }
	if version := waitForAptlyVersion(t, client, baseURL, withCredentials); version != expectedAptlyVersion {
		t.Fatalf("aptly version through the proxy: got %q, want %q", version, expectedAptlyVersion)
	}

	cases := map[string]func(*http.Request){
		"without credentials": nil,
		"wrong password":      func(request *http.Request) { request.SetBasicAuth(username, password+"-wrong") },
	}
	for name, prepare := range cases {
		t.Run(name, func(t *testing.T) {
			status, body, err := do(t.Context(), client, http.MethodGet, baseURL+"/api/version", nil, prepare)
			if err != nil {
				t.Fatalf("request through the proxy: %v", err)
			}
			if status != http.StatusUnauthorized {
				t.Fatalf("status: got %d, want %d (body %q)", status, http.StatusUnauthorized, body)
			}
		})
	}
}

// TestAptlyVersionThroughSocket checks that aptly answers on /api/version
// through a Unix socket. The socket cannot be shared between containers, so
// it is only checked in a CI job of its own, which runs aptly and this test
// in the same container and sets the socket path; elsewhere it is skipped.
//
// This test was written by an AI agent (Claude).
func TestAptlyVersionThroughSocket(t *testing.T) {
	socket := os.Getenv(envAptlySocket)
	if socket == "" {
		t.Skipf("%s is not set: the socket is only checked in its own CI job", envAptlySocket)
	}
	client := &http.Client{
		Timeout: requestTimeout,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var dialer net.Dialer
				return dialer.DialContext(ctx, "unix", socket)
			},
		},
	}

	// The host is ignored: every connection goes to the socket.
	if version := waitForAptlyVersion(t, client, "http://aptly", nil); version != expectedAptlyVersion {
		t.Fatalf("aptly version through the socket: got %q, want %q", version, expectedAptlyVersion)
	}
}

// TestTestRepositoryReachableFromAptly checks that aptly reaches the test
// repository: it creates a mirror of it, which makes aptly download its
// Release file, and deletes the mirror afterwards. Signatures are ignored so
// that the test adds no key to aptly's trustedkeys.gpg, which other tests
// expect empty (REQ-023).
//
// This test was written by an AI agent (Claude).
func TestTestRepositoryReachableFromAptly(t *testing.T) {
	baseURL := requireEnv(t, envAptlyURL)
	repositoryURL := requireEnv(t, envTestRepositoryURL)
	client := &http.Client{Timeout: requestTimeout}
	waitForAptlyVersion(t, client, baseURL, nil)

	name := fmt.Sprintf("environment-check-%d", time.Now().UnixNano())
	mirror := map[string]any{
		"Name":             name,
		"ArchiveURL":       repositoryURL,
		"Distribution":     "stable",
		"Components":       []string{"main", "extra"},
		"IgnoreSignatures": true,
	}

	// The test repository may still be starting, as in the CI.
	deadline := time.Now().Add(readyTimeout)
	for {
		status, body, err := do(t.Context(), client, http.MethodPost, baseURL+"/api/mirrors", mirror, nil)
		if err == nil && status == http.StatusCreated {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("creating a mirror of %s: status %d, error %v, body %q", repositoryURL, status, err, body)
		}
		time.Sleep(time.Second)
	}

	t.Cleanup(func() {
		status, body, err := do(context.WithoutCancel(t.Context()), client, http.MethodDelete, baseURL+"/api/mirrors/"+name, nil, nil)
		if err != nil || status != http.StatusNoContent {
			t.Errorf("deleting mirror %s: status %d, error %v, body %q", name, status, err, body)
		}
	})
}
