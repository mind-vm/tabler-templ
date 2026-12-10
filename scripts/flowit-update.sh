#!/bin/sh
# Updates the embedded Flowit (package flowit): downloads flowit.iife.js, flowit.css and integrity.txt of a
# release of github.com/mind-vm/flowit, checks their SRI hashes against integrity.txt, takes the LICENSE of the
# tag, writes flowit/dist/ and sets versions.Flowit.
#
#   scripts/flowit-update.sh v0.1.0
#   FLOWIT_DIST=/path/to/release/0.1.0 scripts/flowit-update.sh v0.1.0   # files from a local folder, not the release
#
# Needs curl, openssl and sed. Afterwards run `go test ./flowit` (TestEmbeddedMatchesRelease) and regenerate
# what AGENTS.md lists.
set -eu
[ $# -eq 1 ] || { echo "usage: $0 <flowit release tag, e.g. v0.1.0>" >&2; exit 2; }
tag=$1
version=${tag#v}
root=$(cd "$(dirname "$0")/.." && pwd)
dist=$root/flowit/dist
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
rel=https://github.com/mind-vm/flowit/releases/download/$tag

for f in flowit.iife.js flowit.css integrity.txt; do
	if [ -n "${FLOWIT_DIST:-}" ]; then cp "$FLOWIT_DIST/$f" "$tmp/$f"; else curl -fsSL -o "$tmp/$f" "$rel/$f"; fi
done
curl -fsSL -o "$tmp/LICENSE" "https://raw.githubusercontent.com/mind-vm/flowit/$tag/LICENSE"

for f in flowit.iife.js flowit.css; do
	want=$(awk -v f="$f" '$1 == f { print $2 }' "$tmp/integrity.txt")
	got=sha384-$(openssl dgst -sha384 -binary "$tmp/$f" | openssl base64 -A)
	[ -n "$want" ] && [ "$want" = "$got" ] || { echo "$f: SRI $got does not match integrity.txt ($want)" >&2; exit 1; }
done

mkdir -p "$dist"
cp "$tmp/flowit.iife.js" "$tmp/flowit.css" "$tmp/integrity.txt" "$tmp/LICENSE" "$dist/"
printf '%s\n' "$version" >"$dist/VERSION"
sed -i -E "s|^(\tFlowit +)= \"[^\"]*\"|\1= \"$version\"|" "$root/versions/versions.go"
echo "flowit $version embedded in flowit/dist, versions.Flowit set"
