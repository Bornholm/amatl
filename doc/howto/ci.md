# Render documents in CI

A job needs the `amatl` binary, and a Chrome or Chromium for PDF files. Pin the version of amatl, because a new release can change the look of your documents.

## GitHub Actions

The `ubuntu-latest` runners already have Chrome:

```yaml
name: documents

on: [push]

env:
  AMATL_VERSION: "@{ trimPrefix "v" .Vars.amatlVersion }@"

jobs:
  render:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7

      - name: Install amatl
        run: |
          curl -fsSL "https://github.com/Bornholm/amatl/releases/download/v${AMATL_VERSION}/amatl_${AMATL_VERSION}_linux_amd64.tar.gz" \
            | sudo tar -xz -C /usr/local/bin amatl

      - name: Render
        run: |
          mkdir -p out
          amatl render pdf --pdf-no-sandbox -o out/report.pdf report.md

      - uses: actions/upload-artifact@v4
        with:
          name: documents
          path: out/
```

## GitLab CI

```yaml
documents:
  image: debian:stable-slim
  variables:
    AMATL_VERSION: "@{ trimPrefix "v" .Vars.amatlVersion }@"
  before_script:
    - apt-get update
    - apt-get install -y --no-install-recommends ca-certificates curl chromium fonts-dejavu fonts-noto-color-emoji
    - curl -fsSL "https://github.com/Bornholm/amatl/releases/download/v${AMATL_VERSION}/amatl_${AMATL_VERSION}_linux_amd64.tar.gz" | tar -xz -C /usr/local/bin amatl
  script:
    - mkdir -p out
    - amatl render pdf -o out/report.pdf report.md
  artifacts:
    paths:
      - out/
```

A slim image has no fonts. Install the ones your documents use, or the text will not look like it does on your computer.

## When it fails

**Chrome does not start.** Recent versions of Ubuntu restrict the sandbox of Chrome, hence `--pdf-no-sandbox` in the first example. The second one runs as root in a container, where amatl turns the sandbox off without being asked. This is acceptable for your own documents in a throwaway job. Do not print documents that strangers send you this way.

**The render times out.** Printing has one minute by default, startup of Chrome included. Raise the limit with `--pdf-timeout 3m`. A document with Mermaid diagrams also waits for a script from jsDelivr. If the runner has no access to it, add `--html-mermaid-embed`.

**You need more details.** `amatl --log-level debug render ...` prints each file amatl reads.

A failed render exits with the status 1, which fails the job. To check documents without publishing them, render them as HTML to `/dev/null`. This needs no browser, and catches missing files and template errors:

```sh
amatl render html -o /dev/null report.md
```
