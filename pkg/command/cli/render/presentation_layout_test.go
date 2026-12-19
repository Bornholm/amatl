package render

import (
	"context"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/pipeline"
)

// TestPresentationLayoutIsSelfContained checks that the presentation layout
// embeds its stylesheets from the binary, typed as CSS, and that the Mermaid
// script is the fixed version
func TestPresentationLayoutIsSelfContained(t *testing.T) {
	source := "# One\n\n---\n\n# Two\n\n```mermaid\ngraph TD; A-->B;\n```\n"

	transformer := pipeline.Pipeline(
		HTMLMiddleware(WithLayoutURL("amatl://presentation.html")),
	)

	payload := pipeline.NewPayload([]byte(source))

	if err := transformer.Transform(context.Background(), payload); err != nil {
		t.Fatalf("%+v", err)
	}

	html := string(payload.GetData())

	if e, g := 2, strings.Count(html, `rel="stylesheet" href=data:text/css;`); e != g {
		t.Errorf("expected %d embedded CSS stylesheets, got %d", e, g)
	}

	for _, unexpected := range []string{"data:text/plain", "cdnjs.cloudflare.com"} {
		if strings.Contains(html, unexpected) {
			t.Errorf("unexpected %q in html", unexpected)
		}
	}

	if !strings.Contains(html, `<script src="`+MermaidURL+`">`) {
		t.Errorf("expected the script %q in html", MermaidURL)
	}

	if !strings.Contains(MermaidURL, "/mermaid@") {
		t.Errorf("expected a fixed version in %q", MermaidURL)
	}
}
