//go:build integration_tests || unit_tests || aptly_tests || aptly_unit_tests

package aptly

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// testTiming is the timing of the unit tests: the waits are those of
// decision 0012, which the fake clock only records, except the time an
// answer may take, which is short so that the timeout test is quick.
var testTiming = timing{
	requestTimeout:   300 * time.Millisecond,
	firstRetryWait:   time.Second,
	maxRetryWait:     30 * time.Second,
	maxRetries:       5,
	fastPollInterval: 10 * time.Second,
	fastPollPeriod:   2 * time.Minute,
	slowPollInterval: 30 * time.Second,
}

// fakeClock replaces the waits of the client: it records each wait and
// moves its time forward by it, without waiting.
//
// This type was written by an AI agent (Claude).
type fakeClock struct {
	// mutex protects the fields.
	mutex sync.Mutex
	// current is the time of the clock.
	current time.Time
	// waits are the waits, in order.
	waits []time.Duration
}

// sleep records a wait and moves the clock forward, unless the context has
// ended.
//
// This function was written by an AI agent (Claude).
func (f *fakeClock) sleep(ctx context.Context, wait time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.waits = append(f.waits, wait)
	f.current = f.current.Add(wait)
	return nil
}

// now returns the time of the clock.
//
// This function was written by an AI agent (Claude).
func (f *fakeClock) now() time.Time {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.current
}

// recorded is a request that the test server received.
//
// This type was written by an AI agent (Claude).
type recorded struct {
	// method is the HTTP method.
	method string
	// path is the path as it was sent, escaped, without the query.
	path string
	// query is the raw query.
	query string
	// body is the body.
	body string
	// contentType is the Content-Type header.
	contentType string
	// authorization is the Authorization header.
	authorization string
}

// testServer is a fake aptly: a test HTTP server that records every request
// and answers it with a handler.
//
// This type was written by an AI agent (Claude).
type testServer struct {
	// server is the HTTP server.
	server *httptest.Server
	// mutex protects requests.
	mutex sync.Mutex
	// requests are the requests received, in order.
	requests []recorded
}

// newTestServer starts a fake aptly with the handler, until the test ends.
//
// This function was written by an AI agent (Claude).
func newTestServer(t *testing.T, handler http.HandlerFunc) *testServer {
	t.Helper()
	fake := &testServer{}
	fake.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		fake.mutex.Lock()
		fake.requests = append(fake.requests, recorded{
			method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery, body: string(body),
			contentType: r.Header.Get("Content-Type"), authorization: r.Header.Get("Authorization"),
		})
		fake.mutex.Unlock()
		handler(w, r)
	}))
	t.Cleanup(fake.server.Close)
	return fake
}

// received returns the requests received so far.
//
// This function was written by an AI agent (Claude).
func (s *testServer) received() []recorded {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return append([]recorded(nil), s.requests...)
}

// testClient returns a client of the fake aptly with the test timing and a
// fake clock, with the given credentials.
//
// This function was written by an AI agent (Claude).
func testClient(t *testing.T, server *testServer, credentials *domain.Credentials) (*Client, *fakeClock) {
	t.Helper()
	client, err := newClient(domain.API{URL: server.server.URL, Credentials: credentials}, testTiming)
	if err != nil {
		t.Fatal(err)
	}
	clock := &fakeClock{current: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)}
	client.sleep = clock.sleep
	client.now = clock.now
	return client, clock
}

