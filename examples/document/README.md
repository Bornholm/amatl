# Example: document

[Markdown source](./document.md) | [HTML output](./document.html) | [PDF output](./document.pdf)

A long text with a cover page and a table of contents. From this directory:

```shell
amatl render html -o document.html ./document.md
amatl render pdf --pdf-display-header-footer -o document.pdf ./document.md
```

The second command needs Chrome or Chromium.
