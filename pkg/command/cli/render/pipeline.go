package render

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"reflect"
	"regexp"
	"runtime"
	"text/template"
	"time"

	"github.com/Bornholm/amatl/pkg/html/layout"
	"github.com/Bornholm/amatl/pkg/html/layout/resolver/amatl"
	"github.com/Bornholm/amatl/pkg/markdown/directive"
	"github.com/Bornholm/amatl/pkg/markdown/directive/include"
	"github.com/Bornholm/amatl/pkg/pipeline"
	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/Bornholm/amatl/pkg/templatefuncs"
	"github.com/pkg/errors"
	"github.com/vincent-petithory/dataurl"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"go.abhg.dev/goldmark/mermaid"
)

const (
	attrMeta = "meta"
)

// parseDocument parses the markdown source. goldmark AST transformers cannot
// return an error, so the directive and resource transformers panic with
// one, for example when a linked resource cannot be resolved: parseDocument
// returns it instead. Runtime errors, which are bugs, still panic.
func parseDocument(parse parser.Parser, reader text.Reader, pc parser.Context) (document ast.Node, err error) {
	defer func() {
		if r := recover(); r != nil {
			recovered, ok := r.(error)
			if !ok {
				panic(r)
			}

			if _, isRuntime := recovered.(runtime.Error); isRuntime {
				panic(r)
			}

			err = recovered
		}
	}()

	return parse.Parse(reader, parser.WithContext(pc)), nil
}

// templateErrorHint returns the prefix of an error of the template step,
// for the given delimiters. The step always runs, so a document that only
// quotes template code fails here, and its author may not know that the
// document is a template at all.
func templateErrorHint(left, right string) string {
	if left == "" {
		left = "{{"
	}

	if right == "" {
		right = "}}"
	}

	return fmt.Sprintf(
		`could not render the document as a template (a literal %q must be written %s %q %s, or the delimiters changed with --template-left-delimiter and --template-right-delimiter)`,
		left, left, left, right,
	)
}

type TemplateTransformerOptions struct {
	Vars           map[string]any
	Funcs          template.FuncMap
	LeftDelimiter  string
	RightDelimiter string
}

type TemplateTransformerOptionFunc func(opts *TemplateTransformerOptions)

func NewTemplateTransformerOptions(funcs ...TemplateTransformerOptionFunc) *TemplateTransformerOptions {
	opts := &TemplateTransformerOptions{
		Vars:  map[string]any{},
		Funcs: templatefuncs.Text(),
	}
	for _, fn := range funcs {
		fn(opts)
	}
	return opts
}

func WithVars(vars map[string]any) TemplateTransformerOptionFunc {
	return func(opts *TemplateTransformerOptions) {
		for key, value := range vars {
			opts.Vars[key] = value
		}
	}
}

func WithFuncs(funcs template.FuncMap) TemplateTransformerOptionFunc {
	return func(opts *TemplateTransformerOptions) {
		opts.Funcs = funcs
	}
}

func WithDelimiters(left, right string) TemplateTransformerOptionFunc {
	return func(opts *TemplateTransformerOptions) {
		opts.LeftDelimiter = left
		opts.RightDelimiter = right
	}
}

func TemplateMiddleware(funcs ...TemplateTransformerOptionFunc) pipeline.Middleware {
	opts := NewTemplateTransformerOptions(funcs...)
	return func(next pipeline.Transformer) pipeline.Transformer {
		return pipeline.TransformerFunc(func(ctx context.Context, payload *pipeline.Payload) error {
			meta, ok := pipeline.GetAttribute[map[string]any](payload, attrMeta)
			if !ok {
				meta = make(map[string]any)
			}

			vars := templateData{
				Vars: opts.Vars,
				Meta: meta,
			}

			// The front matter left the content with the markdown step: its
			// values are rendered here, before the body that reads them
			if ok {
				rendered, err := renderTemplateValue(opts, meta, vars)
				if err != nil {
					return errors.Wrap(err, "could not render the front matter")
				}

				meta = rendered.(map[string]any)
				vars.Meta = meta

				payload.SetAttribute(attrMeta, meta)
			}

			doc, err := renderTemplate(opts, string(payload.GetData()), vars)
			if err != nil {
				return errors.WithStack(err)
			}

			payload.SetData([]byte(doc))

			if err := next.Transform(ctx, payload); err != nil {
				return errors.WithStack(err)
			}

			return nil
		})
	}
}

