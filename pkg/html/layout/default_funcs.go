package layout

import (
	"bytes"
	"context"
	"html/template"
	"io"
	"net/http"
	"strings"

	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/Bornholm/amatl/pkg/templatefuncs"
	"github.com/andybalholm/cascadia"
	"github.com/pkg/errors"
	"github.com/vincent-petithory/dataurl"
	"golang.org/x/net/html"
)

func DefaultFuncs(resolver resolver.Resolver) template.FuncMap {
	funcs := templatefuncs.HTML()
	funcs["htmlQueryFirst"] = htmlQueryFirst
	funcs["htmlQueryAll"] = htmlQueryAll
	funcs["htmlSplit"] = htmlSplit
	funcs["htmlRemove"] = htmlRemove
	funcs["htmlAddAttr"] = htmlAddAttr
	funcs["htmlTextContent"] = htmlTextContent
	funcs["resolve"] = getResolveFunc(resolver)
	return funcs
}

func htmlRemove(rawHTML template.HTML, query string) (template.HTML, error) {
	buff := bytes.NewBuffer([]byte(rawHTML))

	root, err := html.Parse(buff)
	if err != nil {
		return "", errors.WithStack(err)
	}

	selector, err := cascadia.Compile(query)
	if err != nil {
		return "", errors.WithStack(err)
	}

	nodes := selector.MatchAll(root)

	for _, n := range nodes {
		n.Parent.RemoveChild(n)
	}

	rest, err := renderFragment(root)
	if err != nil {
		return "", errors.WithStack(err)
	}

	return rest, nil
}

func htmlTextContent(rawHTML template.HTML, query string) (string, error) {
	buff := bytes.NewBuffer([]byte(rawHTML))

	root, err := html.Parse(buff)
	if err != nil {
		return "", errors.WithStack(err)
	}

	selector, err := cascadia.Compile(query)
	if err != nil {
		return "", errors.WithStack(err)
	}

	nodes := selector.MatchAll(root)

	var sb strings.Builder
	for _, n := range nodes {
		err := walk(n, func(n *html.Node) error {
			if n.Type == html.TextNode {
				sb.WriteString(n.Data)
			}
			return nil
		})
		if err != nil {
			return "", errors.WithStack(err)
		}
	}

	return sb.String(), nil
}

func htmlQueryFirst(rawHTML template.HTML, query string) (template.HTML, error) {
	buff := bytes.NewBuffer([]byte(rawHTML))

	root, err := html.Parse(buff)
	if err != nil {
		return "", errors.WithStack(err)
	}

	selector, err := cascadia.Compile(query)
	if err != nil {
		return "", errors.WithStack(err)
	}

	first := selector.MatchFirst(root)
	if first == nil {
		return "", nil
	}

	var el bytes.Buffer
	if err := html.Render(&el, first); err != nil {
		return "", errors.WithStack(err)
	}

	return template.HTML(el.String()), nil
}

func htmlQueryAll(rawHTML template.HTML, query string) ([]template.HTML, error) {
	buff := bytes.NewBuffer([]byte(rawHTML))

	root, err := html.Parse(buff)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	selector, err := cascadia.Compile(query)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	nodes := selector.MatchAll(root)

	elements := make([]template.HTML, 0, len(nodes))
	for _, n := range nodes {
		var el bytes.Buffer
		if err := html.Render(&el, n); err != nil {
			return nil, errors.WithStack(err)
		}

		elements = append(elements, template.HTML(el.String()))
	}

	return elements, nil
}

func htmlAddAttr(rawHTML template.HTML, query string, key string, value string) (template.HTML, error) {
	buff := bytes.NewBuffer([]byte(rawHTML))

	root, err := html.Parse(buff)
	if err != nil {
		return "", errors.WithStack(err)
	}

	selector, err := cascadia.Compile(query)
	if err != nil {
		return "", errors.WithStack(err)
	}

	nodes := selector.MatchAll(root)

	for _, n := range nodes {
		found := false
		for i := range n.Attr {
			if n.Attr[i].Key != key {
				continue
			}

			n.Attr[i].Val += " " + value
			found = true
			break
		}
		if !found {
			n.Attr = append(n.Attr, html.Attribute{
				Key: key,
				Val: value,
			})
		}

	}

	updated, err := renderFragment(root)
	if err != nil {
		return "", errors.WithStack(err)
	}

	return updated, nil
}