// answer writes a status and a body.
//
// This function was written by an AI agent (Claude).
func answer(w http.ResponseWriter, status int, body string) {
	if len(body) > 0 && (body[0] == '{' || body[0] == '[' || body[0] == '"') {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

// reply is a canned answer of the fake aptly.
//
// This type was written by an AI agent (Claude).
type reply struct {
	// status is the status of the answer.
	status int
	// body is the body of the answer.
	body string
}

// fakeAptly answers like aptly: it starts a task for every request with
// _async=true, answers the state, output and return value of its tasks, and
// answers every other request with its routes.
//
// This type was written by an AI agent (Claude).
type fakeAptly struct {
	// mutex protects the fields.
	mutex sync.Mutex
	// routes answer the requests, by method and path, before anything else.
	routes map[string]reply
	// running is how many times each task answers RUNNING before it ends.
	running int
	// finish returns the state a task ends in and its output, by task ID;
	// when nil, every task succeeds.
	finish func(id int) (taskState, string)
	// returnValue is the JSON value that the tasks return, or empty for
	// null.
	returnValue string
	// started is how many tasks have started.
	started int
	// polls is how many times the state of each task was asked for.
	polls map[int]int
}

// handle answers a request.
//
// This function was written by an AI agent (Claude).
func (f *fakeAptly) handle(w http.ResponseWriter, r *http.Request) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if canned, ok := f.routes[r.Method+" "+r.URL.Path]; ok {
		answer(w, canned.status, canned.body)
		return
	}
	if r.URL.Query().Get("_async") == "true" {
		f.started++
		answer(w, http.StatusAccepted, fmt.Sprintf(`{"ID":%d,"Name":"%s %s","State":%d}`, f.started, r.Method, r.URL.Path, taskRunning))
		return
	}
	rest, isTask := strings.CutPrefix(r.URL.Path, "/api/tasks/")
	if !isTask {
		answer(w, http.StatusOK, `{}`)
		return
	}
	idText, part, _ := strings.Cut(rest, "/")
	id, _ := strconv.Atoi(idText)
	state, output := taskSucceeded, "Task succeeded"
	if f.finish != nil {
		state, output = f.finish(id)
	}
	switch {
	case r.Method == http.MethodDelete:
		answer(w, http.StatusOK, `{}`)
	case part == "output":
		encoded, _ := json.Marshal(output)
		answer(w, http.StatusOK, string(encoded))
	case part == "return_value":
		value := f.returnValue
		if value == "" {
			value = "null"
		}
		answer(w, http.StatusOK, `{"Code":200,"Value":`+value+`}`)
	default:
		if f.polls == nil {
			f.polls = make(map[int]int)
		}
		f.polls[id]++
		if f.polls[id] <= f.running {
			state = taskRunning
		}
		answer(w, http.StatusOK, fmt.Sprintf(`{"ID":%d,"Name":"task","State":%d}`, id, state))
	}
}

// testLogger is a logger.Client over a slog.Logger, so that tests read
// what the client logs.
//
// This type was written by an AI agent (Claude).
type testLogger struct {
	*slog.Logger
}

// With returns a logger that adds the attributes to every record.
//
// This function was written by an AI agent (Claude).
func (l testLogger) With(args ...any) logger.Client {
	return testLogger{l.Logger.With(args...)}
}

// captureLogs returns a context whose logger writes every record, from the
// Debug level, as JSON to the returned buffer.
//
// This function was written by an AI agent (Claude).
func captureLogs(t *testing.T) (context.Context, *bytes.Buffer) {
	t.Helper()
	buffer := &bytes.Buffer{}
	handler := slog.NewJSONHandler(buffer, &slog.HandlerOptions{Level: slog.LevelDebug})
	return logger.WithLogger(t.Context(), testLogger{slog.New(handler)}), buffer
}

// logRecords decodes the JSON records of a buffer.
//
// This function was written by an AI agent (Claude).
func logRecords(t *testing.T, buffer *bytes.Buffer) []map[string]any {
	t.Helper()
	var records []map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(buffer.String()), "\n") {
		if line == "" {
			continue
		}
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("decoding %q: %v", line, err)
		}
		records = append(records, record)
	}
	return records
}

// recordSpans makes the global tracer provider record the spans, until the
// test ends.
//
// This function was written by an AI agent (Claude).
func recordSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })
	return recorder
}

// spanAttributes returns the attributes of a span as a map.
//
// This function was written by an AI agent (Claude).
func spanAttributes(span sdktrace.ReadOnlySpan) map[attribute.Key]attribute.Value {
	values := make(map[attribute.Key]attribute.Value)
	for _, kv := range span.Attributes() {
		values[kv.Key] = kv.Value
	}
	return values
}

// call is a request to the API as the tests compare it.
//
// This type was written by an AI agent (Claude).
type call struct {
	// method is the HTTP method.
	method string
	// path is the path.
	path string
	// query is the raw query.
	query string
	// body is the body.
	body string
}

// apiCalls returns the requests received, without those that follow the
// tasks, which the tests of tasks check.
//
// This function was written by an AI agent (Claude).
func (s *testServer) apiCalls() []call {
	var calls []call
	for _, r := range s.received() {
		if !strings.HasPrefix(r.path, "/api/tasks/") {
			calls = append(calls, call{r.method, r.path, r.query, r.body})
		}
	}
	return calls
}
