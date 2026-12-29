# Selectors

A selector picks parts of a Markdown document, with a syntax borrowed from CSS. The `select` parameter of [`:include{}`](../directives/README.md#select) and the [MCP server](../mcp/README.md) tools both use it.

| Selector                | Matches                                                    |
| ----------------------- | ---------------------------------------------------------- |
| `h2`                    | every level 2 section                                      |
| `h2#api`                | the section of the heading `## API`                        |
| `#api`                  | the same, whatever the level                               |
| `h2:contains("API")`    | the section whose heading is exactly `API`                 |
| `h2:contains("*API*")`  | the sections whose heading has `API` in it                 |
| `code[lang="go"]`       | the fenced code blocks in Go                               |
| `h2#api ~ table`        | every table after the `## API` heading, at the same level  |
| `blockquote p`          | the paragraphs anywhere inside a quote                     |
| `blockquote > p`        | the paragraphs directly inside a quote                     |
| `h2#api, h2#license`    | both sections                                              |

`:include{}`, `read_section` and `update_section` only look at the blocks at the top level of the document. The selectors that go inside a block, such as `blockquote p`, are for the `find_sections` tool.

## Headings match sections

A heading stands for its whole section: the heading, and everything up to the next heading of the same level or above. `h2#api` returns the `## API` heading, its text and its `###` subsections.

## Types

The types are `h1` to `h6`, `p`, `blockquote`, `code`, `ul`, `ol` and `table`. `code` is a fenced block, not inline code. No type matches an image, a link or a [container](../directives/README.md#container-directives).

## Conditions

Write the conditions after the type, in this order: `#id`, `[name="value"]`, then `:contains("text")`. The quotes are required, single or double.

`:contains()` compares the whole text of the element and respects case. `*` stands for any sequence of characters. `h2:contains("Usage")` misses a heading named `Usage guide`, and `h2:contains("Usage*")` finds it.

The id of a heading comes [from its text](../markdown/README.md#heading-anchors).

## Combinators

| Combinator | Meaning                                    |
| ---------- | ------------------------------------------ |
| `A B`      | `B` anywhere inside `A`                    |
| `A > B`    | `B` directly inside `A`                    |
| `A ~ B`    | `B` after `A`, with the same parent        |
| `A, B`     | what `A` or `B` matches                    |

The parent of a paragraph is not its heading. In Markdown, headings and paragraphs sit side by side, so `h2 p` matches nothing. Write `h2 ~ p`.

`~` does not stop at the end of a section: `h2#api ~ table` also returns the tables of the sections that follow.
