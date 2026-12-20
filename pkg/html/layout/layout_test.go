package layout

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/resolver"
	_ "github.com/Bornholm/amatl/pkg/resolver/all"
)

type resolverFunc func(ctx context.Context, path resolver.Path) (io.ReadCloser, error)

func (fn resolverFunc) Resolve(ctx context.Context, path resolver.Path) (io.ReadCloser, error) {
	return fn(ctx, path)
}

const relativeLayout = `{{ resolve .Context "./note.txt" "text/plain" }}`

func writeFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("%+v", err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("%+v", err)
	}
}

// A layout read from a file resolves a relative path from its own directory
func TestRenderResolvesFromLayoutDirectory(t *testing.T) {
	documentDir := t.TempDir()
	layoutDir := t.TempDir()

	writeFile(t, filepath.Join(documentDir, "note.txt"), "document")
	writeFile(t, filepath.Join(layoutDir, "note.txt"), "layout")
	writeFile(t, filepath.Join(layoutDir, "layout.html"), relativeLayout)

	ctx := resolver.WithWorkDir(context.Background(), resolver.Path(documentDir))

	var out bytes.Buffer
	if err := Render(ctx, &out, nil, WithURL(filepath.Join(layoutDir, "layout.html"))); err != nil {
		t.Fatalf("%+v", err)
	}

	// base64 of "layout"
	if e, g := "bGF5b3V0", out.String(); !strings.Contains(g, e) {
		t.Errorf("expected the note of the layout directory, got '%s'", g)
	}
}

// A built-in layout has no directory: a relative path resolves from the
// working directory of the caller, the directory of the document
func TestRenderResolvesFromDocumentDirectoryForBuiltinLayout(t *testing.T) {
	documentDir := t.TempDir()

	writeFile(t, filepath.Join(documentDir, "note.txt"), "document")

	builtin := resolver.DefaultResolver.Extend(
		func() (string, resolver.Resolver) {
			return "amatl", resolverFunc(func(ctx context.Context, path resolver.Path) (io.ReadCloser, error) {
				return io.NopCloser(strings.NewReader(relativeLayout)), nil
			})
		},
	)

	ctx := resolver.WithWorkDir(context.Background(), resolver.Path(documentDir))

	var out bytes.Buffer
	if err := Render(ctx, &out, nil, WithURL("amatl://any.html"), WithResolver(builtin)); err != nil {
		t.Fatalf("%+v", err)
	}

	// base64 of "document"
	if e, g := "ZG9jdW1lbnQ", out.String(); !strings.Contains(g, e) {
		t.Errorf("expected the note of the document directory, got '%s'", g)
	}
}

// The resolve function of a layout reads through the resolver given to
// WithResolver, like the layout itself
func TestRenderResolvesThroughGivenResolver(t *testing.T) {
	given := resolver.DefaultResolver.Extend(
		func() (string, resolver.Resolver) {
			return "amatl", resolverFunc(func(ctx context.Context, path resolver.Path) (io.ReadCloser, error) {
				if path.Host() == "note.txt" {
					return io.NopCloser(strings.NewReader("given")), nil
				}

				return io.NopCloser(strings.NewReader(`{{ resolve .Context "amatl://note.txt" "text/plain" }}`)), nil
			})
		},
	)

	var out bytes.Buffer
	if err := Render(context.Background(), &out, nil, WithURL("amatl://any.html"), WithResolver(given)); err != nil {
		t.Fatalf("%+v", err)
	}

	// base64 of "given"
	if e, g := "Z2l2ZW4", out.String(); !strings.Contains(g, e) {
		t.Errorf("expected the note of the given resolver, got '%s'", g)
	}
}

func TestHasDirectory(t *testing.T) {
	testCases := map[string]bool{
		"amatl://website.html":            false,
		"stdin://":                        false,
		"layout.html":                     true,
		"file:///tmp/layout.html":         true,
		"https://example.com/layout.html": true,
	}

	for path, expected := range testCases {
		if g := hasDirectory(resolver.Path(path)); expected != g {
			t.Errorf("'%s': expected %v, got %v", path, expected, g)
		}
	}
}
