package http

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/pkg/errors"
)

const (
	envBasicAuthUsername = "AMATL_HTTP_BASIC_AUTH_USERNAME"
	envBasicAuthPassword = "AMATL_HTTP_BASIC_AUTH_PASSWORD"
	envBasicAuthHosts    = "AMATL_HTTP_BASIC_AUTH_HOSTS"
)

type Resolver struct {
	// transport sends the requests, http.DefaultTransport when nil
	transport http.RoundTripper
}

// Resolve implements layout.Resolver.
func (r *Resolver) Resolve(ctx context.Context, path resolver.Path) (io.ReadCloser, error) {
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

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestPath.String(), nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	timeout, err := requestTimeout()
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// The timeout covers the whole exchange, the read of the body included
	client := &http.Client{Timeout: timeout, Transport: r.transport}

	res, err := client.Do(req)
	if err != nil {
		// Other timeouts end a request, and are not the one that the
		// variable sets: a deadline of the caller, or the limits of the
		// transport on the connection and on the TLS handshake. net/http
		// marks the timeout of the client in the message of its error.
		if os.IsTimeout(err) && ctx.Err() == nil && strings.Contains(err.Error(), "Client.Timeout") {
			return nil, errors.Wrapf(err, "http request exceeded the timeout of %s, which %s changes", timeout, envTimeout)
		}

		return nil, errors.WithStack(err)
	}

	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusBadRequest {
		if err := res.Body.Close(); err != nil {
			slog.WarnContext(ctx, "could not close http response body", slog.Any("error", err))
		}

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

const (
	// envTimeout names the variable that sets the timeout of a request, as
	// a Go duration such as "30s" or "2m"
	envTimeout = "AMATL_HTTP_TIMEOUT"

	// DefaultTimeout bounds a request when AMATL_HTTP_TIMEOUT is not set,
	// so that a server that never answers does not hang the render
	DefaultTimeout = time.Minute
)

func requestTimeout() (time.Duration, error) {
	raw := os.Getenv(envTimeout)
	if raw == "" {
		return DefaultTimeout, nil
	}

	timeout, err := time.ParseDuration(raw)
	if err != nil {
		return 0, errors.Wrapf(err, "could not parse %s", envTimeout)
	}

	if timeout <= 0 {
		return 0, errors.Errorf("%s must be a positive duration, got '%s'", envTimeout, raw)
	}

	return timeout, nil
}

func NewResolver() *Resolver {
	return &Resolver{}
}

var _ resolver.Resolver = &Resolver{}
