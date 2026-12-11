# AGENTS.md

Guide for agents that change this repository (`github.com/mind-vm/tabler-templ`: Tabler components for Go and templ). To build an app WITH the module, read [llms.txt](llms.txt) instead. `CLAUDE.md` is a symlink to this file.

## Layout

- One directory per component package at the root (`button`, `card`, `modal`, `form`, ...); each has `*.templ`, the committed generated `*_templ.go`, Go code and tests.
- `blocks/*`: composed parts of the Tabler preview and the module's own blocks (`shell`, `listpage`, `detail`, ...).
- `htmx`, `locale`, `kit`, `assets`, `static`, `cdn`, `compress`, `theme`, `themes`, `mcpapp`: support packages. Plugin packages (`datepicker`, `selectbox`, ...) wrap JavaScript libraries; their pinned versions live in `versions/versions.go`.
- `cmd/demo` rebuilds the Tabler preview page by page; `cmd/new` is the starter kit (templates in `cmd/new/template`); `cmd/static` and `cmd/vendor` prepare self-hosted assets.
- `examples/*`: `crud`, `reference`, `copilot`, `mcpapp` are packages of the root module; `examples/mcpserver` (official MCP Go SDK), `examples/admin` (Kontor, a back office on SQLite, plan in #214) and `examples/flowrun` (Flowit's editor with Flowit's Go engine over SSE) are nested modules (own `go.mod`), so `go test ./...` at the root does not build them.
- `internal/catalog`: the checklist of the port (every Tabler component, block and preview page with its status). `internal/csp` and `internal/plugin` render nonced scripts and styles; `internal/tools/*` regenerate data from Tabler's sources.
- `docs/`: guides (`mcp-apps.md`) and `docs/screenshots` (README images, list in `docs/screenshots/pages.txt`). `scripts/`: screenshots, Tabler update.
- Root: `README.md` (human docs), `llms.txt` (agent docs for app builders), `ROADMAP.md` (generated), `CHANGELOG.md`.

## Generated files

- templ: the tool is pinned in `go.mod` (`tool github.com/a-h/templ/cmd/templ`, library `github.com/a-h/templ v0.3.1100`; the generated files carry that version in their header). Run `go tool templ generate` after editing any `.templ` file and commit the `*_templ.go` files. CI runs it and fails on `git diff --exit-code -- '*_templ.go'`, so never edit a `_templ.go` by hand and never generate with another templ version.
- `ROADMAP.md`: `go run ./internal/catalog/roadmap` after changing a status or entry in `internal/catalog`. The demo index is built from the same catalog. `TestRoadmapUpToDate` fails when the file is stale.
- `llms.txt`: the package lists between `<!-- BEGIN GENERATED: packages -->` and `<!-- END GENERATED: packages -->` come from the Go sources (package comment, exported functions that return `templ.Component`) and `internal/catalog`; run `go run ./internal/catalog/llms` after adding, renaming or removing a package or an exported component. `TestLLMsUpToDate` (in `internal/catalog/llms`) fails when it is stale. Hand-written prose stays outside the markers. Give a new package a package comment: its first sentence becomes the one-line purpose in `llms.txt`.
- `docs/components/*.md`: one generated Markdown page per package (props, types, constants, doc comments), linked from `llms.txt`. Run `go run ./internal/catalog/componentmd` after adding, renaming or removing a package, an exported component, a prop or a doc comment (or a screenshot named `<package>-*.png`); `TestComponentPagesUpToDate` fails when the pages are stale. Run it after `llms` and after `go tool templ generate`.
- Tabler updates: `scripts/tabler-update.sh <tabler checkout> <tag>` (see "Updating Tabler" in README.md); it also regenerates the demo data under `internal/tools`.

## Checks

Run before every PR:

```sh
go tool templ generate
git diff --exit-code -- '*_templ.go'   # generated files are up to date
go vet ./...
go test ./...                          # full suite, includes the slow examples/reference tests
```

CI (`.github/workflows/build.yml`) builds, vets, checks the generated templ files, runs `go test -short ./...` and, in `examples/mcpserver`, `examples/admin` and `examples/flowrun`, `go vet ./... && go test ./...`. GitHub Actions only builds; the full suite runs locally. `-short` skips the slow `examples/reference` suite. For `examples/admin` also run locally: `go tool templ generate && go tool sqlc generate && git diff --exit-code .` and `scripts/admin.sh` (browser check at desktop and phone width, German and English, with a fixed `-today`; it refreshes `examples/admin/docs/screenshots`; the example's README is the guide, its "Checks" section lists all of them). For `examples/flowrun`: `scripts/flowrun.sh` (browser check of runs, Stop, Step, a failing node, save; refreshes `examples/flowrun/docs/screenshots`).

Browser checks need Node and a Chromium for Playwright (`CHROMIUM=/path/to/chrome`; the only place that uses Node):

- `scripts/screenshots.sh` starts the demo and takes the screenshots in `docs/screenshots/pages.txt` (`--all`: every rebuilt page).
- `node scripts/screenshots/compare-all.mjs http://localhost:8080 http://localhost:8081` compares every rebuilt demo page with the Tabler preview; `compare.mjs` and `crop.mjs` look at one page.
- `scripts/reference.sh` checks the reference app at desktop and phone width: no sideways scroll, no browser errors, nothing loaded from outside. Other scripts in `scripts/screenshots/*.mjs` cover single behaviours (sidebar, command palette, combobox, chat scroll, shell boost, MCP app, theme cookie across two demo instances).
- `scripts/contrast.sh` checks the text contrast of the demo after WCAG 2.1 AA in every theme, light and dark (`contrast.mjs`: every text against the ground it is painted on; `--pages`, `--themes`). Run it after a change to colours, a theme or `themes.SignalCSS`; known cases of the Tabler preview are listed in the script with their reason.
- When a change alters a component's look, check the demo page against the Tabler original this way; unit tests cannot see it.

## Rules for code

- Tabler's markup and classes stay unchanged: structure and class names follow Tabler's docs and sources (`shared/ui/*.astro`, `shared/components/**`, `docs/content/ui/**` in tabler/tabler). Nothing is invented; if Tabler has no markup for it, say so in the package comment.
- API conventions: one package per component, a `Props` struct, `Class` and `Attributes` on every component, children via `{ children... }`; components with only optional props take `...Props`.
- No inline event handlers (`onclick=`) in packages or examples; every `<script>` and `<style>` goes through `internal/csp` so it carries the nonce (`csp_test.go` enforces it).
- Texts the kit renders itself belong in `kit.Messages` (English and German), not as literals in markup.
- After changing `internal/catalog` or exported components, regenerate `ROADMAP.md` and `llms.txt` (above).

## CHANGELOG

`CHANGELOG.md` has one `## vX.Y.Z` section per release, newest first: a short summary, a line about API breaks (or "No API breaks"), then bullets of the form ``- **New, `pkg.Name`, what it is (#issue, #pr):** ...``. Other kinds in use: `Fix`, `Changed behaviour`, `Breaking`, `Breaking (look)` (Tabler markup that changed visibly). Releases are recorded in their own `CHANGELOG: vX.Y.Z (#n)` pull request, not in feature PRs; do not add a version section in a feature PR unless asked. Read the latest section first and match its style. v0.x: breaking changes are allowed between minors but must be listed.

## Pull requests

Commit titles and PR titles read `package: what changed (#issue)` (see `git log`). One topic per PR; fetch `origin` and branch from `origin/main`.

## Tests

- Do not write tests that only verify hardcoded values. Keep tests insensitive to the exact wording of strings and error messages: assert on structure, classes, attributes, status codes and error types, not on prose.
- Every test protects a specific behaviour or catches a plausible bug. Know which wrong behaviour makes it fail; if you cannot name one, the test is useless.
- Derive expected results from the intended behaviour, not by repeating the implementation. A test that recomputes the answer with the same logic passes when the logic is wrong.
- Be sensitive to broken behaviour and tolerant of refactors that keep behaviour: do not pin incidental details such as attribute order, whitespace or internal helper names.
- Delete useless tests: ones that duplicate another, assert only that code runs, or break on every harmless change.
- Component packages are tested by rendering to HTML and checking the Tabler classes and attributes that matter (see `*_test.go` next to a package); htmx components also get the contract checks `htmx.CheckRoutes` and `htmx.CheckSelectors`.
