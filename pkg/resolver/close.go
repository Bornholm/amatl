package resolver

import (
	"context"
	"io"
	"log/slog"
)

// CloseReader closes a resource that has been read. Its content is already
// in memory by then, so a failure to close it is logged and does not fail
// the render.
func CloseReader(ctx context.Context, reader io.Closer, name string) {
	if err := reader.Close(); err != nil {
		slog.WarnContext(ctx, "could not close resource", slog.String("resource", name), slog.Any("error", err))
	}
}
