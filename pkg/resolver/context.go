package resolver

import (
	"context"
	"log/slog"
)

type contextKey string

const (
	contextKeyWorkDir  contextKey = "workdir"
	contextKeyResolver contextKey = "resolver"
)

func WithWorkDir(ctx context.Context, path Path) context.Context {
	slog.DebugContext(ctx, "using work dir", slog.String("workdir", path.String()))
	return context.WithValue(ctx, contextKeyWorkDir, path)
}

func ContextWorkDir(ctx context.Context) Path {
	workDir, ok := ctx.Value(contextKeyWorkDir).(Path)
	if !ok {
		return ""
	}

	return workDir
}

func WithResolver(ctx context.Context, resolver Resolver) context.Context {
	return context.WithValue(ctx, contextKeyResolver, resolver)
}

func ContextResolver(ctx context.Context) Resolver {
	resolver, ok := ctx.Value(contextKeyResolver).(Resolver)
	if !ok {
		return nil
	}

	return resolver
}

const contextKeyRecorder contextKey = "recorder"

// WithRecorder returns a context that reports to fn each local file a
// resolver reads, or tries to read, with its path on the filesystem
func WithRecorder(ctx context.Context, fn func(filePath string)) context.Context {
	return context.WithValue(ctx, contextKeyRecorder, fn)
}

// Record reports the given local file to the recorder of the context, if
// it has one
func Record(ctx context.Context, filePath string) {
	fn, ok := ctx.Value(contextKeyRecorder).(func(filePath string))
	if !ok {
		return
	}

	fn(filePath)
}
