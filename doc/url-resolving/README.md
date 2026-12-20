# URL Resolving

Amatl provides a flexible URL resolver to access various types of resources. It supports the following URL schemes:

- `file://` — Refers to local filesystem resources. Paths without a scheme are also interpreted as local files.
- `http://` and `https://` — Used to access HTTP(S) resources.
- `stdin://` — Refers to data piped in via standard input (`stdin`).

These URL schemes can be used consistently across the application, including when specifying inputs for commands like `render`.

> ### 🔐 Basic authentication
>
> Amatl supports HTTP [Basic Authentication](https://en.wikipedia.org/wiki/Basic_access_authentication) for `http(s)://` URLs.
>
> To enable it, set the following environment variables:
>
> - `AMATL_HTTP_BASIC_AUTH_USERNAME`
> - `AMATL_HTTP_BASIC_AUTH_PASSWORD`
> - `AMATL_HTTP_BASIC_AUTH_HOSTS`, the hosts that receive the credentials, separated by commas, for example `docs.example.com,assets.example.com:8443`
>
> The credentials are sent only to the hosts of `AMATL_HTTP_BASIC_AUTH_HOSTS`. An entry without a port matches the host on any port. An entry with a port matches that port only, 80 or 443 included when the URL leaves it out. Requests to other hosts go without credentials, so a document can load a stylesheet or an image from a third party without handing it your password.
>
> If `AMATL_HTTP_BASIC_AUTH_HOSTS` is not set, the credentials are sent to no host and amatl logs a warning.

> ### Timeout
>
> A request to an `http(s)://` URL fails after one minute, download of the content included. Set `AMATL_HTTP_TIMEOUT` to a duration such as `30s` or `5m` to change it.
