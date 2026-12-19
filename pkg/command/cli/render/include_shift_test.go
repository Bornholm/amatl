package render

import (
	"strings"
	"testing"
)

// TestIncludeNegativeShiftHeadings checks that a negative shift stops at
// the first heading level instead of producing a level below it
func TestIncludeNegativeShiftHeadings(t *testing.T) {
	html, err := transformContainerTestData(t, "testdata/include-shift-negative")
	if err != nil {
		t.Fatalf("%+v", err)
	}

	for _, expected := range []string{
		`<h1 id="second">Second</h1>`,
		`<h1 id="fourth">Fourth</h1>`,
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("expected %q in html:\n%s", expected, html)
		}
	}
}
