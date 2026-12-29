# Layouts

A layout is the HTML template that wraps your rendered Markdown. Use one to apply your own styles, add content around the document or move parts of it. HTML and PDF output use it, Markdown output does not.

Amatl ships three layouts. Pass another one with the `--html-layout` flag.

## Built-in layouts

All three layouts load `amatl://components.css`, which styles the `columns`, `grid`, `card` and `callout` container directives. See ["Container directives"](../directives/README.md#container-directives).

### `amatl://document.html`

For reports and other long texts, on portrait pages. The first `h1` gets a cover page, and the table of contents ends with a page break. This is the default layout.

[View a sample document (PDF)](../../examples/document/document.pdf)

### `amatl://presentation.html`

Turns the document into slides, on landscape pages. A horizontal rule (`---`) starts a new slide when it sits at the top level of the document. Anywhere else, for example in a container directive, a blockquote or a list item, `---` stays a visible rule in the current slide.

[View a sample presentation (PDF)](../../examples/presentation/presentation.pdf)

### `amatl://website.html`

For a web page, with a header, a menu on the side and the document. It fits phone screens. The page embeds its stylesheets and loads nothing from the network, except the Mermaid script when the document has a diagram. `--html-mermaid-embed` writes that script in the page too.

The [amatl website](https://bornholm.github.io/amatl/) uses it, and ["Publish a website"](../howto/website.md) shows how.

The layout reads these keys from the document front matter:

| Key           | Content                                                                                   |
| ------------- | ----------------------------------------------------------------------------------------- |
| `brand`       | the name shown in the header, the page title by default                                   |
| `links`       | the links of the header, a list of `label` and `href`                                     |
| `menu`        | the groups of the menu, each with a `label` and a list of `items`                         |
| `tocSelector` | without `menu`, the CSS selector of the list used as menu, `ul:first-of-type` by default  |
| `stylesheet`  | the URL of a stylesheet to load after the built-in ones                                   |

An item of the menu has a `label`, a `href` and, for one more level, its own `items`:

```yaml
---
brand: My project
links:
  - label: Sources
    href: "https://example.com/sources"
menu:
  - label: Guide
    items:
      - label: Installation
        href: "#installation"
        items:
          - label: On Linux
            href: "#on-linux"
---
```

`brand`, `links`, `menu` and `stylesheet` can also be given as layout variables, with `--html-layout-vars`. A layout variable wins over the front matter for `brand` and `links`. For `menu`, the front matter wins.

To show a logo in the header, give the `site-logo` class to an image of the document, or to the paragraph that holds it. The layout moves the image next to the brand and removes that paragraph:

```markdown
:attrs{class="site-logo"}

![](./logo.svg)
```

The colors and fonts are CSS custom properties, such as `--site-ground`, `--site-ink` and `--site-accent`. Override them in your own `stylesheet`.

### Page title

The three layouts take the page title from the first of these that is set:

1. the `title` layout variable, given with `--html-layout-vars`;
2. the `title` key of the document front matter;
3. the text of the first `h1` of the document.

### Page size

PDF pages are in the US Letter format, which is what Chrome uses when a layout gives no size. Set another size with an `@page` rule, in your own layout or in a `<style>` block of the document:

```html
<style>
  @page { size: A4 landscape; }
</style>
```

## Using a custom layout

Give the path or URL of your layout to the `--html-layout` flag:

```sh
amatl render html -o output.html --html-layout ./my-layout.html my-doc.md
```

A layout does not have to be long. ["Write your own layout"](../howto/custom-layout.md) builds one from scratch.

`resolve` looks up relative paths from the directory of the layout, not from the directory of the document. A built-in layout has no directory, and neither has one read from the standard input: with an `amatl://` or `stdin://` layout, a relative path is looked up from the directory of the document.

### Template data

A layout is a Go [`html/template`](https://pkg.go.dev/html/template). It receives:

| Field      | Content                                                                 |
| ---------- | ----------------------------------------------------------------------- |
| `.Body`    | the rendered document, as HTML                                          |
| `.Meta`    | the document front matter                                               |
| `.Vars`    | the layout variables given with `--html-layout-vars`                    |
| `.Context` | the rendering context, to pass to `resolve`                             |

### Functions

Every [Sprig](https://masterminds.github.io/sprig/) function is available, except `env`, `expandenv` and `getHostByName`, plus the following ones. The `html*` functions take an HTML string and a CSS selector.

| Function                                  | Returns                                                                                   |
| ----------------------------------------- | ----------------------------------------------------------------------------------------- |
| `htmlQueryFirst .Body "h1"`               | the first matching element, as HTML, or an empty string                                   |
| `htmlQueryAll .Body "h2"`                 | every matching element, as a list of HTML strings                                         |
| `htmlTextContent .Body "h1:first-of-type"` | the text of the matching elements, without tags. When several elements match, their texts run together with no space between them |
| `htmlRemove .Body "h1:first-of-type"`     | the HTML without the matching elements                                                    |
| `htmlAddAttr .Body "table" "class" "wide"` | the HTML with the value appended after a space to the attribute of each matching element, or the attribute created. Use it for attributes that hold a list, such as `class` or `rel`. On `id`, it gives `id="data wide"` |
| `htmlSplit .Body "hr"`                    | the top-level content cut at each matching element, as a list of HTML strings             |
| `resolve .Context "./logo.svg" "image/svg+xml"` | the resource as a `data:` URL, with the given MIME type or a detected one          |

`htmlSplit` drops the blank part that a leading or a trailing separator leaves at the edge of the content. A blank part between two separators stays, at the edges too: a content ending with two separators ends with a blank part.

`htmlQueryFirst`, `htmlRemove` and `htmlAddAttr` return a fragment that you can insert anywhere in the layout. An element the HTML parser moves to the head, such as a `<style>` written at the top of the document, stays in the result.

This layout puts the first heading in a banner and the rest of the document below it:

```html
<header class="banner">{{ htmlQueryFirst .Body "h1:first-of-type" }}</header>
<main>{{ htmlRemove .Body "h1:first-of-type" }}</main>
```
