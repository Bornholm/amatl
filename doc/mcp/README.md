# MCP server

Amatl has a [Model Context Protocol](https://modelcontextprotocol.io/) (MCP) server. An AI assistant connected to it can read and edit the Markdown files of a directory, one section at a time, without loading whole files.

The server talks over the standard input and output, with JSON-RPC 2.0 messages.

## Starting the server

```sh
amatl mcp serve --workspace ./docs
```

Without `--workspace`, the server uses the current directory. You can also set `AMATL_MCP_WORKSPACE`.

The tools cannot read or write outside of the workspace. Inside it, `update_section` overwrites your files, so keep them under version control.

## Configuring your MCP client

Most MCP clients take an entry like this one:

```json
{
  "mcpServers": {
    "amatl": {
      "command": "amatl",
      "args": ["mcp", "serve", "--workspace", "/path/to/your/docs"]
    }
  }
}
```

The documentation of your client says where to write it. Use an absolute path for the workspace, because the client chooses the directory where it starts the server.

## Available tools

| Tool                | Arguments                      | Description                                                   |
| ------------------- | ------------------------------ | ------------------------------------------------------------- |
| `list_files`        | `pattern`                      | list the files whose name matches, `*.md` by default          |
| `table_of_contents` | `file`                         | return the headings of a file as a tree, with their selectors |
| `list_sections`     | `file`                         | return the same headings as a flat list                       |
| `read_section`      | `file`, `selector`             | read a section, heading included                              |
| `find_sections`     | `file`, `selector`             | find every match in a file, nested blocks included            |
| `update_section`    | `file`, `selector`, `content`  | replace a section                                             |

An assistant starts with `table_of_contents`, picks a [selector](../selectors/README.md) such as `h2#install`, then calls `read_section`. `read_section` and `update_section` look at the top level of the document only.

`update_section` replaces the whole section, subsections included. `content` must hold the heading line and all the text to keep.

The tools read [container directives](../directives/README.md#container-directives) the way `amatl render` does. A section that contains a `:::card` block includes the whole block, fences included. A heading written inside a block shows up in `table_of_contents`, `list_sections` and `find_sections`. It does not start a section, so `read_section` and `update_section` reject its selector. Target the top-level heading above the block instead.

The tools skip the front matter of a document. They do not expand `:include{}` or the other directives, because they read and edit the file as written: `read_section` shows the directive line, and `update_section` keeps it unless the new content drops it.
