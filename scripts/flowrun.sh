#!/bin/sh
# Starts examples/flowrun (Flowit's editor with Flowit's Go engine over SSE) and checks it in the browser under the
# app's own strict Content-Security-Policy: a run ends with every node done and the result, the subflow runs on the
# server with the document the editor sends along (status per level, an edited subflow runs as edited), Stop ends a
# run while a node works, Step runs one node at a time and Run continues, a divisor of 0 fails the run, a saved flow
# comes back from the server, the phone width does not scroll sideways, no browser errors, nothing loaded from outside. The
# pictures go to examples/flowrun/docs/screenshots.
# Needs Go, Node and a Chromium for Playwright (set CHROMIUM=/path/to/chrome to use an installed one).
# PORT (default 8396) is the port the app listens on.
set -eu
cd "$(dirname "$0")/.."
root=$(pwd)
port=${PORT:-8396}
work=$(mktemp -d)
trap 'kill $pid 2>/dev/null || true; rm -rf "$work"' EXIT
(cd examples/flowrun && go build -o "$work/flowrun" .)
"$work/flowrun" -addr "127.0.0.1:$port" -slow 1500ms &
pid=$!
until curl -fs "http://127.0.0.1:$port/" >/dev/null; do sleep 0.2; done
cd scripts/screenshots
[ -d node_modules ] || npm install --no-audit --no-fund
node flowrun.mjs "http://127.0.0.1:$port" "$root/examples/flowrun/docs/screenshots"
