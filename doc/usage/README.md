# Usage

The `amatl render` command reads one Markdown document and writes it as HTML, PDF or Markdown.

## Render a first document

Create `report.md`:

````markdown
---
title: Quarterly report
---

# {{ .Meta.title }}

:toc{minLevel=2}

## Sales

| Month | Orders |
| ----- | -----: |
| July  |    120 |

## Next steps

```mermaid
graph LR
  Draft --> Review --> Release
```
````

Then render it as a web page:

```sh
amatl render html -o report.html report.md
```

Open `report.html` in a browser. The title comes from the front matter, `:toc{}` became a table of contents, and Mermaid drew the diagram. The page holds its own styles and images, so you can send that single file to someone.

Without `-o`, amatl writes the result to the standard output.

## Generate a PDF file

Amatl drives Chrome or Chromium to print PDF files. Install one of them first, then run:

```sh
amatl render pdf -o report.pdf report.md
```

To number the pages, display the header and the footer:

```sh
amatl render pdf --pdf-display-header-footer -o report.pdf report.md
```

Pages are in the A4 format by default. For US Letter, add this block to the document, or put the rule in [your own layout](../howto/custom-layout.md):

```html
<style>
  @page { size: Letter; }
</style>
```

The [command line reference](../cli/README.md#pdf-options) lists the options for margins, scale, headers and footers.

## Make slides

The presentation layout starts a new slide at each horizontal rule:

```markdown
# My project

---

## Why

Because.
```

```sh
amatl render pdf --html-layout amatl://presentation.html -o slides.pdf slides.md
```

The [layouts reference](../layouts/README.md) describes the three built-in layouts.

## Split a document into several files

Write one file per chapter, and include them from a main file:

```markdown
# Handbook

:toc{}

:include{url="./chapters/setup.md", shiftHeadings=1}

:include{url="./chapters/deploy.md", shiftHeadings=1}
```

`shiftHeadings=1` turns the `#` title of each chapter into a `##`. An included file can be local or remote. See [`:include{}`](../directives/README.md#include) for the other parameters.

To hand the assembled text to another tool, render it as Markdown:

```sh
amatl render markdown -o handbook-full.md handbook.md
```

Amatl writes a single file, with the included files, the table of contents and the values of the templates in place. `:attrs{}` and the containers stay as they are, because plain Markdown has no equivalent.

## Render again when a file changes

Add `--watch`, or `-w`, to a `render` command that has an output file:

```sh
amatl render html --watch -o report.html report.md
```

Amatl renders the document once, then again each time one of the local files it read changes. That covers the document, the files it includes, its images, the layout and the files of variables. When a render fails, amatl logs the error and keeps watching. Stop it with `Ctrl+C`.

Some changes go unseen:

- Amatl does not watch remote resources, nor the file given to `--config`. Restart the command after you change the configuration.
- Amatl compares the size and the modification time of a file. On a filesystem with a coarse clock, a save can keep both. Save again.

`--watch` cannot read anything from the standard input. The document, the layout and the files of variables must be files or URLs, and a render that includes `stdin://` fails.

## Draw Mermaid diagrams without the network

A page with a [Mermaid](https://mermaid.js.org/) diagram loads the Mermaid script from jsDelivr when someone opens it. Add `--html-mermaid-embed` to write the script in the page instead:

```sh
amatl render html --html-mermaid-embed -o report.html report.md
```

The page then draws its diagrams offline and weighs about 3.5 MB more. Amatl leaves the script out of a document that has no diagram. A layout can also read the script, as `amatl://mermaid.min.js`.

Amatl writes the script as a `data:` URL. If you serve the page with a Content Security Policy that forbids `data:` scripts, the browser will not run it.

## Use the WebAssembly module

Each release has an `amatl.wasm` file, amatl built for WASI preview 1. It runs in a shell that accepts WebAssembly modules, such as the one of [lightness](https://github.com/Bornholm/lightness), and renders HTML and Markdown from the files it can read. It has no PDF output, which needs a browser, and no MCP server.
