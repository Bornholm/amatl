//go:build !wasip1

package render

import (
	"math"
	"testing"
)

func TestPrintParamsPageSize(t *testing.T) {
	params := printParams(NewPDFTransformerOptions(), "", "")

	// A4, in inches
	if math.Abs(params.PaperWidth-8.27) > 0.01 || math.Abs(params.PaperHeight-11.69) > 0.01 {
		t.Errorf("expected an A4 page, got %f x %f", params.PaperWidth, params.PaperHeight)
	}

	if !params.PreferCSSPageSize {
		t.Error("expected an @page rule of the document to win over the default size")
	}
}
