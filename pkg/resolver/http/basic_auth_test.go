package http

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Bornholm/amatl/pkg/resolver"
)

func TestResolveBasicAuthHosts(t *testing.T) {
	var gotAuth bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _, gotAuth = r.BasicAuth()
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

			gotAuth = false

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

			if gotAuth != tc.expected {
				t.Errorf("credentials sent: expected %v, got %v", tc.expected, gotAuth)
			}
		})
	}
}
