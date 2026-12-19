package nodetext

import (
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

func parse(source string) ast.Node {
	markdown := goldmark.New(goldmark.WithExtensions(extension.GFM))

	return markdown.Parser().Parse(text.NewReader([]byte(source)))
}

func TestText(t *testing.T) {
	testCases := []struct {
		name     string
		source   string
		expected string
	}{
		{name: "heading", source: "# Hello *big* `world`\n", expected: "Hello big world"},
		{name: "heading with a link", source: "## See [the docs](https://example.com) now\n", expected: "See the docs now"},
		{name: "heading with an autolink", source: "## Go to <https://example.com>\n", expected: "Go to https://example.com"},
		{name: "setext heading on two lines", source: "One\ntwo\n===\n", expected: "One\ntwo"},
		{name: "paragraph", source: "Some **raw**\ntext\n", expected: "Some **raw**\ntext"},
		{name: "fenced code block", source: "```go\nfunc main() {}\n```\n", expected: "func main() {}\n"},
		{name: "html block", source: "<div>\nhello\n</div>\n", expected: "<div>\nhello\n</div>\n"},
		{name: "blockquote", source: "> quoted *text*\n", expected: "quoted *text*"},
		{name: "list", source: "- one\n- two\n", expected: "onetwo"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(tc.source)

			node := parse(tc.source).FirstChild()
			if node == nil {
				t.Fatal("expected a node")
			}

			if g := string(Text(node, source)); g != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, g)
			}
		})
	}
}

type wrapper struct {
	ast.Node
	source []byte
}

func (w *wrapper) Unwrap() (ast.Node, []byte) {
	return w.Node, w.source
}

func TestTextUnwraps(t *testing.T) {
	source := "# Included title\n"

	node := &wrapper{Node: parse(source).FirstChild(), source: []byte(source)}

	if e, g := "Included title", string(Text(node, []byte("another source"))); e != g {
		t.Errorf("expected %q, got %q", e, g)
	}

	if g := string(Text(&wrapper{}, nil)); g != "" {
		t.Errorf("expected no text, got %q", g)
	}
}
