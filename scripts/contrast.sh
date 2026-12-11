#!/bin/sh
# Starts the demo server and checks the text contrast of its pages after WCAG 2.1 AA in every theme, in light
# and dark mode (scripts/screenshots/contrast.mjs; arguments go to it, e.g. --pages alerts --themes rose).
# Exits with 1 when a text falls short. Needs Go, Node and a Chromium for Playwright (CHROMIUM=/path/to/chrome).
set -eu
cd "$(dirname "$0")/.."
port=${PORT:-8398}
work=$(mktemp -d)
go build -o "$work/demo" ./cmd/demo
"$work/demo" -addr "127.0.0.1:$port" &
pid=$!
trap 'kill $pid 2>/dev/null || true; rm -rf "$work"' EXIT
until curl -fs "http://127.0.0.1:$port/pages.json" >/dev/null; do sleep 0.2; done
cd scripts/screenshots
[ -d node_modules ] || npm install --no-audit --no-fund
node contrast.mjs "http://127.0.0.1:$port" "$@"
