# Variables and Templating

> **Available for:** `Markdown`, `HTML`, `PDF`

Amatl supports dynamic content injection using [Go templates](https://pkg.go.dev/text/template). This allows you to define reusable or customizable elements directly within your documents.

## 🔧 Injecting variables

Use the `--vars` option with a URL (e.g., a local file or `stdin://`) pointing to a JSON document containing your variable values. These will be accessible within the template under `.Vars`.

**Example:**

```sh
echo '{"foo": "bar"}' | amatl render pdf --vars stdin:// my-doc.md
```

In `my-doc.md`, you can access the variable like this:

<!-- Escaping the delimiters here for rendering on https://bornholm.github.io/amatl/ -->

```markdown
# My Document

Here my value will be replaced: {{"{{"}} .Vars.foo {{"}}"}}
```

Amatl also includes the [Sprig function library](https://masterminds.github.io/sprig/) to enhance template expressions with string manipulation, logic functions, and more.

The `env`, `expandenv` and `getHostByName` functions are left out: a template cannot read the environment of the process, or make a DNS lookup. A document is templated together with the files it includes, which may come from another host. To pass a value from the environment to a document, write it to the vars file.

## Writing a literal `{{"{{"}}`

Every document goes through the template step, with or without `--vars`. A `{{"{{"}}` anywhere in it starts a template action, code blocks included, so a document that quotes Helm, Go template, Vue or Jinja code fails to render:

```
could not render the document as a template [...]: template: :7: function "foo" not defined
```

There are two ways around it.

Write `{{"{{"}} "{{"{{"}}" {{"}}"}}` wherever you want a `{{"{{"}}` in the output. A closing `{{"}}"}}` needs nothing:

```markdown
image: {{"{{"}} "{{"{{"}}" {{"}}"}} .Values.image {{"}}"}}
```

Or change the delimiters for the whole document, with `--template-left-delimiter` and `--template-right-delimiter`. `{{"{{"}}` then stands for itself:

```sh
amatl render html --template-left-delimiter '<%' --template-right-delimiter '%>' my-doc.md
```

## 📄 Using metadata from YAML front matter

Amatl parses YAML front matter and exposes its content through the `.Meta` object in templates. This is particularly useful for static values defined in the document itself.

```markdown
---
foo: "bar"
---

# My Document

Here my value will be replaced: {{"{{"}} .Meta.foo {{"}}"}}
```

The string values of the front matter are templates too, at any depth of its maps and lists. They are rendered before the body, with the same variables, functions and delimiters, so the body and the layout read the rendered values:

```markdown
---
title: "Release {{"{{"}} .Vars.version {{"}}"}}"
---

# {{"{{"}} .Meta.title {{"}}"}}
```

A front matter value reads the other values as they are written, before any rendering. Write a literal `{{"{{"}}` in the front matter the same way as in the body.
