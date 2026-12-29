# Configuration file

A configuration file holds the options you would otherwise repeat on each `render` command:

```yaml
# amatl.yml
html-layout: ./layouts/report.html
html-layout-vars: ./layouts/vars.json
vars: ./vars.json
link-replacements:
  - "/home/me/docs::https://example.com/docs"
pdf-display-header-footer: true
pdf-margin-top: 2
pdf-timeout: 2m
```

```sh
amatl render --config amatl.yml pdf -o report.pdf report.md
```

`--config` goes right after `render`. Written after `pdf`, it stops the command with an error. Amatl does not look for a configuration file on its own, so you always have to name it.

## Keys

Every option of the [`render` commands](../cli/README.md#render-options) is a key, without its dashes. Keys are flat: write `html-layout`, not a `layout` key under `html`. One file can serve the three outputs. `render html` ignores the `pdf-*` keys.

Check your spelling. Amatl also ignores a key it does not know, without a message.

An option given on the command line wins over the file.

## Format

The extension of the file sets its format: `.yml`, `.yaml` or `.json`. Amatl refuses any other extension.

The file can be remote. `--config https://example.com/amatl.yml` works like a local path.

## Relative paths

Amatl resolves a relative path from the directory of the configuration file, not from the one where you run the command. This holds for a remote file too: `./layouts/report.html` in `https://example.com/amatl.yml` is `https://example.com/layouts/report.html`.

Two limits apply:

- Amatl recognizes a path by its extension. `./layouts/report.html` is a path, `./layouts/report` is not and stays relative to the current directory.
- Amatl does not look inside lists. In `link-replacements`, write absolute prefixes.

`output` follows the same rule. In a remote configuration, leave it out and pass `-o` on the command line.
