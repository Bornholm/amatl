# Example: presentation

[Markdown source](./presentation.md) | [HTML output](./presentation.html) | [PDF output](./presentation.pdf)

Four slides, with an image, some code and a diagram. From this directory:

```shell
amatl render html --html-layout amatl://presentation.html -o presentation.html ./presentation.md
amatl render pdf --html-layout amatl://presentation.html --pdf-display-header-footer -o presentation.pdf ./presentation.md
```

The second command needs Chrome or Chromium.
