package dataurl

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/markdown/directive/container"
	"github.com/Bornholm/amatl/pkg/pipeline"
	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	// Register the resolver of local files
	_ "github.com/Bornholm/amatl/pkg/resolver/file"
)

// transform parses the given markdown with the data URL transformer,
// resolving the relative paths against the testdata directory
func transform(t *testing.T, source string) ast.Node {
	t.Helper()

	workDir, err := resolver.Path("testdata").Abs()
	if err != nil {
		t.Fatalf("%+v", err)
	}

	markdown := goldmark.New(goldmark.WithExtensions(&container.Extension{}))

	parse := markdown.Parser()
	parse.AddOptions(parser.WithASTTransformers(util.Prioritized(&Transformer{}, 0)))

	ctx := resolver.WithWorkDir(context.Background(), workDir)
	pc := pipeline.WithContext(ctx, parser.NewContext())

	return parse.Parse(text.NewReader([]byte(source)), parser.WithContext(pc))
}

// findImage returns the destination of the first image of the document
func findImage(t *testing.T, document ast.Node) string {
	t.Helper()

	var destination string

	_ = ast.Walk(document, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if image, ok := n.(*ast.Image); ok && entering {
			destination = string(image.Destination)
			return ast.WalkStop, nil
		}

		return ast.WalkContinue, nil
	})

	if destination == "" {
		t.Fatal("expected an image")
	}

	return destination
}

func expectedDataURL(t *testing.T, mimeType string, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("%+v", err)
	}

	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)
}

func TestTransformImage(t *testing.T) {
	testCases := []struct {
		name     string
		source   string
		file     string
		mimeType string
	}{
		{name: "png, type read from the content", source: "![pixel](./pixel.png)", file: "pixel.png", mimeType: "image/png"},
		{name: "svg, type read from the extension", source: "![img](./img.svg)", file: "img.svg", mimeType: "image/svg+xml"},
		{name: "percent-encoded destination", source: "![img](./with%20space.svg)", file: "with space.svg", mimeType: "image/svg+xml"},
		{name: "destination in angle brackets", source: "![img](<./with space.svg>)", file: "with space.svg", mimeType: "image/svg+xml"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			destination := findImage(t, transform(t, tc.source))

			if e, g := expectedDataURL(t, tc.mimeType, tc.file), destination; e != g {
				t.Errorf("expected %q, got %q", e, g)
			}
		})
	}
}

func TestTransformContainerBackground(t *testing.T) {
	document := transform(t, ":::card{bg=\"./pixel.png\"}\nContent\n:::\n")

	var background string

	_ = ast.Walk(document, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if node, ok := n.(*container.Node); ok && entering {
			if value, exists := node.AttributeString(container.AttrNameBackground); exists {
				background = string(value.([]byte))
			}
		}

		return ast.WalkContinue, nil
	})

	if e, g := expectedDataURL(t, "image/png", "pixel.png"), background; e != g {
		t.Errorf("expected %q, got %q", e, g)
	}
}

func TestTransformMissingResource(t *testing.T) {
	defer func() {
		recovered := recover()

		err, ok := recovered.(error)
		if !ok {
			t.Fatalf("expected a panic with an error, got %v", recovered)
		}

		if !strings.Contains(err.Error(), "could not resolve resource './missing.png'") {
			t.Errorf("unexpected error: %+v", err)
		}
	}()

	transform(t, "![missing](./missing.png)")
}
