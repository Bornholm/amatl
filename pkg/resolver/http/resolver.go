package http

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/pkg/errors"
)

const (
	envBasicAuthUsername = "AMATL_HTTP_BASIC_AUTH_USERNAME"
	envBasicAuthPassword = "AMATL_HTTP_BASIC_AUTH_PASSWORD"
	envBasicAuthHosts    = "AMATL_HTTP_BASIC_AUTH_HOSTS"
)

type Resolver struct {
}

// Resolve implements layout.Resolver.
func (*Resolver) Resolve(ctx context.Context, path resolver.Path) (io.ReadCloser, error) {
	scheme := path.Scheme()

	// Only handle HTTP/HTTPS schemes
	if scheme != "http" && scheme != "https" {
		return nil, errors.Errorf("http resolver can only handle http/https schemes, got: %s", scheme)
	}

	username := os.Getenv(envBasicAuthUsername)
	password := os.Getenv(envBasicAuthPassword)

	// The credentials only go to the hosts they were declared for: a
	// document also loads resources from hosts that must not receive them
	requestPath := path
	if (username != "" || password != "") && isBasicAuthHost(ctx, path) {
		requestPath = path.WithAuth(username, password)
	}

	var buff bytes.Buffer

	req, err := http.NewRequestWithContext(ctx, "GET", requestPath.String(), &buff)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusBadRequest {
		return nil, errors.Errorf("unexpected http response status '%s' (%d)", res.Status, res.StatusCode)
	}

	return res.Body, nil
}

var warnMissingBasicAuthHosts sync.Once

// isBasicAuthHost reports whether the host of the given URL is one of the
// comma-separated hosts of AMATL_HTTP_BASIC_AUTH_HOSTS. An entry without a
// port matches the host on any port. An entry with a port only matches that
// port, which is 80 or 443 for a URL that does not name one.
func isBasicAuthHost(ctx context.Context, path resolver.Path) bool {
	rawHosts := strings.TrimSpace(os.Getenv(envBasicAuthHosts))
	if rawHosts == "" {
		warnMissingBasicAuthHosts.Do(func() {
			slog.WarnContext(ctx, "http basic auth credentials are set but not sent: list the hosts that should receive them in "+envBasicAuthHosts)
		})

		return false
	}

	u, err := path.URL()
	if err != nil {
		return false
	}

	hostname := strings.ToLower(u.Hostname())

	port := u.Port()
	if port == "" {
		switch u.Scheme {
		case "http":
			port = "80"
		case "https":
			port = "443"
		}
	}

	for _, allowed := range strings.Split(rawHosts, ",") {
		allowed = strings.ToLower(strings.TrimSpace(allowed))
		if allowed == "" {
			continue
		}

		allowedHostname, allowedPort, err := net.SplitHostPort(allowed)
		if err != nil {
			// No port in the entry. An IPv6 address comes in brackets.
			allowedHostname, allowedPort = strings.Trim(allowed, "[]"), ""
		}

		if allowedHostname != hostname {
			continue
		}

		if allowedPort == "" || allowedPort == port {
			return true
		}
	}

	return false
}

func NewResolver() *Resolver {
	return &Resolver{}
}

var _ resolver.Resolver = &Resolver{}
