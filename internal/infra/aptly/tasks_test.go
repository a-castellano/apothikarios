//go:build integration_tests || unit_tests || aptly_tests || aptly_unit_tests

package aptly

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// taskRequests returns the method and path of each request received.
//
// This function was written by an AI agent (Claude).
func taskRequests(server *testServer) []string {
	var requests []string
	for _, r := range server.received() {
		line := r.method + " " + r.path
		if r.query != "" {
			line += "?" + r.query
		}
		requests = append(requests, line)
	}
	return requests
}

// TestTaskIntervals checks how a long task is followed: it is started with
// _async=true, its state is asked for every 10 seconds during its first 2
// minutes and every 30 seconds after that, and it is deleted from aptly once
// it ends.
//
// This test was written by an AI agent (Claude).
func TestTaskIntervals(t *testing.T) {
	fake := &fakeAptly{running: 14}
	server := newTestServer(t, fake.handle)
	client, clock := testClient(t, server, nil)
	if err := client.DeleteSnapshot(t.Context(), "nightly"); err != nil {
		t.Fatal(err)
	}
	var want []time.Duration
	for range 12 {
		want = append(want, 10*time.Second)
	}
	want = append(want, 30*time.Second, 30*time.Second)
	if !reflect.DeepEqual(clock.waits, want) {
		t.Fatalf("waits %v, want %v", clock.waits, want)
	}
	requests := taskRequests(server)
	wantRequests := []string{"DELETE /api/snapshots/nightly?_async=true"}
	for range 15 {
		wantRequests = append(wantRequests, "GET /api/tasks/1")
	}
	wantRequests = append(wantRequests, "DELETE /api/tasks/1")
	if !slices.Equal(requests, wantRequests) {
		t.Fatalf("requests %v", requests)
	}
}

// TestTaskFirstQuestion checks that the state of a task is asked for as
// soon as aptly creates it, so that a short task does not wait at all.
//
// This test was written by an AI agent (Claude).
func TestTaskFirstQuestion(t *testing.T) {
	fake := &fakeAptly{}
	server := newTestServer(t, fake.handle)
	client, clock := testClient(t, server, nil)
	if err := client.CleanupDatabase(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(clock.waits) != 0 {
		t.Fatalf("waited %v", clock.waits)
	}
	want := []string{"POST /api/db/cleanup?_async=true", "GET /api/tasks/1", "DELETE /api/tasks/1"}
	if requests := taskRequests(server); !slices.Equal(requests, want) {
		t.Fatalf("requests %v", requests)
	}
}

// TestTaskFailed checks that a task that ends in FAILED is an operation
// that aptly failed, with the output of the task as its message, that it is
// deleted too and that it is not retried.
//
// This test was written by an AI agent (Claude).
func TestTaskFailed(t *testing.T) {
	fake := &fakeAptly{finish: func(int) (taskState, string) {
		return taskFailed, "Task failed with error: unable to drop, local repo has snapshots, use ?force=1 to override\n"
	}}
	server := newTestServer(t, fake.handle)
	client, clock := testClient(t, server, nil)
	err := client.DeleteLocalRepo(t.Context(), "tools")
	if !errors.Is(err, domain.ErrAptlyRefused) || !strings.HasSuffix(err.Error(), "Task failed with error: unable to drop, local repo has snapshots, use ?force=1 to override") {
		t.Fatalf("got %v", err)
	}
	want := []string{"DELETE /api/repos/tools?_async=true", "GET /api/tasks/1", "GET /api/tasks/1/output", "DELETE /api/tasks/1"}
	if requests := taskRequests(server); !slices.Equal(requests, want) || len(clock.waits) != 0 {
		t.Fatalf("requests %v, waits %v", requests, clock.waits)
	}
}

// TestTaskFailedDatabaseUnavailable checks that a task that fails because
// another process holds the database of aptly is started again, with the
// waits of the retries, and counts as refused after the last retry; and
// that one that succeeds on a retry succeeds. Every task is deleted.
//
// This test was written by an AI agent (Claude).
func TestTaskFailedDatabaseUnavailable(t *testing.T) {
	const output = "Task failed with error: unable to open database: resource temporarily unavailable"
	t.Run("always", func(t *testing.T) {
		fake := &fakeAptly{finish: func(int) (taskState, string) { return taskFailed, output }}
		server := newTestServer(t, fake.handle)
		client, clock := testClient(t, server, nil)
		err := client.CleanupDatabase(t.Context())
		if !errors.Is(err, domain.ErrAptlyRefused) || !strings.Contains(err.Error(), "after 5 retries") || !strings.Contains(err.Error(), output) {
			t.Fatalf("got %v", err)
		}
		want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second}
		if fake.started != 6 || !reflect.DeepEqual(clock.waits, want) {
			t.Fatalf("started %d, waits %v", fake.started, clock.waits)
		}
		deleted := 0
		for _, r := range taskRequests(server) {
			if strings.HasPrefix(r, "DELETE /api/tasks/") {
				deleted++
			}
		}
		if deleted != 6 {
			t.Fatalf("deleted %d tasks", deleted)
		}
	})
	t.Run("released", func(t *testing.T) {
		fake := &fakeAptly{finish: func(id int) (taskState, string) {
			if id < 3 {
				return taskFailed, output
			}
			return taskSucceeded, "done"
		}}
		server := newTestServer(t, fake.handle)
		client, clock := testClient(t, server, nil)
		if err := client.CleanupDatabase(t.Context()); err != nil {
			t.Fatal(err)
		}
		if fake.started != 3 || !reflect.DeepEqual(clock.waits, []time.Duration{time.Second, 2 * time.Second}) {
			t.Fatalf("started %d, waits %v", fake.started, clock.waits)
		}
	})
}

