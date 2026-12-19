package render

import (
	"context"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/pipeline"
)

// TestTemplateErrorHint checks that a document quoting template code fails
// with an error that says how to write a literal "{{"
func TestTemplateErrorHint(t *testing.T) {
	for _, source := range []string{
		"Inline `{{ foo }}`",     // fails at parse
		"image: {{ .Values.x }}", // fails at execution
	} {
		transformer := pipeline.Pipeline(TemplateMiddleware())

		err := transformer.Transform(context.Background(), pipeline.NewPayload([]byte(source)))
		if err == nil {
			t.Fatalf("%s: expected an error", source)
		}

		if !strings.Contains(err.Error(), "--template-left-delimiter") {
			t.Errorf("%s: expected a hint in error: %v", source, err)
		}
	}

	// The escape the hint gives must work
	payload := pipeline.NewPayload([]byte(`image: {{ "{{" }} .Values.x }}`))

	if err := pipeline.Pipeline(TemplateMiddleware()).Transform(context.Background(), payload); err != nil {
		t.Fatalf("%+v", err)
	}

	if e, g := "image: {{ .Values.x }}", string(payload.GetData()); e != g {
		t.Errorf("expected %q, got %q", e, g)
	}
}

// TestTemplateErrorHintWithDelimiters checks that the hint is written with
// the delimiters of the document, and that the escape it gives works
func TestTemplateErrorHintWithDelimiters(t *testing.T) {
	newTransformer := func() pipeline.Transformer {
		return pipeline.Pipeline(TemplateMiddleware(WithDelimiters("<%", "%>")))
	}

	err := newTransformer().Transform(context.Background(), pipeline.NewPayload([]byte("<% foo %>")))
	if err == nil {
		t.Fatal("expected an error")
	}

	if expected := `a literal "<%" must be written <% "<%" %>`; !strings.Contains(err.Error(), expected) {
		t.Errorf("expected %q in error: %v", expected, err)
	}

	payload := pipeline.NewPayload([]byte(`<% "<%" %> foo %> and {{ bar }}`))

	if err := newTransformer().Transform(context.Background(), payload); err != nil {
		t.Fatalf("%+v", err)
	}

	if e, g := "<% foo %> and {{ bar }}", string(payload.GetData()); e != g {
		t.Errorf("expected %q, got %q", e, g)
	}
}
