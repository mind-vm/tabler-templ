#!/bin/sh
# Starts Kontor (examples/admin) on a throwaway database with a fixed -today and checks it in the browser at the
# desktop and on a phone, in German and English: no sideways scroll, no browser errors, no CSP violation, nothing
# loaded from outside. The pictures go to examples/admin/docs/screenshots (German only).
# Needs Go, Node and a Chromium for Playwright (set CHROMIUM=/path/to/chrome to use an installed one).
# PORT (default 8397) is the port the app listens on.
set -eu
cd "$(dirname "$0")/.."
root=$(pwd)
port=${PORT:-8397}
work=$(mktemp -d)
trap 'kill $pid 2>/dev/null || true; rm -rf "$work"' EXIT
(cd examples/admin && go build -o "$work/kontor" .)
(cd examples/admin && exec "$work/kontor" -addr "127.0.0.1:$port" -db "$work/kontor.db" -reset -today 2026-11-15) &
pid=$!
until curl -fs "http://127.0.0.1:$port/" >/dev/null; do sleep 0.2; done
cd scripts/screenshots
[ -d node_modules ] || npm install --no-audit --no-fund
node admin.mjs "http://127.0.0.1:$port" "$root/examples/admin/docs/screenshots"
