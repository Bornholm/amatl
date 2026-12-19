package render

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/markdown/directive/attrs"
	"github.com/Bornholm/amatl/pkg/markdown/directive/toc"
	"github.com/Bornholm/amatl/pkg/pipeline"
	"github.com/Bornholm/amatl/pkg/resolver"
)

var (
	// spaces matches the whitespace that the layout leaves between its elements
	spaces = regexp.MustCompile(`\s+`)
	// embedded matches the content of an embedded resource, where
	// html/template may write a '+' as '&#43;'
	embedded = regexp.MustCompile(`;base64,(?:[A-Za-z0-9+/=]|&#\d+;)+`)
)

// TestWebsiteLayout checks what the website layout builds around a document:
// the header with its logo, brand and links, the menu and the content
func TestWebsiteLayout(t *testing.T) {
	html := renderWebsiteTestData(t, "testdata/website")

	expected := []string{
		`<title>The title</title>`,
		// The header takes the logo out of the document
		`<a class="site-brand" href="#"> <img src="data:image/svg+xml;base64," alt="The logo"/> <span>The brand</span> </a>`,
		`<nav class="site-links"> <a href=https://example.test/sources>Sources</a> </nav>`,
		`<p class="site-menu-label">Guide</p>`,
		`<li> <a href=#install>Install</a> </li>`,
		`<h1 id="install">Install</h1>`,
	}

	for _, e := range expected {
		if !strings.Contains(html, e) {
			t.Errorf("expected %q in html:\n%s", e, html)
		}
	}

	if _, content, _ := strings.Cut(html, `<main class="site-content">`); strings.Contains(content, "<img") {
		t.Errorf("unexpected logo left in the content:\n%s", content)
	}
}

// TestWebsiteLayoutLogoOnImage checks that the header also takes a logo
// whose image carries the class itself
func TestWebsiteLayoutLogoOnImage(t *testing.T) {
	html := renderWebsiteTestData(t, "testdata/website-logo-image")

	if e := `<a class="site-brand" href="#"> <img class="site-logo" src="logo.png" alt="The logo"/> <span>Logo</span> </a>`; !strings.Contains(html, e) {
		t.Errorf("expected %q in html:\n%s", e, html)
	}

	if _, content, _ := strings.Cut(html, `<main class="site-content">`); strings.Contains(content, "<img") {
		t.Errorf("unexpected logo left in the content:\n%s", content)
	}

	// The document has no list to use as menu
	if strings.Contains(html, `class="site-menu-label"`) {
		t.Errorf("unexpected menu label in html:\n%s", html)
	}
}

// TestWebsiteLayoutDefaults checks that a document without front matter
// gets its title as brand and its first list as menu
func TestWebsiteLayoutDefaults(t *testing.T) {
	html := renderWebsiteTestData(t, "testdata/website-plain")

	expected := []string{
		`<a class="site-brand" href="#"> <span>Plain</span> </a>`,
		`<p class="site-menu-label">Menu</p> <ul> <li><a href="#first">First</a></li> </ul>`,
	}

	for _, e := range expected {
		if !strings.Contains(html, e) {
			t.Errorf("expected %q in html:\n%s", e, html)
		}
	}

	if strings.Contains(html, `class="site-links"`) {
		t.Errorf("unexpected links in html:\n%s", html)
	}
}

// TestWebsiteLayoutIsSelfContained checks that the page loads nothing from
// the network: its stylesheets are embedded
func TestWebsiteLayoutIsSelfContained(t *testing.T) {
	html := renderWebsiteTestData(t, "testdata/website-plain")

	head, _, _ := strings.Cut(html, "</head>")

	for _, unexpected := range []string{"http://", "https://"} {
		if strings.Contains(head, unexpected) {
			t.Errorf("unexpected %q in the head of the page", unexpected)
		}
	}

	if strings.Count(head, `rel="stylesheet" href=data:text/css;base64, />`) != 2 {
		t.Errorf("expected two embedded stylesheets in the head of the page")
	}
}

// renderWebsiteTestData renders the main.md file of the given directory
// with the website layout, as the html command does. It collapses the
// whitespace of the result and empties its embedded resources.
func renderWebsiteTestData(t *testing.T, dir string) string {
	t.Helper()

	sourcePath, err := resolver.Path(dir + "/main.md").Abs()
	if err != nil {
		t.Fatalf("%+v", err)
	}

	source, err := os.ReadFile(sourcePath.String())
	if err != nil {
		t.Fatalf("%+v", err)
	}

	baseDir, err := sourcePath.Dir().Abs()
	if err != nil {
		t.Fatalf("%+v", err)
	}

	ctx := resolver.WithWorkDir(context.Background(), baseDir)

	transformer := pipeline.Pipeline(
		MarkdownMiddleware(
			WithSourcePath(sourcePath),
			WithIgnoredDirectives(toc.Type, attrs.Type),
		),
		HTMLMiddleware(
			WithMarkdownTransformerOptions(
				WithSourcePath(sourcePath),
			),
			WithLayoutURL("amatl://website.html"),
		),
	)

	payload := pipeline.NewPayload(source)

	if err := transformer.Transform(ctx, payload); err != nil {
		t.Fatalf("%+v", err)
	}

	html := embedded.ReplaceAllString(string(payload.GetData()), ";base64,")

	return spaces.ReplaceAllString(html, " ")
}
