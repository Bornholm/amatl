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