// TestTaskAnswers checks the answers that stop a task: a start that aptly
// refuses, an answer to the start that cannot be read, a state, output or
// return value that cannot be asked for.
//
// This test was written by an AI agent (Claude).
func TestTaskAnswers(t *testing.T) {
	cases := []struct {
		name   string
		routes map[string]reply
		finish func(int) (taskState, string)
		want   error
		text   string
	}{
		{"start refused", map[string]reply{"POST /api/db/cleanup": {http.StatusNotFound, `{"error":"not found"}`}}, nil, domain.ErrAptlyRefused, "not found"},
		{"start unreadable", map[string]reply{"POST /api/db/cleanup": {http.StatusAccepted, "accepted"}}, nil, domain.ErrAptlyRefused, "cannot be read"},
		{"state unavailable", map[string]reply{"GET /api/tasks/1": {http.StatusServiceUnavailable, "down"}}, nil, domain.ErrAptlyUnavailable, "down"},
		{"output unavailable", map[string]reply{"GET /api/tasks/1/output": {http.StatusBadGateway, "down"}},
			func(int) (taskState, string) { return taskFailed, "" }, domain.ErrAptlyUnavailable, "down"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeAptly{routes: c.routes, finish: c.finish}
			server := newTestServer(t, fake.handle)
			client, _ := testClient(t, server, nil)
			if err := client.CleanupDatabase(t.Context()); !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.text) {
				t.Fatalf("got %v", err)
			}
		})
	}
	t.Run("return value unavailable", func(t *testing.T) {
		fake := &fakeAptly{routes: map[string]reply{"GET /api/tasks/1/return_value": {http.StatusGatewayTimeout, "late"}}}
		server := newTestServer(t, fake.handle)
		client, _ := testClient(t, server, nil)
		if _, err := client.runTask(t.Context(), request{method: http.MethodPost, path: "/db/cleanup"}, true); !errors.Is(err, domain.ErrAptlyUnavailable) {
			t.Fatalf("got %v", err)
		}
	})
}

// TestTaskDeletionFails checks that a task that cannot be deleted is only
// logged, at the Debug level (decision 0008): the operation itself
// succeeded.
//
// This test was written by an AI agent (Claude).
func TestTaskDeletionFails(t *testing.T) {
	ctx, logs := captureLogs(t)
	fake := &fakeAptly{routes: map[string]reply{"DELETE /api/tasks/1": {http.StatusInternalServerError, `{"error":"task is running"}`}}}
	server := newTestServer(t, fake.handle)
	client, _ := testClient(t, server, nil)
	if err := client.CleanupDatabase(ctx); err != nil {
		t.Fatal(err)
	}
	for _, record := range logRecords(t, logs) {
		if record["msg"] == "aptly task cannot be deleted" {
			if record["level"] != "DEBUG" || record["operation"] != "Client.CleanupDatabase" || record["taskID"] != float64(1) ||
				!strings.Contains(record["error"].(string), "task is running") {
				t.Fatalf("record %v", record)
			}
			return
		}
	}
	t.Fatalf("no warning in %s", logs)
}

// TestTaskCancelled checks that following a task stops when the context
// ends while it waits.
//
// This test was written by an AI agent (Claude).
func TestTaskCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	fake := &fakeAptly{running: 100}
	server := newTestServer(t, fake.handle)
	client, clock := testClient(t, server, nil)
	client.sleep = func(ctx context.Context, wait time.Duration) error {
		if len(clock.waits) == 2 {
			cancel()
		}
		return clock.sleep(ctx, wait)
	}
	if err := client.CleanupDatabase(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
