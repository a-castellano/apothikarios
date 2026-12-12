//go:build integration_tests || unit_tests || aptly_tests || aptly_unit_tests

package aptly

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestClassification checks every case of the classification of answers
// of decision 0012: done, refused or failed by aptly, and aptly not
// available, telling an error from aptly, a JSON object, from an error page
// of a proxy.
//
// This test was written by an AI agent (Claude).
func TestClassification(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		want    error
		message string
	}{
		{"200", http.StatusOK, `[]`, nil, ""},
		{"201", http.StatusCreated, `{}`, nil, ""},
		{"404 from aptly", http.StatusNotFound, `{"error":"local repo with name missing not found"}`, domain.ErrAptlyRefused, "local repo with name missing not found"},
		{"400 plain", http.StatusBadRequest, "bad request", domain.ErrAptlyRefused, "bad request"},
		{"401 of a proxy", http.StatusUnauthorized, "401 Unauthorized", domain.ErrAptlyRefused, "401 Unauthorized"},
		{"409 refusal", http.StatusConflict, `{"error":"unable to drop, local repo has snapshots, use ?force=1 to override"}`, domain.ErrAptlyRefused, "local repo has snapshots"},
		{"500 from aptly", http.StatusInternalServerError, `{"error":"unable to detached sign file: exit status 2"}`, domain.ErrAptlyRefused, "unable to detached sign file"},
		{"500 of a proxy", http.StatusInternalServerError, "<html>Internal Server Error</html>", domain.ErrAptlyUnavailable, "Internal Server Error"},
		{"501 of a proxy", http.StatusNotImplemented, "not implemented", domain.ErrAptlyUnavailable, "not implemented"},
		{"502", http.StatusBadGateway, "bad gateway", domain.ErrAptlyUnavailable, "bad gateway"},
		{"503", http.StatusServiceUnavailable, `{"error":"maintenance"}`, domain.ErrAptlyUnavailable, "maintenance"},
		{"504", http.StatusGatewayTimeout, "", domain.ErrAptlyUnavailable, "answered 504"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			server := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { answer(w, c.status, c.body) })
			client, clock := testClient(t, server, nil)
			body, err := client.do(t.Context(), get("/repos"))
			if c.want == nil {
				if err != nil || string(body) != c.body {
					t.Fatalf("got %q, %v", body, err)
				}
				return
			}
			if !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.message) || !strings.Contains(err.Error(), "GET /repos") {
				t.Fatalf("got %v, want %v with %q", err, c.want, c.message)
			}
			if len(server.received()) != 1 || len(clock.waits) != 0 {
				t.Fatalf("retried: %d requests, waits %v", len(server.received()), clock.waits)
			}
		})
	}
}

// TestRetriesWhileDatabaseHeld checks that an answer that says that another
// process holds the database of aptly is retried up to 5 times, waiting 1
// second before the first retry and twice as long before each following
// one, and that after the last retry the operation counts as refused. Both
// the 409 of decision 0012 and the 500 that aptly 1.6.3 answers are retried.
//
// This test was written by an AI agent (Claude).
func TestRetriesWhileDatabaseHeld(t *testing.T) {
	for name, c := range map[string]struct {
		status int
		body   string
	}{
		"409 Aptly db locked":              {http.StatusConflict, `{"error":"Aptly db locked"}`},
		"resource temporarily unavailable": {http.StatusInternalServerError, `{"error":"unable to open database: resource temporarily unavailable"}`},
	} {
		t.Run(name, func(t *testing.T) {
			server := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { answer(w, c.status, c.body) })
			client, clock := testClient(t, server, nil)
			_, err := client.do(t.Context(), get("/repos"))
			if !errors.Is(err, domain.ErrAptlyRefused) || !strings.Contains(err.Error(), "after 5 retries") {
				t.Fatalf("got %v", err)
			}
			if len(server.received()) != 6 {
				t.Fatalf("got %d requests, want 6", len(server.received()))
			}
			want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second}
			if !reflect.DeepEqual(clock.waits, want) {
				t.Fatalf("waits %v, want %v", clock.waits, want)
			}
		})
	}
}

// TestRetryWaitLimit checks that the wait between retries stops growing at
// 30 seconds.
//
// This test was written by an AI agent (Claude).
func TestRetryWaitLimit(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		answer(w, http.StatusConflict, `{"error":"Aptly db locked"}`)
	})
	client, clock := testClient(t, server, nil)
	client.timing.maxRetries = 7
	_, _ = client.do(t.Context(), get("/repos"))
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second, 30 * time.Second}
	if !reflect.DeepEqual(clock.waits, want) {
		t.Fatalf("waits %v, want %v", clock.waits, want)
	}
}

// TestRetrySucceeds checks that a request whose database is released
// during the retries succeeds.
//
// This test was written by an AI agent (Claude).
func TestRetrySucceeds(t *testing.T) {
	calls := 0
	server := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls < 3 {
			answer(w, http.StatusConflict, `{"error":"Aptly db locked"}`)
			return
		}
		answer(w, http.StatusOK, `[]`)
	})
	client, clock := testClient(t, server, nil)
	if body, err := client.do(t.Context(), get("/repos")); err != nil || string(body) != "[]" {
		t.Fatalf("got %q, %v", body, err)
	}
	if !reflect.DeepEqual(clock.waits, []time.Duration{time.Second, 2 * time.Second}) {
		t.Fatalf("waits %v", clock.waits)
	}
}

