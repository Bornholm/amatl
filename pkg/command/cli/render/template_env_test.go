package render

import (
	"context"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/pipeline"
)

// TestTemplateCannotReadEnvironment checks that a document template has no
// function to read the environment of the process
func TestTemplateCannotReadEnvironment(t *testing.T) {
	t.Setenv("AMATL_TEST_SECRET", "s3cret")

	for _, source := range []string{
		`{{ env "AMATL_TEST_SECRET" }}`,
		`{{ expandenv "$AMATL_TEST_SECRET" }}`,
	} {
		transformer := pipeline.Pipeline(TemplateMiddleware())

		payload := pipeline.NewPayload([]byte(source))

		err := transformer.Transform(context.Background(), payload)
		if err == nil {
			t.Fatalf("%s: expected an error, got %q", source, payload.GetData())
		}

		if !strings.Contains(err.Error(), "not defined") {
			t.Errorf("%s: unexpected error: %+v", source, err)
		}
	}
}
