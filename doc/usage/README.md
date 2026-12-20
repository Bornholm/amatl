# Usage

Amatl's `render` command allows you to convert Markdown files into various output formats. Below are common use cases.

## 🖥️ Generate an HTML file

```sh
amatl render html -o output.html your-file.md
```

This will convert `your-file.md` into a standalone `output.html` file.

## 🖨️ Generate a PDF file

> Note: PDF generation requires Chrome or Chromium to be installed on your system.

```sh
amatl render pdf -o output.pdf your-file.md
```

This creates a `output.pdf` file from the specified Markdown input.

## 🔁 Render again when a file changes

Add `--watch` (or `-w`) to any `render` command, with an output file:

```bash
amatl render html --watch -o output.html your-file.md
```

Amatl renders once, then again each time a local file read by the render changes: the document, the files it includes, its images, the layout and the files of variables. A render that fails is logged and the watch goes on. Stop it with `Ctrl+C`.

Remote resources are not watched, and neither is the file given to `--config`: restart the command after a change of the configuration. Nothing can be read from the standard input with `--watch`: the document, the layout and the files of variables must be files or URLs, and a render that includes `stdin://` fails.

A change is seen through the size and the modification time of a file. A save that keeps both, on a filesystem with a coarse clock, goes unseen: save again.
## 📊 Draw Mermaid diagrams without the network

A document with a [Mermaid](https://mermaid.js.org/) diagram loads the Mermaid script from jsDelivr when it is opened. Add `--html-mermaid-embed` to `render html` or `render pdf` to write the script in the document instead:

```bash
amatl render html --html-mermaid-embed -o output.html your-file.md
```

The document then draws its diagrams offline. It grows by about 3.5 MB, and only when it has a diagram. A layout can also read the script itself, as `amatl://mermaid.min.js`.

The script is written as a `data:` URL. A page served with a Content Security Policy that forbids `data:` scripts will not run it.

## 📝 Generate a Markdown file (processed)

> Useful for combining multiple files using the `include{}` directive or for generating a table of contents using `toc{}`.

```sh
amatl render markdown -o output.md your-file.md
```

This produces a processed Markdown file with all directives resolved.