// TestRetryCancelled checks that a retry stops when the context ends while
// it waits.
//
// This test was written by an AI agent (Claude).
func TestRetryCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	server := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		cancel()
		answer(w, http.StatusConflict, `{"error":"Aptly db locked"}`)
	})
	client, _ := testClient(t, server, nil)
	if _, err := client.do(ctx, get("/repos")); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}

// TestRequestTimeout checks that a request that is not a task waits a
// limited time for its answer, and that a late answer is an aptly that is
// not available.
//
// This test was written by an AI agent (Claude).
func TestRequestTimeout(t *testing.T) {
	release := make(chan struct{})
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
		answer(w, http.StatusOK, `[]`)
	})
	defer close(release)
	client, _ := testClient(t, server, nil)
	start := time.Now()
	_, err := client.do(t.Context(), get("/repos"))
	if !errors.Is(err, domain.ErrAptlyUnavailable) || !strings.Contains(err.Error(), "no answer in time") {
		t.Fatalf("got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 5*testTiming.requestTimeout {
		t.Fatalf("waited %v", elapsed)
	}
}

// TestDefaultTiming checks the waits of decision 0012.
//
// This test was written by an AI agent (Claude).
func TestDefaultTiming(t *testing.T) {
	want := timing{30 * time.Second, time.Second, 30 * time.Second, 5, 10 * time.Second, 2 * time.Minute, 30 * time.Second}
	if defaultTiming != want {
		t.Fatalf("got %+v", defaultTiming)
	}
	client, err := NewClient(domain.API{URL: "http://aptly:8081"})
	if err != nil || client.timing != defaultTiming {
		t.Fatalf("got %+v, %v", client, err)
	}
}

// TestUnavailableServer checks that a server that does not answer is an
// aptly that is not available, and that a context ended by the caller is
// returned as it is.
//
// This test was written by an AI agent (Claude).
func TestUnavailableServer(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { answer(w, http.StatusOK, `[]`) })
	client, _ := testClient(t, server, nil)
	server.server.Close()
	if _, err := client.do(t.Context(), get("/repos")); !errors.Is(err, domain.ErrAptlyUnavailable) || !strings.Contains(err.Error(), "no answer") {
		t.Fatalf("closed server: got %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := client.do(ctx, get("/repos")); !errors.Is(err, context.Canceled) || errors.Is(err, domain.ErrAptlyUnavailable) {
		t.Fatalf("cancelled: got %v", err)
	}
}

// TestRequestHeaders checks the JSON body and its type, the basic
// authentication of each request, and that an answer that cannot be read is
// an operation that aptly failed.
//
// This test was written by an AI agent (Claude).
func TestRequestHeaders(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { answer(w, http.StatusOK, `not json`) })
	client, _ := testClient(t, server, &domain.Credentials{Username: "apothikarios", Password: "secret"})
	if _, err := client.do(t.Context(), request{method: http.MethodPost, path: "/repos", body: apiLocalRepo{Name: "tools"}}); err != nil {
		t.Fatal(err)
	}
	got := server.received()[0]
	if got.body != `{"Name":"tools"}` || got.contentType != "application/json" || got.authorization != "Basic YXBvdGhpa2FyaW9zOnNlY3JldA==" {
		t.Fatalf("got %+v", got)
	}
	if _, err := getJSON[[]string](t.Context(), client, "/repos"); !errors.Is(err, domain.ErrAptlyRefused) || !strings.Contains(err.Error(), "cannot be read") {
		t.Fatalf("got %v", err)
	}
	unauthenticated, _ := testClient(t, server, nil)
	if _, err := unauthenticated.do(t.Context(), get("/version")); err != nil || server.received()[2].authorization != "" {
		t.Fatalf("got %v, %+v", err, server.received()[2])
	}
}

// TestBadRequests checks the requests that cannot even be sent: a body that
// cannot be encoded, a file to upload that cannot be opened, and a path that
// does not make a URL.
//
// This test was written by an AI agent (Claude).
func TestBadRequests(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { answer(w, http.StatusOK, `{}`) })
	client, _ := testClient(t, server, nil)
	if _, err := client.do(t.Context(), request{method: http.MethodPost, path: "/repos", body: make(chan int)}); err == nil || !strings.Contains(err.Error(), "encoding") {
		t.Fatalf("body: got %v", err)
	}
	if err := client.upload(t.Context(), "/missing/package.deb"); err == nil || !strings.Contains(err.Error(), "opening the file") {
		t.Fatalf("upload: got %v", err)
	}
	if _, err := client.do(t.Context(), request{method: "BAD METHOD", path: "/repos", open: nil}); err == nil {
		t.Fatal("method: expected an error")
	}
	if len(server.received()) != 0 {
		t.Fatalf("sent %v", server.received())
	}
}
