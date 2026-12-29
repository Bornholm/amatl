package render

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"github.com/Bornholm/amatl/pkg/markdown/dataurl"
	"github.com/Bornholm/amatl/pkg/markdown/directive"
	"github.com/Bornholm/amatl/pkg/markdown/directive/attrs"
	"github.com/Bornholm/amatl/pkg/markdown/directive/container"
	"github.com/Bornholm/amatl/pkg/markdown/directive/include"
	"github.com/Bornholm/amatl/pkg/markdown/directive/toc"
	"github.com/Bornholm/amatl/pkg/markdown/linkrewriter"
	"github.com/Bornholm/amatl/pkg/pipeline"
	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"go.abhg.dev/goldmark/frontmatter"
	"go.abhg.dev/goldmark/mermaid"
)

type ParserOptions struct {
	EmbedLinkedResources bool
	LinkReplacements     map[string]string
	IgnoredDirectives    []directive.Type
	// UnhandledDirective is called with each directive amatl does not know
	// or ignores
	UnhandledDirective directive.UnhandledFunc
}

func newParser(sourcePath resolver.Path, opts ParserOptions) parser.Parser {
	markdown := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			&container.Extension{},
			&mermaid.Extender{
				RenderMode: mermaid.RenderModeClient,
			},
			&frontmatter.Extender{
				Mode: frontmatter.SetMetadata,
			},
		),
	)

	parse := markdown.Parser()

	directiveTransformers := []directive.TransformerOptionFunc{
		directive.WithUnhandled(opts.UnhandledDirective),
	}

	if !isDirectiveIgnored(toc.Type, opts.IgnoredDirectives) {
		directiveTransformers = append(directiveTransformers,
			directive.WithTransformer(
				toc.Type,
				&toc.NodeTransformer{},
			),
		)
	}

	if !isDirectiveIgnored(attrs.Type, opts.IgnoredDirectives) {
		directiveTransformers = append(directiveTransformers,
			directive.WithTransformer(
				attrs.Type,
				&attrs.NodeTransformer{},
			),
		)
	}

	if !isDirectiveIgnored(include.Type, opts.IgnoredDirectives) {
		directiveTransformers = append(directiveTransformers,
			directive.WithTransformer(
				include.Type,
				&include.NodeTransformer{
					SourcePath: sourcePath,
					Parser:     parse,
				},
			),
		)
	}

	parse.AddOptions(
		parser.WithAutoHeadingID(),
		parser.WithInlineParsers(
			util.Prioritized(&directive.InlineParser{}, 0),
		),
		parser.WithASTTransformers(
			util.Prioritized(
				directive.NewTransformer(directiveTransformers...),
				0,
			),
		),
	)

	if opts.EmbedLinkedResources {
		parse.AddOptions(
			parser.WithASTTransformers(
				util.Prioritized(&dataurl.Transformer{}, 990),
			),
		)
	}

	if opts.LinkReplacements != nil {
		parse.AddOptions(
			parser.WithASTTransformers(
				util.Prioritized(linkrewriter.NewTransformer(opts.LinkReplacements), 999),
			),
		)
	}

	return parse
}

// warnUnknownDirective returns a function that logs a warning for each
// directive amatl does not know, which the HTML output leaves out. The
// ignored ones are known, and handled by a later step.
func warnUnknownDirective(sourcePath resolver.Path, ignored []directive.Type) directive.UnhandledFunc {
	return func(node *directive.Node, reader text.Reader, pc parser.Context) {
		if isDirectiveIgnored(node.DirectiveType(), ignored) {
			return
		}

		slog.WarnContext(parserContext(pc),
			fmt.Sprintf("unknown directive ':%s{}', expected :include{}, :toc{} or :attrs{}", node.DirectiveType()),
			slog.String("file", include.SourcePath(pc, sourcePath).String()),
			slog.Int("line", node.Line(reader.Source())),
		)
	}
}

// warnTemplatedInclude logs a warning for an include written by a template:
// the files are already read when the templates run
func warnTemplatedInclude(node *directive.Node, reader text.Reader, pc parser.Context) {
	if node.DirectiveType() != include.Type {
		return
	}

	url, _ := node.AttributeString("url")

	slog.WarnContext(parserContext(pc),
		"an :include{} written by a template is left out, amatl reads the included files before it runs the templates",
		slog.Any("url", url),
	)
}

func parserContext(pc parser.Context) context.Context {
	ctx, err := pipeline.FromParserContext(pc)
	if err != nil {
		return context.Background()
	}

	return ctx
}

func isDirectiveIgnored(dt directive.Type, ignored []directive.Type) bool {
	return slices.ContainsFunc(ignored, func(curr directive.Type) bool {
		return dt == curr
	})
}
