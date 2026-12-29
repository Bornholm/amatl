package render

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/markdown/directive/attrs"
	"github.com/Bornholm/amatl/pkg/markdown/directive/toc"
	"github.com/Bornholm/amatl/pkg/pipeline"
	"github.com/Bornholm/amatl/pkg/resolver"
)

// TestDirectiveWarnings checks that a directive that ends up with no
// output is reported, once, with its place
func TestDirectiveWarnings(t *testing.T) {
	testCases := []struct {
		Name     string
		Document string
		Included string
		// Expected are the parts of the only warning, none for no warning
		Expected []string
	}{
		{
			Name:     "known directives",
			Document: "# A\n\n:toc{}\n\n:attrs{class=\"a\"}\n\ntext\n\n:include{url=\"./part.md\", select=\"h2#b\"}\n",
			Included: "## B\n",
		},
		{
			Name:     "unknown directive",
			Document: "---\ntitle: T\n---\n\n# A\n\n:tocc{}\n",
			Expected: []string{"unknown directive ':tocc{}'", "doc.md", "line=7"},
		},
		{
			Name:     "unknown directive in an included file",
			Document: "# A\n\n:include{url=\"./part.md\"}\n",
			Included: "## B\n\n:nope{a=1}\n",
			Expected: []string{"unknown directive ':nope{}'", "part.md", "line=3"},
		},
		{
			Name:     "selector without a match",
			Document: "# A\n\n:include{url=\"./part.md\", select=\"h2#c\"}\n",
			Included: "## B\n",
			Expected: []string{"matches nothing", "select=h2#c", "part.md", "doc.md", "line=3"},
		},
		{
			Name:     "include written by a template",
			Document: "# A\n\n:include{url=\"{{ \"./part.md\" }}\"}\n",
			Included: "## B\n",
			Expected: []string{"written by a template", "url=./part.md"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "doc.md")

			for path, content := range map[string]string{source: tc.Document, filepath.Join(dir, "part.md"): tc.Included} {
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatalf("%+v", err)
				}
			}

			var logs bytes.Buffer

			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn})))
			t.Cleanup(func() { slog.SetDefault(previous) })

			transformer := pipeline.Pipeline(
				MarkdownMiddleware(
					WithSourcePath(resolver.Path(source)),
					WithIgnoredDirectives(toc.Type, attrs.Type),
				),
				TemplateMiddleware(),
				HTMLMiddleware(
					WithMarkdownTransformerOptions(WithSourcePath(resolver.Path(source))),
				),
			)

			ctx := resolver.WithWorkDir(context.Background(), resolver.Path(dir))
			if err := transformer.Transform(ctx, pipeline.NewPayload([]byte(tc.Document))); err != nil {
				t.Fatalf("%+v", err)
			}

			expectedCount := min(len(tc.Expected), 1)
			if g := strings.Count(logs.String(), "level=WARN"); g != expectedCount {
				t.Fatalf("expected %d warning, got %d:\n%s", expectedCount, g, logs.String())
			}

			for _, part := range tc.Expected {
				if !strings.Contains(logs.String(), part) {
					t.Errorf("expected %q in:\n%s", part, logs.String())
				}
			}
		})
	}
}
