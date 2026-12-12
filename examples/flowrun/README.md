# flowrun: a flow editor whose flows run on the server

flowrun is a small app with one page: Flowit's editor (package [`flowit`](../../flowit) of tabler-templ) in
blueprint mode, and **Flowit's Go engine** ([`github.com/mind-vm/flowit/go/engine`](https://github.com/mind-vm/flowit/blob/main/docs/go-engine.md))
on the server that runs the flow. Run, Step and Stop drive the run; the editor shows each node's state while it
runs and the output values as badges; a node that fails marks its successors skipped. The node "Times seven" is a
subflow: the server runs it as a level of its own, with the document the editor sends along.

![A finished run](docs/screenshots/flowrun-desktop.png)

**The engine belongs to the app, not to tabler-templ.** The package `flowit` only renders the editor and its JSON
options (`flowit.RunnerSSE`, `flowit.RunnerOptions`, `BlueprintData.Op`); it does not import the engine, and
neither does the root module. This example is a **nested Go module** (own `go.mod`, `replace` to the repository
root, like `examples/admin`) that requires `github.com/mind-vm/flowit/go/engine v0.3.0` itself. An app of yours
does the same: `go get github.com/mind-vm/flowit/go/engine@v0.3.0`, or runs its flows any other way that speaks
the runner's protocol.

## Run it

```sh
cd examples/flowrun
go run .                      # http://127.0.0.1:8392
go run . -slow 2s             # "Wait" takes longer: time to press Stop or Step
go run . -addr 0.0.0.0:8392   # reachable from other machines
```

The start flow is (6 + 4), waited, × 7 in the subflow "Times seven", ÷ 2: Run shows `Result: 35`. Double-click
"Times seven" (or its open button) to see the flow behind it, Value → Multiply by 7 → Product, with the state and
badges of its nodes from the last run; the breadcrumb leads back. Change Multiply's B there and run again: the
server runs the subflow as edited (B = 8 gives `Result: 40`). Set Divide's B to 0 and run again: Divide
fails with "division by zero", Result is skipped, the run ends failed. Step runs one node at a time (the badge
says paused), Run continues freely, Stop ends a run. Space on the canvas, or a pin dragged into empty space,
opens the node search; Save keeps the flow on the server (in memory, until it restarts), Reset brings the start
flow back.

## How it fits together

```
browser                                         server (this module)
<flowit-editor plugins="… runner">              app.go
  Run    ── POST /runs/ {runId, flow, …} ──▶    sse.New(engine.New(NodeTypes(…)))  under /runs/
           (flow.flows: the subflows)            Prepare: engine.TakeBundle(&req.Flow) → the run's resolver
         ◀── GET /runs/stream?runId=… (SSE) ──  one RunMessage per line: run.start, node.status, node.output, run.end
                                                  (messages of the subflow's level carry path: ["times"])
  open "Times seven" ── GET /flows/times-seven ▶ the subflow's document, for el.subflowResolver
  Step/Stop/Run (paused) ── POST /runs/{runId}/{step|stop|resume}
  Save   ── POST / (form field "flow") ──▶       flowit.ParseForm, kept in memory, 303 back to the page
```

- **Node types** (`nodes.go`): Go functions by name, `engine.NodeTypes{"add": …}`. Which one runs a node is its
  `data.op`, set in Go as `flowit.BlueprintData.Op`. Inputs arrive by handle ID: the inline value of an unconnected
  pin (`data.values`) or the value of the incoming edge; outputs go out by handle ID. `wait` listens on
  `ctx.Context()`, so Stop ends it at once.
- **The editor** (`page.templ`, `editorProps`): blueprint mode with typed pins, a palette of the node types
  (`Props.Palette`, also opened by dropping an edge end in empty space: `ReconnectPalette`) and the runner over SSE:
  `flowit.RunnerSSE("/runs/")` gives `{"transport": "sse", "startUrl": "/runs/", "url": "/runs/stream",
  "controlUrl": "/runs/{runId}/{cmd}"}`. The flow
  goes in the body of the POST, not in the URL, so its size does not matter.
- **Subflows** (`flow.go`, `app.go`): "Times seven" is a `flowit.SubflowNode` (flow ID `times-seven`); in its
  document the port nodes `subflow-input` "value" and `subflow-output` "product" (with `dataType: "number"`) become
  the node's pins. The editor has the `Subflows` plugin and `flowit.RunnerOptions{Resolve: true}`: before each run
  the runner loads every reachable subflow through `el.subflowResolver` and sends them along in the POST as
  `flow.flows` ({flowId: document}). The server turns that bundle into the run's resolver,
  `req.Resolver, err = engine.TakeBundle(&req.Flow)`, in `sse.Options.Prepare` (POST) and `Source` (a run from the
  query); the engine then runs the subflow node as a level of its own, and its messages carry `path` (`["times"]`),
  so the editor shows each level's status where it is open. So the server runs exactly what the editor shows,
  including a subflow edited in the page; it keeps no subflow of its own for runs. A run without the bundle (a
  runner without `resolve`) fails at the subflow node with `resolve: unknown flow "times-seven"`
  (`engine.WithResolver(noFlows)`); a bundle that is not a set of flows is refused with 400. `GET /flows/{id}`
  serves the documents only to the editor. Save keeps the start flow; edits of a subflow live in the page until it
  reloads. Subflow nodes are not in the palette; copy and paste one to use it twice.
