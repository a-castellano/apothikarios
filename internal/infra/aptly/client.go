package aptly

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// redacted replaces the password, and the authentication header that carries
// it, in every error message (REQ-007).
const redacted = "***"

// socketBaseURL is the base URL of the requests sent through a Unix socket:
// every connection goes to the socket, so the host is never resolved.
const socketBaseURL = "http://aptly"

// uploadDirectoryPrefix starts the name of the temporary directory where the
// files of local repos are uploaded.
const uploadDirectoryPrefix = "apothikarios-"

// ErrInvalidAPI is an API configuration that gives neither a URL nor a
// socket, both, or a URL that is not http:// or https://. The schema of the
// configuration already rejects them.
var ErrInvalidAPI = errors.New("the API configuration is not valid")

// timing holds every wait of decision 0012. Tests shorten them.
//
// This type was written by an AI agent (Claude).
type timing struct {
	// requestTimeout is how long a request that is not a task waits for an
	// answer.
	requestTimeout time.Duration
	// firstRetryWait is the wait before the first retry of a request that
	// meets the database held by another process.
	firstRetryWait time.Duration
	// maxRetryWait is the longest wait between retries; each wait doubles
	// the one before up to it.
	maxRetryWait time.Duration
	// maxRetries is how many times such a request is retried.
	maxRetries int
	// fastPollInterval is how often the state of a task is asked for during
	// its first fastPollPeriod.
	fastPollInterval time.Duration
	// fastPollPeriod is how long a task is asked for every
	// fastPollInterval.
	fastPollPeriod time.Duration
	// slowPollInterval is how often the state of a task is asked for after
	// fastPollPeriod.
	slowPollInterval time.Duration
}

// defaultTiming is the timing of decision 0012.
var defaultTiming = timing{
	requestTimeout:   30 * time.Second,
	firstRetryWait:   time.Second,
	maxRetryWait:     30 * time.Second,
	maxRetries:       5,
	fastPollInterval: 10 * time.Second,
	fastPollPeriod:   2 * time.Minute,
	slowPollInterval: 30 * time.Second,
}

// Client is the client of the aptly REST API (decision 0012). It implements
// the ports of the domain that talk to aptly. Its requests are made one
// after another; it is not meant to be used from several goroutines at once.
//
// This type was written by an AI agent (Claude).
type Client struct {
	// baseURL is the URL that the paths of the API are added to.
	baseURL string
	// httpClient sends the requests, through a transport wrapped with
	// otelhttp.
	httpClient *http.Client
	// credentials are the credentials of the basic authentication, or nil.
	credentials *domain.Credentials
	// redactor removes the password from a text.
	redactor *strings.Replacer
	// uploadDirectory is the name of the temporary directory of the Files
	// API where the files of local repos are uploaded, unique to the
	// execution.
	uploadDirectory string
	// timing holds the waits of decision 0012.
	timing timing
	// sleep waits for the given time, or until the context ends. Tests
	// replace it to check the waits without waiting.
	sleep func(ctx context.Context, wait time.Duration) error
	// now returns the current time. Tests replace it along with sleep.
	now func() time.Time
}

// The client implements every port of the domain that talks to aptly.
var (
	_ domain.AptlyVersionChecker       = (*Client)(nil)
	_ domain.MirrorRepository          = (*Client)(nil)
	_ domain.LocalRepoRepository       = (*Client)(nil)
	_ domain.SnapshotRepository        = (*Client)(nil)
	_ domain.PublicationRepository     = (*Client)(nil)
	_ domain.VerificationKeyRepository = (*Client)(nil)
	_ domain.DatabaseCleaner           = (*Client)(nil)
)

// NewClient returns a client of the aptly API that the configuration
// describes: through its URL, over http:// or https://, checking
// certificates against the authorities that the system trusts (REQ-005), or
// through its Unix socket; with basic authentication when it gives
// credentials.
//
// This function was written by an AI agent (Claude).
func NewClient(api domain.API) (*Client, error) {
	return newClient(api, defaultTiming)
}

// newClient returns a client with the given timing.
//
// This function was written by an AI agent (Claude).
func newClient(api domain.API, waits timing) (*Client, error) {
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		ResponseHeaderTimeout: waits.requestTimeout,
		MaxIdleConns:          4,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
	}
	baseURL, err := endpoint(api, transport)
	if err != nil {
		return nil, err
	}
	directory, err := uploadDirectoryName()
	if err != nil {
		return nil, err
	}
	return &Client{
		baseURL:         baseURL,
		httpClient:      &http.Client{Transport: otelhttp.NewTransport(transport)},
		credentials:     api.Credentials,
		redactor:        newRedactor(api.Credentials),
		uploadDirectory: directory,
		timing:          waits,
		sleep:           sleepContext,
		now:             time.Now,
	}, nil
}

// endpoint returns the base URL of the requests and, for a socket, makes the
// transport connect to it.
//
// This function was written by an AI agent (Claude).
func endpoint(api domain.API, transport *http.Transport) (string, error) {
	switch {
	case api.URL != "" && api.Socket != "":
		return "", fmt.Errorf("%w: it gives both a URL and a socket", ErrInvalidAPI)
	case api.Socket != "":
		socket := api.Socket
		transport.Proxy = nil
		transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			var dialer net.Dialer
			return dialer.DialContext(ctx, "unix", socket)
		}
		return socketBaseURL, nil
	case api.URL == "":
		return "", fmt.Errorf("%w: it gives neither a URL nor a socket", ErrInvalidAPI)
	}
	parsed, err := url.Parse(api.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("%w: the URL must be http:// or https:// with a host", ErrInvalidAPI)
	}
	return strings.TrimSuffix(api.URL, "/"), nil
}

// uploadDirectoryName returns a name for the upload directory that no other
// execution uses: the prefix and 16 random hexadecimal digits.
//
// This function was written by an AI agent (Claude).
func uploadDirectoryName() (string, error) {
	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("choosing the name of the upload directory: %w", err)
	}
	return uploadDirectoryPrefix + hex.EncodeToString(random), nil
}

// newRedactor returns what removes the password from a text: the password
// itself and the value of the basic authentication header, which encodes it
// with the username. The developer settled that the username is not secret.
// Without credentials, nothing is removed.
//
// This function was written by an AI agent (Claude).
func newRedactor(credentials *domain.Credentials) *strings.Replacer {
	if credentials == nil || credentials.Password == "" {
		return strings.NewReplacer()
	}
	token := base64.StdEncoding.EncodeToString([]byte(credentials.Username + ":" + credentials.Password))
	return strings.NewReplacer(token, redacted, credentials.Password, redacted)
}

// redact removes the password from a text that goes into an error.
//
// This function was written by an AI agent (Claude).
func (c *Client) redact(text string) string {
	return c.redactor.Replace(text)
}

// sleepContext waits for the given time, or until the context ends.
//
// This function was written by an AI agent (Claude).
func sleepContext(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
