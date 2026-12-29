# Directives

A directive is an instruction to amatl, written in the Markdown document:

```markdown
:name{attribute="value", other=2}
```

Leave a blank line before and after it. Without them, Markdown takes the directive for a piece of the surrounding paragraph: `:toc{}` replaces that paragraph, and `:attrs{}` shows up as text.

A value is a quoted string, a bare number or a boolean. `minLevel="2"` and `minLevel=2` mean the same thing.

Amatl knows three directives, plus the [containers](#container-directives) that wrap several blocks. HTML and PDF output drop an unknown directive, such as a misspelled one, and amatl logs a warning with its file and its line.

## `:include{}`

Insert another Markdown file:

```markdown
:include{url="./chapters/setup.md", shiftHeadings=1}
```

| Parameter       | Type   | Description                                        |
| --------------- | ------ | -------------------------------------------------- |
| `url`           | string | the file to include, required                      |
| `select`        | string | keep only the parts that match a selector          |
| `fromHeadings`  | int    | keep only the headings from this level, and below  |
| `shiftHeadings` | int    | move the headings down by this number of levels    |

An included file can include other files. Amatl stops with an error when a file ends up including itself, and prints the chain of files. It also stops past 32 levels, which catches a cycle through a symbolic link.

### `url`

A path or a URL, see ["URL resolving"](../url-resolving/README.md). A relative path starts from the directory of the file that holds the directive.

The relative links and images of the included file keep pointing next to that file, at every level of inclusion.

The URL cannot hold a template such as `{{ .Vars.file }}`. Amatl reads the files [before it runs the templates](../markdown/README.md#amatls-own-syntax), so it leaves such a directive out of HTML and PDF files, with a warning.

### `select`

A [selector](../selectors/README.md). To include only the `## API` section of a file:

```markdown
:include{url="./reference.md", select="h2#api"}
```

`select` looks at the top level of the file, so it does not find a table inside a quote. When nothing matches, amatl includes nothing and logs a warning.

### `fromHeadings`

Drop the content that sits under a heading above this level, and the text before the first heading. With `fromHeadings=2`, amatl drops the `#` title and its introduction, and keeps each `##` section with its subsections.

### `shiftHeadings`

`shiftHeadings=1` turns `#` into `##`, `##` into `###` and so on. A negative number moves the headings up. Levels stay between 1 and 6. Amatl applies the shift after `select` and `fromHeadings`, which see the levels of the file.

## `:toc{}`

Insert a table of contents of the whole document, included files too:

```markdown
:toc{minLevel=2, maxLevel=3}
```

| Parameter  | Type | Default | Description                     |
| ---------- | ---- | ------- | ------------------------------- |
| `minLevel` | int  | 1       | the highest heading level to list |
| `maxLevel` | int  | none    | the deepest heading level to list |

In HTML, the list has the `amatl-toc` class.

## `:attrs{}`

Set HTML attributes on the block that follows:

```markdown
:attrs{class="lead" id="summary"}

This paragraph gets the class and the id.
```

```html
<p class="lead" id="summary">This paragraph gets the class and the id.</p>
```

It works on paragraphs, headings, lists, tables, quotes and containers. Code blocks with colored syntax ignore it. The built-in layouts do not style your classes: do that in [your own layout](../howto/custom-layout.md), or in a `<style>` block of the document.

## Container directives

A container directive wraps several Markdown blocks in one HTML element. Use it to lay out columns, cards or sections without writing HTML.

A line of three or more colons, followed by a name and optional attributes, opens a container. A line of at least as many colons closes it:

```
:::card{#security .highlight}
### Security

Sovereign hosting, end-to-end encryption.
:::
```

Containers nest. A closing fence closes the innermost open container, so you can use three colons at every level:

```
:::columns{count=3}
:::card
### Security
:::
:::card
### Simplicity
:::
:::card
### Sobriety
:::
:::
```

A closing fence counts even inside a code block. To show the syntax of a container in a container, open the outer one with four colons, and close it with four.

Indentation matters when a container sits in a list item. A closing fence closes the deepest open container whose opening fence is not more indented than the closing fence. Everything opened inside that container closes with it. In practice, indent a closing fence like its opening fence.

Other directives work inside a container, `:include{}` included.

### HTML output

The container becomes an element with the `amatl-<name>` class, plus the classes given in its attributes.

The `article`, `aside`, `figcaption`, `figure`, `footer`, `header`, `main`, `nav` and `section` containers use the HTML element of the same name. Any other name gives a `<div>`.

Global HTML attributes such as `id`, `class`, `style`, `title` or `role` are copied as they are, and so are `data-*` and `aria-*` attributes. Any other attribute becomes a `data-*` attribute, except [`bg`](#background-image). For example, `:::columns{count=3}` gives `<div class="amatl-columns" data-count="3">`.

An `:attrs{}` directive placed right before a container adds its attributes to the container.

### Background image

The `bg` attribute sets a background image on a container:

```
:::section{.hero bg="./cover.jpg"}
# Our offer
:::
```

Amatl resolves the path like an image path, so a relative path in an included file points next to that file. If the file does not exist, the render stops with an error. HTML and PDF output embed the image as a `data:` URL and pass it to CSS through the `--amatl-bg` custom property:

```html
<section class="amatl-section hero" style="--amatl-bg: url(&quot;data:image/jpeg;base64,...&quot;)">
```

`amatl://components.css` turns it into a centered background that covers the element. A custom layout can use `var(--amatl-bg)` in its own rules. Markdown output keeps the path. In an included file, amatl makes it absolute, as it does for images.

### Built-in styles

The built-in layouts load `amatl://components.css`, which styles four containers:

| Container | Rendering                                                                 |
| --------- | ------------------------------------------------------------------------- |
| `columns` | one column per child, 2 by default, set `count` from 1 to 6 to change it  |
| `grid`    | as many columns as fit the page width                                     |
| `card`    | a box with a border and rounded corners                                   |
| `callout` | a tinted box with a colored left border                                   |

In `columns` and `grid`, a horizontal rule (`---`) spans the whole row instead of taking a cell.

Change the spacing and colors with these CSS custom properties: `--amatl-gap`, `--amatl-grid-min`, `--amatl-radius`, `--amatl-border-color`, `--amatl-card-bg`, `--amatl-accent` and `--amatl-callout-bg`.

A container with any other name has no default style. Style it in your own layout through its `amatl-<name>` class.
