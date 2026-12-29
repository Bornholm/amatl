# Markdown syntax

Amatl reads [CommonMark](https://commonmark.org/) with the extensions below.

## GitHub extensions

Amatl supports the tables, task lists, strikethrough and automatic links of [GitHub Flavored Markdown](https://github.github.com/gfm/):

```markdown
| Name | Price |
| ---- | ----: |
| Tea  |  2.50 |

- [x] Write the document
- [ ] Render it

~~Old text~~, and a bare link: https://example.com
```

Footnotes, definition lists, emoji shortcodes and `> [!NOTE]` alerts are not supported. For a tinted box, use the [`callout` container](../directives/README.md#built-in-styles).

## Code blocks

Name the language after the fence, and amatl colors the code. It uses [Chroma](https://github.com/alecthomas/chroma), which knows more than 200 languages. Add `hl_lines` to highlight lines:

````markdown
```go {hl_lines=[2]}
func main() {
	fmt.Println("hello")
}
```
````

## Diagrams

A `mermaid` code block becomes a [Mermaid](https://mermaid.js.org/) diagram:

````markdown
```mermaid
graph TD
  A --> B
```
````

The browser draws it, so the page needs a script from the network, unless you [embed it](../usage/README.md#draw-mermaid-diagrams-without-the-network).

## Front matter

A document can start with metadata, in YAML between `---` lines or in TOML between `+++` lines:

```markdown
---
title: Quarterly report
---
```

Templates read it as [`.Meta`](../templating/README.md#using-the-front-matter). The built-in layouts read `title`, and the website layout [several more keys](../layouts/README.md#amatlwebsitehtml). Amatl ignores the front matter of an included file.

## Images

In HTML and PDF, amatl embeds the images in the page as `data:` URLs, remote ones included. The render stops with an error when it cannot read one. Markdown output keeps the links.

Write a path with spaces percent-encoded, or between angle brackets:

```markdown
![Cover](./my%20image.png)
![Cover](<./my image.png>)
```

## HTML

Raw HTML goes through as you wrote it, `<style>` and `<script>` included. Render only documents you trust, or publish the result with that in mind.

## Heading anchors

Each heading gets an `id` made from its text, in lower case, with dashes for the spaces and without punctuation: `## Next steps` gives `#next-steps`. When two headings have the same text, the second one gets `-1` at the end. Links, the table of contents and [selectors](../selectors/README.md) use these ids.

## Amatl's own syntax

[Directives](../directives/README.md) include files, generate a table of contents, set HTML attributes and lay out blocks. [Templates](../templating/README.md) insert variables.

For HTML and PDF, amatl processes a document in this order:

1. It resolves the `:include{}` directives.
2. It runs the templates on the assembled document.
3. It applies `:toc{}` and `:attrs{}`, and renders the HTML.
4. It wraps the result in the layout, then prints the PDF.

An included file can therefore use the variables of the document. The reverse does not work: a template cannot write the URL of an `:include{}`, because amatl has already read the files when templates run.
