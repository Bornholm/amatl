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
	if (username != "" || password != "") && isBasicAuthHost(ctx, path.Host()) {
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

// isBasicAuthHost reports whether the given host, with or without its port,
// is one of the comma-separated hosts of AMATL_HTTP_BASIC_AUTH_HOSTS. An
// entry with a port only matches that port.
func isBasicAuthHost(ctx context.Context, host string) bool {
	rawHosts := strings.TrimSpace(os.Getenv(envBasicAuthHosts))
	if rawHosts == "" {
		warnMissingBasicAuthHosts.Do(func() {
			slog.WarnContext(ctx, "http basic auth credentials are set but not sent: list the hosts that should receive them in "+envBasicAuthHosts)
		})

		return false
	}

	host = strings.ToLower(host)

	hostname := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		hostname = h
	}

	for _, allowed := range strings.Split(rawHosts, ",") {
		allowed = strings.ToLower(strings.TrimSpace(allowed))
		if allowed == "" {
			continue
		}

		if allowed == host || allowed == hostname {
			return true
		}
	}

	return false
}

func NewResolver() *Resolver {
	return &Resolver{}
}

var _ resolver.Resolver = &Resolver{}
