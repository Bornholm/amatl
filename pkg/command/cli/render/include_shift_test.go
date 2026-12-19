package render

import (
	"strings"
	"testing"
)

// TestIncludeShiftHeadingsBounds checks that a shift stops at the first and
// at the sixth heading level, instead of producing a level outside of them
func TestIncludeShiftHeadingsBounds(t *testing.T) {
	html, err := transformContainerTestData(t, "testdata/include-shift-bounds")
	if err != nil {
		t.Fatalf("%+v", err)
	}

	for _, expected := range []string{
		`<h1 id="second">Second</h1>`,
		`<h1 id="fourth">Fourth</h1>`,
		`<h6 id="sixth">Sixth</h6>`,
		// A quoted value reaches the transformer as it is written, and
		// adding a level to the largest integer would overflow
		`<h6 id="huge">Huge</h6>`,
		`<h1 id="tiny">Tiny</h1>`,
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("expected %q in html:\n%s", expected, html)
		}
	}
}
