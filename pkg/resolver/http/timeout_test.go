package http

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Bornholm/amatl/pkg/resolver"
)

func TestResolveTimeout(t *testing.T) {
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Never answer, until the test ends
		<-release
	}))
	defer server.Close()
	defer close(release)

	t.Setenv(envTimeout, "50ms")

	// The context only keeps the test from hanging if the timeout is lost
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := NewResolver().Resolve(ctx, resolver.Path(server.URL))
	if err == nil {
		t.Fatal("expected an error")
	}

	if ctx.Err() != nil {
		t.Fatalf("the request was stopped by the context of the test, not by its timeout: %v", err)
	}

	if !strings.Contains(err.Error(), envTimeout) {
		t.Errorf("expected the error to name %s: %v", envTimeout, err)
	}
}

// TestResolveTimeoutCoversBody checks that the timeout also bounds the read
// of a body that the server starts and never finishes
func TestResolveTimeoutCoversBody(t *testing.T) {
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "partial")

		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}

		<-release
	}))
	defer server.Close()
	defer close(release)

	t.Setenv(envTimeout, "100ms")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	reader, err := NewResolver().Resolve(ctx, resolver.Path(server.URL))
	if err != nil {
		t.Fatalf("%+v", err)
	}
	defer reader.Close()

	if _, err := io.ReadAll(reader); err == nil {
		t.Fatal("expected the read of the body to fail")
	}

	if ctx.Err() != nil {
		t.Fatal("the read was stopped by the context of the test, not by the timeout")
	}
}

func TestResolveInvalidTimeout(t *testing.T) {
	for _, raw := range []string{"soon", "0s", "-1s"} {
		t.Setenv(envTimeout, raw)

		_, err := NewResolver().Resolve(context.Background(), resolver.Path("http://127.0.0.1:1/"))
		if err == nil || !strings.Contains(err.Error(), envTimeout) {
			t.Errorf("%s: expected an error naming %s, got %v", raw, envTimeout, err)
		}
	}
}

func TestResolveErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer server.Close()

	_, err := NewResolver().Resolve(context.Background(), resolver.Path(server.URL))
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("expected a 404 error, got %v", err)
	}
}

// TestResolveCallerDeadline checks that a deadline of the caller is not
// reported as the timeout of the resolver
func TestResolveCallerDeadline(t *testing.T) {
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	defer server.Close()
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := NewResolver().Resolve(ctx, resolver.Path(server.URL))
	if err == nil {
		t.Fatal("expected an error")
	}

	if strings.Contains(err.Error(), envTimeout) {
		t.Errorf("unexpected mention of %s: %v", envTimeout, err)
	}
}

type recordingBody struct {
	io.Reader
	closed bool
}

func (b *recordingBody) Close() error {
	b.closed = true
	return nil
}

type roundTripperFunc func(req *http.Request) (*http.Response, error)

func (fn roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

// TestResolveClosesErrorBody checks that the body of a response with an
// error status is closed, as the caller never gets it
func TestResolveClosesErrorBody(t *testing.T) {
	body := &recordingBody{Reader: strings.NewReader("not found")}

	r := &Resolver{
		transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				Status:     "404 Not Found",
				StatusCode: http.StatusNotFound,
				Body:       body,
				Request:    req,
			}, nil
		}),
	}

	_, err := r.Resolve(context.Background(), resolver.Path("http://example.test/doc.md"))
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("expected a 404 error, got %v", err)
	}

	if !body.closed {
		t.Error("expected the body of the error response to be closed")
	}
}

type transportTimeout struct{}

func (transportTimeout) Error() string   { return "dial tcp: i/o timeout" }
func (transportTimeout) Timeout() bool   { return true }
func (transportTimeout) Temporary() bool { return true }

// TestResolveTransportTimeout checks that a timeout of the transport, such
// as the one on the connection, is not reported as the timeout of the
// resolver
func TestResolveTransportTimeout(t *testing.T) {
	r := &Resolver{
		transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			return nil, transportTimeout{}
		}),
	}

	_, err := r.Resolve(context.Background(), resolver.Path("http://example.test/doc.md"))
	if err == nil {
		t.Fatal("expected an error")
	}

	if strings.Contains(err.Error(), envTimeout) {
		t.Errorf("unexpected mention of %s: %v", envTimeout, err)
	}
}
