#!/usr/bin/env bash
# Builds the release documents (see .specs/raphael-docs.md) into build/docs/
# (not dist/, which goreleaser cleans): each guide, an AsciiDoc book in docs/,
# is set as a tagged PDF (PDF/UA-1) by aldvs, at a pinned version, in the
# theme of docs/theme.
#
#   docs/build.sh                  # every document
#   docs/build.sh setup-guide      # one document
#
# DOCS_VERSION sets the version printed in the documents (default: git
# describe). Needs Go only: aldvs is installed into build/tools.
set -euo pipefail

readonly ALDVS_VERSION=v0.11.0
readonly DOCUMENTS=(setup-guide operators-guide architecture)

declare -A FILE_NAMES=(
	[setup-guide]=setup-guide
	[operators-guide]=operators-guide
	[architecture]=architecture-and-design
)

die() {
	echo "docs: $*" >&2
	exit 1
}

repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo"

version="${DOCS_VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
version="${version#v}"
date="$(date -u +%Y-%m-%d)"

documents=("$@")
[[ ${#documents[@]} -gt 0 ]] || documents=("${DOCUMENTS[@]}")
for d in "${documents[@]}"; do
	[[ -n "${FILE_NAMES[$d]:-}" ]] || die "unknown document $d (one of: ${DOCUMENTS[*]})"
done

tools="$repo/build/tools"
aldvs="$tools/aldvs-$ALDVS_VERSION"
if [[ ! -x "$aldvs" ]]; then
	echo "docs: installing aldvs $ALDVS_VERSION"
	GOBIN="$tools" go install "github.com/dihedron/aldvs/cmd/aldvs@$ALDVS_VERSION"
	mv "$tools/aldvs" "$aldvs"
fi

out=build/docs stage=build/docs/theme
rm -rf "$out"
mkdir -p "$stage/fonts" "$stage/images" "$out/themes"
cp docs/theme/*.yaml "$stage/"
cp docs/theme/fonts/* "$stage/fonts/"
cp docs/common/artwork/logo.png "$stage/images/"
"$aldvs" theme pack --force -o "$out/themes" "$stage" >/dev/null

for d in "${documents[@]}"; do
	pdf="$out/raphael-${FILE_NAMES[$d]}-$version.pdf"
	echo "docs: $pdf"
	"$aldvs" document convert -q -b pdf -O pdfua=1 --theme-dir "$out/themes" --theme raphael-docs \
		-a revnumber="$version" -a revdate="$date" -o "$pdf" "docs/$d.adoc"
done
rm -rf "$stage" "$out/themes"
