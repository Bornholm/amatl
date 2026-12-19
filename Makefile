GORELEASER_ARGS ?= --snapshot --clean

AMATL_LATEST_VERSION ?= $(shell git describe --tags --abbrev=0)

build:
	CGO_ENABLED=0 go build -o bin/amatl ./cmd/amatl

# amatl as a WASI module, for a shell that runs WebAssembly: without the pdf
# output and the MCP server.
wasm:
	GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/amatl.wasm ./cmd/amatl

release:
	goreleaser $(GORELEASER_ARGS)

examples: example-document example-presentation

example-%: build
	bin/amatl --log-level debug render html --html-layout amatl://$*.html -o ./examples/$*/$*.html ./examples/$*/$*.md
	bin/amatl --log-level debug render pdf --pdf-display-header-footer --html-layout amatl://$*.html -o ./examples/$*/$*.pdf ./examples/$*/$*.md

website: build
	mkdir -p dist/website
	echo '{"amatlVersion":"$(AMATL_LATEST_VERSION)"}' | bin/amatl \
		--log-level debug \
		render html \
		--link-replacements "file://$(PWD)::https://github.com/Bornholm/amatl/blob/$(AMATL_LATEST_VERSION)" \
		--vars stdin:// \
		--html-layout amatl://website.html \
		-o ./dist/website/index.html \
		./misc/website/index.md

include misc/make/*.mk