package include

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/markdown/directive"
	"github.com/Bornholm/amatl/pkg/markdown/directive/container"
	"github.com/Bornholm/amatl/pkg/resolver"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

func parseMarkdown(source string) ast.Node {
	return goldmark.New().Parser().Parse(text.NewReader([]byte(source)))
}

// outline lists the top-level nodes of a document: the level of a heading,
// "p" for a paragraph, the kind of any other node
func outline(root ast.Node) string {
	parts := make([]string, 0)

	for node := root.FirstChild(); node != nil; node = node.NextSibling() {
		switch n := node.(type) {
		case *ast.Heading:
			parts = append(parts, "h"+string(rune('0'+n.Level)))
		case *ast.Paragraph:
			parts = append(parts, "p")
		default:
			parts = append(parts, node.Kind().String())
		}
	}

	return strings.Join(parts, " ")
}

const sections = "intro\n\n# One\n\nfirst\n\n## Two\n\nsecond\n\n- item\n\n### Three\n\nthird\n\n# Other\n\nlast\n"

func TestShiftHeadings(t *testing.T) {
	testCases := []struct {
		Shift    int
		Expected string
	}{
		{Shift: 0, Expected: "p h1 p h2 p List h3 p h1 p"},
		{Shift: 1, Expected: "p h2 p h3 p List h4 p h2 p"},
		{Shift: 4, Expected: "p h5 p h6 p List h6 p h5 p"},
		{Shift: -1, Expected: "p h1 p h1 p List h2 p h1 p"},
		// A shift past the six levels stops at the last one, even when
		// adding it to a level would overflow
		{Shift: math.MaxInt, Expected: "p h6 p h6 p List h6 p h6 p"},
		{Shift: math.MinInt, Expected: "p h1 p h1 p List h1 p h1 p"},
	}

	for _, tc := range testCases {
		root := parseMarkdown(sections)

		if err := (&NodeTransformer{}).shiftHeadings(root, tc.Shift); err != nil {
			t.Fatalf("shift %d: %+v", tc.Shift, err)
		}

		if e, g := tc.Expected, outline(root); e != g {
			t.Errorf("shift %d: expected '%s', got '%s'", tc.Shift, e, g)
		}
	}
}

func TestExcludeSections(t *testing.T) {
	testCases := []struct {
		MinLevel int
		Expected string
	}{
		{MinLevel: 0, Expected: "p h1 p h2 p List h3 p h1 p"},
		// The content before the first heading has the level 0: it is
		// dropped as soon as a level is asked for
		{MinLevel: 1, Expected: "h1 p h2 p List h3 p h1 p"},
		{MinLevel: 2, Expected: "h2 p List h3 p"},
		{MinLevel: 3, Expected: "h3 p"},
		{MinLevel: 4, Expected: ""},
		{MinLevel: 7, Expected: ""},
	}

	for _, tc := range testCases {
		root := parseMarkdown(sections)

		if err := (&NodeTransformer{}).excludeSections(root, tc.MinLevel); err != nil {
			t.Fatalf("level %d: %+v", tc.MinLevel, err)
		}

		if e, g := tc.Expected, outline(root); e != g {
			t.Errorf("level %d: expected '%s', got '%s'", tc.MinLevel, e, g)
		}
	}
}

func TestGetNodeIntAttribute(t *testing.T) {
	testCases := []struct {
		Name     string
		Value    any
		Expected int
		Fails    bool
	}{
		{Name: "missing", Value: nil, Expected: 0},
		{Name: "integer", Value: "2", Expected: 2},
		{Name: "negative", Value: "-2", Expected: -2},
		{Name: "above the highest", Value: "9223372036854775807", Expected: 5},
		{Name: "below the lowest", Value: "-9223372036854775808", Expected: -5},
		{Name: "not a number", Value: "two", Fails: true},
		{Name: "decimal", Value: "1.5", Fails: true},
		{Name: "empty", Value: "", Fails: true},
		{Name: "past 64 bits", Value: "99999999999999999999", Fails: true},
		{Name: "not a string", Value: 2, Fails: true},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			node := ast.NewParagraph()
			if tc.Value != nil {
				node.SetAttributeString("level", tc.Value)
			}

			value, err := getNodeIntAttribute(node, "level", -5, 5)

			if tc.Fails {
				if err == nil {
					t.Fatalf("expected an error, got %d", value)
				}

				if !strings.Contains(err.Error(), "'level'") {
					t.Errorf("expected the name of the attribute in error: %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("%+v", err)
			}

			if e, g := tc.Expected, value; e != g {
				t.Errorf("expected %d, got %d", e, g)
			}
		})
	}
}

