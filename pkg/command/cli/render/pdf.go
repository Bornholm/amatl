//go:build !wasip1

package render

import (
	"io"
	"log/slog"

	"github.com/Bornholm/amatl/pkg/log"
	"github.com/Bornholm/amatl/pkg/markdown/directive/attrs"
	"github.com/Bornholm/amatl/pkg/markdown/directive/toc"
	"github.com/Bornholm/amatl/pkg/pipeline"
	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/pkg/errors"
	"github.com/urfave/cli/v2"
	"github.com/urfave/cli/v2/altsrc"
)

func PDF() *cli.Command {
	flags := withPDFFlags()
	return &cli.Command{
		Name:   "pdf",
		Flags:  flags,
		Before: altsrc.InitInputSourceWithContext(flags, NewResolverSourceFromFlagFunc("config")),
		Action: func(ctx *cli.Context) error {
			sourcePath, source, err := getMarkdownSource(ctx)
			if err != nil {
				return errors.WithStack(err)
			}

			vars, err := getVars(ctx, paramTemplateVars)
			if err != nil {
				return errors.WithStack(err)
			}

			leftDelimiter, rightDelimiter := getTemplateDelimiters(ctx)

			linkReplacements, err := getLinkReplacements(ctx)
			if err != nil {
				return errors.WithStack(err)
			}

			layoutVars, err := getVars(ctx, paramHTMLLayoutVars)
			if err != nil {
				return errors.WithStack(err)
			}

			marginTop, marginRight, marginBottom, marginLeft := getPDFMargin(ctx)
			scale := getPDFScale(ctx)
			timeout := getPDFTimeout(ctx)
			background := getPDFBackground(ctx)
			execPath := getPDFExecPath(ctx)
			displayHeaderFooter, headerTemplate, footerTemplate := getPDFHeaderFooter(ctx)
			noSandbox := getPDFNoSandbox(ctx)

			baseDir, err := sourcePath.Dir().Abs()
			if err != nil {
				return errors.WithStack(err)
			}

			pipelineCtx := log.WithAttrs(ctx.Context, slog.Any("source", sourcePath.String()))

			pipelineCtx = resolver.WithWorkDir(pipelineCtx, baseDir)

			htmlLayoutPath, err := getHTMLLayout(ctx)
			if err != nil {
				return errors.Wrap(err, "could not retrieve html layout")
			}

			transformer := pipeline.Pipeline(
				// Preprocess the markdown entrypoint
				// document to include potential directives
				MarkdownMiddleware(
					WithSourcePath(sourcePath),
					WithLinkReplacements(linkReplacements),
					WithIgnoredDirectives(toc.Type, attrs.Type),
				),
				TemplateMiddleware(
					WithVars(vars),
					WithDelimiters(leftDelimiter, rightDelimiter),
				),
				// Render the consolidated document
				// as HTML
				HTMLMiddleware(
					WithMarkdownTransformerOptions(
						WithSourcePath(sourcePath),
						WithLinkReplacements(linkReplacements),
					),
					WithLayoutURL(htmlLayoutPath.String()),
					WithLayoutVars(layoutVars),
				),
				// Render generated HTML to PDF with Chromium
				PDFMiddleware(
					WithMarginTop(marginTop),
					WithMarginRight(marginRight),
					WithMarginBottom(marginBottom),
					WithMarginLeft(marginLeft),
					WithScale(scale),
					WithTimeout(timeout),
					WithBackground(background),
					WithExecPath(execPath),
					WithDisplayFooterHeader(displayHeaderFooter),
					WithHeaderTemplate(headerTemplate),
					WithFooterTemplate(footerTemplate),
					WithNoSandbox(noSandbox),
				),
			)

			payload := pipeline.NewPayload(source)

			if err := transformer.Transform(pipelineCtx, payload); err != nil {
				return errors.WithStack(err)
			}

			output, err := getOutput(ctx)
			if err != nil {
				return errors.WithStack(err)
			}

			defer func() {
				if err := output.Close(); err != nil {
					panic(errors.WithStack(err))
				}
			}()

			if _, err := io.Copy(output, payload.Buffer()); err != nil {
				return errors.WithStack(err)
			}

			return nil
		},
	}
}
