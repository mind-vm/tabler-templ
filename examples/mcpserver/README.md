# examples/mcpserver

A real MCP server, built on the official Go SDK
([`github.com/modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk) v1.9.0), that
serves the order list of [`examples/mcpapp`](../mcpapp) as an MCP App.

The guide to MCP Apps with tabler-templ (concepts, bundle sizes, security, what is verified) is
[docs/mcp-apps.md](../../docs/mcp-apps.md); see also the [root README](../../README.md#mcp-apps).

It is a nested module (its own `go.mod`, with `replace github.com/mind-vm/tabler-templ => ../..`), so the
SDK is not a dependency of the kit and `go test ./...` at the root does not build it.

| MCP method | What the server answers |
|---|---|
| `resources/list`, `resources/read` | `ui://orders/list` and `ui://orders/insights` (charts), MIME type `text/html;profile=mcp-app`, the page from `mcpapp.Page`, `_meta.ui.csp` |
| `tools/list` | `list_orders` with `_meta.ui.resourceUri`; `refresh_orders`, `bulk_orders`, `complete_order` with `_meta.ui.visibility: ["app"]` (only the view calls them); `order_insights` shows the chart view (`ui://orders/insights`), with the view-only `refresh_insights` and `complete_overdue` |
| `tools/call` | text for the model (the summary) and the table as HTML in `_meta` (`mcpapp.MetaHTML`); the host's language arrives in the call's `_meta` |

## How `_meta` is carried

The SDK supports `_meta` directly: `mcp.Tool`, `mcp.Resource`, `mcp.ResourceContents`, `mcp.CallToolParams`
and `mcp.CallToolResult` all embed `mcp.Meta`, a `map[string]any` that is `_meta` on the wire. So the maps
from package `mcpapp` (`ToolMeta`, `ResourceMeta.Meta`, `ResultMeta`) are assigned as they are, and the
request's `_meta` (`req.Params.Meta`) goes to `App.Call` for the host's locale and theme. The tools use the
low-level `Server.AddTool` (raw arguments, no schema inference), because the demo already declares their
schemas.

## Run

```sh
cd examples/mcpserver
go run .                       # MCP over stdio
go run . -http 0.0.0.0:8090    # streamable HTTP at http://dolphin:8090/mcp
go test ./...                  # in-memory and HTTP round trips with the SDK client
```

### Self-contained resource

Without a bundle the page links Tabler on jsDelivr and the resource declares that origin in its CSP. For a
resource that loads nothing, write the bundle with `cmd/static` and pass it:

```sh
go run ./cmd/static -out /tmp/orders-static ./examples/mcpapp   # at the repo root: the icons the app uses
cd examples/mcpserver && go run . -static /tmp/orders-static
```

The resource is then about 700 KB (Tabler's CSS inline) and its `_meta.ui` declares no origins. The chart view
(`mcpapp.Props.Charts`) also inlines ECharts, which `cmd/vendor` writes into the same folder (about 1.1 MB more,
2 MB in all); without it in the bundle reading that resource fails:

```sh
go run ./cmd/vendor -out /tmp/orders-static chart
```

(`-static` calls `mcpapp.UseBundle`. In a program of your own, embed the folder instead, see package
`mcpapp`'s `UseBundle`.)

## Connect a host (manual check, not done in CI)

These steps are the way to look at it in a real host; the automated test only covers the protocol round
trip with the SDK client.

- **Claude Desktop**: build with `go build -o mcpserver .`, then add to `claude_desktop_config.json`:
  `{"mcpServers": {"orders": {"command": "/path/to/mcpserver", "args": ["-static", "/path/to/orders-static"]}}}`.
  Restart Claude and ask for the open orders.
- **ext-apps basic-host**: clone [modelcontextprotocol/ext-apps](https://github.com/modelcontextprotocol/ext-apps),
  start `go run . -http 127.0.0.1:8090`, and point the basic host at `http://127.0.0.1:8090/mcp`
  (`SERVERS='["http://127.0.0.1:8090/mcp"]'` in its examples; see its README for the current variable).
  Choose `list_orders`; the table renders in the sandboxed iframe.
