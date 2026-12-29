---
title: "amatl | Markdown to HTML, PDF and slides"
---

:attrs{class="site-logo"}

![](../../resources/logo.svg)

# Markdown in, documents out

Amatl is a command-line tool that turns [CommonMark](https://commonmark.org/) files, also known as Markdown, into web pages, PDF reports, slides or a small website.

::::columns
::::card
**You write**

````markdown
:::callout
Orders grew by **12%** in July.
:::

| Month | Orders |
| ----- | -----: |
| June  |    107 |
| July  |    120 |

```mermaid
graph LR
  Draft --> Review --> Release
```
````
::::
::::card
**You get**

:::callout
Orders grew by **12%** in July.
:::

| Month | Orders |
| ----- | -----: |
| June  |    107 |
| July  |    120 |

```mermaid
graph LR
  Draft --> Review --> Release
```
::::
::::

## Quick start

[Install amatl](../../../doc/install/linux.md), then render a file:

```sh
amatl render html -o report.html report.md
amatl render pdf -o report.pdf report.md
```

The HTML page is a single file with its styles and images inside. The PDF needs Chrome or Chromium on your computer. The [usage guide](../../../doc/usage/README.md) goes on from there, and the [examples](../../../examples/README.md) show the result.

## What it does

- [Includes](../../../doc/directives/README.md#include) local or remote files, whole or by section, and generates the table of contents
- Lays out [columns, cards and callouts](../../../doc/directives/README.md#container-directives) without HTML
- Inserts variables and loops with [Go templates](../../../doc/templating/README.md)
- Wraps the text in one of [three layouts](../../../doc/layouts/README.md), or in [yours](../../../doc/howto/custom-layout.md)
- Runs [in CI](../../../doc/howto/ci.md), and [renders again](../../../doc/usage/README.md#render-again-when-a-file-changes) at each save on your computer
- Lets an AI assistant read and edit your files, through an [MCP server](../../../doc/mcp/README.md)

> **Why the name `amatl`?**
>
> Amate (Spanish: amate `[aˈmate]` from Nahuatl languages: āmatl `[ˈaːmat͡ɬ]` is a type of bark paper that has been manufactured in Mexico since the precontact times. It was used primarily to create codices.
>
> Source: [Wikipedia](https://en.wikipedia.org/wiki/Amate)

## Credits

Amatl is [free software](https://github.com/Bornholm/amatl) under the [MIT licence](../../../LICENCE). It relies on [goldmark](https://github.com/yuin/goldmark) and its extensions to read Markdown, on [Chroma](https://github.com/alecthomas/chroma) to color code, and on [Mermaid](https://github.com/mermaid-js/mermaid) to draw diagrams. Thank you to their authors.