type templateData struct {
	Vars map[string]any
	Meta map[string]any
}

// renderTemplate renders the given text as a template of the document
func renderTemplate(opts *TemplateTransformerOptions, source string, data templateData) (string, error) {
	tmpl, err := template.New("").
		Funcs(opts.Funcs).
		Delims(opts.LeftDelimiter, opts.RightDelimiter).
		Parse(source)
	if err != nil {
		return "", errors.Wrap(err, templateErrorHint(opts.LeftDelimiter, opts.RightDelimiter))
	}

	var out bytes.Buffer

	if err := tmpl.Execute(&out, data); err != nil {
		return "", errors.Wrap(err, templateErrorHint(opts.LeftDelimiter, opts.RightDelimiter))
	}

	return out.String(), nil
}

// renderTemplateValue returns a copy of a front matter value where every
// string is rendered as a template, at any depth of its maps and lists.
// Keys and the values of other types are kept as they are.
//
// The maps and lists of a front matter come in several types, depending
// on its format: a TOML array of tables is a []map[string]any, for
// example. They are walked by kind. A map is copied with its type of
// key and values of any type, a list as a []any: a template reads them
// the same way as the original.
func renderTemplateValue(opts *TemplateTransformerOptions, value any, data templateData) (any, error) {
	if raw, ok := value.(string); ok {
		rendered, err := renderTemplate(opts, raw, data)
		if err != nil {
			return nil, errors.WithStack(err)
		}

		return rendered, nil
	}

	reflected := reflect.ValueOf(value)

	switch reflected.Kind() {
	case reflect.Map:
		if reflected.IsNil() {
			return value, nil
		}

		// The keys keep their type: two keys that differ by it, such as
		// 1 and "1", stay apart
		rendered := reflect.MakeMapWithSize(
			reflect.MapOf(reflected.Type().Key(), reflect.TypeFor[any]()),
			reflected.Len(),
		)

		iter := reflected.MapRange()
		for iter.Next() {
			item, err := renderTemplateValue(opts, iter.Value().Interface(), data)
			if err != nil {
				return nil, errors.Wrapf(err, "key '%v'", iter.Key().Interface())
			}

			// A nil item has no reflected value of its own
			renderedItem := reflect.Zero(reflect.TypeFor[any]())
			if item != nil {
				renderedItem = reflect.ValueOf(item)
			}

			rendered.SetMapIndex(iter.Key(), renderedItem)
		}

		return rendered.Interface(), nil

	case reflect.Slice:
		// A sequence of bytes is a value, not a list
		if reflected.IsNil() || reflected.Type().Elem().Kind() == reflect.Uint8 {
			return value, nil
		}

		rendered := make([]any, reflected.Len())

		for index := range rendered {
			item, err := renderTemplateValue(opts, reflected.Index(index).Interface(), data)
			if err != nil {
				return nil, errors.Wrapf(err, "item %d", index)
			}

			rendered[index] = item
		}

		return rendered, nil

	default:
		return value, nil
	}
}

type MarkdownTransformerOptions struct {
	SourcePath        resolver.Path
	LinkReplacements  map[string]string
	IgnoredDirectives []directive.Type
}

type MarkdownTransformerOptionFunc func(opts *MarkdownTransformerOptions)

func NewMarkdownTransformerOptions(funcs ...MarkdownTransformerOptionFunc) *MarkdownTransformerOptions {
	opts := &MarkdownTransformerOptions{
		LinkReplacements: make(map[string]string),
	}
	for _, fn := range funcs {
		fn(opts)
	}
	return opts
}

func WithSourcePath(sourcePath resolver.Path) MarkdownTransformerOptionFunc {
	return func(opts *MarkdownTransformerOptions) {
		opts.SourcePath = sourcePath
	}
}

