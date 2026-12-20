package render

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/Bornholm/amatl/pkg/html/layout/resolver/amatl"
	"github.com/Bornholm/amatl/pkg/pipeline"
)

const mermaidDocument = "# Diagram\n\n```mermaid\ngraph TD; A-->B;\n```\n"

func renderMermaidDocument(t *testing.T, source string, embed bool) string {
	t.Helper()

	transformer := pipeline.Pipeline(
		HTMLMiddleware(WithEmbeddedMermaid(embed)),
	)

	payload := pipeline.NewPayload([]byte(source))

	if err := transformer.Transform(context.Background(), payload); err != nil {
		t.Fatalf("%+v", err)
	}

	return string(payload.GetData())
}

var mermaidLicenseComment = regexp.MustCompile(`(?s)<!--[^>]*?This document embeds Mermaid.*?-->`)

var mermaidVersion = regexp.MustCompile(`/mermaid@([0-9.]+)/`)

// TestMermaidEmbed checks that the option writes the script in the
// document, in the version the link names, and leaves the network out
func TestMermaidEmbed(t *testing.T) {
	html := renderMermaidDocument(t, mermaidDocument, true)

	if strings.Contains(html, MermaidURL) {
		t.Errorf("unexpected link to %q", MermaidURL)
	}

	const prefix = `<script src="data:text/javascript;base64,`

	start := strings.Index(html, prefix)
	if start == -1 {
		t.Fatal("expected the script as a data URL")
	}

	encoded := html[start+len(prefix):]
	encoded = encoded[:strings.Index(encoded, `"`)]

	script, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("%+v", err)
	}

	version := mermaidVersion.FindStringSubmatch(MermaidURL)
	if version == nil {
		t.Fatalf("expected a version in %q", MermaidURL)
	}

	// The embedded copy and the link must name the same version
	if !strings.Contains(string(script), `"`+version[1]+`"`) {
		t.Errorf("expected the version %s in the embedded script", version[1])
	}

	// The embedded copy is the file the link serves, byte for byte
	if e, g := MermaidSHA256, fmt.Sprintf("%x", sha256.Sum256(script)); e != g {
		t.Errorf("embedded script: expected the SHA-256 %s, got %s", e, g)
	}

	if !strings.Contains(html, "mermaid.initialize(") {
		t.Error("expected the call that draws the diagrams")
	}

	// The license of Mermaid goes with its copy, in a comment
	comment := mermaidLicenseComment.FindString(html)
	if comment == "" {
		t.Fatal("expected the license of Mermaid in a comment")
	}

	for _, expected := range []string{"The MIT License", "Knut Sveidqvist", "Permission is hereby granted"} {
		if !strings.Contains(comment, expected) {
			t.Errorf("expected %q in the license comment", expected)
		}
	}
}

// TestMermaidLink checks that a document links to the script by default
func TestMermaidLink(t *testing.T) {
	html := renderMermaidDocument(t, mermaidDocument, false)

	if !strings.Contains(html, `<script src="`+MermaidURL+`">`) {
		t.Errorf("expected the script %q in html", MermaidURL)
	}

	if strings.Contains(html, "data:text/javascript") {
		t.Error("unexpected embedded script")
	}

	if strings.Contains(html, "Knut Sveidqvist") {
		t.Error("unexpected license of a script the document does not carry")
	}
}

// TestMermaidEmbedWithoutDiagram checks that a document without a diagram
// does not carry the script
func TestMermaidEmbedWithoutDiagram(t *testing.T) {
	html := renderMermaidDocument(t, "# No diagram\n", true)

	if strings.Contains(html, "data:text/javascript") {
		t.Error("unexpected embedded script")
	}
}

// TestMermaidLicense checks that the license of Mermaid ships with its
// embedded script
func TestMermaidLicense(t *testing.T) {
	reader, err := amatl.NewResolver().Resolve(context.Background(), MermaidLicenseAsset)
	if err != nil {
		t.Fatalf("%+v", err)
	}

	defer reader.Close()

	license, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("%+v", err)
	}

	for _, expected := range []string{"The MIT License", "Knut Sveidqvist"} {
		if !strings.Contains(string(license), expected) {
			t.Errorf("expected %q in the license", expected)
		}
	}
}

// TestMermaidEmbedLicenseSurvivesLayout checks that the license stays in a
// presentation that ends with a separator, where the layout drops the
// empty last slide
func TestMermaidEmbedLicenseSurvivesLayout(t *testing.T) {
	transformer := pipeline.Pipeline(
		HTMLMiddleware(WithEmbeddedMermaid(true), WithLayoutURL("amatl://presentation.html")),
	)

	payload := pipeline.NewPayload([]byte(mermaidDocument + "\n---\n"))

	if err := transformer.Transform(context.Background(), payload); err != nil {
		t.Fatalf("%+v", err)
	}

	html := string(payload.GetData())

	comment := mermaidLicenseComment.FindString(html)
	if comment == "" {
		t.Fatal("expected the license of Mermaid in a comment")
	}

	if strings.Index(html, comment) > strings.LastIndex(html, "</body>") {
		t.Error("expected the license inside the body")
	}
}

func TestWithNotice(t *testing.T) {
	testCases := []struct {
		Document string
		Expected string
	}{
		{Document: "<html><body>a</body></html>", Expected: "<html><body>a<!--n--></body></html>"},
		{Document: "<HTML><BODY>a</BODY></HTML>", Expected: "<HTML><BODY>a<!--n--></BODY></HTML>"},
		{Document: "<p>a</p>", Expected: "<p>a</p><!--n-->"},
		// Characters whose lower case form has another length in bytes
		{Document: "<body>\u212b\u0130\u1e9e</body>", Expected: "<body>\u212b\u0130\u1e9e<!--n--></body>"},
		{Document: "<body>a</body><body>b</body >", Expected: "<body>a</body><body>b<!--n--></body >"},
	}

	for _, tc := range testCases {
		if e, g := tc.Expected, string(withNotice([]byte(tc.Document), []byte("<!--n-->"))); e != g {
			t.Errorf("expected %q, got %q", e, g)
		}
	}

	if e, g := "<p>a</p>", string(withNotice([]byte("<p>a</p>"), nil)); e != g {
		t.Errorf("expected %q, got %q", e, g)
	}
}