- **The page script** (`runJS` in `script.go`, rendered by `plugin.Once` with the page's nonce) wires the buttons to the element's methods `run()`,
  `step()`, `stop()` and shows `flowit:runstatechange` and `flowit:runmessage`; and it sets `el.subflowResolver`
  (fetch `GET /flows/{id}`, keep edits of a subflow in the page), the one thing about subflows that is not JSON.
  The runner's back channel is JSON too. `RunnerSSE` sets `controlUrl: "/runs/{runId}/{cmd}"` (Flowit 0.5.1), so the runner
  posts stop, step and resume to the engine's route `POST /runs/{runId}/{cmd}` by itself. (With Flowit 0.5.0 this
  took a `control` function that a page script had to inject; that workaround is gone.)
- **Results per level**: the page script reads the result only from the start level (`node.output` without
  `path`); the runner's `outputs` hold only that level too. Since Flowit 0.6.1 the element also keeps the last
  run's outputs: `el.runOutputs` (start level, e.g. `el.runOutputs.result.result`) and `el.outputsAt(["times"])`
  (the subflow's level, e.g. `.multiply.out`).
- **What else the engine can do** (`go/engine` v0.3.0; this app does not use it): a node type can call
  `ctx.Warn(text)` and then ends `warning` instead of `done` (its outputs still flow on); the built-in types
  `loop.for-each` and `loop.while` (`data.op`, with exec pins `body` and `done`) repeat a chain. Upgrading from
  v0.1.0: `engine.Ctx` gained the method `Warn` (v0.2.0), which matters only to an implementation of `Ctx` of
  one's own (this app has none); v0.3.0 only adds API (`sse.Request.Resolver`, `engine.TakeBundle`).
- **Security**: a Content-Security-Policy with a nonce per response (`script-src 'nonce-…'`, `connect-src 'self'`
  for the stream and its posts), `http.CrossOriginProtection` for every POST (the form and the run routes), Tabler
  and its icons from the bundle of `examples/reference` (`reference.StaticFS`), Flowit from `flowit.Handler`:
  nothing is loaded from another origin. The SSE handler itself checks no permission; an app with users puts its
  sign-in in front of `/runs/` and can check each run in `sse.Options.Prepare`.

## Where to look

| Path | What is there |
|---|---|
| `main.go` | flags (`-addr`, `-slow`), start and shutdown |
| `app.go` | `New`, the routes, the run server under `/runs/` with the subflows of each run, `GET /flows/{id}`, save and reset, the policy |
| `nodes.go` | the engine node types: number, add, multiply, divide, wait, result |
| `flow.go` | the pin types, the palette, the start flow (built with `flowit.BlueprintNode` and `flowit.SubflowNode`) and the subflow "Times seven" |
| `page.templ` | the page in `blocks/shell`, the editor's props, the run buttons |
| `script.go` | the page script: buttons, state and result, `el.subflowResolver` |
| `app_test.go` | the start flow through the run routes with its subflow (and an edited one, and none), the failing divide, `GET /flows/{id}`, the page (nonce on every script, the runner options), save and load, the run routes |
| `../../scripts/flowrun.sh` | the browser check (below) |

## Checks

```sh
# repository root
go tool templ generate && git diff --exit-code -- '*_templ.go'
# examples/flowrun
go vet ./... && go test ./...
scripts/flowrun.sh             # browser check from the root; Node and Chromium (CHROMIUM=/path)
```

`scripts/flowrun.sh` starts the app and runs `scripts/screenshots/flowrun.mjs` under the app's own policy: a run
ends with every node done and `Result: 35`; the subflow goes along with the run as `flow.flows`, opened it shows
its nodes done with Multiply's badge, and edited in the page it runs as edited (`Result: 40`); Stop ends a run while Wait works, Step runs one node per step and Run
continues, a divisor of 0 fails the run, a saved flow comes back from the server and runs with its new value, 390 px
wide nothing scrolls sideways; no browser error, no policy violation, nothing from outside. It writes the pictures
in `docs/screenshots/`. Run `go tool templ generate` at the repository root, not here (the generated files name
their source relative to the root). CI vets and tests the module; the browser check runs locally.

| | |
|---|---|
| Inside the subflow after a run | ![](docs/screenshots/flowrun-subflow-desktop.png) |
| A divisor of 0 | ![](docs/screenshots/flowrun-error-desktop.png) |
| Phone | ![](docs/screenshots/flowrun-phone.png) |