func WithLinkReplacements(replacements map[string]string) MarkdownTransformerOptionFunc {
	return func(opts *MarkdownTransformerOptions) {
		opts.LinkReplacements = replacements
	}
}

func WithIgnoredDirectives(directiveTypes ...directive.Type) MarkdownTransformerOptionFunc {
	return func(opts *MarkdownTransformerOptions) {
		opts.IgnoredDirectives = directiveTypes
	}
}

func MarkdownMiddleware(funcs ...MarkdownTransformerOptionFunc) pipeline.Middleware {
	opts := NewMarkdownTransformerOptions(funcs...)
	return func(next pipeline.Transformer) pipeline.Transformer {
		return pipeline.TransformerFunc(func(ctx context.Context, payload *pipeline.Payload) error {
			slog.DebugContext(ctx, "entering markdown middleware")

			data := payload.GetData()
			reader := text.NewReader(data)

			parse := newParser(opts.SourcePath, ParserOptions{
				EmbedLinkedResources: false,
				LinkReplacements:     opts.LinkReplacements,
				IgnoredDirectives:    opts.IgnoredDirectives,
				UnhandledDirective:   warnUnknownDirective(opts.SourcePath, opts.IgnoredDirectives),
			})
			render := newMarkdownRenderer()

			slog.DebugContext(ctx, "parsing markdown file")

			pc := parser.NewContext()
			pc = pipeline.WithContext(ctx, pc)

			document, err := parseDocument(parse, reader, pc)
			if err != nil {
				return errors.WithStack(err)
			}

			var doc bytes.Buffer

			if err := render.Render(&doc, data, document); err != nil {
				return errors.WithStack(err)
			}

			payload.SetData(doc.Bytes())

			meta := document.OwnerDocument().Meta()
			payload.SetAttribute(attrMeta, meta)

			if err := next.Transform(ctx, payload); err != nil {
				return errors.WithStack(err)
			}

			slog.DebugContext(ctx, "exiting markdown middleware")

			return nil
		})
	}
}

type HTMLTransformerOptions struct {
	*MarkdownTransformerOptions
	LayoutURL  string
	LayoutVars map[string]any
	// EmbedMermaid writes the Mermaid script in the document, instead of
	// a link to it
	EmbedMermaid bool
}

type HTMLTransformerOptionFunc func(opts *HTMLTransformerOptions)

func WithMarkdownTransformerOptions(funcs ...MarkdownTransformerOptionFunc) HTMLTransformerOptionFunc {
	return func(opts *HTMLTransformerOptions) {
		opts.MarkdownTransformerOptions = NewMarkdownTransformerOptions(funcs...)
	}
}

func NewHTMLTransformerOptions(funcs ...HTMLTransformerOptionFunc) *HTMLTransformerOptions {
	opts := &HTMLTransformerOptions{
		MarkdownTransformerOptions: NewMarkdownTransformerOptions(),
		LayoutURL:                  layout.DefaultRawURL,
		LayoutVars:                 make(map[string]any),
	}
	for _, fn := range funcs {
		fn(opts)
	}
	return opts
}

func WithLayoutURL(layoutURL string) HTMLTransformerOptionFunc {
	return func(opts *HTMLTransformerOptions) {
		opts.LayoutURL = layoutURL
	}
}

func WithLayoutVars(vars map[string]any) HTMLTransformerOptionFunc {
	return func(opts *HTMLTransformerOptions) {
		opts.LayoutVars = vars
	}
}

func WithEmbeddedMermaid(embed bool) HTMLTransformerOptionFunc {
	return func(opts *HTMLTransformerOptions) {
		opts.EmbedMermaid = embed
	}
}

// readAsset returns the content of a resource embedded in amatl
func readAsset(ctx context.Context, url string) ([]byte, error) {
	reader, err := amatl.NewResolver().Resolve(ctx, resolver.Path(url))
	if err != nil {
		return nil, errors.WithStack(err)
	}

	defer resolver.CloseReader(ctx, reader, url)

	content, err := io.ReadAll(reader)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return content, nil
}

