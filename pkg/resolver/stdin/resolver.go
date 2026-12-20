package stdin

import (
	"context"
	"io"
	"os"

	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/pkg/errors"
)

type Resolver struct {
}

// Resolve implements layout.Resolver.
func (*Resolver) Resolve(ctx context.Context, path resolver.Path) (io.ReadCloser, error) {
	if !resolver.StdinAllowed(ctx) {
		return nil, errors.Errorf("could not read '%s': the standard input cannot be read by a render that runs more than once", path)
	}

	return os.Stdin, nil
}

func NewResolver() *Resolver {
	return &Resolver{}
}

var _ resolver.Resolver = &Resolver{}
