# Publish a website

Amatl renders one page per command. A small site is a loop over your files, with the [website layout](../layouts/README.md#amatlwebsitehtml) and a menu they share. The [amatl website](https://bornholm.github.io/amatl/) works this way.

Take this directory:

```
docs/
  index.md
  install.md
  site.json
```

## Share the menu

Put the name, the header links and the menu in `docs/site.json`. The layout reads them as layout variables, so the pages do not repeat them:

```json
{
  "brand": "My project",
  "links": [{ "label": "Sources", "href": "https://example.com/sources" }],
  "menu": [
    {
      "label": "Guide",
      "items": [
        { "label": "Home", "href": "index.html" },
        { "label": "Installation", "href": "install.html" }
      ]
    }
  ]
}
```

## Render the pages

In the Markdown files, link to the other `.md` files. The links work on your forge and in your editor. `--link-replacements` turns them into links to the pages:

```sh
#!/bin/sh
set -e

BASE="${BASE-/my-project}"
mkdir -p public

for page in index install; do
  amatl render html \
    --html-layout amatl://website.html \
    --html-layout-vars docs/site.json \
    --link-replacements "$PWD/docs/index.md::$BASE/index.html" \
    --link-replacements "$PWD/docs/install.md::$BASE/install.html" \
    --link-replacements "$PWD::https://example.com/sources" \
    -o "public/$page.html" "docs/$page.md"
done
```

`BASE` is the path of the site on its server, `/my-project` for `https://me.github.io/my-project/`. Leave it empty for a site at the root of its domain. The last replacement sends every other relative link, such as `../LICENCE`, to the repository.

To read the site on your computer, build it for the root and serve it:

```sh
BASE= ./build.sh
python3 -m http.server -d public
```

## Publish it

`public/` holds plain HTML files, with their styles and images inside. Copy it to any web server. On GitHub Pages, push it to the `gh-pages` branch from a [CI job](./ci.md).
