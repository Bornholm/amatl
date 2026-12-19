package http

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/Bornholm/amatl/pkg/resolver"
)

func TestResolveBasicAuthHosts(t *testing.T) {
	var gotAuth atomic.Bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _, ok := r.BasicAuth()
		gotAuth.Store(ok)
	}))
	defer server.Close()

	serverURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("%+v", err)
	}

	testCases := []struct {
		name     string
		hosts    string
		expected bool
	}{
		{name: "no host declared", hosts: "", expected: false},
		{name: "another host", hosts: "example.com", expected: false},
		{name: "host with port", hosts: serverURL.Host, expected: true},
		{name: "host without port", hosts: serverURL.Hostname(), expected: true},
		{name: "host with another port", hosts: serverURL.Hostname() + ":1", expected: false},
		{name: "host among others", hosts: "example.com, " + serverURL.Hostname() + " ,", expected: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(envBasicAuthUsername, "user")
			t.Setenv(envBasicAuthPassword, "secret")
			t.Setenv(envBasicAuthHosts, tc.hosts)

			gotAuth.Store(false)

			reader, err := NewResolver().Resolve(context.Background(), resolver.Path(server.URL+"/doc.md"))
			if err != nil {
				t.Fatalf("%+v", err)
			}

			if _, err := io.Copy(io.Discard, reader); err != nil {
				t.Fatalf("%+v", err)
			}

			if err := reader.Close(); err != nil {
				t.Fatalf("%+v", err)
			}

			if g := gotAuth.Load(); g != tc.expected {
				t.Errorf("credentials sent: expected %v, got %v", tc.expected, g)
			}
		})
	}
}

func TestIsBasicAuthHost(t *testing.T) {
	testCases := []struct {
		hosts    string
		url      string
		expected bool
	}{
		// Default ports
		{hosts: "docs.example.com:443", url: "https://docs.example.com/doc.md", expected: true},
		{hosts: "docs.example.com:80", url: "http://docs.example.com/doc.md", expected: true},
		{hosts: "docs.example.com:443", url: "http://docs.example.com/doc.md", expected: false},
		{hosts: "docs.example.com:80", url: "https://docs.example.com/doc.md", expected: false},
		{hosts: "docs.example.com", url: "https://docs.example.com:8443/doc.md", expected: true},
		{hosts: "docs.example.com:8443", url: "https://docs.example.com/doc.md", expected: false},
		// Case
		{hosts: "Docs.Example.COM", url: "https://docs.example.com/doc.md", expected: true},
		// Another host, a suffix or a prefix of the declared one
		{hosts: "example.com", url: "https://docs.example.com/doc.md", expected: false},
		{hosts: "docs.example.com", url: "https://docs.example.com.evil.test/doc.md", expected: false},
		// IPv6
		{hosts: "[::1]", url: "http://[::1]:8080/doc.md", expected: true},
		{hosts: "::1", url: "http://[::1]/doc.md", expected: true},
		{hosts: "[::1]:8080", url: "http://[::1]:8080/doc.md", expected: true},
		{hosts: "[::1]:8080", url: "http://[::1]/doc.md", expected: false},
	}

	for _, tc := range testCases {
		t.Run(tc.hosts+" "+tc.url, func(t *testing.T) {
			t.Setenv(envBasicAuthHosts, tc.hosts)

			if g := isBasicAuthHost(context.Background(), resolver.Path(tc.url)); g != tc.expected {
				t.Errorf("expected %v, got %v", tc.expected, g)
			}
		})
	}
}
