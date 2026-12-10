#!/bin/sh
# Starts the demo server and takes the screenshots of the reference app (examples/reference) at the desktop and on
# a phone into docs/screenshots/reference/. Fails when a page scrolls sideways (GS-14), logs an error in the browser
# or loads anything from outside (GS-09). navigation.mjs runs the reference with the navigation switch on and off.
# Needs Go, Node and a Chromium for Playwright (set CHROMIUM=/path/to/chrome to use an installed one).
set -eu
cd "$(dirname "$0")/.."
port=${PORT:-8398}
go build -o /tmp/tabler-templ-demo-reference ./cmd/demo
/tmp/tabler-templ-demo-reference -addr "127.0.0.1:$port" &
pid=$!
go build -o /tmp/tabler-templ-shell-testapp ./blocks/shell/testapp
shellport=${SHELL_PORT:-8399}
/tmp/tabler-templ-shell-testapp -addr "127.0.0.1:$shellport" &
shellpid=$!
trap 'kill $pid $shellpid' EXIT
until curl -fs "http://127.0.0.1:$port/reference" >/dev/null; do sleep 0.2; done
cd scripts/screenshots
[ -d node_modules ] || npm install --no-audit --no-fund
node reference.mjs "http://127.0.0.1:$port" ../../docs/screenshots/reference
node htmx-nav.mjs "http://127.0.0.1:$port"
node mcpapp-list.mjs "http://127.0.0.1:$port"
node lifecycle.mjs "http://127.0.0.1:$port"
node command.mjs "http://127.0.0.1:$port"
node combobox.mjs "http://127.0.0.1:$port"
node flowit.mjs "http://127.0.0.1:$port" ../../docs/screenshots
node sidebar-actions.mjs "http://127.0.0.1:$port"
node navigation.mjs "http://127.0.0.1:$port" ../../docs/screenshots/reference
until curl -fs "http://127.0.0.1:$shellport/a" >/dev/null; do sleep 0.2; done
node shell-boost.mjs "http://127.0.0.1:$shellport"
node shell-fullheight.mjs "http://127.0.0.1:$shellport"
node chat-scroll.mjs "http://127.0.0.1:$shellport" ../../docs/screenshots/reference
