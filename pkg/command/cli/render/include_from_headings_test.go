package render

import (
	"strings"
	"testing"
)

// TestIncludeFromHeadings checks that fromHeadings drops every node of the
// sections above the given level, and not only the first one
func TestIncludeFromHeadings(t *testing.T) {
	html, err := transformContainerTestData(t, "testdata/include-from-headings")
	if err != nil {
		t.Fatalf("%+v", err)
	}

	for _, expected := range []string{"Main", "Sub", "Kept text", "Deep", "Deep text", "Second sub", "Kept too"} {
		if !strings.Contains(html, expected) {
			t.Errorf("expected %q in html:\n%s", expected, html)
		}
	}

	for _, unexpected := range []string{"Preamble", "Title", "Intro one", "Intro two", "Other", "Dropped again"} {
		if strings.Contains(html, unexpected) {
			t.Errorf("unexpected %q in html:\n%s", unexpected, html)
		}
	}
}
