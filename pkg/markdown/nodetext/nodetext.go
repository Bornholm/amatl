// Package nodetext returns the text of a goldmark node. It replaces the
// Text method of ast.Node, which goldmark deprecated, and returns what that
// method returned.
package nodetext

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
)

// softLineBreaker is a node that may end with a soft line break, as
// ast.Text does
type softLineBreaker interface {
	SoftLineBreak() bool
}

// Text returns the text of the given node.
//
// A paragraph, a text block, a code block and an HTML block give their raw
// source lines. Any other node gives the text of its inline descendants,
// with a line feed for each soft line break.
func Text(n ast.Node, source []byte) []byte {
	var buf bytes.Buffer

	write(&buf, n, source)

	return buf.Bytes()
}

func write(buf *bytes.Buffer, n ast.Node, source []byte) {
	if n == nil {
		return
	}

	switch typed := n.(type) {
	case *ast.Text:
		buf.Write(typed.Value(source))

	case *ast.String:
		buf.Write(typed.Value)

	case *ast.AutoLink:
		buf.Write(typed.Label(source))

	case *ast.RawHTML:
		buf.Write(typed.Segments.Value(source))

	case *ast.TextBlock, *ast.Paragraph, *ast.CodeBlock, *ast.FencedCodeBlock:
		buf.Write(n.Lines().Value(source))

	case *ast.HTMLBlock:
		buf.Write(typed.Lines().Value(source))

		if typed.HasClosure() {
			buf.Write(typed.ClosureLine.Value(source))
		}

	default:
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			write(buf, child, source)

			if breaker, ok := child.(softLineBreaker); ok && breaker.SoftLineBreak() {
				buf.WriteByte('\n')
			}
		}
	}
}
