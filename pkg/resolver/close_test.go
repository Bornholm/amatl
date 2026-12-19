package resolver

import (
	"context"
	"errors"
	"testing"
)

type failingCloser struct{}

func (failingCloser) Close() error {
	return errors.New("boom")
}

// TestCloseReaderDoesNotPanic checks that a failure to close a resource
// that has been read is not fatal
func TestCloseReaderDoesNotPanic(t *testing.T) {
	CloseReader(context.Background(), failingCloser{}, "test")
}