// mermaidScript returns the URL of the script that draws the Mermaid
// diagrams: a link to it, or its embedded copy as a data URL. With the
// copy comes the license of Mermaid, as an HTML comment to write in the
// document that carries it.
func mermaidScript(ctx context.Context, embed bool) (url string, notice []byte, err error) {
	if !embed {
		return MermaidURL, nil, nil
	}

	script, err := readAsset(ctx, MermaidAsset)
	if err != nil {
		return "", nil, errors.WithStack(err)
	}

	license, err := readAsset(ctx, MermaidLicenseAsset)
	if err != nil {
		return "", nil, errors.WithStack(err)
	}

	// A comment ends at the first "--": the license must not hold one
	if bytes.Contains(license, []byte("--")) {
		return "", nil, errors.Errorf("the license in %s cannot be written as an HTML comment", MermaidLicenseAsset)
	}

	notice = fmt.Appendf(nil, "\n<!--\nThis document embeds Mermaid (https://mermaid.js.org), under this license:\n\n%s\n-->\n", bytes.TrimSpace(license))

	return dataurl.New(script, "text/javascript").String(), notice, nil
}

var closingBodyTag = regexp.MustCompile(`(?i)</body\s*>`)

// withNotice writes the given notice at the end of the body of an HTML
// document, or at its end when it has no closing body tag. The notice
// goes in after the layout, which may drop or move parts of the content.
func withNotice(document []byte, notice []byte) []byte {
	if len(notice) == 0 {
		return document
	}

	// Searched in the document itself: a lower case copy may not have the
	// same length in bytes
	matches := closingBodyTag.FindAllIndex(document, -1)
	if len(matches) == 0 {
		return append(document, notice...)
	}

	index := matches[len(matches)-1][0]

	withNotice := make([]byte, 0, len(document)+len(notice))
	withNotice = append(withNotice, document[:index]...)
	withNotice = append(withNotice, notice...)
	withNotice = append(withNotice, document[index:]...)

	return withNotice
}

// hasMermaidScript reports whether the document holds the script node the
// Mermaid extension adds to a document with a diagram
func hasMermaidScript(document ast.Node) bool {
	found := false

	_ = ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering && node.Kind() == mermaid.ScriptKind {
			found = true
			return ast.WalkStop, nil
		}

		return ast.WalkContinue, nil
	})

	return found
}

func HTMLMiddleware(funcs ...HTMLTransformerOptionFunc) pipeline.Middleware {
	opts := NewHTMLTransformerOptions(funcs...)
	return func(next pipeline.Transformer) pipeline.Transformer {
		return pipeline.TransformerFunc(func(ctx context.Context, payload *pipeline.Payload) error {
			slog.DebugContext(ctx, "entering html middleware")

			data := payload.GetData()

			reader := text.NewReader(data)

			parse := newParser(opts.SourcePath, ParserOptions{
				EmbedLinkedResources: true,
				LinkReplacements:     opts.LinkReplacements,
				// The markdown step has read the included files: an
				// include left here comes from a template
				IgnoredDirectives:  []directive.Type{include.Type},
				UnhandledDirective: warnTemplatedInclude,
			})
			pc := parser.NewContext()
			pc = pipeline.WithContext(ctx, pc)

			slog.DebugContext(ctx, "parsing markdown file")

			document, err := parseDocument(parse, reader, pc)
			if err != nil {
				return errors.WithStack(err)
			}

			meta, ok := pipeline.GetAttribute[map[string]any](payload, attrMeta)
			if !ok {
				meta = make(map[string]any)
			}

			// The embedded script is only read for a document that draws
			// a diagram: it weighs a few megabytes
			mermaidURL, mermaidNotice, err := mermaidScript(ctx, opts.EmbedMermaid && hasMermaidScript(document))
			if err != nil {
				return errors.WithStack(err)
			}

			render := newHTMLRenderer(mermaidURL)

			var body bytes.Buffer

			if err := render.Render(&body, data, document); err != nil {
				return errors.WithStack(err)
			}

			var doc bytes.Buffer

			slog.DebugContext(ctx, "rendering html layout", slog.String("layout", opts.LayoutURL))

			err = layout.Render(
				ctx, &doc, body.Bytes(),
				layout.WithURL(opts.LayoutURL),
				layout.WithVars(opts.LayoutVars),
				layout.WithMeta(meta),
			)
			if err != nil {
				return errors.WithStack(err)
			}

			payload.SetData(withNotice(doc.Bytes(), mermaidNotice))

			if err := next.Transform(ctx, payload); err != nil {
				return errors.WithStack(err)
			}

			slog.DebugContext(ctx, "exiting html middleware")

			return nil
		})
	}
}

