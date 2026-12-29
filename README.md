<p align="center">
  <img src="./misc/resources/logo.svg" style="height:150px" />
</p>

# `amatl`

Write in [CommonMark](https://commonmark.org/), also known as Markdown, and get web pages, PDF reports, slides or a small website from the command line.

[Website](https://bornholm.github.io/amatl/) | [Documentation](./doc/README.md) | [Examples](./examples/README.md) | [Releases](https://github.com/Bornholm/amatl/releases)

> **Why the name `amatl`?**
>
> Amate (Spanish: amate `[aˈmate]` from Nahuatl languages: āmatl `[ˈaːmat͡ɬ]` is a type of bark paper that has been manufactured in Mexico since the precontact times. It was used primarily to create codices.
>
> Source: [Wikipedia](https://en.wikipedia.org/wiki/Amate)

## Features

- Print PDF files with Chrome or Chromium, or write self-contained HTML pages
- [Include](./doc/directives/README.md) local or remote Markdown files, whole or by section, and generate the table of contents
- Lay out [columns, cards and callouts](./doc/directives/README.md#container-directives) without writing HTML
- Draw [Mermaid](https://mermaid.js.org/) diagrams and color code blocks
- Insert variables and loops with [Go templates](./doc/templating/README.md)
- Choose between [three layouts](./doc/layouts/README.md), for documents, slides and websites, or [write yours](./doc/howto/custom-layout.md)
- [Render again](./doc/usage/README.md#render-again-when-a-file-changes) each time you save a file
- Let an AI assistant read and edit your documents through an [MCP server](./doc/mcp/README.md)

## Quick start

> **Caution:** the project is young. Options and layouts can change between two versions. Read the [release notes](https://github.com/Bornholm/amatl/releases) before you upgrade.

Install amatl on [Linux](./doc/install/linux.md), [macOS](./doc/install/macos.md) or [Windows](./doc/install/windows.md). On Arch Linux, it is in the AUR:

```shell
yay -S amatl-bin
```

Then render a document:

```shell
amatl render html -o my-doc.html my-doc.md
amatl render pdf -o my-doc.pdf my-doc.md
```

The [usage guide](./doc/usage/README.md) goes on from there.

Each release also has `amatl.wasm`, a [WebAssembly module](./doc/usage/README.md#use-the-webassembly-module) without PDF output and MCP server.

## Development

You need Go, at the version of [`go.mod`](./go.mod), and Chrome or Chromium for the PDF examples.

```shell
make build     # build bin/amatl
go test ./...  # run the tests
make examples  # render the examples
make website   # build the website in dist/website
```

## Sponsors

<a title="Cadoles" href="https://www.cadoles.com">
  <img alt="Logo Cadoles" src="https://www.cadoles.com/images/logo-long.svg" width="200" />
</a>

## Licence

[MIT](./LICENCE)
