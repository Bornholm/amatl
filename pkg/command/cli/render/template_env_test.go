package render

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/pipeline"
)

// TestTemplateCannotReadEnvironment checks that a document template has no
// function to read the environment of the process or to make a DNS lookup
func TestTemplateCannotReadEnvironment(t *testing.T) {
	t.Setenv("AMATL_TEST_SECRET", "s3cret")

	for _, source := range []string{
		`{{ env "AMATL_TEST_SECRET" }}`,
		`{{ expandenv "$AMATL_TEST_SECRET" }}`,
		`{{ getHostByName "localhost" }}`,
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

// TestLayoutCannotReadEnvironment checks the same for a layout template
func TestLayoutCannotReadEnvironment(t *testing.T) {
	t.Setenv("AMATL_TEST_SECRET", "s3cret")

	for _, layout := range []string{
		`{{ env "AMATL_TEST_SECRET" }}{{ .Body }}`,
		`{{ expandenv "$AMATL_TEST_SECRET" }}{{ .Body }}`,
		`{{ getHostByName "localhost" }}{{ .Body }}`,
	} {
		layoutPath := filepath.Join(t.TempDir(), "layout.html")

		if err := os.WriteFile(layoutPath, []byte(layout), 0o644); err != nil {
			t.Fatalf("%+v", err)
		}

		transformer := pipeline.Pipeline(HTMLMiddleware(WithLayoutURL(layoutPath)))

		payload := pipeline.NewPayload([]byte("# Title\n"))

		err := transformer.Transform(context.Background(), payload)
		if err == nil {
			t.Fatalf("%s: expected an error, got %q", layout, payload.GetData())
		}

		if !strings.Contains(err.Error(), "not defined") {
			t.Errorf("%s: unexpected error: %+v", layout, err)
		}
	}
}
