package aptly

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	logger "github.com/a-castellano/go-services/infra/logger"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// The texts by which an answer says that another process holds the database
// of aptly. aptly 1.6.3 answers the second, after trying to open its database
// for a while; the first is the one of its documentation (decision 0012),
// kept in case a version of aptly sends it. The developer settled that both
// are retried.
const (
	databaseLockedText      = "Aptly db locked"
	databaseUnavailableText = "resource temporarily unavailable"
)

// request is a request to the aptly API.
//
// This type was written by an AI agent (Claude).
type request struct {
	// method is the HTTP method.
	method string
	// path is the path, from /api, with each value already escaped.
	path string
	// query holds the query parameters, or nil.
	query url.Values
	// body is sent as JSON, unless it is nil.
	body any
	// open, when it is not nil, returns the body to upload, which is sent as
	// it is. It is called again for each attempt. A request with a body to
	// upload is only bounded until its answer starts, since the upload of a
	// large file can take longer than the time an answer may take.
	open func() (io.ReadCloser, error)
}

// String returns the method and the path of the request, for messages.
//
// This function was written by an AI agent (Claude).
func (r request) String() string {
	return r.method + " " + r.path
}

// get returns a GET request of the path.
//
// This function was written by an AI agent (Claude).
func get(path string) request {
	return request{method: http.MethodGet, path: path}
}

// segment escapes a value, such as the name of a resource, to put it in a
// path.
//
// This function was written by an AI agent (Claude).
func segment(value string) string {
	return url.PathEscape(value)
}

// answerKind is how an answer of aptly is classified (decision 0012).
//
// This type was written by an AI agent (Claude).
type answerKind int

// The kinds of answer.
const (
	// answerDone is an operation done or accepted.
	answerDone answerKind = iota
	// answerBusy is a database held by another process: the request is
	// retried.
	answerBusy
	// answerRefused is an operation refused or failed by aptly.
	answerRefused
	// answerUnavailable is an aptly that is not available.
	answerUnavailable
)

// classify classifies an answer of aptly (decision 0012), and returns the
// message that explains it when it is not done.
//
//   - 2xx: done.
//   - 409 with "Aptly db locked", or an error from aptly with "resource
//     temporarily unavailable": the database is held by another process.
//   - Any other 4xx, or a 5xx with an error from aptly: refused or failed.
//   - 502, 503 or 504, or another 5xx without an error from aptly, which
//     comes from a proxy in front of aptly: not available.
//
// aptly answers its errors with a JSON object, such as {"error": "..."};
// that is how an error from aptly is told apart from an error page of a
// proxy.
//
// This function was written by an AI agent (Claude).
func classify(status int, body []byte) (answerKind, string) {
	message, fromAptly := aptlyMessage(body)
	switch {
	case status >= 200 && status < 300:
		return answerDone, ""
	case status == http.StatusConflict && strings.Contains(message, databaseLockedText),
		fromAptly && strings.Contains(message, databaseUnavailableText):
		return answerBusy, message
	case status == http.StatusBadGateway || status == http.StatusServiceUnavailable || status == http.StatusGatewayTimeout:
		return answerUnavailable, message
	case status >= 500 && !fromAptly:
		return answerUnavailable, message
	default:
		return answerRefused, message
	}
}

// aptlyMessage returns the message of an answer and whether it is an error
// from aptly: a JSON object, whose "error" member, when it has one, is the
// message. Any other answer is its own message.
//
// This function was written by an AI agent (Claude).
func aptlyMessage(body []byte) (string, bool) {
	var object map[string]any
	if err := json.Unmarshal(body, &object); err != nil {
		return strings.TrimSpace(string(body)), false
	}
	if message, ok := object["error"].(string); ok {
		return message, true
	}
	return strings.TrimSpace(string(body)), true
}

// do sends a request and returns the body of its answer when it is done
// (decision 0012). While another process holds the database of aptly, the
// request is retried up to timing.maxRetries times, waiting
// timing.firstRetryWait before the first retry and twice as long before each
// following one, up to timing.maxRetryWait; after the last retry, the
// operation counts as refused. Every other answer that is not done is
// returned as an error that wraps domain.ErrAptlyRefused or
// domain.ErrAptlyUnavailable.
//
// This function was written by an AI agent (Claude).
func (c *Client) do(ctx context.Context, r request) ([]byte, error) {
	var body []byte
	err := c.retryWhileBusy(ctx, r.String(), func() (string, error) {
		status, answer, err := c.send(ctx, r)
		if err != nil {
			return "", err
		}
		kind, message := classify(status, answer)
		switch kind {
		case answerDone:
			body = answer
			return "", nil
		case answerBusy:
			return message, nil
		case answerUnavailable:
			return "", fmt.Errorf("%w: %s answered %d: %s", domain.ErrAptlyUnavailable, r, status, c.redact(message))
		default:
			return "", fmt.Errorf("%w: %s answered %d: %s", domain.ErrAptlyRefused, r, status, c.redact(message))
		}
	})
	return body, err
}

