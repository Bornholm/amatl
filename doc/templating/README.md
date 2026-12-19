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

## 📄 Using metadata from YAML front matter

Amatl parses YAML front matter and exposes its content through the `.Meta` object in templates. This is particularly useful for static values defined in the document itself.

```markdown
---
foo: "bar"
---

# My Document

Here my value will be replaced: {{"{{"}} .Meta.foo {{"}}"}}
```
