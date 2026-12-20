package render

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/pipeline"
)

// TestTemplateFrontMatter checks that the template step renders the string
// values of the front matter, and that the body reads the rendered values
func TestTemplateFrontMatter(t *testing.T) {
	meta := map[string]any{
		"title":   "Version {{ .Vars.version }}",
		"count":   3,
		"draft":   true,
		"literal": `{{ "{{" }} kept }}`,
		"links": []any{
			map[string]any{
				"label": "v{{ .Vars.version }}",
				"href":  "https://example.com/{{ .Vars.version }}",
			},
			"plain",
		},
		"nested": map[string]any{
			"upper": "{{ upper .Vars.version }}",
		},
	}

	payload := pipeline.NewPayload([]byte("# {{ .Meta.title }}"))
	payload.SetAttribute(attrMeta, meta)

	transformer := pipeline.Pipeline(TemplateMiddleware(WithVars(map[string]any{"version": "1.2b"})))

	if err := transformer.Transform(context.Background(), payload); err != nil {
		t.Fatalf("%+v", err)
	}

	if e, g := "# Version 1.2b", string(payload.GetData()); e != g {
		t.Errorf("body: expected %q, got %q", e, g)
	}

	rendered, ok := pipeline.GetAttribute[map[string]any](payload, attrMeta)
	if !ok {
		t.Fatal("expected the front matter on the payload")
	}

	expected := map[string]any{
		"title":   "Version 1.2b",
		"count":   3,
		"draft":   true,
		"literal": "{{ kept }}",
		"links": []any{
			map[string]any{
				"label": "v1.2b",
				"href":  "https://example.com/1.2b",
			},
			"plain",
		},
		"nested": map[string]any{
			"upper": "1.2B",
		},
	}

	if !reflect.DeepEqual(expected, rendered) {
		t.Errorf("front matter: expected %#v, got %#v", expected, rendered)
	}

	// The front matter given to the step is left as it was
	if e, g := "Version {{ .Vars.version }}", meta["title"]; e != g {
		t.Errorf("source front matter: expected %q, got %q", e, g)
	}
}

// TestTemplateFrontMatterDelimiters checks that the front matter follows
// the delimiters of the document
func TestTemplateFrontMatterDelimiters(t *testing.T) {
	payload := pipeline.NewPayload([]byte("body"))
	payload.SetAttribute(attrMeta, map[string]any{
		"title": "<% .Vars.name %> and {{ kept }}",
	})

	transformer := pipeline.Pipeline(TemplateMiddleware(
		WithVars(map[string]any{"name": "amatl"}),
		WithDelimiters("<%", "%>"),
	))

	if err := transformer.Transform(context.Background(), payload); err != nil {
		t.Fatalf("%+v", err)
	}

	rendered, _ := pipeline.GetAttribute[map[string]any](payload, attrMeta)

	if e, g := "amatl and {{ kept }}", rendered["title"]; e != g {
		t.Errorf("expected %q, got %q", e, g)
	}
}

// TestTemplateFrontMatterError checks that a failing value is named in the
// error, with the hint on literal delimiters
func TestTemplateFrontMatterError(t *testing.T) {
	payload := pipeline.NewPayload([]byte("body"))
	payload.SetAttribute(attrMeta, map[string]any{
		"links": []any{
			map[string]any{"label": "{{ unknown }}"},
		},
	})

	err := pipeline.Pipeline(TemplateMiddleware()).Transform(context.Background(), payload)
	if err == nil {
		t.Fatal("expected an error")
	}

	for _, expected := range []string{"front matter", "key 'links'", "item 0", "key 'label'", "--template-left-delimiter"} {
		if !strings.Contains(err.Error(), expected) {
			t.Errorf("expected %q in error: %v", expected, err)
		}
	}
}
