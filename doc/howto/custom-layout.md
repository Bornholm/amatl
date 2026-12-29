# Write your own layout

A layout is one HTML file with a few Go template actions. This one gives a report a company name, a banner and A4 pages.

Save it as `report.html`:

```html
<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <title>{{ get .Meta "title" | default "Untitled" }}</title>
    <link rel="stylesheet" href="{{ resolve .Context "amatl://components.css" "text/css" }}">
    <style>
      @page { size: A4; }
      body { font: 11pt/1.5 Georgia, serif; }
      h1, h2, h3 { font-family: Helvetica, Arial, sans-serif; break-after: avoid; }
      table { border-collapse: collapse; }
      td, th { border-bottom: 1px solid #ccc; padding: .3em .8em; }
      .banner { border-bottom: 3px solid #a33; margin-bottom: 2em; }
      .banner p { color: #a33; margin: 0; }
      .lead { font-size: 1.2em; }
    </style>
  </head>
  <body>
    <header class="banner">
      <p>{{ get .Vars "company" }}</p>
      {{ htmlQueryFirst .Body "h1" }}
    </header>
    <main>{{ htmlRemove .Body "h1:first-of-type" }}</main>
  </body>
</html>
```

Then use it, with the company name in a file of layout variables:

```sh
echo '{"company": "ACME"}' > layout-vars.json
amatl render pdf --html-layout ./report.html --html-layout-vars layout-vars.json -o report.pdf report.md
```

## How it works

`.Body` is the rendered document. The simplest layout is `{{ .Body }}` between two `<body>` tags. Here, the layout takes the first `h1` out of the body to put it in the banner.

`.Meta` is the front matter of the document, and `.Vars` the content of `--html-layout-vars`. Put what changes with each document in the front matter, and what is common to all of them in the layout variables. `get` returns an empty string when the key does not exist.

`resolve` reads a file and returns it as a `data:` URL, so the page stays a single file. The layout loads `amatl://components.css` for the `columns`, `grid`, `card` and `callout` containers. Leave that line out if you do not use them. For a logo stored next to the layout:

```html
<img src="{{ resolve .Context "./logo.svg" "image/svg+xml" }}" alt="ACME">
```

## Styling your own blocks

A container with a name of your choice becomes a `<div>` with the `amatl-<name>` class. Add this rule to the layout:

```css
.amatl-signature { border: 1px dashed #999; height: 3cm; padding: .5em; }
```

Then write this in the document:

```markdown
:::signature
Date and signature:
:::
```

For a single paragraph, `:attrs{class="lead"}` is enough.

## Working on it

Let amatl render at each save of the layout or of the document, and reload the page in your browser:

```sh
amatl render html --watch --html-layout ./report.html -o report-preview.html report.md
```

To start from a built-in layout instead, copy its [source](https://github.com/Bornholm/amatl/tree/master/pkg/html/layout/resolver/amatl/templates). The [layouts reference](../layouts/README.md#template-data) lists every field and function.
