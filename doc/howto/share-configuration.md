# Share your configuration

To give a team the same layout and the same margins, put them in one directory with a configuration file:

```
amatl/
  config.yml
  layouts/
    report.html
    logo.svg
    vars.json
```

```yaml
# config.yml
html-layout: ./layouts/report.html
html-layout-vars: ./layouts/vars.json
pdf-margin-top: 2
pdf-margin-bottom: 2
pdf-display-header-footer: true
```

Paths are relative to `config.yml`, and `resolve` looks for `logo.svg` next to `report.html`. You can move or copy the directory without editing anything.

## In a Git repository

Commit the directory with your documents:

```sh
amatl render -c amatl/config.yml pdf -o report.pdf report.md
```

## On a web server

Several projects can read the same directory over HTTP. Amatl fetches the layout and its variables from the server too:

```sh
amatl render -c https://docs.example.com/amatl/config.yml pdf -o report.pdf report.md
```

Raw file URLs of a public forge work, for example `https://raw.githubusercontent.com/<owner>/<repository>/v1/amatl/config.yml`. Point to a tag rather than a branch, so that a change of the layout does not alter your documents by surprise.

For a server behind a password, see ["Basic authentication"](../url-resolving/README.md#basic-authentication).

Load a configuration only from a source you trust. A layout can hold scripts, which run in Chrome when you print a PDF.

## Overriding a value

The command line wins over the file:

```sh
amatl render -c amatl/config.yml pdf --pdf-margin-top 3 -o report.pdf report.md
```

See ["Configuration file"](../configuration/README.md) for the format and the rules on paths.
