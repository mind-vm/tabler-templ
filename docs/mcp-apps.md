# MCP Apps with tabler-templ

An [MCP App](https://modelcontextprotocol.io/docs/extensions/apps) (formerly MCP-UI) is an MCP tool that comes
with a user interface: the host (Claude, ChatGPT, VS Code, ...) shows an HTML page in a sandboxed iframe in the
conversation, next to the model's answer. The user clicks in it; the clicks call the server's tools.

tabler-templ renders such pages on the server, as every page of the kit. Package `mcpapp` has no dependency on
an MCP SDK: it gives the strings and `_meta` maps an SDK needs, the HTML document, and a small script in it
(the bridge) that speaks the protocol (JSON-RPC over `postMessage`, `mcpapp.ProtocolVersion`).
A complete server is [`examples/mcpserver`](../examples/mcpserver) (official Go SDK, stdio and streamable HTTP);
the same views run in a simulated host at `/mcpapp` of the demo (`examples/mcpapp`).

## The three pieces

A server serves a kit UI with a resource, a tool that points at it, and a tool result that carries the HTML:

```go
// resources/read "ui://orders/list": a shell; the host may cache it
html, _ := mcpapp.Page(ctx, mcpapp.Props{Title: "Orders"}, shell()) // shell holds <div { mcpapp.Result()... }>
// → {uri, mimeType: mcpapp.MIMEType, text: html, _meta: mcpapp.ResourceMeta{}.Meta()}

// tools/list: list_orders shows the resource; complete_order is only for the view's buttons
// _meta: mcpapp.ToolMeta("ui://orders/list")   and   _meta: mcpapp.AppToolMeta()

// tools/call: text for the model, HTML for the view
table, _ := mcpapp.Render(ctx, orderTable(orders))
// → {content: [{type: "text", text: summary}], _meta: mcpapp.ResultMeta(table)}
```

- The **resource** is a shell: title, a spinner in the `mcpapp.Result()` element. Hosts cache it, so the data
  comes with the tool result, not with the resource.
- The **tool** declares `_meta.ui.resourceUri` (`mcpapp.ToolMeta`). A tool only the view calls uses
  `mcpapp.AppToolMeta()` (`visibility: ["app"]`) and is hidden from the model.
- The **result** has text for the model (`content`) and the HTML for the view in `_meta` (`mcpapp.ResultMeta`,
  key `mcpapp.MetaHTML`). The bridge also reads it from `structuredContent`, for hosts that drop `_meta`.

In the sandbox there is no request to the app (no htmx), so elements say what they do:

```templ
<button class="btn" { mcpapp.Tool("complete_order", map[string]any{"id": o.ID}, mcpapp.Target("#order-"+o.ID, true))... }>Done</button>
<form { mcpapp.Tool("find_orders", nil, mcpapp.Target("#orders", false))... }>...</form>
<button class="btn" { mcpapp.Prompt("Draft a reminder for each overdue order.")... }>Draft reminders</button>
<button class="btn" { mcpapp.ModelContext("The user is looking at overdue orders")... }>Tell the model</button>
<button class="btn" { mcpapp.Fullscreen()... }>Full screen</button>
<a href="https://example.com">opens through the host</a>
```

`Tool` calls a tool (`tools/call`) on click or submit and swaps the HTML of the result into `Target` (inside, or
in place with `outer`); forms are sent by the bridge, also in a sandbox without `allow-forms`. `Prompt` writes
into the conversation (`ui/message`), `ModelContext` tells the model something without a message
(`ui/update-model-context`), `Display`/`Fullscreen` ask for a display mode (`ui/request-display-mode`; the
element is hidden when the host does not offer it), links open through the host (`ui/open-link`). Scripts in
swapped HTML do not run: `Props.Scripts` loads Tabler's script for dropdowns and modals, once, in the resource.

## The bundle and its size

Without a bundle the page links Tabler on jsDelivr and the resource's CSP declares that origin
(`mcpapp.DefaultCSP`). That is small (the resource is a few KB) but depends on the host allowing the origin, and
on the network. A self-contained resource inlines everything and declares no origin. Write the bundle with
`cmd/static` (see [Serve Tabler yourself](../README.md#serve-tabler-yourself)) and give it to the package:

```sh
go run github.com/mind-vm/tabler-templ/cmd/static -out static ./cmd/server   # Tabler, the icons the app uses, fonts
go run github.com/mind-vm/tabler-templ/cmd/vendor -out static chart          # ECharts, only for chart views
```

```go
//go:embed all:static
var embedded embed.FS

mcpapp.UseBundle(must(fs.Sub(embedded, "static"))) // for every Document; Props.Bundle sets it for one
// Props.CDN: true links Tabler on cdn.Base again even with a bundle
```

| Resource | Size |
|---|---|
| Linked on jsDelivr (no bundle) | a few KB, origin in the CSP |
| Bundle: Tabler CSS, icon subset, fonts inline | about 715 KB |
| Bundle and `Props.Charts` (ECharts inline) | about 2 MB |

The trade-off: a bundle makes the view work offline, in a strict host CSP and without trusting a CDN, and costs
one larger `resources/read` (hosts cache it). Use the CDN while developing, the bundle when you ship.
`Props.Charts` without ECharts in the bundle makes reading the resource fail, so the mistake shows at the
first call and not in the iframe.

## Host language and theme

The host tells the view its locale, theme and time zone in the handshake. The view takes the light or dark theme
(with `Props.HostStyles` also the host's colors, font and radius) and reports its height. The bridge puts the
host's context into the `_meta` of every `tools/call` (key `mcpapp.MetaHost`); the server reads it:

```go
ctx = mcpapp.Context(ctx, req.Params.Meta, locale.German, locale.English) // first = fallback
host := mcpapp.HostOf(ctx)                                                // Locale, Theme, TimeZone
```

Every component rendered with that context follows the host's language. The model's own first call carries no
host context, so the first result is in the server's language. `Props.RefreshOnLocale: "refresh_orders"` names an
app-only tool that renders the same result; the view calls it once after the handshake (and when the host
changes its language) and swaps the result in. It costs one round trip and is off by default.

## Lists

`listpage.Config{MCPTool: "list_orders"}` turns a list into MCP mode: sorting, paging, page size, search,
filters and Reset call that tool with the list state as arguments and swap the returned card;
`listpage.NewFromArgs(args, cfg, filters...)` reads the state back, `listpage.Schema` gives the tool's input
schema and `listpage.SelectedArgs` the selected rows of a bulk action. `BulkProps.Tool` sends the bulk bar's
action to a tool. Put `listpage.Scripts()` in the resource. A bulk action with `Confirm` is confirmed inline in
the bar, because the sandbox has no `window.confirm`: pressing it asks there, and only "Yes" calls the tool.

## Charts and assistant actions

`Props.Charts` loads ECharts and the script that starts the charts of package `chart`, also in swapped results
(the script of a swapped result does not run, so the resource carries it; the bridge announces swaps as
`mcp:swapped` and frees the charts of replaced content). Charts of `chart/svg` are drawn on the server and need
nothing. `assistant.ResultActions` is a row of buttons for a result block; each is a `Tool` call, a `Prompt`
(the follow-up the reader would type) or a `Context` for the model:

```go
assistant.ResultActions([]assistant.ResultAction{
	{Label: "Complete overdue", Tool: "complete_overdue", Target: "#insights", Primary: true},
	{Label: "Explain", Prompt: "Explain the overdue orders"},
})
```

The example `ui://orders/insights` (`order_insights`) shows a chart view with such actions.

## Spec features covered

Resources and tools with `_meta.ui` (`resourceUri`, `visibility`); `ui/initialize` with host context and its
changes; `tools/call` from the view; `ui/message`; `ui/open-link`; `ui/update-model-context`;
`ui/request-display-mode` (inline, fullscreen, pip) and the host's container dimensions (the root element
scrolls inside them); `_meta.ui.csp` (`CSP`: connect, resource, frame and base-URI domains);
`_meta.ui.permissions` (`ResourceMeta.Permissions`: camera, microphone, geolocation, clipboard-write).

## Security

- **Sandbox.** The host runs the view in a sandboxed iframe: no cookies, no access to the host page, no request
  to your server except through the host's `tools/call`. Treat every tool the view can call as you treat an
  HTTP endpoint: validate the arguments. `AppToolMeta` hides a tool from the model, it is not access control.
- **No nonce.** The host's sandbox adds none, so the inline styles and the bridge rely on the host's
  `'unsafe-inline'`. The page is therefore not protected by its own CSP against injected markup: keep escaping
  (templ does) and never put untrusted HTML into a result. Everything the page loads from outside must be in
  the resource's CSP; the bundle makes that list empty.
- **Permissions only as needed.** `ResourceMeta.Permissions` asks the host for browser features; ask for none
  by default, and only for the view that needs one. The host may refuse.
- **Destructive actions are confirmed inline.** Bulk actions with `Confirm` ask in the view before the tool is
  called; a tool that deletes should still check its arguments on the server.
- Scripts in swapped HTML do not run, so a result cannot start code in the view.

## What was verified, and what was not

Verified (in `go test ./...` and the tests of `examples/mcpserver`): the document, the `_meta` maps and the
bridge's attributes (`mcpapp` tests); the round trip with the official SDK client over memory and streamable
HTTP (resources, tools, a tool call, the host's language in `_meta`, view-only tools); the bundle's size and
that it declares no origin; MCP mode of lists and charts; and the bridge against the demo's host simulation
(`/mcpapp`), which plays a host's side of the protocol.

Not verified: a real host. Claude Desktop, ChatGPT, VS Code and other clients were not tried, so how a host
treats `_meta` on results, its CSP, container dimensions, display modes and permissions may differ from the
simulation and the specification. Try it:

- **Claude Desktop**: `cd examples/mcpserver && go build -o mcpserver .`, add
  `{"mcpServers": {"orders": {"command": "/path/to/mcpserver", "args": ["-static", "/path/to/bundle"]}}}` to
  `claude_desktop_config.json`, restart, and ask for the open orders.
- **ext-apps basic host**: run the server with `-http 127.0.0.1:8090` and point
  [modelcontextprotocol/ext-apps](https://github.com/modelcontextprotocol/ext-apps)'s basic host at
  `http://127.0.0.1:8090/mcp`.

See [`examples/mcpserver/README.md`](../examples/mcpserver/README.md) for running it and for the bundle.
