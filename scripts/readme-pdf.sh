#!/bin/sh
# Builds PDFs of the documents with pandoc and Prince, using docs/print.css,
# for reading offline. The PDFs are git-ignored: build them when you want
# them. The CHANGELOG and the change records have none, but the roadmap
# beside those does: they're read on
# GitHub, or as Markdown.
#
#   scripts/readme-pdf.sh                      # every document, each PDF beside it
#   scripts/readme-pdf.sh docs/REFERENCE.md    # docs/REFERENCE.pdf
#   scripts/readme-pdf.sh README.md out.pdf
set -eu

if [ $# -gt 2 ]; then
	echo "usage: $0 [FILE.md [out.pdf]]" >&2
	exit 2
fi

# The second argument is written over, so a document named there by
# mistake, as in "readme-pdf.sh README.md docs/REFERENCE.md", would be
# lost: only a .pdf is written.
case ${2:-x.pdf} in
*.pdf) ;;
*)
	echo "$0: $2: the output must be a .pdf" >&2
	echo "usage: $0 [FILE.md [out.pdf]]" >&2
	exit 2
	;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "${tmp:?}"' EXIT

# build makes one PDF: build FILE.md OUT.pdf
build() {
	# By its full path, so that changes/x.md, given from docs/, is refused too.
	case $(cd "$(dirname "$1")" && pwd)/$(basename "$1") in
	"$root"/docs/changes/ROADMAP.md) ;;
	*/CHANGELOG.md | */docs/changes/*)
		echo "$0: $1: the CHANGELOG and change records have no PDF" >&2
		exit 2
		;;
	esac
	title=$(sed -n 's/^# //p' "$1" | head -n 1)
	html=$tmp/page.html
	mkdir -p "$(dirname "$2")"
	# print.css is linked from the page, after pandoc's own styles, so that it
	# takes precedence over them (a style sheet given to prince --style wouldn't).
	pandoc "$1" --from gfm --standalone --metadata pagetitle="${title:-README}" \
		--css "file://$root/docs/print.css" --output "$html"
	prince "$html" --no-warn-css --output "$2"
	echo "$2"
}

if [ $# -eq 0 ]; then
	for doc in README.md docs/changes/ROADMAP.md docs/HOWTO.md docs/REFERENCE.md docs/EXAMPLES.md docs/PERL.md docs/MAINTAINING.md; do
		build "$root/$doc" "$root/${doc%.md}.pdf"
	done
else
	build "$1" "${2:-${1%.md}.pdf}"
fi
