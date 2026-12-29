//go:build !wasip1

package render

// The PDF output drives a Chromium: WebAssembly cannot start one, so a
// build for wasip1 leaves it out (see pdf_wasip1.go).

import (
	"bytes"
	"context"
	"log/slog"
	"sync"
	"text/template"

	"github.com/Bornholm/amatl/pkg/pipeline"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/pkg/errors"
)

func PDFMiddleware(funcs ...PDFTransformerOptionFunc) pipeline.Middleware {
	opts := NewPDFTransformerOptions(funcs...)

	return func(next pipeline.Transformer) pipeline.Transformer {
		return pipeline.TransformerFunc(func(ctx context.Context, payload *pipeline.Payload) error {
			slog.DebugContext(ctx, "entering pdf middleware")

			data := payload.GetData()

			allocatorOptions := chromedp.DefaultExecAllocatorOptions[:]

			// chromedp waits 20 seconds by default for Chrome to start, and a
			// cold start on a CI runner can take longer. Allow the startup the
			// whole render budget (--pdf-timeout), which also bounds it below.
			allocatorOptions = append(allocatorOptions, chromedp.WSURLReadTimeout(opts.Timeout))

			if opts.NoSandbox {
				allocatorOptions = append(allocatorOptions, chromedp.NoSandbox)
			}

			if opts.ExecPath != "" {
				allocatorOptions = append(allocatorOptions, chromedp.ExecPath(opts.ExecPath))
			}

			allocatorCtx, allocatorCtxCancel := chromedp.NewExecAllocator(ctx,
				allocatorOptions...,
			)
			defer allocatorCtxCancel()

			timeoutCtx, timeoutCancel := context.WithTimeout(allocatorCtx, opts.Timeout)
			defer timeoutCancel()

			ctx, cancel := chromedp.NewContext(timeoutCtx)
			defer cancel()

			var output []byte

			slog.DebugContext(ctx, "rendering pdf with chrome", slog.Duration("timeout", opts.Timeout))

			if err := chromedp.Run(ctx, printToPDF(data, &output, opts)); err != nil {
				return errors.Wrap(err, "could not execute chrome")
			}

			payload.SetData(output)

			if err := next.Transform(ctx, payload); err != nil {
				return errors.WithStack(err)
			}

			slog.DebugContext(ctx, "exiting pdf middleware")

			return nil
		})
	}
}

func printToPDF(html []byte, res *[]byte, opts *PDFTransformerOptions) chromedp.Tasks {
	return chromedp.Tasks{
		enableLifeCycleEvents(),
		chromedp.Navigate("about:blank"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			lctx, cancel := context.WithCancel(ctx)
			defer cancel()
			// Each event closes its channel once: a page can fire
			// networkIdle more than once.
			loaded, idle := make(chan struct{}), make(chan struct{})
			var loadedOnce, idleOnce sync.Once
			chromedp.ListenTarget(lctx, func(e any) {
				switch evt := e.(type) {
				case *page.EventLoadEventFired:
					loadedOnce.Do(func() { close(loaded) })
				case *page.EventLifecycleEvent:
					if evt.Name == "networkIdle" {
						idleOnce.Do(func() { close(idle) })
					}
				}
			})
			frameTree, err := page.GetFrameTree().Do(ctx)
			if err != nil {
				return errors.WithStack(err)
			}
			if err := page.SetDocumentContent(frameTree.Frame.ID, string(html)).Do(ctx); err != nil {
				return errors.WithStack(err)
			}
			// --pdf-timeout bounds a page that never settles.
			for _, event := range []chan struct{}{loaded, idle} {
				select {
				case <-event:
				case <-ctx.Done():
					return errors.Wrap(ctx.Err(), "the page did not finish loading")
				}
			}
			return nil
		}),
		chromedp.ActionFunc(func(ctx context.Context) error {
			headerTemplate, err := template.New("").Parse(opts.HeaderTemplate)
			if err != nil {
				return errors.Wrapf(err, "could not parse header template")
			}

			var header bytes.Buffer
			if err := headerTemplate.Execute(&header, opts); err != nil {
				return errors.Wrapf(err, "could not execute header template")
			}

			footerTemplate, err := template.New("").Parse(opts.FooterTemplate)
			if err != nil {
				return errors.Wrapf(err, "could not parse footer template")
			}

			var footer bytes.Buffer
			if err := footerTemplate.Execute(&footer, opts); err != nil {
				return errors.Wrapf(err, "could not execute footer template")
			}

			buf, _, err := printParams(opts, header.String(), footer.String()).Do(ctx)
			if err != nil {
				return err
			}

			*res = buf
			return nil
		}),
	}
}

// The size of an A4 page, in centimeters
const (
	a4Width  = 21.0
	a4Height = 29.7
)

// printParams returns the parameters of the print. Pages are in the A4
// format, unless an @page rule of the document gives another size.
func printParams(opts *PDFTransformerOptions, header, footer string) *page.PrintToPDFParams {
	return page.PrintToPDF().
		WithDisplayHeaderFooter(opts.DisplayHeaderFooter).
		WithFooterTemplate(footer).
		WithHeaderTemplate(header).
		WithPreferCSSPageSize(true).
		WithPaperWidth(centimetersToInches(a4Width)).
		WithPaperHeight(centimetersToInches(a4Height)).
		WithMarginRight(centimetersToInches(opts.MarginRight)).
		WithMarginTop(centimetersToInches(opts.MarginTop)).
		WithMarginBottom(centimetersToInches(opts.MarginBottom)).
		WithMarginLeft(centimetersToInches(opts.MarginLeft)).
		WithPrintBackground(opts.Background).
		WithScale(opts.Scale)
}

func enableLifeCycleEvents() chromedp.ActionFunc {
	return func(ctx context.Context) error {
		err := page.Enable().Do(ctx)
		if err != nil {
			return err
		}
		err = page.SetLifecycleEventsEnabled(true).Do(ctx)
		if err != nil {
			return err
		}
		return nil
	}
}

func centimetersToInches(cm float64) float64 {
	return cm / 2.54
}
