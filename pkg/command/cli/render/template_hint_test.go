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
