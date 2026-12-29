# Command line

```
amatl [global options] render [--config <url>] html|pdf|markdown [options] <document>
amatl [global options] mcp serve [options]
```

Options go before the document. `<document>` is a path or a URL, see ["URL resolving"](../url-resolving/README.md). Give `stdin://` to read the document from the standard input:

```sh
echo '# Hello' | amatl render html stdin://
```

A command that fails exits with the status 1 and logs the error to the standard error output.

## Global options

| Option              | Environment variable | Default               | Description                                                 |
| ------------------- | -------------------- | --------------------- | ----------------------------------------------------------- |
| `--workdir <dir>`   | `AMATL_WORKDIR`      | the current directory | change to this directory before running the command         |
| `--log-level <lvl>` | `AMATL_LOG_LEVEL`    | `info`                | `debug`, `info`, `warn` or `error`                          |
| `--debug`           | `AMATL_DEBUG`        | `false`               | add the stack trace to an error                             |
| `--version`, `-v`   |                      |                       | print the version                                           |
| `--help`, `-h`      |                      |                       | print the help, after any command too                       |

## Render options

`--config <url>`, or `-c`, reads options from a file. It belongs to `render`, so write it before `html`, `pdf` or `markdown`. See ["Configuration file"](../configuration/README.md).

The three outputs share these options:

| Option                                     | Default | Description                                                                                      |
| ------------------------------------------ | ------- | ------------------------------------------------------------------------------------------------ |
| `--output <file>`, `-o`                    | `-`     | file to write, `-` for the standard output. The directory must exist                              |
| `--watch`, `-w`                            | `false` | render again when a file changes, see ["Usage"](../usage/README.md#render-again-when-a-file-changes) |
| `--vars <url>`                             |         | JSON document that templates read as `.Vars`                                                     |
| `--template-left-delimiter <str>`          | `{{`    | opening delimiter of the templates                                                               |
| `--template-right-delimiter <str>`         | `}}`    | closing delimiter of the templates                                                               |
| `--link-replacements <prefix>::<new>`      |         | rewrite the links that start with a prefix, repeatable, see [below](#link-replacements)          |

## HTML options

`render html` and `render pdf` accept them:

| Option                     | Default                 | Description                                              |
| -------------------------- | ----------------------- | -------------------------------------------------------- |
| `--html-layout <url>`      | `amatl://document.html` | [layout](../layouts/README.md) that wraps the document   |
| `--html-layout-vars <url>` |                         | JSON document that the layout reads as `.Vars`           |
| `--html-mermaid-embed`     | `false`                 | write the Mermaid script in the page                     |

## PDF options

Only `render pdf` accepts them:

| Option                          | Default      | Description                                                            |
| ------------------------------- | ------------ | ---------------------------------------------------------------------- |
| `--pdf-margin-top <cm>`         | `1`          | top margin, in centimeters                                             |
| `--pdf-margin-right <cm>`       | `1`          | right margin                                                           |
| `--pdf-margin-bottom <cm>`      | `1`          | bottom margin                                                          |
| `--pdf-margin-left <cm>`        | `1`          | left margin                                                            |
| `--pdf-scale <number>`          | `1`          | scale of the content                                                   |
| `--pdf-background`              | `true`       | print the background colors and images, `--pdf-background=false` for none |
| `--pdf-display-header-footer`   | `false`      | print the header and the footer                                        |
| `--pdf-header-template <html>`  | date, title  | HTML of the header                                                     |
| `--pdf-footer-template <html>`  | page numbers | HTML of the footer                                                     |
| `--pdf-timeout <duration>`      | `1m`         | time allowed to print the file, Chrome startup included                |
| `--pdf-exec-path <path>`        | detected     | Chrome or Chromium binary to run                                       |
| `--pdf-no-sandbox`              | `false`      | run Chrome without its sandbox                                         |

No option sets the page size. CSS does, with an `@page` rule. See ["Page size"](../layouts/README.md#page-size).

`--pdf-no-sandbox` removes the isolation between the page and your system. Some CI runners need it, because Chrome cannot start its sandbox there. Amatl turns the sandbox off by itself when it runs as root, as in most containers. In both cases, print only documents you trust.

### Header and footer

Chrome fills the elements that have one of the classes `title`, `date`, `url`, `pageNumber` and `totalPages`. Amatl renders the header and the footer as Go templates first, with the margins in `.MarginTop`, `.MarginRight`, `.MarginBottom` and `.MarginLeft`:

```sh
amatl render pdf \
  --pdf-display-header-footer \
  --pdf-margin-top 2 \
  --pdf-header-template '<div style="font-size:9px;padding-left:{{ .MarginLeft }}cm"><span class="title"></span></div>' \
  -o report.pdf report.md
```

Without a header template, Chrome prints the date and the title of the page. For a footer alone, give an empty element: `--pdf-header-template '<span></span>'`.

Set a `font-size`: Chrome prints headers and footers in a tiny size without one. Chrome draws them inside the margins, so widen a margin when the text overlaps the page.

## Link replacements

Amatl makes the relative links of a document absolute, from the directory of the file that holds them. In a page you publish elsewhere, these paths lead nowhere. `--link-replacements` swaps the start of a link for something else:

```sh
amatl render html \
  --link-replacements "$PWD::https://github.com/me/my-project/blob/main" \
  -o index.html docs/index.md
```

With this option, `[licence](../LICENCE)` in `docs/index.md` becomes `https://github.com/me/my-project/blob/main/LICENCE`.

- A prefix is an absolute path, without `file://`. For a remote document, it is a URL.
- When several prefixes match, the longest wins. You can map one file to a page and the rest of its directory to a repository.
- The query and the fragment of the link stay as written, `#section` for example.
- Amatl leaves the links to `https://` URLs and to `#anchors` alone. Images are not links either: in HTML and PDF, amatl embeds them in the page.
- Start a replacement with a scheme or with `/`. Amatl takes `page.html` for a path to complete.

## MCP options

`amatl mcp serve` has one option:

| Option                    | Environment variable  | Default               | Description                              |
| ------------------------- | --------------------- | --------------------- | ---------------------------------------- |
| `--workspace <dir>`, `-w` | `AMATL_MCP_WORKSPACE` | the current directory | directory the server can read and write  |

See ["MCP server"](../mcp/README.md).

## Environment variables

Besides the variables above, amatl reads these four for [`http(s)://` URLs](../url-resolving/README.md): `AMATL_HTTP_BASIC_AUTH_USERNAME`, `AMATL_HTTP_BASIC_AUTH_PASSWORD`, `AMATL_HTTP_BASIC_AUTH_HOSTS` and `AMATL_HTTP_TIMEOUT`. The `render` options have no environment variable.
