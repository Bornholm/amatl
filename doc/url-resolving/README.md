# URL resolving

Amatl accepts a path or a URL for the document, `:include{}`, images, layouts, files of variables and the configuration file. It knows these schemes:

| Scheme                 | Reads                                                                                   |
| ---------------------- | --------------------------------------------------------------------------------------- |
| none, or `file://`     | a local file                                                                            |
| `http://`, `https://`  | a remote file                                                                           |
| `stdin://`             | the standard input, for one resource per command                                        |
| `amatl://`             | a file built into amatl, only as a layout or in the `resolve` function of a layout      |

You can mix them. This command renders a remote document with a local layout:

```sh
amatl render html --html-layout ./layout.html -o out.html https://example.com/doc.md
```

A relative path starts from the directory of the file that holds it, and from the current directory on the command line. The relative links and images of a remote document resolve against its URL.

## Built-in files

| URL                           | Content                                                       |
| ----------------------------- | ------------------------------------------------------------- |
| `amatl://document.html`       | the [default layout](../layouts/README.md#built-in-layouts)   |
| `amatl://presentation.html`   | the slides layout                                             |
| `amatl://website.html`        | the website layout                                            |
| `amatl://components.css`      | the styles of the [containers](../directives/README.md#built-in-styles) |
| `amatl://github-markdown.css` | the text styles of the document and slides layouts            |
| `amatl://website.css`         | the styles of the website layout                              |
| `amatl://mermaid.min.js`      | the Mermaid script                                            |

## Basic authentication

To read a file behind HTTP [basic authentication](https://en.wikipedia.org/wiki/Basic_access_authentication), set three environment variables:

```sh
export AMATL_HTTP_BASIC_AUTH_USERNAME=me
export AMATL_HTTP_BASIC_AUTH_PASSWORD=secret
export AMATL_HTTP_BASIC_AUTH_HOSTS=docs.example.com,assets.example.com:8443
```

Amatl sends the credentials only to the hosts of `AMATL_HTTP_BASIC_AUTH_HOSTS`, so an image from another site never gets your password. Without this variable, it sends them to no host and logs a warning.

An entry without a port matches the host on any port. An entry with a port matches that port only. When a URL has no port, amatl compares with 80 for `http` and 443 for `https`.

## Timeout

A request fails after one minute, download included. Set `AMATL_HTTP_TIMEOUT` to change this limit, for example to `30s` or `5m`.
