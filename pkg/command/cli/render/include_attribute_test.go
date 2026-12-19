package render

import (
	"strings"
	"testing"
)

// TestIncludeInvalidIntAttribute checks that a shiftHeadings or fromHeadings
// value that is not an integer fails the render instead of being ignored
func TestIncludeInvalidIntAttribute(t *testing.T) {
	testCases := []struct {
		dir      string
		expected string
	}{
		{
			dir:      "testdata/include-invalid-shift",
			expected: "invalid value 'abc' for 'shiftHeadings' attribute",
		},
		{
			dir:      "testdata/include-invalid-from",
			expected: "invalid value '1.5' for 'fromHeadings' attribute",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.dir, func(t *testing.T) {
			_, err := transformContainerTestData(t, tc.dir)
			if err == nil {
				t.Fatal("expected an error")
			}

			if !strings.Contains(err.Error(), tc.expected) {
				t.Errorf("expected %q in error: %+v", tc.expected, err)
			}
		})
	}
}

// TestIncludeValidIntAttribute checks that an integer value is applied, quoted
// or not, and that an include without the attributes is left as it is
func TestIncludeValidIntAttribute(t *testing.T) {
	html, err := transformContainerTestData(t, "testdata/include-valid-int")
	if err != nil {
		t.Fatalf("%+v", err)
	}

	for _, expected := range []string{
		// shiftHeadings=2
		`<h3 id="first">First</h3>`,
		`<h4 id="second">Second</h4>`,
		// no attribute
		`<h3 id="other">Other</h3>`,
		// fromHeadings="2", which drops the first level
		`<h2 id="second-1">Second</h2>`,
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("expected %q in html:\n%s", expected, html)
		}
	}

	if strings.Contains(html, `<h1 id="first`) {
		t.Errorf("unexpected level 1 heading 'First' in html:\n%s", html)
	}
}
