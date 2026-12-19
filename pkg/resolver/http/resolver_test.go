package http

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/resolver"
)

func TestResolve(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/doc.md", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method %s", r.Method)
		}

		_, _ = io.WriteString(w, "# Remote")
	})
	mux.HandleFunc("/moved.md", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/doc.md", http.StatusFound)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	for _, path := range []string{"/doc.md", "/moved.md"} {
		reader, err := NewResolver().Resolve(context.Background(), resolver.Path(server.URL+path))
		if err != nil {
			t.Fatalf("%s: %+v", path, err)
		}

		data, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("%s: %+v", path, err)
		}

		if err := reader.Close(); err != nil {
			t.Fatalf("%s: %+v", path, err)
		}

		if e, g := "# Remote", string(data); e != g {
			t.Errorf("%s: expected %q, got %q", path, e, g)
		}
	}
}

func TestResolveStatus(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusUnauthorized, http.StatusInternalServerError} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
		}))

		_, err := NewResolver().Resolve(context.Background(), resolver.Path(server.URL))

		server.Close()

		if err == nil || !strings.Contains(err.Error(), http.StatusText(status)) {
			t.Errorf("%d: expected an error naming the status, got %v", status, err)
		}
	}
}

func TestResolveUnsupportedScheme(t *testing.T) {
	for _, path := range []string{"file:///tmp/doc.md", "ftp://example.com/doc.md", "doc.md"} {
		_, err := NewResolver().Resolve(context.Background(), resolver.Path(path))
		if err == nil || !strings.Contains(err.Error(), "http/https") {
			t.Errorf("%s: expected a scheme error, got %v", path, err)
		}
	}
}
