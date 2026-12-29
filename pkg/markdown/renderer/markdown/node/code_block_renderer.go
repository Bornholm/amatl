package node

import (
	"bytes"

	"github.com/Bornholm/amatl/pkg/markdown/renderer/markdown"
	"github.com/yuin/goldmark/ast"
)

type CodeBlockRenderer struct {
}

// Render implements NodeRenderer.
func (*CodeBlockRenderer) Render(r *markdown.Render, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}

	var info, lang []byte
	if fencedNode, isFenced := node.(*ast.FencedCodeBlock); isFenced && fencedNode.Info != nil {
		info = fencedNode.Info.Value(r.Source())
		lang = info
		for _, elt := range bytes.Fields(lang) {
			elt = bytes.TrimSpace(bytes.TrimLeft(elt, ". "))
			if len(elt) == 0 {
				continue
			}
			lang = elt
			break
		}
	}

	codeBuf := bytes.Buffer{}
	for i := 0; i < node.Lines().Len(); i++ {
		line := node.Lines().At(i)
		_, _ = codeBuf.Write(line.Value(r.Source()))
	}

	code := codeBuf.Bytes()
	if formatCode, ok := r.Renderer().Formatters()[noAllocString(lang)]; ok {
		code = formatCode(code)
		if !bytes.HasSuffix(code, markdown.NewLineChar) {
			// Ensure code sample ends with a newline.
			code = append(code, markdown.NewLineChar...)
		}
	}

	fence := markdown.CodeFence(code)

	_, _ = r.Writer().Write(fence)
	_, _ = r.Writer().Write(info)
	_, _ = r.Writer().Write(markdown.NewLineChar)
	_, _ = r.Writer().Write(code)
	_, _ = r.Writer().Write(fence)

	return ast.WalkSkipChildren, nil
}

var _ markdown.NodeRenderer = &CodeBlockRenderer{}