type PDFTransformerOptions struct {
	MarginTop           float64
	MarginLeft          float64
	MarginRight         float64
	MarginBottom        float64
	Scale               float64
	Background          bool
	Timeout             time.Duration
	ExecPath            string
	DisplayHeaderFooter bool
	NoSandbox           bool
	HeaderTemplate      string
	FooterTemplate      string
}

const (
	DefaultPDFMargin              float64       = 1
	DefaultPDFScale               float64       = 1
	DefaultPDFTimeout             time.Duration = time.Minute
	DefaultPDFBackground          bool          = true
	DefaultPDFExecPath            string        = ""
	DefaultPDFDisplayHeaderFooter bool          = true
	DefaultPDFHeaderTemplate      string        = ``
	DefaultPDFFooterTemplate      string        = `
		<div style="font-size:10px;width:100%;padding-left:{{ .MarginLeft }}cm;padding-right:{{ .MarginRight }}cm">
			<span style="float:right"><span class="pageNumber"></span> / <span class="totalPages"></span></span>
		</div>`
	DefaultPDFNoSandbox bool = false
)

type PDFTransformerOptionFunc func(opts *PDFTransformerOptions)

func NewPDFTransformerOptions(funcs ...PDFTransformerOptionFunc) *PDFTransformerOptions {
	opts := &PDFTransformerOptions{
		MarginTop:           DefaultPDFMargin,
		MarginLeft:          DefaultPDFMargin,
		MarginRight:         DefaultPDFMargin,
		MarginBottom:        DefaultPDFMargin,
		Scale:               DefaultPDFScale,
		Background:          DefaultPDFBackground,
		Timeout:             DefaultPDFTimeout,
		ExecPath:            DefaultPDFExecPath,
		DisplayHeaderFooter: DefaultPDFDisplayHeaderFooter,
		HeaderTemplate:      DefaultPDFHeaderTemplate,
		FooterTemplate:      DefaultPDFFooterTemplate,
		NoSandbox:           DefaultPDFNoSandbox,
	}
	for _, fn := range funcs {
		fn(opts)
	}
	return opts
}

func WithMarginTop(margin float64) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.MarginTop = margin
	}
}

func WithMarginLeft(margin float64) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.MarginLeft = margin
	}
}

func WithMarginBottom(margin float64) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.MarginBottom = margin
	}
}

func WithMarginRight(margin float64) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.MarginRight = margin
	}
}

func WithScale(scale float64) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.Scale = scale
	}
}

func WithTimeout(timeout time.Duration) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.Timeout = timeout
	}
}

func WithBackground(background bool) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.Background = background
	}
}

func WithExecPath(execPath string) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.ExecPath = execPath
	}
}

func WithDisplayFooterHeader(displayHeaderFooter bool) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.DisplayHeaderFooter = displayHeaderFooter
	}
}

func WithHeaderTemplate(headerTemplate string) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.HeaderTemplate = headerTemplate
	}
}

func WithFooterTemplate(footerTemplate string) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.FooterTemplate = footerTemplate
	}
}

func WithNoSandbox(noSandbox bool) PDFTransformerOptionFunc {
	return func(opts *PDFTransformerOptions) {
		opts.NoSandbox = noSandbox
	}
}

func ToggleableMiddleware(t pipeline.Transformer, enabled bool) pipeline.Middleware {
	return func(next pipeline.Transformer) pipeline.Transformer {
		return pipeline.TransformerFunc(func(ctx context.Context, payload *pipeline.Payload) error {
			if enabled {
				if err := t.Transform(ctx, payload); err != nil {
					return errors.WithStack(err)
				}
			}

			if err := next.Transform(ctx, payload); err != nil {
				return errors.WithStack(err)
			}

			return nil
		})
	}
}
