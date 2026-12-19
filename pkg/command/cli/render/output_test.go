package render

import (
	"context"
	"strings"
	"testing"

	"github.com/pkg/errors"
)

type failingOutput struct {
	writeErr error
	closeErr error
	closed   bool
}

func (o *failingOutput) Write(data []byte) (int, error) {
	if o.writeErr != nil {
		return 0, o.writeErr
	}

	return len(data), nil
}

func (o *failingOutput) Close() error {
	o.closed = true
	return o.closeErr
}

// TestWriteAndCloseReturnsErrors checks that a failure to write or to close
// the output comes back as an error, and that the output is closed either way
func TestWriteAndCloseReturnsErrors(t *testing.T) {
	testCases := []struct {
		name     string
		output   *failingOutput
		expected string
	}{
		{name: "success", output: &failingOutput{}},
		{name: "close fails", output: &failingOutput{closeErr: errors.New("disk full")}, expected: "could not close output: disk full"},
		{name: "write fails", output: &failingOutput{writeErr: errors.New("read-only")}, expected: "could not write output: read-only"},
		{
			name:     "both fail",
			output:   &failingOutput{writeErr: errors.New("read-only"), closeErr: errors.New("disk full")},
			expected: "could not write output: read-only",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := writeAndClose(context.Background(), tc.output, []byte("data"))

			switch {
			case tc.expected == "" && err != nil:
				t.Errorf("unexpected error: %+v", err)
			case tc.expected != "" && (err == nil || !strings.Contains(err.Error(), tc.expected)):
				t.Errorf("expected error %q, got %v", tc.expected, err)
			}

			if !tc.output.closed {
				t.Error("expected the output to be closed")
			}
		})
	}
}
