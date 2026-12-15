package aptly

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	logger "github.com/a-castellano/go-services/infra/logger"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// taskState is the state of a task of aptly, which its JSON gives as a
// number.
//
// This type was written by an AI agent (Claude).
type taskState int

// The states of a task, as aptly 1.6.3 numbers them.
const (
	// taskIdle is a task waiting for its resources.
	taskIdle taskState = iota
	// taskRunning is a task running.
	taskRunning
	// taskSucceeded is a task that ended well.
	taskSucceeded
	// taskFailed is a task that failed.
	taskFailed
)

// task is a task of aptly, as the API returns it.
//
// This type was written by an AI agent (Claude).
type task struct {
	// ID identifies the task.
	ID int `json:"ID"`
	// Name says what the task does.
	Name string `json:"Name"`
	// State is the state of the task.
	State taskState `json:"State"`
}

// path returns the path of the task, or of one of its parts, such as
// output.
//
// This function was written by an AI agent (Claude).
func (t task) path(parts ...string) string {
	return "/tasks/" + strings.Join(append([]string{strconv.Itoa(t.ID)}, parts...), "/")
}

// taskReturnValue is the return value of a task: the status and the body
// that the same request would have answered without _async.
//
// This type was written by an AI agent (Claude).
type taskReturnValue struct {
	// Code is the status.
	Code int `json:"Code"`
	// Value is the body.
	Value jsontext.Value `json:"Value"`
}

// runTask runs a long operation as a task of aptly (decision 0012): it
// starts the request with _async=true, follows the task until it ends, and
// deletes it. A task that ends in FAILED is an operation that aptly failed,
// with the output of the task as its message; one that failed because
// another process holds the database of aptly is started again, as do
// retries a request. When wantValue is true, it returns the body that the
// request would have answered without _async.
//
// This function was written by an AI agent (Claude).
func (c *Client) runTask(ctx context.Context, r request, wantValue bool) (jsontext.Value, error) {
	query := url.Values{}
	for key, values := range r.query {
		query[key] = values
	}
	query.Set("_async", "true")
	r.query = query

	var value jsontext.Value
	err := c.retryWhileBusy(ctx, r.String(), func() (string, error) {
		body, err := c.do(ctx, r)
		if err != nil {
			return "", err
		}
		started, err := decode[task](c, r, body)
		if err != nil {
			return "", err
		}
		value, err = c.finishTask(ctx, started, wantValue)
		var failed *taskFailedError
		if errors.As(err, &failed) && strings.Contains(failed.output, databaseUnavailableText) {
			return failed.output, nil
		}
		return "", err
	})
	return value, err
}

// taskFailedError is a task that ended in FAILED, with its output.
//
// This type was written by an AI agent (Claude).
type taskFailedError struct {
	// name is the name of the task.
	name string
	// output is the output of the task, without the password.
	output string
}

// Error returns the message of the error.
//
// This function was written by an AI agent (Claude).
func (e *taskFailedError) Error() string {
	return fmt.Sprintf("%s: the task %q failed: %s", domain.ErrAptlyRefused, e.name, e.output)
}

// Unwrap returns domain.ErrAptlyRefused, so that errors.Is finds it.
//
// This function was written by an AI agent (Claude).
func (e *taskFailedError) Unwrap() error {
	return domain.ErrAptlyRefused
}

// finishTask waits for a task to end, reads its output when it failed or
// its return value when it is wanted, and deletes it from aptly, so that
// finished tasks do not pile up there. A task that cannot be deleted is only
// logged: the operation itself is over.
//
// This function was written by an AI agent (Claude).
func (c *Client) finishTask(ctx context.Context, started task, wantValue bool) (jsontext.Value, error) {
	log := logger.FromContext(ctx).With(logKeyTaskID, started.ID, logKeyTaskName, started.Name)
	log.DebugContext(ctx, "aptly task has started")
	ended, err := c.waitForTask(ctx, started)
	if err != nil {
		return nil, err
	}
	var value jsontext.Value
	switch {
	case ended.State == taskFailed:
		err = c.taskFailure(ctx, ended)
	case wantValue:
		value, err = c.taskValue(ctx, ended)
	}
	if _, deleteErr := c.do(ctx, request{method: http.MethodDelete, path: ended.path()}); deleteErr != nil {
		log.DebugContext(ctx, "aptly task cannot be deleted", logKeyError, deleteErr)
	}
	return value, err
}

// waitForTask asks for the state of a task until it ends: once as soon as
// aptly creates it, then every timing.fastPollInterval during its first
// timing.fastPollPeriod and every timing.slowPollInterval after that, with
// no time limit (decision 0012).
//
// This function was written by an AI agent (Claude).
func (c *Client) waitForTask(ctx context.Context, started task) (task, error) {
	since := c.now()
	for {
		current, err := getJSON[task](ctx, c, started.path())
		if err != nil {
			return task{}, err
		}
		if current.State == taskSucceeded || current.State == taskFailed {
			return current, nil
		}
		interval := c.timing.fastPollInterval
		if c.now().Sub(since) >= c.timing.fastPollPeriod {
			interval = c.timing.slowPollInterval
		}
		if err := c.sleep(ctx, interval); err != nil {
			return task{}, err
		}
	}
}

// taskFailure reads the output of a failed task and returns the error of
// the task. aptly ends the output with "Task failed with error: " and the
// error.
//
// This function was written by an AI agent (Claude).
func (c *Client) taskFailure(ctx context.Context, failed task) error {
	output, err := getJSON[string](ctx, c, failed.path("output"))
	if err != nil {
		return err
	}
	return &taskFailedError{name: failed.Name, output: c.redact(strings.TrimSpace(output))}
}

// taskValue reads the return value of a task that succeeded.
//
// This function was written by an AI agent (Claude).
func (c *Client) taskValue(ctx context.Context, succeeded task) (jsontext.Value, error) {
	value, err := getJSON[taskReturnValue](ctx, c, succeeded.path("return_value"))
	if err != nil {
		return nil, err
	}
	return value.Value, nil
}
