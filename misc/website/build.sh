#!/usr/bin/env bash
# Renders each file of misc/website/pages to a page of the website, then
# checks the links between the pages.
#
# Usage: misc/website/build.sh <version> <output directory>
#
# WEBSITE_BASE is the path of the website on its server, /amatl by default.
# Leave it empty to serve the output directory at the root of a local server.
set -euo pipefail

version=$1
out=$2
base=${WEBSITE_BASE-/amatl}

cd "$(dirname "$0")/../.."
root=$PWD
pages=misc/website/pages

mkdir -p "$out/examples"
out=$(cd "$out" && pwd)

vars=$(mktemp)
trap 'rm -f "$vars"' EXIT
printf '{"amatlVersion":"%s"}' "$version" >"$vars"

# A link to a file of the documentation leads to the page that includes it,
# a link to an example to its copy, and any other one to the repository
replacements=(
	--link-replacements "$root::https://github.com/Bornholm/amatl/blob/$version"
	--link-replacements "$root/examples/README.md::$base/examples.html"
)

for example in document presentation; do
	for ext in html pdf; do
		cp "examples/$example/$example.$ext" "$out/examples/"
		replacements+=(--link-replacements "$root/examples/$example/$example.$ext::$base/examples/$example.$ext")
	done
done

for page in "$pages"/*.md; do
	name=$(basename "$page" .md)
	while read -r doc; do
		replacements+=(--link-replacements "$root/$doc::$base/$name.html")
	done < <(sed -n 's/^:include{url="\(\.\.\/\)*\([^"]*\)".*/\2/p' "$page")
done

for page in "$pages"/*.md; do
	bin/amatl render html \
		--html-layout amatl://website.html \
		--html-layout-vars misc/website/layout.json \
		--vars "$vars" \
		--template-left-delimiter '@{' \
		--template-right-delimiter '}@' \
		"${replacements[@]}" \
		-o "$out/$(basename "$page" .md).html" \
		"$page"
done

# Every link must lead to an existing page and an existing heading
broken=0
for page in "$out"/*.html; do
	while read -r href; do
		case $href in
		http://* | https://* | '#') continue ;;
		'#'*) target=$page ;;
		"$base"/*) target=$out/${href#"$base/"} ;;
		*) target=$out/$href ;;
		esac

		fragment=
		if [[ $href == *'#'* ]]; then
			fragment=${href#*#}
			target=${target%%#*}
		fi

		if [[ ! -f $target ]] || { [[ -n $fragment ]] && ! grep -qF "id=\"$fragment\"" "$target"; }; then
			echo "broken link in $(basename "$page"): $href" >&2
			broken=1
		fi
	done < <(grep -oE '<a [^>]*href="?[^" >]+' "$page" | sed -E 's/.*href="?//' | sort -u)
done

exit $broken