func htmlSplit(rawHTML template.HTML, query string) ([]template.HTML, error) {
	buff := bytes.NewBuffer([]byte(rawHTML))

	root, err := html.Parse(buff)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	bodySelector, err := cascadia.Compile("body")
	if err != nil {
		return nil, errors.WithStack(err)
	}

	elements := make([]template.HTML, 0)

	body := bodySelector.MatchFirst(root)
	if body == nil {
		return elements, nil
	}

	splitSelector, err := cascadia.Compile(query)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// The children of the body, grouped by the separators between them
	blocks := [][]*html.Node{{}}

	for child := body.FirstChild; child != nil; child = child.NextSibling {
		if splitSelector.Match(child) {
			blocks = append(blocks, []*html.Node{})
			continue
		}

		last := len(blocks) - 1
		blocks[last] = append(blocks[last], child)
	}

	// A separator opening or closing the content delimits nothing: drop the
	// blank block it leaves at that edge, which would otherwise render as
	// an empty part. Only that one block goes. A blank block between two
	// separators is kept wherever it is, as it may be intended, and so is
	// the single block of a content without separator.
	hasSeparator := len(blocks) > 1

	if hasSeparator && isBlankBlock(blocks[0]) {
		blocks = blocks[1:]
	}

	if hasSeparator && len(blocks) > 0 && isBlankBlock(blocks[len(blocks)-1]) {
		blocks = blocks[:len(blocks)-1]
	}

	for _, block := range blocks {
		var el bytes.Buffer

		for _, n := range block {
			if err := html.Render(&el, n); err != nil {
				return nil, errors.WithStack(err)
			}
		}

		elements = append(elements, template.HTML(el.String()))
	}

	return elements, nil
}

// isBlankBlock reports whether the given nodes hold nothing to display:
// no element, and no text other than white space
func isBlankBlock(block []*html.Node) bool {
	for _, n := range block {
		switch n.Type {
		case html.TextNode:
			if strings.TrimSpace(n.Data) != "" {
				return false
			}
		case html.CommentNode:
			continue
		default:
			return false
		}
	}

	return true
}

func getResolveFunc(res resolver.Resolver) func(ctx context.Context, rawURL string, mimeTypes ...string) (template.URL, error) {
	return func(ctx context.Context, rawURL string, mimeTypes ...string) (template.URL, error) {
		path := resolver.Path(rawURL)

		reader, err := res.Resolve(ctx, path)
		if err != nil {
			return "", errors.WithStack(err)
		}

		defer reader.Close()

		data, err := io.ReadAll(reader)
		if err != nil {
			return "", errors.WithStack(err)
		}

		var mimeType string
		if len(mimeTypes) == 0 {
			mimeType = http.DetectContentType(data)
		} else {
			mimeType = mimeTypes[0]
		}

		dataURL := dataurl.New(data, mimeType)

		return template.URL(dataURL.String()), nil
	}
}

// walk calls fn on the given node and all its descendants, in document order
func walk(n *html.Node, fn func(n *html.Node) error) error {
	if err := fn(n); err != nil {
		return errors.WithStack(err)
	}

	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if err := walk(child, fn); err != nil {
			return errors.WithStack(err)
		}
	}

	return nil
}

// renderFragment renders the content of a document parsed with html.Parse
// without the <html>, <head> and <body> elements added by the parser.
// Every other node is rendered in document order, including the ones the
// parser moved to the <head> (i.e. a leading <style>) or attached to the
// document itself (i.e. a leading comment).
func renderFragment(root *html.Node) (template.HTML, error) {
	var buf bytes.Buffer

	var render func(n *html.Node) error
	render = func(n *html.Node) error {
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if isParserWrapper(child) {
				if err := render(child); err != nil {
					return errors.WithStack(err)
				}
				continue
			}

			if err := html.Render(&buf, child); err != nil {
				return errors.WithStack(err)
			}
		}

		return nil
	}

	if err := render(root); err != nil {
		return "", errors.WithStack(err)
	}

	return template.HTML(buf.String()), nil
}

func isParserWrapper(n *html.Node) bool {
	if n.Type != html.ElementNode || n.Parent == nil {
		return false
	}

	switch n.Data {
	case "html":
		return n.Parent.Type == html.DocumentNode
	case "head", "body":
		return n.Parent.Type == html.ElementNode && n.Parent.Data == "html" && n.Parent.Parent != nil && n.Parent.Parent.Type == html.DocumentNode
	default:
		return false
	}
}
