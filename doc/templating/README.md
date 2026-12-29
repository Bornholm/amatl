# Variables and templating

Amatl renders each document as a [Go template](https://pkg.go.dev/text/template) before it converts it. Templates insert values, loop over lists and test conditions.

## Passing variables

Write your variables in a JSON file, and give its path or URL to `--vars`:

```sh
echo '{"customer": "ACME"}' > vars.json
amatl render pdf --vars vars.json -o offer.pdf offer.md
```

The document reads them under `.Vars`:

```markdown
# Offer for {{ .Vars.customer }}
```

`--vars stdin://` reads the JSON from the standard input:

```sh
echo '{"customer": "ACME"}' | amatl render pdf --vars stdin:// -o offer.pdf offer.md
```

A variable that does not exist renders as `<no value>`.

## Using the front matter

The front matter of the document is under `.Meta`:

```markdown
---
title: Quarterly report
---

# {{ .Meta.title }}
```

The strings of the front matter are templates too, at any depth of its maps and lists. Amatl renders them before the body, with the same variables, functions and delimiters. The body and the layout read the rendered values:

```markdown
---
title: "Release {{ .Vars.version }}"
---

# {{ .Meta.title }}
```

A front matter value sees the other values as you wrote them, not rendered.

## Loops and conditions

With these variables:

```json
{"items": [{"name": "Tea", "price": 2.5}, {"name": "Coffee", "price": 3}], "draft": true}
```

This document writes one list item per entry, and a warning when `draft` is true:

```markdown
{{ range .Vars.items }}
- {{ .name }}: {{ printf "%.2f" .price }}
{{ end }}

{{ if .Vars.draft }}

> Draft, do not share.

{{ end }}
```

Amatl reads the Markdown once before it runs the templates, to include the other files. Your document must therefore be correct Markdown with its `{{ }}` in place. Two cases go wrong in tables:

- A line with only `{{ range }}` between two rows counts as a row, and leaves an empty one in the output. Write the table in HTML instead:

  ```markdown
  <table>
  <tr><th>Name</th><th>Price</th></tr>
  {{- range .Vars.items }}
  <tr><td>{{ .name }}</td><td>{{ printf "%.2f" .price }}</td></tr>
  {{- end }}
  </table>
  ```

- A `|` inside a cell ends the cell. Write `{{ upper .Vars.name }}`, not `{{ .Vars.name | upper }}`.

## Functions

Every function of [Sprig](https://masterminds.github.io/sprig/) is available, except `env`, `expandenv` and `getHostByName`:

```markdown
Printed on {{ now | date "2006-01-02" }} for {{ .Vars.customer | upper }}.
```

Those three would let a template read the environment of the process or make a DNS lookup, and a document can include files from another host. To use an environment variable, write its value in the file of variables.

## Writing a literal `{{`

Amatl runs the templates on every document, with or without `--vars`, code blocks included. A document that quotes Helm, Vue or Jinja code therefore fails to render, with an error that starts with `could not render the document as a template`.

If the document has no template of its own, change the delimiters to something it does not contain. `{{` then stands for itself:

```sh
amatl render html --template-left-delimiter '<%' --template-right-delimiter '%>' chart.md
```

Otherwise, write `{{ "{{" }}` for each opening `{{`. A closing `}}` needs nothing:

```markdown
image: {{ "{{" }} .Values.image }}
```

The same holds for the front matter.
