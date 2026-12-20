package stdin

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/resolver"
)

func TestResolve(t *testing.T) {
	reader, err := NewResolver().Resolve(context.Background(), "stdin://")
	if err != nil {
		t.Fatalf("%+v", err)
	}

	if reader != os.Stdin {
		t.Error("expected the standard input")
	}
}

// A render that runs more than once cannot read the standard input
func TestResolveWithoutStdin(t *testing.T) {
	ctx := resolver.WithoutStdin(context.Background())

	reader, err := NewResolver().Resolve(ctx, "stdin://")
	if err == nil {
		t.Fatal("expected an error")
	}

	if reader != nil {
		t.Error("expected no reader")
	}

	if !strings.Contains(err.Error(), "standard input") {
		t.Errorf("expected the standard input in error: %v", err)
	}
}