func TestRewriteDestination(t *testing.T) {
	dir := resolver.Path(filepath.FromSlash("docs/guide"))
	absolute, err := filepath.Abs("image.png")
	if err != nil {
		t.Fatalf("%+v", err)
	}

	testCases := []struct {
		Raw      string
		Expected string
	}{
		{Raw: "image.png", Expected: "docs/guide/image.png"},
		{Raw: "./image.png", Expected: "docs/guide/image.png"},
		{Raw: "../image.png", Expected: "docs/image.png"},
		{Raw: "my%20image.png", Expected: "docs/guide/my%20image.png"},
		{Raw: "https://example.com/image.png", Expected: "https://example.com/image.png"},
		{Raw: "#section", Expected: "#section"},
		{Raw: absolute, Expected: absolute},
	}

	for _, tc := range testCases {
		if e, g := tc.Expected, string(rewriteDestination(dir, []byte(tc.Raw))); e != g {
			t.Errorf("'%s': expected '%s', got '%s'", tc.Raw, e, g)
		}
	}
}

func TestRewriteRelativeLinks(t *testing.T) {
	root := parseMarkdown("[doc](other.md) [section](other.md#part?) ![image](img/a.png) [site](https://example.com) [anchor](#top)\n")

	basePath := resolver.Path(filepath.FromSlash("docs/guide/page.md"))

	if err := (&NodeTransformer{}).rewriteRelativeLinks(root, basePath); err != nil {
		t.Fatalf("%+v", err)
	}

	destinations := make([]string, 0)

	err := ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch n := node.(type) {
		case *ast.Link:
			destinations = append(destinations, string(n.Destination))
		case *ast.Image:
			destinations = append(destinations, string(n.Destination))
		}

		return ast.WalkContinue, nil
	})
	if err != nil {
		t.Fatalf("%+v", err)
	}

	expected := "docs/guide/other.md docs/guide/other.md#part? docs/guide/img/a.png https://example.com #top"

	if g := strings.Join(destinations, " "); expected != g {
		t.Errorf("expected '%s', got '%s'", expected, g)
	}
}

func TestRewriteContainerBackground(t *testing.T) {
	absolute, err := filepath.Abs("image.png")
	if err != nil {
		t.Fatalf("%+v", err)
	}

	basePath := resolver.Path(filepath.FromSlash("docs/guide/page.md"))

	testCases := []struct {
		Background any
		Expected   string
	}{
		{Background: []byte("img/bg.png"), Expected: filepath.FromSlash("docs/guide/img/bg.png")},
		{Background: "img/bg.png", Expected: filepath.FromSlash("docs/guide/img/bg.png")},
		{Background: "https://example.com/bg.png", Expected: "https://example.com/bg.png"},
		{Background: absolute, Expected: absolute},
		{Background: "", Expected: ""},
	}

	for _, tc := range testCases {
		root := ast.NewDocument()

		node := container.NewNode("slide", 3, 0)
		node.SetAttributeString(container.AttrNameBackground, tc.Background)
		root.AppendChild(root, node)

		if err := (&NodeTransformer{}).rewriteRelativeLinks(root, basePath); err != nil {
			t.Fatalf("%+v", err)
		}

		value, _ := node.AttributeString(container.AttrNameBackground)

		if e, g := tc.Expected, directive.AttributeValueString(value); e != g {
			t.Errorf("'%v': expected '%s', got '%s'", tc.Background, e, g)
		}
	}

	// A container without a background is left alone
	root := ast.NewDocument()
	node := container.NewNode("slide", 3, 0)
	root.AppendChild(root, node)

	if err := (&NodeTransformer{}).rewriteRelativeLinks(root, basePath); err != nil {
		t.Fatalf("%+v", err)
	}

	if _, exists := node.AttributeString(container.AttrNameBackground); exists {
		t.Error("unexpected background")
	}
}

func TestIncludeChain(t *testing.T) {
	pc := parser.NewContext()
	source := resolver.Path("main.md")

	// Without a chain, the document holding the directive starts it
	chain := getIncludeChain(pc, source)
	if len(chain) != 1 || chain[0] != includeChainKey(source) {
		t.Errorf("expected a chain made of the source, got %v", chain)
	}

	setIncludeChain(pc, []string{"a", "b"})

	if e, g := "a b", strings.Join(getIncludeChain(pc, source), " "); e != g {
		t.Errorf("expected '%s', got '%s'", e, g)
	}

	// The same document reached through two relative paths has one key
	if a, b := includeChainKey("docs/../main.md"), includeChainKey("main.md"); a != b {
		t.Errorf("expected the same key, got '%s' and '%s'", a, b)
	}
}

func TestBuildFilteredDocument(t *testing.T) {
	root := parseMarkdown(sections)

	nodes := make([]ast.Node, 0)
	for node := root.FirstChild(); node != nil; node = node.NextSibling() {
		if _, ok := node.(*ast.Heading); ok {
			nodes = append(nodes, node)
		}
	}

	filtered := buildFilteredDocument(nodes)

	if e, g := "h1 h2 h3 h1", outline(filtered); e != g {
		t.Errorf("filtered: expected '%s', got '%s'", e, g)
	}

	// The nodes moved: the source document no longer holds them
	if e, g := "p p p List p p", outline(root); e != g {
		t.Errorf("source: expected '%s', got '%s'", e, g)
	}
}
