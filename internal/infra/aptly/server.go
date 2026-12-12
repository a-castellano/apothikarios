package aptly

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// minimumVersion is the oldest version of aptly that Apothikarios works
// with (REQ-003): major, minor and patch.
var minimumVersion = [3]int{1, 6, 3}

// versionPattern takes the major, minor and patch numbers from the start of
// a version, such as 1.6.3 or 1.6.3+ds1-2.
var versionPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)`)

// apiVersion is the answer of GET /api/version.
//
// This type was written by an AI agent (Claude).
type apiVersion struct {
	// Version is the version of aptly; 1.6.3 ends it with a newline.
	Version string `json:"Version"`
}

// CheckVersion asks aptly for its version with GET /api/version, before
// anything else (decision 0012). An aptly older than 1.6.3, or whose version
// cannot be read, is a domain.ErrUnsupportedAptlyVersion (REQ-003); one that
// does not answer is a domain.ErrAptlyUnavailable.
//
// This function was written by an AI agent (Claude).
func (c *Client) CheckVersion(ctx context.Context) error {
	return traced(ctx, "Client.CheckVersion", "aptly version cannot be checked",
		outcome{message: "aptly version is supported"}, nil, func(ctx context.Context) error {
			answer, err := getJSON[apiVersion](ctx, c, "/version")
			if err != nil {
				return err
			}
			version := strings.TrimSpace(answer.Version)
			trace.SpanFromContext(ctx).SetAttributes(attribute.String(attributeVersion, version))
			logger.FromContext(ctx).DebugContext(ctx, "aptly version has been read", logKeyVersion, version)
			return checkVersion(version)
		})
}

// checkVersion compares a version of aptly with the minimum version.
//
// This function was written by an AI agent (Claude).
func checkVersion(version string) error {
	parts := versionPattern.FindStringSubmatch(version)
	if parts == nil {
		return fmt.Errorf("%w: %q is not a version", domain.ErrUnsupportedAptlyVersion, version)
	}
	for i := range minimumVersion {
		number, err := strconv.Atoi(parts[i+1])
		if err != nil {
			return fmt.Errorf("%w: %q is not a version", domain.ErrUnsupportedAptlyVersion, version)
		}
		if number != minimumVersion[i] {
			if number < minimumVersion[i] {
				return fmt.Errorf("%w: aptly %s is older than %d.%d.%d", domain.ErrUnsupportedAptlyVersion, version,
					minimumVersion[0], minimumVersion[1], minimumVersion[2])
			}
			return nil
		}
	}
	return nil
}

// CleanupDatabase runs the database cleanup of aptly, which removes the
// packages that nothing references, as a task (REQ-078).
//
// This function was written by an AI agent (Claude).
func (c *Client) CleanupDatabase(ctx context.Context) error {
	return traced(ctx, "Client.CleanupDatabase", "aptly database cannot be cleaned up",
		outcome{message: "aptly database has been cleaned up", info: true}, nil, func(ctx context.Context) error {
			_, err := c.runTask(ctx, request{method: http.MethodPost, path: "/db/cleanup"}, false)
			return err
		})
}