// retryWhileBusy runs an attempt until it is not busy. An attempt returns
// the message of a database held by another process, which makes it be
// retried as do says, or an empty message and its result. what names the
// operation in the error of the last retry.
//
// This function was written by an AI agent (Claude).
func (c *Client) retryWhileBusy(ctx context.Context, what string, attempt func() (string, error)) error {
	wait := c.timing.firstRetryWait
	for retry := 0; ; retry++ {
		busy, err := attempt()
		if busy == "" || err != nil {
			return err
		}
		if retry == c.timing.maxRetries {
			return fmt.Errorf("%w: %s: the database of aptly is still held by another process after %d retries: %s",
				domain.ErrAptlyRefused, what, c.timing.maxRetries, c.redact(busy))
		}
		logger.FromContext(ctx).DebugContext(ctx, "aptly database is held by another process, retrying",
			logKeyAttempt, retry+1, logKeyWait, wait)
		if err := c.sleep(ctx, wait); err != nil {
			return err
		}
		wait = min(2*wait, c.timing.maxRetryWait)
	}
}

// send sends a request once and returns the status and the body of its
// answer. A request without a body to upload waits at most
// timing.requestTimeout for its whole answer; one with a body to upload
// waits that long for its answer to start, which the transport bounds. A
// connection error or a timeout is an aptly that is not available; a
// context that the caller ended is returned as it is.
//
// This function was written by an AI agent (Claude).
func (c *Client) send(ctx context.Context, r request) (int, []byte, error) {
	requestContext := ctx
	if r.open == nil {
		var cancel context.CancelFunc
		requestContext, cancel = context.WithTimeout(ctx, c.timing.requestTimeout)
		defer cancel()
	}
	httpRequest, err := c.newRequest(requestContext, r)
	if err != nil {
		return 0, nil, err
	}
	response, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return 0, nil, c.sendError(ctx, r, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, nil, c.sendError(ctx, r, err)
	}
	return response.StatusCode, body, nil
}

// newRequest builds the HTTP request of a request, with its body and the
// basic authentication header.
//
// This function was written by an AI agent (Claude).
func (c *Client) newRequest(ctx context.Context, r request) (*http.Request, error) {
	var body io.Reader
	contentType := ""
	switch {
	case r.open != nil:
		file, err := r.open()
		if err != nil {
			return nil, fmt.Errorf("%s: opening the file to upload: %w", r, err)
		}
		body = file
		contentType = "application/octet-stream"
	case r.body != nil:
		encoded, err := json.Marshal(r.body)
		if err != nil {
			return nil, fmt.Errorf("%s: encoding the request: %w", r, err)
		}
		body = bytes.NewReader(encoded)
		contentType = "application/json"
	}
	target := c.baseURL + "/api" + r.path
	if len(r.query) > 0 {
		target += "?" + r.query.Encode()
	}
	httpRequest, err := http.NewRequestWithContext(ctx, r.method, target, body)
	if err != nil {
		if closer, ok := body.(io.Closer); ok {
			_ = closer.Close()
		}
		return nil, fmt.Errorf("%s: building the request: %s", r, c.redact(err.Error()))
	}
	if contentType != "" {
		httpRequest.Header.Set("Content-Type", contentType)
	}
	if c.credentials != nil {
		httpRequest.SetBasicAuth(c.credentials.Username, c.credentials.Password)
	}
	return httpRequest, nil
}

// sendError turns the error of a request that got no answer into an aptly
// that is not available, unless the caller ended the context.
//
// This function was written by an AI agent (Claude).
func (c *Client) sendError(ctx context.Context, r request, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%s: %w", r, ctx.Err())
	}
	var timeout interface{ Timeout() bool }
	what := "no answer"
	if errors.As(err, &timeout) && timeout.Timeout() {
		what = "no answer in time"
	}
	return fmt.Errorf("%w: %s: %s: %s", domain.ErrAptlyUnavailable, r, what, c.redact(err.Error()))
}

// decode reads the JSON answer of a request into a value of type T. An
// answer that cannot be read is an operation that aptly failed.
//
// This function was written by an AI agent (Claude).
func decode[T any](c *Client, r request, body []byte) (T, error) {
	var value T
	if err := json.Unmarshal(body, &value); err != nil {
		return value, fmt.Errorf("%w: %s: the answer cannot be read: %s", domain.ErrAptlyRefused, r, c.redact(err.Error()))
	}
	return value, nil
}

// getJSON sends a GET request of the path and reads its JSON answer into a
// value of type T.
//
// This function was written by an AI agent (Claude).
func getJSON[T any](ctx context.Context, c *Client, path string) (T, error) {
	r := get(path)
	body, err := c.do(ctx, r)
	if err != nil {
		var zero T
		return zero, err
	}
	return decode[T](c, r, body)
}
