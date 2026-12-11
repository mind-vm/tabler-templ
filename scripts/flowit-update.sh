#!/bin/sh
# Updates the embedded Flowit (package flowit): downloads flowit.core.iife.js, flowit.iife.js, flowit.css,
# plugins.tgz (plugins/<name>.iife.js), integrity.json and integrity.txt of a release of
# github.com/mind-vm/flowit, checks the SRI hash of every file against integrity.txt, takes the LICENSE of the
# tag, writes flowit/dist/ and sets versions.Flowit.
#
#   scripts/flowit-update.sh v0.2.0
#   FLOWIT_DIST=/path/to/release scripts/flowit-update.sh v0.2.0   # files from a local folder, not the release
#
# FLOWIT_DIST holds the release assets (plugins.tgz packed as in the release). Needs curl, tar, openssl and sed.
# Afterwards run `go test ./flowit` (TestEmbeddedMatchesRelease) and regenerate what AGENTS.md lists.
set -eu
[ $# -eq 1 ] || { echo "usage: $0 <flowit release tag, e.g. v0.2.0>" >&2; exit 2; }
tag=$1
version=${tag#v}
root=$(cd "$(dirname "$0")/.." && pwd)
dist=$root/flowit/dist
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
rel=https://github.com/mind-vm/flowit/releases/download/$tag

for f in flowit.core.iife.js flowit.iife.js flowit.css plugins.tgz integrity.json integrity.txt; do
	if [ -n "${FLOWIT_DIST:-}" ]; then cp "$FLOWIT_DIST/$f" "$tmp/$f"; else curl -fsSL -o "$tmp/$f" "$rel/$f"; fi
done
curl -fsSL -o "$tmp/LICENSE" "https://raw.githubusercontent.com/mind-vm/flowit/$tag/LICENSE"
mkdir "$tmp/unpack"
tar -xzf "$tmp/plugins.tgz" -C "$tmp/unpack"
mv "$tmp/unpack/plugins" "$tmp/plugins"

# Every file of integrity.txt that the program embeds (the core, the bundle, the CSS and each plugin) must match.
n=0
while read -r f want; do
	[ -f "$tmp/$f" ] || continue
	got=sha384-$(openssl dgst -sha384 -binary "$tmp/$f" | openssl base64 -A)
	[ "$want" = "$got" ] || { echo "$f: SRI $got does not match integrity.txt ($want)" >&2; exit 1; }
	n=$((n + 1))
done <"$tmp/integrity.txt"
# ... and every file unpacked from plugins.tgz is listed there (no file without a hash).
for f in "$tmp"/plugins/*.iife.js; do
	grep -q "^plugins/$(basename "$f") " "$tmp/integrity.txt" || { echo "plugins/$(basename "$f") is not in integrity.txt" >&2; exit 1; }
done
[ "$n" -ge 4 ] || { echo "too few files checked ($n)" >&2; exit 1; }

rm -rf "$dist"
mkdir -p "$dist"
cp "$tmp/flowit.core.iife.js" "$tmp/flowit.iife.js" "$tmp/flowit.css" "$tmp/integrity.json" "$tmp/integrity.txt" "$tmp/LICENSE" "$dist/"
cp -r "$tmp/plugins" "$dist/plugins"
printf '%s\n' "$version" >"$dist/VERSION"
# -i.bak works with GNU and BSD sed (macOS); [[:space:]] because BSD sed has no \t.
sed -i.bak -E "s|^([[:space:]]+Flowit +)= \"[^\"]*\"|\1= \"$version\"|" "$root/versions/versions.go"
rm -f "$root/versions/versions.go.bak"
echo "flowit $version embedded in flowit/dist ($n files checked), versions.Flowit set"
