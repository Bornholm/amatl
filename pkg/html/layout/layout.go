package layout

import (
	"context"
	"html/template"
	"io"

	"github.com/Bornholm/amatl/pkg/html/layout/resolver/amatl"
	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/Bornholm/amatl/pkg/resolver/stdin"
	"github.com/Bornholm/amatl/pkg/transform"
	"github.com/pkg/errors"
)

type layoutData struct {
	Vars    map[string]any
	Meta    map[string]any
	Body    template.HTML
	Context context.Context
}

func Render(ctx context.Context, w io.Writer, body []byte, funcs ...OptionFunc) error {
	opts := NewLayoutOptions(funcs...)

	layoutPath := resolver.Path(opts.RawURL)

	// Resolve the layout file with clean context (no working directory interference)
	reader, err := opts.Resolver.Resolve(ctx, layoutPath)
	if err != nil {
		return errors.WithStack(err)
	}

	defer resolver.CloseReader(ctx, reader, layoutPath.String())

	transformed := transform.NewNewlineReader(reader)

	rawTmpl, err := io.ReadAll(transformed)
	if err != nil {
		return errors.WithStack(err)
	}

	// Template functions resolve relative resources from the directory of
	// the layout. A layout that has none leaves the working directory to
	// the one of the caller, the directory of the document.
	if hasDirectory(layoutPath) {
		workDir, err := layoutPath.Dir().Abs()
		if err != nil {
			return errors.WithStack(err)
		}

		ctx = resolver.WithWorkDir(ctx, workDir)
	}

	layout, err := template.New("").Funcs(opts.Funcs).Parse(string(rawTmpl))
	if err != nil {
		return errors.WithStack(err)
	}

	data := &layoutData{
		Vars:    opts.Vars,
		Meta:    opts.Meta,
		Body:    template.HTML(body),
		Context: ctx,
	}

	if err := layout.Execute(w, data); err != nil {
		return errors.WithStack(err)
	}

	return nil
}

// hasDirectory reports whether resources can be looked up beside the given
// layout. A built-in layout and one read from the standard input are names
// without a directory. A new scheme that names its resources by the host
// of the URL, without a path, belongs to this list too.
func hasDirectory(layoutPath resolver.Path) bool {
	switch layoutPath.Scheme() {
	case amatl.Scheme, stdin.Scheme:
		return false
	default:
		return true
	}
}

type LayoutOptions struct {
	RawURL   string
	Vars     map[string]any
	Meta     map[string]any
	Resolver resolver.Resolver
	Funcs    template.FuncMap
}

type OptionFunc func(opts *LayoutOptions)

const DefaultRawURL = "amatl://document.html"

func NewLayoutOptions(funcs ...OptionFunc) *LayoutOptions {
	resolver := resolver.DefaultResolver.Extend(
		func() (scheme string, resolver resolver.Resolver) {
			return amatl.Scheme, amatl.NewResolver()
		},
	)
	opts := &LayoutOptions{
		RawURL:   DefaultRawURL,
		Vars:     map[string]any{},
		Meta:     map[string]any{},
		Resolver: resolver,
		Funcs:    DefaultFuncs(resolver),
	}

	for _, fn := range funcs {
		fn(opts)
	}

	return opts
}

func WithVar(key string, value any) OptionFunc {
	return func(opts *LayoutOptions) {
		opts.Vars[key] = value
	}
}

func WithVars(vars map[string]any) OptionFunc {
	return func(opts *LayoutOptions) {
		for key, value := range vars {
			opts.Vars[key] = value
		}
	}
}

func WithMeta(meta map[string]any) OptionFunc {
	return func(opts *LayoutOptions) {
		for key, value := range meta {
			opts.Meta[key] = value
		}
	}
}

func WithURL(rawURL string) OptionFunc {
	return func(opts *LayoutOptions) {
		opts.RawURL = rawURL
	}
}

func WithResolver(resolver resolver.Resolver) OptionFunc {
	return func(opts *LayoutOptions) {
		opts.Resolver = resolver
		// The resolve function of a layout reads through the same resolver
		opts.Funcs["resolve"] = getResolveFunc(resolver)
	}
}
