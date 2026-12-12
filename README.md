<!-- For agents: read llms.txt for tabler-templ's APIs and app conventions. -->
# tabler-templ

**[Tabler](https://tabler.io) for Go and [templ](https://templ.guide).** Server-rendered components, composed
blocks and whole pages with Tabler's own classes and markup, so an admin or back-office app in Go gets the
Tabler look without a frontend toolchain.

> Formerly `github.com/mind-vm/tablerkit`. The repository was renamed; the module path is now
> `github.com/mind-vm/tabler-templ` from v0.8.0 on. Replace the import path in your code and `go.mod`
> (GitHub redirects the old repository, but Go modules need the new path).

![The demo index: every page of the Tabler preview](docs/screenshots/index.png)

## Why

There are good component libraries for templ, modelled after [shadcn/ui](https://ui.shadcn.com) and built
on Tailwind ([shadcn-templ](https://github.com/axadrn/shadcn-templ) and others). There was none for Tabler.
tabler-templ differs from them in three ways:

- **No Node, no Tailwind, no build step.** Go, templ and Tabler's ready-made CSS and JS (from a CDN or
  embedded in your binary). One binary.
- **Whole pages, not only building blocks.** The goal is all of Tabler: every component of the Tabler docs,
  every composed part of the Tabler preview (sign-in cards, modals, navbars …) as a block, and every page of
  the [preview](https://preview.tabler.io) rebuilt in Go.
- **Tabler's markup, unchanged.** Classes and structure follow the Tabler docs and its Astro sources, so the
  Tabler docs (and the agents that read them) apply as they are.

The API follows shadcn-templ: one package per component, a `Props` struct, `Class` and `Attributes` on every
component, children via `{ children... }`. Except for the sidebar and the detail dialogs the module has no
JavaScript of its own: components emit Tabler's classes and `data-bs-*` attributes, and Tabler's bundled
script does the rest (modals, dropdowns, dismissible alerts).

## Status

v0.x: the API may still change between minor versions until v1; breaking changes are listed in
[CHANGELOG.md](CHANGELOG.md). Since v0.9.0 the module covers Tabler 1.7:
- every component of the Tabler docs is a package;
- the composed parts of the preview are blocks;
- 146 of 158 preview pages (Tabler 1.8.1) are rebuilt in the demo and checked against the original by screenshot.

[ROADMAP.md](ROADMAP.md) is the checklist with the status of each. The rest of the module:
- the plugins as packages;
- ready-made themes;
- a starter kit (`cmd/new`);
- a script for Tabler updates.

```sh
go get github.com/mind-vm/tabler-templ@latest
```

## Demo

`cmd/demo` rebuilds the Tabler preview page by page with this module. Its index lists all 158 preview pages;
rebuilt ones are linked, open ones grey.

```sh
go run ./cmd/demo -addr localhost:8080
```

| Buttons | Avatars |
|---|---|
| ![Buttons](docs/screenshots/buttons.png) | ![Avatars](docs/screenshots/avatars.png) |
| **Sign in** | **Onboarding** |
| ![Sign in](docs/screenshots/sign-in.png) | ![Onboarding](docs/screenshots/onboarding.png) |
| **Settings** | **Invoice** |
| ![Settings](docs/screenshots/settings.png) | ![Invoice](docs/screenshots/invoice.png) |
| **Profile** | **Pricing table** |
| ![Profile](docs/screenshots/profile.png) | ![Pricing table](docs/screenshots/pricing-table.png) |
| **CRM dashboard** | **Crypto dashboard** |
| ![CRM dashboard](docs/screenshots/dashboard-crm.png) | ![Crypto dashboard](docs/screenshots/dashboard-crypto.png) |
| **Charts** | **Widgets** |
| ![Charts](docs/screenshots/charts-advanced.png) | ![Widgets](docs/screenshots/widgets.png) |
| **Tasks** | **Mail** |
| ![Tasks](docs/screenshots/tasks.png) | ![Mail](docs/screenshots/email-inbox.png) |
| **Dashboard (vertical layout)** | **Tables** |
| ![Dashboard in the vertical layout](docs/screenshots/layout-vertical.png) | ![Tables](docs/screenshots/tables.png) |

**CRUD demo (`/crud`).** `examples/crud` is a small contacts app built from co-located HTMX components, the
pattern package `htmx` is made for. Each component is one package with its contract (routes, ids, events),
handlers, markup and tests; `crud.go` only composes them:

| Package | Shows |
|---|---|
| `contacttable` | search, filter, sort links in the header and pages in the URL (`blocks/listpage`), boosted with htmx, the address follows |
| `contactform` | create and edit in a dialog; 422 with errors at the fields; 409 when someone else saved first; a page and Post/Redirect/Get without JavaScript |
| `contactrow` | the status cell edited in place (only the cell is swapped) |
| `contactdelete` | deleting after a question, with Undo in the toast |
| `contactcount` | a count shown twice on the page, refreshed by the other components' events |
| `contactdetail` | the contact's page in `blocks/split`, the activity loaded lazily |

The components share only two small packages: `events` (the event names they fire and listen to, so no
component imports another to learn them) and `uierr` (how the domain's errors read, as `htmx.Is` rules).
The routes carry the `/crud` prefix of the demo; to mount the components elsewhere, change it in their
`routes.go`. The tests check every component's handlers and contract (`htmx.CheckRoutes`), that the page has no
duplicate id and no target pointing nowhere (`htmx.CheckSelectors`), and that no template holds a URL as a
string literal.

**Kontor (`examples/admin`).** A back office on SQLite, built from the blocks of this module and the largest example
here: staff sign in with a role (admin, staff, viewer), a dashboard with figures and SVG charts, an order list with
search, filters, sorting and bulk changes, an order page with status changes and a history, products with forms
and validation, customers with their order history, German and English, a strict Content-Security-Policy and
everything served from the app itself. It is a nested Go module (clone the repository to run it); the README
of the example has the demo accounts, the flags and the map of the code: [examples/admin](examples/admin).

![Kontor dashboard](examples/admin/docs/screenshots/dashboard-desktop.png)

**flowrun (`examples/flowrun`).** A flow editor whose flows run on the server: `flowit.Editor` in blueprint mode
with the runner over SSE, and Flowit's Go engine (`github.com/mind-vm/flowit/go/engine`) behind `/runs/`. Run, Step
and Stop, the state of each node while it runs, a subflow that the server runs as a level of its own, a failing
node, save and load. A nested Go module: the engine is a
dependency of the example, not of tabler-templ. See [examples/flowrun](examples/flowrun).

**MCP App demo (`/mcpapp`).** `examples/mcpapp` is an order list as an [MCP App](https://modelcontextprotocol.io/docs/extensions/apps)
(formerly MCP-UI): a tool of an MCP server returns tabler-templ HTML, and the host (Claude, ChatGPT, VS Code …)
shows it beside the conversation. The page plays the host, loads the resource into a sandboxed iframe with its CSP
and logs the protocol. See [MCP Apps](#mcp-apps).

`scripts/screenshots.sh` takes the screenshots listed in `docs/screenshots/pages.txt` (`--all`: every rebuilt
page) with Playwright (the only place that
uses Node; set `CHROMIUM` to use an installed Chromium). `scripts/screenshots/compare.mjs` puts a rebuilt page
next to the Tabler original to check it by eye.

## Checks before every PR

GitHub Actions builds, vets, checks the generated templ files and runs `go test -short ./...` (a few seconds).
`-short` skips the slow `examples/reference` suite (~16 s); the full suite runs locally before each PR:

```sh
go tool templ generate
git diff --exit-code -- '*_templ.go'   # generated files are committed and up to date
go vet ./...
go test ./...
```

## Start a new app

```sh
go run github.com/mind-vm/tabler-templ/cmd/new@latest -module example.com/acme -name Acme acme
cd acme && go run .
```

`cmd/new` creates a running app: Tabler's page frame with menu, user menu and theme toggle, sign-in, a
dashboard with metric cards and charts, and a list of projects with search, filter and pages, a create page
and a detail page whose edit dialog reopens with the errors after a failed save. Only the standard library
besides tabler-templ and templ; the account comes from the environment and the data lives in memory, both
marked as the places to replace. It runs `go get`, `go tool templ generate` and `go mod tidy` for you
(`-no-setup` skips that; `-replace <dir>` uses a local tabler-templ checkout). `-theme rose` picks one of the
ready-made themes; `-self-host` serves Tabler, its icons, ECharts and the fonts from the app (package `static`, `go tool static`) instead of jsDelivr.

![The dashboard of a new app](docs/screenshots/new-app.png)

## Use

```go
import (
	"github.com/mind-vm/tabler-templ/button"
	"github.com/mind-vm/tabler-templ/card"
	"github.com/mind-vm/tabler-templ/modal"
)

templ Customer(c Customer) {
	@card.Card(card.Props{Section: true}) {
		@card.Header() {
			@card.Title() { Customer }
			@card.Actions() {
				@button.Button(button.Props{Size: button.SizeSmall, Icon: "ti-pencil", Type: "button",
					Attributes: modal.Trigger("edit-customer")}) { Edit }
			}
		}
		@card.Body() { { c.Name } }
	}
	@modal.Modal(modal.Props{ID: "edit-customer", Title: "Customer", Centered: true, Fade: true}) {
		…form…
	}
}
```

The page must load Tabler's CSS and JS (`@tabler/core`) and, for icons, the Tabler icons webfont plus `icon.Styles()`
(the blocks' pages include it). `assets.Head()` and `assets.Scripts()` load them from jsDelivr in the versions
the module is built against (with flags, payments, vendors and ECharts as options); or serve them yourself
([Serve Tabler yourself](#serve-tabler-yourself)).
jsDelivr sends them minified, compressed and cached for a year. The pages themselves are your server's:
wrap the handler in `compress.Handler` to gzip them (templ pages shrink to a sixth or less), unless a proxy
in front compresses already.

## Components

| Package | Components |
|---|---|
| `button` | `Button` (`<button>` or `<a>` with `Href`), colors, outline, ghost, pill, square, sizes up to xl, icon at start or end, icon-only, action, block, loading, animated icons, floating; `List`, `Actions`, `Group` (button groups), `Check` (radio or checkbox as a button); `Classes(p)` |
| `card` | `Card` (sizes, link with hover effect, borderless, dashed, transparent, stacked, active, inactive, status line, gradients, rotation), `Header` (light), `Title`, `Subtitle`, `Actions`, `Dropdown`, `Body` (scrollable), `Footer` (transparent), `Stamp`, `Progress`, `Image` (top, bottom, start, end, full), `Overlay`, `Cover`, `Button`, `Meta`, `Code` |
| `modal` | `Modal` (sizes sm/lg/xl/full-width/fullscreen, centered, scrollable, blur, status line, without header, several `Body` sections, `<form>` as content, shown inline), `Title`, `Trigger(id)`, `Dismiss()`; `Dialog` (native `<dialog>` as a card) with `DialogOpen` and `DialogScript` |
| `command` | `Palette` (⌘K / Ctrl+K command palette in a native `<dialog>`: static `Group`s and `Item`s filtered in the browser, links, forms or htmx buttons, shortcuts, recent items, an htmx `Source` asked 150 ms after the last key, ARIA combobox and listbox, a full-screen sheet on phones), `Results` (what a `Source` answers), `Trigger` (a button like a search field), `Open(id)`, `Shortcuts` (help dialog, ⌘/) with `ShortcutsOf`; see [Command palette](#command-palette) |
| `form` | `Field` (label, required, description, help popover, hint, error, valid feedback), `Input` (sizes, rounded, flush, plaintext, color, datalist, validation incl. lite), `Select` (groups, multiple, sizes), `Combobox` (searchable picker with `ComboboxGroup` and `ComboboxOption`: icon, description, badges, disabled with reason; hidden input, `<select>` without JavaScript, compact variant, a sheet on phones), `Textarea` (autosize), `Check` (checkbox, radio, switch, large, inline, on/off labels), `Group`/`Addon`/`AddonLink` (input groups), `InputIcon`, `PasswordToggle` + `PasswordToggleScript`, `SelectGroup`/`SelectItem` (pills, boxes), `ImageCheck`, `ColorCheck`, `Floating`, `Fieldset`, `Range`, `NumberInput`, `OTP`, `Strength`, `Footer`, `Text` |
| `table` | `Table` (card, vcenter, nowrap, striped, hover, borderless, center, small, selectable, mobile layout, responsive wrapper), `SortHeader`, `SelectCheck`, `Empty` row; `Classes(p)` |
| `pagination` | `Pagination` with first/last/neighbour pages, arrows or text labels, first/last links, named previous/next pages; `Numbers(page, pages)` |
| `alert` | `Alert` (variant with its default icon, heading and description, important, minor, dismissible), `Action`, `Link`, `List` |
| `badge` | `Badge` (color, light, outline, sizes, pill, icons, icon-only, dot, notification, blink), `List` |
| `dropdown` | `Dropdown` (direction), `Toggle` (any `button.Props`), `ToggleAttributes`, `Menu` (end, arrow, dark, card, scrollable), `Item` (link or button, icon, active, disabled), `Text`, `Check` (checkbox, radio, switch), `Header`, `Divider`, `Columns`/`Column`, `Submenu` |
| `nav` | `Nav` (tabs, pills, underline, bordered, vertical, fill, justified, sizes, in a card header, overflow into a "More" menu), `Item` (link or tab for a `Pane`, icon, active, disabled), `Dropdown`, `Content`, `Pane`; `Segmented`/`Segment` (segmented control as tabs or radio buttons) |
| `breadcrumb` | `Breadcrumb` (separators, muted, icon crumbs) |
| `offcanvas` | `Offcanvas` (placement, responsive, floating, narrow, title/header, footer, scroll, backdrop), `Trigger(id)`, `Dismiss()` |
| `toast` | `Toast` (header with avatar, title and time, colors, autohide, urgent), `Container` (screen position), `Trigger(id)`, `Dismiss()` |
| `tooltip` | `Attrs(title, placement)`, `HTML(…)`: attributes for any element |
| `popover` | `Attrs(Props)`: title, content, placement, trigger, container, HTML |
| `avatar` | `Avatar` (photo, initials, icon, link, sizes xxs–2xl, shapes, color, status, brand, cover), `List` (stacked, sizes), `Upload` |
| `flag` | `Flag("de")` with sizes (needs Tabler's `tabler-flags.css`) |
| `listgroup` | `List` (sizes, flush, hoverable, selectable, transparent, horizontal, numbered, `<ul>`, `<nav>`, in a card), `Item` (div, link, button, label or li; media, title, description, meta and actions slots; active, disabled, colors), `Header`, `Nested` with `CollapseToggle` and `ToggleIcon`, `SelectCheck` |
| `progress` | `Progress` (value, color, sizes, shown value, indeterminate, striped, animated), `Multi`, `Stacked`, `Background`, `Description`, `Steps` |
| `steps` | `Steps(Props, []Step)`: titles, numbers (counter), descriptions (vertical), colors, tooltips, or dots with read-out labels |
| `status` | `Status` (color, dot, animated, lite), `Dot`, `Indicator` |
| `timeline` | `Timeline` (simple), `Event` (icon or avatar marker, color, time, title) |
| `datagrid` | `Grid` (horizontal, columns, item and title width, gap, as `<dl>`), `Item` |
| `empty` | `Empty` (icon, illustration or big header text, title, subtitle, action) |
| `ribbon` | `Ribbon` (top, bottom, start, end, bookmark, color, text or icon) |
| `tracking` | `Tracking(Props, []Block)`: colored blocks with tooltips, squares |
| `divider` | `Text`: rule with a label ("or"), start/end, colors |
| `iconlist` | `List` (inline, marker color, size, row gap), `Item` (icon, color) |
| `accordion` | `Accordion(Props, []Item)`: chevron or plus toggle, icons, flush, inverted, tabs, several open |
| `carousel` | `Carousel(Props, []Slide)`: captions, controls, line/dot/thumbnail/vertical indicators, fade, interval |
| `theme`, `themes` | Tabler's theme settings as typed values (`theme.Settings`: accent color, base, font, radius); `theme.Cookie` shares the color mode between apps; 13 ready-made themes (`themes.Rose` …) with `Apply`, `Head`, `Section` for the settings panel, and your own via `themes.Theme` |
| `vectormap` | Tabler's vector map: `Map` (world and other maps, values, selected regions, markers, lines, legend, zoom), `Library` |
| `chart` | Apache ECharts the Tabler way: `Chart` (line, area, bar, pie, donut, radial bar, radar, polar area, heatmap, treemap, timeline, box plot, bubble, scatter, candlestick; sparkline, stacked, horizontal bars, funnel, two y-axes, a value unit (`Unit`), German or other number formats (`Format`), annotations, brush, synced groups, legend toggles; options built in Go, any ECharts option on top), `Radial` (one percentage), `Library`, `Toggle` |
| `chart/svg` | Simple charts drawn as SVG on the server, without a chart library or JavaScript: `Chart` (bar vertical, horizontal or stacked, line straight, smooth or stepped, area, mixed columns and lines, pie, donut, radial bar and gauge; axes, grid, legend, value labels, target lines, tooltips as `<title>`, a hidden data table), `FromChart` (from `chart.Props`), `Number`/`German`/`English` (number formats), `Supported`; see [SVG charts](#svg-charts-without-javascript) |
| `chat` | `Chat`, `Message` (author, time, avatar, own messages), `Bubble`, `Typing`, `ScrollAnchor` (stick-to-bottom and a "Scroll to latest" button) |
| `hovergallery` | `Gallery(Props, []Image)`: indicators, aspect ratio |
| `imagelabel` | `Labeled`, `Label` (corner, text or icon) |
| `legend` | `Legend` (value, unit, large, color, link or toggle button, off), `List` (vertical, divided), `Dot` |
| `mention` | `Mention` (person, app or color, count) |
| `mockup` | `Browser` (address bar, secure, small) |
| `placeholder` | `Placeholder` (width, sizes, color), `Glow`, `Wave` |
| `pricing` | `Pricing`, `Card` (price, features, featured, label, button) |
| `shape` | `Shape(icon)` with sizes and colors |
| `shimmer` | `Shimmer`: text shimmer with loader, live region |
| `signal` | `Signal`: stepped bars with value, max, color |
| `sparkline` | `Sparkline`: line, bar, tristate or circle chart drawn by Tabler's script (fill, spot, range, threshold, label) |
| `spinner` | `Spinner` (border or grow, color, small), `Dots` |
| `switchicon` | `SwitchIcon`: icon toggle with transitions, filled active icon, loading, action button |
| `tag` | `Tag` (flag, icon, avatar, status or legend dot, check box, badge, removable), `List` |
| `typography` | `Subheader`, `Keys` (keyboard shortcut) |
| `trending` | `Trending`: change with arrow and color |
| `clipboard` | `Button`: copy a target's or a fixed text with Tabler's script (feedback, delay, icon-only, link style) |
| `colorswatch` | `Swatch` (color with name and value), `Gradient` (`bg-gradient-*` with direction) |
| `pattern` | `Pattern`: Tabler's background patterns (type, color, size, opacity) |
| `payment` | `Payment(code)`: the 169 payment provider logos (needs `tabler-payments.css`) |
| `prose` | `Prose` (rich text), `HTML` (checked HTML, e.g. rendered Markdown), `Callout` |
| `htmx` | htmx for interactive components with their own endpoints: `Library` (head), `SSE` (head, after `Library`: htmx's server-sent events extension `htmx-ext-sse`, vendor group `htmx-sse`; `<div hx-ext="sse" sse-connect="/events" sse-swap="message">` swaps the data of each `message` event into the element, `sse-swap="name"` takes a named event), `Setup` (once per page: toast container, a dialog, a question dialog for `hx-confirm` and `hx-prompt`, 422 and `Error` responses swapped in, eval off, offline toast, Tabler after swaps), `DialogHeader` (title and a close button), `DialogBody`, `DialogFooter` (`Cancel: true` adds a Cancel button that closes the dialog) and `DialogClose` for the fragment swapped into the dialog; `Route` (an endpoint defined once: `Pattern` for the mux, `URL` for the markup), `ID`, `Target`, `Vals`, `Query`, `On` (hx-trigger for events from the body); `Respond` (headers before the body, `Vary: HX-Request`, `Status`, `Trigger`, `Retarget`, `Reswap`, `PushURL`, `OOB`, `Toast`, `CloseDialog`, `FullPage`, `Frame.Page` for requests without htmx; render errors are logged), `Error` with the real status (`Fail`, rules from domain errors with `Is`; `ErrorLog` takes the logger for the errors it logs, nil logs nothing), `Redirect` (local paths only, `LocalPath`; `RedirectExternal`), `Vary`; `CheckRoutes` and `CheckSelectors` (contract tests: routes registered; ids unique, every `#id` of `hx-target`, `hx-include`, `hx-indicator`, `hx-disabled-elt`, `hx-swap-oob` on the page) |
| `markdown` | `Markdown(src)`: GitHub-flavoured Markdown (tables, task lists, autolinks) in a `Prose`, `HTML(src)`; raw HTML and `javascript:` links are dropped, so it is safe for user or model text (goldmark). `Strict(src)` / `StrictHTML(src)` also turn links into their text and images into their alt text, so nothing leads to another site or loads a file from outside |
| `social` | `Social`: brand icons of the socials stylesheet (sizes, grey) |
| `sidebar` | `Sidebar` (fixed left, collapsible to icons, a sheet on small screens), `Header`, `Brand`, `Switcher` (workspace or team with a dropdown, in place of the brand), `Content`, `Group` (optionally `Collapsible`), `Item` (icon, active, count badge: red, or neutral or primary with `CountVariant`), `Separator`, `Footer`, `User` (dropdown), `Trigger` (menu and collapse buttons for the page header), `Styles`, `Script`, `Collapsed(r)` |
| `icon` | `Icon("ti-…")` with Tabler's `.icon` sizing, sizes, color, inline, filled icons (`Filled` or a `-filled` name, from the filled webfont) – full class name, so icon-font subsetters can find it in the source; `Styles()` sizes webfont icons where Tabler's CSS only sizes SVG (avatars, stamps, empty states) |
| `kit` | `Classes`, `If`, `Attrs`, `Default`, `Messages` |

Everything else in Tabler is listed in [ROADMAP.md](ROADMAP.md).

### Command palette

`command.Palette` is one keyboard entry point for the pages, actions and records of an app. Put it once in the layout
(the demo's `/command` page shows it all):

```go
@command.Trigger(command.TriggerProps{})           // in sidebar.Top: looks like a search field, shows Ctrl K / ⌘K
@command.Palette(command.Props{
	Groups: []command.Group{
		{Label: "Pages", Items: []command.Item{{Text: "Dashboard", Icon: "ti-home", Href: "/"}}},
		{Label: "Actions", Items: []command.Item{
			{Text: "New chat", Icon: "ti-plus", Href: "/chats/new", Shortcut: "mod+shift+o"},
			{Text: "Sign out", Action: "/logout", Values: map[string]string{"csrf": token}},
		}},
	},
	Source:    "/search", // records while typing
	RecentKey: "user-42", // the "Recent" list lives in localStorage: name the user on a shared computer
})
@command.Shortcuts(command.ShortcutsProps{Groups: []command.ShortcutGroup{command.ShortcutsOf("Actions", groups...)}})
```

The handler of `Source` gets the query as `?q=` (`SourceParam`) and renders `command.Results(command.Group{Label:
"Chats", Items: items})`; an empty answer clears the list. htmx sends the request 150 ms after the last key and drops an
earlier one; `SourceOnOpen` also asks with an empty query for suggestions. Without htmx on the page the static items
still work. Static items are filtered by every word of the query in the text, hint and keywords, ignoring case and
accents. An item is a link (`Href`, boosted pages keep their partial navigation), a form (`Action`, sent with POST), or a
`<button>` that takes htmx `Attributes`. A `Shortcut` ("mod" is ⌘ on a Mac, Ctrl elsewhere; it needs mod, ctrl or alt)
is shown at the right and pressed anywhere on the page it activates the item. The field keeps the focus and the arrow
keys, Home and End move `aria-activedescendant`; Enter opens (Ctrl or ⌘ with Enter: in a new tab), Esc closes, and the
number of results is announced. The texts are `kit.Messages.Command` (English, German).

### Plugins

Each plugin package loads its library from jsDelivr in the version Tabler 1.8 uses (`Library()`, in the
head before Tabler's CSS and script) and starts itself with a small script rendered once per page, again
after htmx swaps.

| Package | |
|---|---|
| `datepicker` | `Input` (plain, with icon, inline; single, multiple, range; min/max, months), `Attrs` for any trigger (Tabler's Datepicker on Vanilla Calendar Pro) |
| `selectbox` | `Select` (search, multiple, groups, create, indicators such as flags or avatars), `Attrs` to enhance a `form.Select` (Tom Select) |
| `inputmask` | `Input`, `Attrs(mask)` for any input (IMask) |
| `rangeslider` | `Slider` (one or two handles, steps, hidden inputs) (noUiSlider) |
| `wysiwyg` | `Editor` (toolbar, height, dark mode) (HugeRTE) |
| `dropzone` | `Dropzone` (upload area with title and text) |
| `colorpicker` | `Input` (formats, alpha, Tabler's colors as swatches) (Coloris) |
| `signature` | `Pad` (value as PNG data URL in a hidden field, clear button) (Signature Pad) |
| `rating` | `Rating` (stars or other icons, colors, sizes, labels) (star-rating.js) |
| `calendar` | `Calendar` (views, events with colors) (FullCalendar) |
| `datatable` | `Table` with search, sort buttons and pages (List.js) |
| `sortable` | `Attrs` to make lists, rows, grids and boards sortable (Tabler's Sortable) |
| `tour` | `Tour` (steps on elements), `StartAttrs` (Driver.js) |
| `confetti` | `Attrs` for a button, `Burst` on render (Tabler's own) |
| `motion` | `Attrs` to fade, slide or pop elements in (on load, htmx swap or scroll) and out (htmx), `Counter`; Motion without React |
| `sound` | Interface sounds by Web Audio: `Attrs` (on click), `Play` (in a swapped fragment), `HX-Trigger` events, `Toggle` |
| `mapview` | `Map` (MapLibre via Tabler's map script: style, dark style, globe, route, GeoJSON, bubbles, clusters, arcs), `Marker` (dot, circle, pin, pulse, draggable, popup), `Popup`, `FlyTo` |
| `lightbox` | `Link` around a thumbnail, galleries (fslightbox) |
| `player` | `Player` for YouTube, Vimeo or a file (Plyr) |
| `flowit` | `Editor` for nodes and graphs, with a blueprint mode of typed pins (Flowit web component, embedded, no CDN); `Library`, `Handler`, `ParseForm` |

### Flowit: nodes and blueprints

`flowit` draws a node and graph editor (workflows, pipelines, visual programming) with [Flowit](https://github.com/mind-vm/flowit), a small
web component without dependencies (MIT). Unlike the other plugin packages it has no CDN: Flowit is not on npm, so the files of its
release are embedded in the program (core, stylesheet, one file per plugin and the bundle of all, about 560 KB, only in apps that
import `flowit`) and served from your own origin. `Library` loads the core (about 90 KB); each editor fetches the plugin files it
names. A strict policy needs nothing but `'self'` and the nonce, and every script and the stylesheet carry an `integrity` attribute.

```go
mux.Handle("GET "+flowit.Prefix, flowit.Handler()) // /static/flowit/v<hash>/flowit.css, cached for a year
```

```templ
<head> … @flowit.Library() </head>
<form method="post" action="/flows">
	@flowit.Editor(flowit.Props{Name: "flow", Doc: doc, Plugins: flowit.Standard, SnapGrid: 20, FitView: true, Height: "480px"})
	<button class="btn btn-primary">Save</button>
</form>
```

```go
doc, err := flowit.ParseForm(r, "flow") // JSON in the form field, parsed and checked (errors.Is: ErrEmpty, ErrVersion, ErrInvalid)
```

`Doc`, `Node`, `Edge` are the document (`Props.Raw` takes a stored one as it is), `Plugins` switch on controls, minimap, undo, clipboard
and more (auto layout, run status, levels of detail, right-angled edges with `Routing` and `DefaultEdgeType: flowit.EdgeOrthogonal`,
SVG/PNG with `Export`), and with `Blueprint: true` and `PinTypes` nodes get typed pins (`BlueprintNode`, `BlueprintData`) and with
`Palette` a node search. A selected edge has grips at both ends to move it to other handles (`Edge.Reconnectable`,
`Props.ReconnectToEmpty`). `Subflows` (nested documents, `SubflowNode`) and `Runner` (runs the flow) take their loader or engine
from a short page script; the package renders the tokens and their JSON options (`RunnerOptions`, `RunnerSSE` for a
server that runs flows over SSE, as in [examples/flowrun](examples/flowrun); `RunnerOptions.Resolve` with `Subflows` runs subflow
nodes in the engine). Light and dark theme and
theme packs apply by themselves, and the editor speaks English or German after `<html lang>`. The height is an attribute, never `style=`.
`scripts/flowit-update.sh <tag>` moves the embedded files to another Flowit release. Demo: `/flowit`.

![Flowit workflow editor](docs/screenshots/flowit-desktop.png)

## Blocks

Components are small and know nothing about the app. Blocks are bigger pieces built from them, the
way [shadcn/ui](https://ui.shadcn.com/blocks) separates the two: a whole page frame or a whole list
page, so a new app starts with the parts every app needs. Like components they are packages with
props; what differs per app goes into slots (`templ.Component` props) or the children.

| Package | Block |
|---|---|
| `blocks/shell` | `Page`: the HTML document with sidebar, sticky header (sidebar buttons, breadcrumbs, actions), page header (heading, extra, subtitle, actions, `Tabs`), flash message and content (`SetFlash` before a redirect, `TakeFlash` on the next page: a one-time message in a cookie); `Compact` tightens the spacing for pages dense with data; `Header`, `Breadcrumbs`, `PageHeader`, `Styles` for own frames |
| `blocks/listpage` | `New(r, Config, filters…)` reads search, filters and page from the URL; `Paginate` cuts out a page (25 rows); `Card` = `Search` (search field, filter selects, Reset) + children + `Footer` ("1–25 of 80" and page numbers). Sorting: `Config.Columns`/`DefaultSort` give `?sort=name` or `?sort=-name`; `SortLink`, `SizeLink`, `ResetLink` and `Link` keep the sort and every other query parameter; `OrderSQL` (only from your own allow-list map), `SortValue` (the `?sort=` value, e.g. for sqlc, see "Lists from a database") and `SortRows` apply it. `Table(l, TableProps{Rows: Rows(items, f)})` renders the header from `Config.Columns` (sortable headers are links with `aria-sort`, `Num` right-aligned with tabular digits, `Hide` per breakpoint), `data-label` on every cell for `Mobile` cards, a caption, an empty row with Reset,, a "Sort by" select for phones, and (with `Config.PageSizes`) a "Rows per page" select that works as a GET form and submits on change; `TableProps{Sticky: true}` (opt-in) scrolls the table in a box of its own with the header kept at its top, from the `Mobile` breakpoint up, `StickyHeight` "sm" or "lg" sizes the box. Selection: `TableProps.BulkForm` adds a checkbox column (rows need `Row.ID`, `Row.Label`) tied to the `BulkBar(l, BulkProps{ID, Action}){ BulkAction… }` form by the `form` attribute, so rows may hold forms of their own; select-all, "2 of 25 selected" and Clear apply to the current page only, a destructive `BulkAction{Confirm}` asks first, and it works without JavaScript; the handler calls `Selected(r)` and `Return(w, r, fallback)` (local paths only). htmx (opt-in): `Config{HTMX: true}` swaps only the card (id `Config.ID`, default `list`) for the list's own sort, page, size and search links and forms, pushes the URL, dims the rows with a progress bar and sets `aria-busy`, and moves focus back to the sorted header, the search field or the table; `l.Partial(r)` tells the handler to answer with the card alone (`htmx.Respond`), and without htmx everything stays plain links and forms. `Live` searches while typing, `Lazy` with `Loading(l, props, n)` fetches the card after the page is shown, and the bulk form posts with htmx. Row links are not boosted. `Config.Attributes` go on the card (e.g. `hx-trigger="sse:notes"`) and win over its htmx attributes, but never over its id (`Config.ID`); `class` is added |
| `blocks/detail` | `Section` (card with title, extra and at most one action), `Actions`, `EditButton`, `Fields`/`Field`; `Dialog` (a section's edit dialog: context line, error, `Section` hint, `Large` for lists) and `Script(ScriptConfig)`: hidden fields in its forms, footer with Cancel, focus, reopening with error and values after a failed save, reopening a large dialog after saving a row, values from the opening button; `window.kitDialog.open/matchForm`. `TypedConfirm` (a typed confirmation before an action that cannot be undone: the dialog's submit buttons stay disabled until the word matches) with `TypedMatches` and `TypedError` for the server |
| `blocks/create` | `Form` (post form of a create page) and `Footer` (hint, Cancel back to the list, primary Create button): creating is a page of its own, not a dialog |
| `blocks/history` | `Timeline([]Entry)`: when, who, what and the changed fields, newest first; the app phrases the text |
| `blocks/signin` | `Page` (centered sign-in page without sidebar: brand, heading, intro, flash, footer), `Password` (user name and password with the browser's autocomplete names, error, "stay signed in", hidden fields) and `Picker` (accounts to choose, e.g. for demos; `Hidden` fields in every row, e.g. a CSRF token); `Theme`, `Appearance` and `HTMLAttributes` (`themes.Theme.ApplySignin`) as on the other pages; credentials and sessions stay in the app |
| `blocks/layout` | Tabler's page frame: `Page` (`BodyClass`, `BodyAttributes` on `<body>` e.g. `hx-ext="sse"`; sidebar and/or navbar, page header, footer; layout variants vertical, combined, fluid, boxed, sticky, floating, dark or primary navigation, folded sidebar, floating offcanvas, RTL, theme `Appearance` as props), `ThemeSettings` (Tabler's theme panel), `Navbar` (condensed, dark, transparent), `Sidebar` (end, transparent, folded), `Menu` from `[]Entry` (sections, dropdowns with columns and submenus, badges, active state), `Brand`, `FoldToggle`, `ThemeToggle`, `NavDropdown`, `Notifications`, `Apps`, `UserMenu`, `SidebarUser`, `Search`, `PageHeader`, `Footer` |
| `blocks/errorpage` | `Page` (404, 500, maintenance: illustration or code, title, text, button home), `LoaderPage` |
| `blocks/modals` | Ready-made dialogs: `Status` (success, danger …), `Confirm`, `ConfirmDelete` (items, check box before deleting), `ChangePassword` (strength, match check) |
| `blocks/auth` | Tabler's sign-in and account pages: `Page` (centered, optional illustration `Aside`), `CoverPage` (form beside a cover image), `OnboardingPage` (top bar with progress); `SignInForm`, `SignInCard` (other providers), `SignUpCard` (password strength, terms), `ForgotPasswordCard`, `LockCard`, `VerifyCard` (OTP code), `FormCard` (own fields), `Card`, `Message`, `Note`, `Logo`. All texts are props (Tabler's English by default). Every card has `Class`, `Attributes` (outer element) and `FormAttributes` (the `<form>`; passed `action`, `method` win); `SignUpCard`, `SignInForm` and `ForgotPasswordCard` show `Errors` (by field name, like `form.Field`) and keep `Values` (never the password) |
| `blocks/settings` | `Frame` (settings card with navigation groups), `Content`, `Section`, `Footer` |
| `blocks/plans` | `Plan` (plan card with features), `Quote` (custom offer), `Featured` (plan on a gradient) |
| `blocks/pricing` | `Table`: plan comparison with groups of features |
| `blocks/invoice` | `Invoice` (from, to, lines, totals, note), `PrintButton` |
| `blocks/billing` | `Card`, `Plan` (usage), `Invoices`, `Methods`, `Cancel`, `CheckoutPage`, `CardForm` |
| `blocks/metric` | Dashboard cards: `Card` (label, time `Range`, value, trend, note, chart, progress), `Overview` (total with a multi-series chart and legend), `ChartCard` (titled chart, side `Values`), `Small` (icon or avatar with a number), `Tile` (CRM stat), `IconCard` (stat with icon, count-up), `Gauge`, `Ticker` |
| `blocks/game` | Gamification (see [Gamification](#gamification)): `Level`, `LevelBadge`, `AvatarRing`, `Leaderboard`, `Streak`, `Achievements`, `Quests`, `Reward`, `Celebrate` |
| `blocks/dashboard` | Cards of Tabler's dashboard: `Welcome`, `Usage` (storage), `ChartTable` with `Goal` and `Commits`, `Banner`, `Visits` (pages with sparklines), `Bars` (traffic by source), `Tasks`, `Checklist`, `Leaderboard`, `Sponsor` |
| `blocks/crm` | `Deals`, `Funnel` (pipeline), `Activity`, `Risks` (churn) |
| `blocks/crypto` | `Markets` (coin table), `Orders` (order book), `OrderForm` (buy/sell), `ChartCard` with a time-frame `Switch` |
| `blocks/split` | Back-office panes: `Split` (a list beside its detail, an inspector on the right; each pane scrolls on its own and fills the window; on small screens list or detail with a back link), `ListItem` (title, time, text, badge, unread), `AsideToggle`; demo at `/enterprise` |
| `blocks/actionbar` | `Bar`: a form's buttons in a bar that sticks to the bottom of the window, says "Unsaved changes" once a field changed and, with `Guard`, asks before leaving the page |
| `blocks/assistant` | An AI assistant's conversation, rendered on the server and streamed as fragments: `Conversation` (intro with example prompts, composer, the client script; fields beyond message, sessionId and model go into the run POST through `Extra`, CSS selectors of forms, fields or data-* elements read at send time, or an `assistant:send` listener extending `event.detail.body`), `Turn` (slots for steps, questions, blocks, answer, status), `Step` (a folded script or tool call with its result), `Ask`/`Answered` (text, confirm, choice or a form of questions), `BlockView` (markdown, table, chart, stats; a block sent again under its id replaces the earlier one), `Answer` (Markdown), `Failure`, `Usage`; `Thinking`, `ToolChips`, `Cite`/`Sources`, `FollowUps`; more block types (code, context, screen, tasks, insights); interactive blocks as Go state + method + htmx component: `RecommendationCard`, `ApprovalCard`, `DiffCard`, `TaskListCard`; `Open` starts the event stream, `Fragment` renders without page-wide scripts. The payloads follow thinking-core's `ext.BlocksPack`; demo at `/assistant` and `/assistant/parts`. **Acting on the page:** `Catalog` (the app's allowlist of actions: open a page, fill in a form, point at an element; refuses unknown actions, foreign pages, invalid IDs (an ID is 1 to 64 letters, digits, `-` and `_`; no `/`, `.` or spaces), sensitive fields and values such as IBAN and e-mail), `Stream.Action` (card plus event), `ActionScript` (runs actions on the page, also after going to another page; never submits), `ActionCard`/`ActionRefused`, `AnswerStrict` (no links or images); `Copilot`/`CopilotButton` (the conversation as a panel beside the app, open from page to page) and `Transcript` (the server keeps the conversation and draws it again on the next page). Demo app at `/copilot` (`examples/copilot`) |
| `blocks/activity` | `Feed` (avatar, text, time, unread), `Card` (scrolling activity card) |
| `blocks/uptime` | Monitor page: `Header`, `SystemStatus` (services with history), `Incidents`, `Availability` |
| `blocks/tasks` | `Board` (kanban columns of task `Card`s: status, image, people, due date, subtasks, comments), `Table` (tasks with priority) |
| `blocks/projects` | Project cards: `Progress`, `Summary`, `Kanban` |
| `blocks/messenger` | Chat app: `App` (contacts, search, conversation, `Composer`), `Contacts`, `SearchField` |
| `blocks/mail` | Mail app: `Inbox` (folders as offcanvas on small screens), `Folders` (labels, storage), `List`, `Pager`, `Compose` dialog, `ComposeButton` |
| `blocks/music` | `Tracks` (track list with like and menu), `Info` |
| `blocks/wizard` | `Step`: a wizard step with media, progress and actions around its fields |
| `blocks/maps` | Map cards: `StoreLocator` (list with search driving the markers), `Delivery` (route and order status), `LiveUsers`, `Homes` (price markers), `AddressPicker` (draggable pin fills a field), `ServerStatus`, `UsersByCountry` |
| `blocks/marketing` | Marketing pages: `Page`, `Navbar`, `Footer`, `Legal`; heroes (`Hero` with `Browser`/`Screenshot`, `SideHero`, `CoverHero` with `SearchForm`, `Typed`); sections (`Section` with wave or arc dividers, `SectionHeader`, `Logos`, `Features`, `FeatureList`, `Split`, `CTA`, `Counters`, `Subscribe`, `Testimonials`, `FAQGrid`, `FAQList`, `Banner`, `CheckList`, `Price`, `PropertyCard`); landing sections (`Announcement` pill for a hero, `FeatureCards`, `Bento`, `Steps`, `CTABox`, `Plans` with a monthly/yearly switch in pure CSS, `Team`, `Quote`, `Integrations`, `Contact`); demo at `/landing`, `/landing/saas`, `/landing/app` |
| `blocks/legal` | `Card` and `Page` around prose (license, terms), `LicenseSummary` |
| `blocks/faq` | `FAQ`: sections of questions in accordions |
| `blocks/profile` | `Header` (avatar, name, bio, facts, actions), `Info` |
| `blocks/users` | `Card`: a person with avatar, detail, badge and actions |
| `blocks/gallery` | `Photo` (photo card with author, views, likes), `Tile` |
| `blocks/search` | `Filters`, `Categories`, `Choices`, `Range`, `Select`, `Buttons`: a filter sidebar |
| `blocks/jobs` | `Job`: job offer card |
| `blocks/logs` | `Section`, `Code`, `Text`, `Pairs`: a log view |
| `blocks/cookie` | `Banner`: cookie consent at the bottom |
| `blocks/cards` | `UsersList`, `People`, `TopUsers`, `Invite`, `CreditCard`, `Photo`, `SideImage`, `Placeholder`, `BottomTabs` |
| `blocks/tables` | `Ranking` (progress background rows), `Invoices`, `RowActions`, `Advanced` (search, sort, select, paging with List.js) |
| `blocks/landing` | `Page` (public start page without sidebar: top bar with brand, anchor links and actions, footer slot), `Hero` (title, lead, actions, optional visual), `Section` (full-width band with heading, `Muted` to set it apart), `Features` (icon, title, text in a grid), `Steps` (numbered), `CallToAction`, `Footer` (text and links); no script |
| `blocks/tabscard` | `Card(Props, []Tab)`: the tabbed card of the preview, and `Tabs` (card-tabs: each panel a card of its own) (tabs in the header, one panel each; icons, end tab, disabled, fill, reverse, fade, a dropdown tab) |
| `blocks/stats` | `Row([]Stat)` and `Tile`: key figures in a strip (label with optional marker, value, small extra, link to act on it) |

```go
func customers(w http.ResponseWriter, r *http.Request) {
	l := listpage.New(r, listpage.Config{Placeholder: "Name, city …"})
	rows := listpage.Paginate(l, allCustomers(), func(c Customer) bool { return listpage.Contains(l.Query, c.Name, c.City) })
	customersPage(r, l, rows).Render(r.Context(), w)
}

templ customersPage(r *http.Request, l *listpage.List, rows []Customer) {
	@shell.Page(shell.Props{Title: "Customers", AppName: "Acme", Head: head(), Scripts: scripts(),
		Sidebar: nav(r), Collapsed: sidebar.Collapsed(r), Breadcrumbs: []shell.Crumb{{Text: "Customers"}}}) {
		@listpage.Card(l) {
			@table.Table() { … rows … }
		}
	}
}
```

`shell.Page` renders the kit's CSS before `Head`, so the app's theme overrides it, and the sidebar
script after `Scripts`. Texts come from `kit.Messages` (Search, Reset, "of", Breadcrumbs, Edit, Cancel, Create, NoEntries, SignIn, Username, Password …).

The content is `<main id="kit-content" tabindex="-1">` (the target of the skip link and of `shell.Boost`) and the
page heading is the page's one `<h1 class="page-title">`. An app page without a page header, such as a chat, a mail
view or an editor, sets `NoPageHeader` and `FullHeight`:

```go
shell.Props{Title: "Chat", NoPageHeader: true, FullHeight: true,
	HeaderTitle:   renameTitle(chat), // phrasing content, the shell wraps it in the <h1>
	HeaderActions: shareButton(chat)}
```

`NoPageHeader` leaves out `.page-header` (the title goes into the sticky header as `HeaderTitle`, after the
breadcrumbs; without it the heading stays as a visually hidden `<h1>`), `FullHeight` makes the page `100dvh` high:
`.page-body` takes the space below the header, so the app can pin a composer to the bottom and scroll a list above
it. The page stays within the viewport however long the content is, so the app puts the list directly in the
content (`<div class="kit-shell-scroll">`, which is `flex:1 1 auto;min-height:0;overflow:auto`) and the composer after it: the list scrolls,
the window does not.

A chat in that area follows its newest content with `chat.ScrollAnchor`, which wraps the messages inside the scroll area
(the composer stays outside, after it):

```go
<div class="kit-shell-scroll">
	@chat.ScrollAnchor(chat.ScrollAnchorProps{}) {
		@chat.Chat() { /* the messages */ }
	}
</div>
<form class="py-2">/* the composer */</form>
```

The anchor starts at the bottom and follows content that is appended or grows (an htmx swap, an SSE append, a streamed
answer; a `ResizeObserver` watches it) only while the reader is within 80 px of the end. Scrolled up, the reader is left
alone and a floating button "Scroll to latest" (`Messages.ScrollToLatest`) shows, with a dot while more content keeps
arriving; Tab reaches it, Enter or a click scrolls to the end (smoothly, instantly with `prefers-reduced-motion`) and the
anchor follows again. The scroll container is the nearest ancestor that scrolls (`kit-shell-scroll`, a `scrollable` card
body, an offcanvas body), or the window with `Window: true` (a plain page: then `Inset: "#composer"` names a bar that sticks
to the bottom, so the button floats above it). `KeepPosition: true` skips the scroll to the end at load, for a
conversation on a page with other content above it. `overflow-anchor` is off while the anchor follows, so the browser's own
scroll anchoring does not move the content a second time. An app's own script scrolls to the end by dispatching
`kit:scroll-latest` (`chat.ScrollLatestEvent`, `detail: {smooth: true}` optional) on the anchor or an element inside it.
`blocks/assistant` and `blocks/messenger` use it.

### Partial navigation (opt-in)

Partial navigation is opt-in: wrap the app's handler with `shell.Boost(h)`. Then `shell.Page` boosts the links and
forms inside `#kit-page` (`.page`, which always carries that id), answers an htmx request with `HX-Target: kit-page`
with the title and the region alone (`shell.Partial(r)` tells a handler), and sends `Vary: HX-Request, HX-Target,
HX-History-Restore-Request` and, for htmx requests answered with 400 or more, `HX-Push-Url: false`. The page needs
htmx (`htmx.Library`, `htmx.Setup`); without it the links are plain links. The client loads the whole URL when the
frame around the region differs (`data-kit-frame`: Head, Scripts and `<html>` attributes) or the page sets
`Props.FullLoad`; `Props.Panel` renders inside the region so a side panel follows the page. An element of the app
with its own `hx-get` keeps its own target (the shell sets no `hx-target` on the region). Without `Boost` the page is as before.

A page swap also tidies up and announces itself: open Tabler modals, tooltips, popovers and offcanvas of the old page are
disposed (no backdrop, no `modal-open` left behind) and the shared htmx dialog closes; after the swap the page scrolls to
the top or to the URL's `#anchor`, `#kit-content` takes the focus (unless the page reopened a dialog, e.g. after a 422), and
a visually hidden live region (`#kit-announcer`, text `Messages.PageLoaded`: "Page loaded: …" / "Seite geladen: …")
announces the new title; a thin bar at the top (`#kit-page.kit-navigating`, static under `prefers-reduced-motion`) shows
while the request runs. A boosted GET answered with 4xx/5xx loads the URL as a whole page, so the app's error page shows
with its real status; a boosted POST with 422 is swapped like a page and not pushed; any other error on a POST stays the
error toast. `htmx.Redirect` answers a shell navigation (`HX-Target: kit-page`) with a plain 303 instead of `HX-Redirect`.

**Switching it on** takes three things, and an app that does none of them behaves as before:

```go
http.ListenAndServe(addr, shell.Boost(mux)) // 1. one line: the middleware (inside the one that sets the nonce)

templ head() {
	@static.Head(files)   // 2. htmx in the head of every page (the page's own copy, not only pages with a list) …
	@htmx.Library()
}

templ scripts() {
	@static.Scripts(files)
	@htmx.Setup()         // … and its client after Tabler's script on every page
}
```

and, if the page has a side panel, `Props.Panel: sidepanel.Aside(panel)` instead of rendering the panel in `Scripts`,
so it is part of the region and follows the page (its `sidepanel.Script()` stays in `Scripts`). `examples/reference`
shows both ways: its switch „Navigation: ganze Seite / Teilseite“ in the sidebar's foot (or `?navigation=teil` and
`?navigation=ganz`, kept in a cookie) is off by default and, when on, wraps the app in `shell.Boost`, loads htmx and
`htmx.Setup` on every page and moves the panel into `Props.Panel`; `scripts/screenshots/navigation.mjs` runs the same
pages with the switch on and off.

**Rules for an app's own scripts and markup.** Only `#kit-page` is swapped; `<head>`, the scripts after the page and
`<html>` stay, and the client loads the page whole when they differ.

- A script that binds to elements inside the region (the sidebar, the header, the content) must be set up again after a
  swap. Write it like the kit's plugins: `plugin`-style, once-per-element setup on page load and after each htmx swap
  (`htmx.onLoad`, or an `htmx:afterSwap` listener that looks below the swapped root and skips what carries a ready
  mark), with listeners on `document` or `window` added once per document, and delegated (`document.addEventListener(
  "change", e => e.target.closest("[data-x]")…)`), so an element the swap replaced still works. A listener bound once
  to an element of the old page is gone with it. Do not read the state once from the element at load; ask the DOM when
  the event happens.
- A script in the swapped content runs only with the nonce the server set for that response (see "Content-Security-Policy");
  a script in `Head` or after the region does not run again. Put what must run once per document in `Scripts`.
- An element with its own `hx-get`/`hx-post` sets its own `hx-target` (and `hx-swap`) to its fragment. The region sets
  none, but an inherited `hx-target` or `hx-boost` on an element above would reach it; `hx-boost="false"` on a link or
  form opts that one out and loads it whole (downloads, `target=_blank` links, logout through a different frame).
- A page that cannot be swapped in (its scripts or head differ, it needs a fresh document, e.g. WebCrypto) sets
  `Props.FullLoad`; the client then loads it whole when it is navigated to.
- Handlers: `shell.Partial(r)` tells a navigation request (to skip work the partial does not show);
  `htmx.RegionTarget` (= `shell.RegionID`, "kit-page") is the `HX-Target` of one, for apps that answer by themselves.
  A redirect in a handler stays `htmx.Redirect`, which sends 303 for a navigation request and `HX-Redirect` otherwise.
- The theme, language or anything else the head depends on changes the frame: the next navigation loads whole once and
  the pages after it are partial again (the reference does that after a theme change, which links the new theme's fonts).

**Behaviour change for every app using `htmx.Setup`, with or without `Boost`:** the history cache is off, so Back and
Forward to a page htmx pushed load that URL as a whole page (one full load, fresh data and nonce); going forward by a link stays partial with `Boost`.

**Texts and style hooks.** The announcement is `kit.Messages.PageLoaded` ("Page loaded: …" / "Seite geladen: …"; override it
like any message, see "Texts and languages"). The classes `kit-navigating` (on `#kit-page` while a request runs, a bar
at the top; restyle `#kit-page.kit-navigating::before`) and `kit-announcer` (the visually hidden live region
`#kit-announcer`) are the hooks.

**CSP.** Nothing changes in the policy: scripts keep running only with the response's nonce (`htmx.Setup` carries the
response's nonce over to the page's, never htmx's `inlineScriptNonce`), no `'unsafe-eval'`, no inline handlers. The
browser's own `fetch` and `history` need `connect-src 'self'`.

The detail script is the kit's second script (after the sidebar's). The server and the script exchange
the dialog's state after a failed save: `detail.StateScript` renders it as data, `<script type="application/json"
data-kit-dialog-state>{"id": …, "error": …, "values": {field: [values]}}</script>` (not executed, so it needs no nonce
and works in content swapped in by htmx; a page that sets the global `kitDialogState` itself still works), and the forms carry hidden fields with the dialog's
ID and the page to return to. `ScriptConfig` renames all of them for apps that already have their own.

The scripts of `detail`, `rowedit`, `upload`, `blocks/sidepanel` and `sidebar` can be rendered again inside content
that htmx swaps in (partial navigation): their listeners on `document` are added once per page (`window.kitInit`),
and what binds to elements (dialogs, drop zones, the panel) is set up once per element (`data-kit-ready`) on page
load and after each swap. Further scripts follow in later releases.

### Lists for real data

`blocks/listpage` is one table for data that lives on the server: search, filters, sorting, paging, selection with
bulk actions, empty states and phones. Everything is server-driven, the state is in the URL and it works without
JavaScript; htmx only makes it quicker. For a small table that is already on the page (a few dozen rows, sorted and
searched in the browser) use `datatable` (List.js) instead. The reference app shows both paths: `/reference/kunden`
(sorting, htmx) and `/reference/anfragen` (selection, a bulk action, no JavaScript needed), and `examples/crud` the
sort links inside a component of its own.

```go
var columns = []listpage.Column{
	{Key: "name", Label: "Name", Sort: true},
	{Key: "city", Label: "City", Sort: true, Hide: "md"},
	{Key: "revenue", Label: "Revenue", Sort: true, DescFirst: true, Num: true},
}

// The allow-list: the only place where a key from the URL is looked up.
var order = map[string]func(a, b Customer) int{
	"name":    func(a, b Customer) int { return strings.Compare(a.Name, b.Name) },
	"city":    func(a, b Customer) int { return strings.Compare(a.City, b.City) },
	"revenue": func(a, b Customer) int { return cmp.Compare(a.Revenue, b.Revenue) },
}

func customers(w http.ResponseWriter, r *http.Request) {
	l := listpage.New(r, listpage.Config{ID: "customers", Columns: columns, DefaultSort: "name", PageSizes: []int{25, 50, 100}, HTMX: true})
	rows := listpage.Paginate(l, listpage.SortRows(l, allCustomers(), order), func(c Customer) bool { return listpage.Contains(l.Query, c.Name, c.City) })
	customersPage(l, rows).Render(r.Context(), w)
}

templ customersPage(l *listpage.List, rows []Customer) {
	@listpage.Card(l) {
		@listpage.Table(l, listpage.TableProps{
			Props:   table.Props{Card: true, VCenter: true, Mobile: "md"},
			Caption: "Customers",
			Sticky:  true,
			Rows: listpage.Rows(rows, func(c Customer) listpage.Row {
				return listpage.Row{Cells: []templ.Component{nameCell(c), cityCell(c), revenueCell(c)}}
			}),
		})
	}
}
```

- **State in the URL.** `?q=…&filter=…&sort=-revenue&size=50&page=2`. `l.Link(page)`, `SortLink(key)`, `SizeLink(n)` and
  `ResetLink()` keep every other parameter (a `theme`, an app's `tab`); a new sort, size or filter goes back to page 1,
  and the default sort is left out of the links.
- **Sorting with an allow-list.** A sort key from the URL is never SQL. Unknown keys and columns without `Sort` are
  ignored and show the default order. For rows in memory `SortRows` takes a map from key to comparison; for SQL
  `l.OrderSQL(map[string]string{"name": "c.name", …}, "c.id")` returns the `ORDER BY` expression from your map only,
  and `l.Window()` / `l.SetTotal(n)` page in SQL. A sortable header is a link with `aria-sort` on the sorted column;
  `DescFirst` starts amounts and dates descending. Sorting is an addition: keep the order that puts what needs action
  first as `DefaultSort` (or as the base order of your rows).
- **Selection and bulk actions.** `TableProps.BulkForm` adds a checkbox column (a row without `Row.ID` has none) and
  `BulkBar(l, BulkProps{ID, Action}){ BulkAction… }` renders the form the boxes belong to, so rows may hold forms of
  their own. The handler reads `listpage.Selected(r)`, acts and answers `listpage.Return(w, r, fallback)`, a redirect
  to the list the visitor came from, with its sort and page (local paths only). Without JavaScript you tick rows and
  press an action; the script adds select-all, "2 of 25 selected" and Clear selection, and a `BulkAction{Confirm}`
  asks first. Selection covers the current page only. On phones the header is hidden, so the bar holds its own
  "select all on this page" box there (`BulkProps.Mobile` names the breakpoint, "md" by default).
- **htmx (opt-in).** `Config{HTMX: true}` swaps only the card for the list's own links and forms, pushes the URL,
  dims the rows with a progress bar and sets `aria-busy`. Load htmx yourself (`htmx.Library()`); without it everything
  is a plain link or GET form. `l.Partial(r)` lets a handler answer with the card alone; a handler that always renders
  the page works too. `Live` searches while typing, `Lazy` with `Loading` fetches the card after the page.
- **Sticky header, page size.** `TableProps{Sticky: true}` scrolls the table in a box of its own with the header kept
  at its top (opt-in, `StickyHeight` "sm" or "lg"); `Config.PageSizes` adds a "Rows per page" select.
- **Phones.** With `Mobile: "md"` the table becomes cards below 768 px, every cell with its column as `data-label`;
  a "Sort by" select above the cards takes the place of the header links.
- **Texts.** Everything the list says (Sort by, sorted ascending, Select all rows on this page, "2 of 25 selected",
  Rows per page, Loading …, empty states) comes from `kit.Messages` and the request's locale, so `locale.With(ctx,
  locale.German)` makes the whole list German, plural forms and number formats included.

#### Lists from a database

`l.Window()` gives `OFFSET` and `LIMIT`, `l.Patterns()` the search words as `LIKE` patterns, `l.Value(name)` a
filter and `l.SetTotal(n)` the count. The sort needs the one decision SQL cannot take from the URL: which column.
The URL only ever contributes a key, and the key is looked up in a list you wrote.

- **sqlc.** sqlc compiles static SQL and cannot take a dynamic `ORDER BY`, so put the allow-list into the query and
  pass the sort key as a parameter. `l.SortValue()` is the `?sort=` value, `"name"` or `"-name"` (`""` for none), and
  it is only ever the key of a column listed in `Config.Columns` with `Sort: true`, so an unknown key from the URL
  arrives as `''` and matches no `CASE` branch. Add the `id` last so that pages are stable:

  ```sql
  -- name: ListCustomers :many
  SELECT c.*, count(*) OVER () AS total FROM customers c
  WHERE NOT EXISTS (SELECT 1 FROM unnest(@patterns::text[]) AS p WHERE lower(c.name || ' ' || c.city) NOT LIKE p)
    AND (@status::text = '' OR c.status = @status)
  ORDER BY
    CASE WHEN @sort::text = 'name'     THEN c.name    END ASC,
    CASE WHEN @sort::text = '-name'    THEN c.name    END DESC,
    CASE WHEN @sort::text = 'revenue'  THEN c.revenue END ASC,
    CASE WHEN @sort::text = '-revenue' THEN c.revenue END DESC,
    c.id
  LIMIT @lim OFFSET @off;
  ```

  ```go
  off, lim := l.Window()
  rows, err := q.ListCustomers(ctx, db.ListCustomersParams{
  	Patterns: l.Patterns(), Status: l.Value("status"), Sort: l.SortValue(), Lim: int32(lim), Off: int32(off),
  })
  ```

  Keep the keys in the query and in `Config.Columns` in step; a column that is in `Columns` but not in the query just
  sorts nothing. The search expects the column folded like the words (`listpage.FoldSQL("c.name || ' ' || c.city")`
  gives the expression; sqlc does not call Go, so paste it into the query, or `lower()` as above for plain ASCII). Do not wrap the database handle (a `DBTX`) to rewrite the generated SQL: the query above is the
  recommended path.
- **pgx, `database/sql` or any raw SQL.** Build the `ORDER BY` from your own map: `l.OrderSQL(map[string]string{"name":
  "c.name", "revenue": "c.revenue"}, "c.id")` returns `c.name DESC, c.id`, from the map only (see above). It is
  a string for you to put in the query text; never one from the request.
- **A page past the end.** With `count(*) OVER ()` the total is a column of the rows, so a page beyond the last
  returns no rows and no total: `SetTotal(0)` then shows page 1 of an empty list, and returns false. What the
  kit does: reports false and shows page 1 of an empty list; it cannot know the last page. What the app does:
  count in a query of its own (`SELECT count(*) …` with the same `WHERE`) before the page query, so that
  `SetTotal` clamps the page to the last one, or fetch again with `l.Window()` (now page 1) when `SetTotal`
  returns false, as in the comment of `Window`. In memory (`Paginate`) a page past the end shows the last page.
- **Reload a list on a server event, keeping the URL.** Load the SSE extension (`htmx.SSE()` after `htmx.Library()`
  in the head), connect once for the page (`layout.Page{BodyAttributes: templ.Attributes{"hx-ext": "sse",
  "sse-connect": "/events"}}`) and let the card ask for itself when the server sends the event `notes`, with its own
  URL (`l.Link(l.Page)` is the current path with search, filters, sort, size and page, and with the page
  corrected after `Paginate` or `SetTotal`). The answer is the card (`l.Partial(r)`), swapped in without pushing
  the address:

  ```go
  l := listpage.New(r, listpage.Config{ID: "notes", HTMX: true, Columns: columns})
  rows := listpage.Paginate(l, notes, keep) // or SetTotal: the page must be known before the next line
  l.Attributes = templ.Attributes{
  	"hx-trigger": "sse:notes", "hx-get": l.Link(l.Page), "hx-push-url": "false",
  	"hx-target": "#notes", "hx-select": "#notes", "hx-swap": "outerHTML",
  }
  ```

  The server sends `event: notes` with any data on `/events`. The attributes are rendered with the card, so
  after the list's own htmx navigation (which swaps the card and pushes the address) the next refresh uses the new
  state. Elements inside the rows that make their own htmx
  requests inherit `hx-target` and `hx-select` from the card, so give them their own.

### A section with its own navigation

An area like "Settings" or "Master data" with its own menu needs no block: render the sidebar with a
back link and the area's group while one of its pages is open.

```go
templ nav(current string) {
	@sidebar.Sidebar(sidebar.Props{ID: "sidebar"}) {
		@sidebar.Content() {
			if inSettings(current) {
				@sidebar.Group(sidebar.GroupProps{}) {
					@sidebar.Item(sidebar.ItemProps{Href: "/", Icon: "ti-arrow-left", Label: "Back"})
				}
				@sidebar.Group(sidebar.GroupProps{Label: "Settings"}) {
					@sidebar.Item(sidebar.ItemProps{Href: "/settings/users", Icon: "ti-users", Label: "Users", Active: current == "users"})
				}
			} else {
				@sidebar.Group(sidebar.GroupProps{Label: "Work"}) { … }
				@sidebar.Group(sidebar.GroupProps{End: true}) {
					@sidebar.Item(sidebar.ItemProps{Href: "/settings/users", Icon: "ti-settings", Label: "Settings", Trailing: "ti-chevron-right"})
				}
			}
		}
	}
}
```

### Sidebar

Tabler has no sidebar that collapses to icons, so `sidebar` is the one package with CSS and script of its
own: render `@sidebar.Styles()` in `<head>` and `@sidebar.Script()` after Tabler's script. On large screens
the sidebar is fixed on the left and the `Trigger` collapses it to icons (items show their label as a
tooltip then); the script remembers the choice in the cookie `kit_sidebar`, and `sidebar.Collapsed(r)`
reads it so the server renders the same state. On small screens the sidebar is Tabler's offcanvas
(`offcanvas-lg`), opened by the menu button of the `Trigger`. Theme it with the CSS variables listed in
`sidebar/sidebar.go` (`--kit-sidebar-width`, `--kit-sidebar-bg`, …). The page's `.page-wrapper` must be the
sidebar's next sibling:

```go
templ Layout(r *http.Request) {
	<div class="page">
		@sidebar.Sidebar(sidebar.Props{ID: "sidebar", Collapsed: sidebar.Collapsed(r)}) {
			@sidebar.Header() {
				@sidebar.Brand(sidebar.BrandProps{Href: "/", Title: "Acme"})
			}
			@sidebar.Content() {
				@sidebar.Group(sidebar.GroupProps{Label: "Work"}) {
					@sidebar.Item(sidebar.ItemProps{Href: "/customers", Icon: "ti-building", Label: "Customers", Active: true})
				}
			}
			@sidebar.Footer() {
				@sidebar.User(sidebar.UserProps{Initials: "AA", Name: "Ann Example"}) {
					<a class="dropdown-item" href="/logout">Log out</a>
				}
			}
		}
		<div class="page-wrapper">
			<header>@sidebar.Trigger(sidebar.TriggerProps{Target: "sidebar", Collapsed: sidebar.Collapsed(r)})</header>
			…
		</div>
	</div>
}
```

A long list (the conversations of a chat app) wants the header, a primary button and the footer to stay where they
are and only the list to scroll: put a `sidebar.Top` (fixed; "New chat", a search trigger) after the `Header` and a
`sidebar.Scroll` in place of `Content` (the same `<nav>`, so `shell.Boost` keeps its scroll position across swaps, and the
current item, `aria-current="page"`, is scrolled into view on load and after an htmx swap). `ItemProps.Actions` adds a
`⋯` button with a dropdown (the entries are `dropdown.Item`s): a tab stop of its own after the link, shown on hover and
focus and always on touch screens, hidden when collapsed; Esc closes the menu and focus returns to the button
(`ActionsLabel` names it, default "More actions: <Label>"). `GroupProps.Remember` keeps the state of a `Collapsible`
group in the cookie `kit_sidebar_groups`: pass `sidebar.Groups(r)` as `Props.Groups`, and the remembered state wins over `Open`.

```go
@sidebar.Sidebar(sidebar.Props{ID: "sidebar", Collapsed: sidebar.Collapsed(r), Groups: sidebar.Groups(r)}) {
	@sidebar.Header() { @sidebar.Brand(sidebar.BrandProps{Href: "/", Title: "Chat"}) }
	@sidebar.Top() {
		<a class="btn btn-primary w-100" href="/new">@icon.Icon("ti-plus")<span class="kit-sidebar-text">New chat</span></a>
	}
	@sidebar.Scroll(sidebar.SectionProps{Attributes: templ.Attributes{"aria-label": "Chats"}}) {
		@sidebar.Group(sidebar.GroupProps{Label: "Today", Collapsible: true, Open: true, Remember: true}) {
			@sidebar.Item(sidebar.ItemProps{Href: "/c/1", Label: "Trip plan", Active: true, Actions: chatMenu(1)})
		}
	}
	@sidebar.Footer() { … }
}
```

## Conventions

- Every component takes `Class` (appended) and `Attributes` (spread last; an attribute you pass wins over a
  default, e.g. `title`, `id`, `type`).
- Components with only optional props take `...Props`, so `@card.Body()` works; components with a required
  prop (`modal.Modal`, `pagination.Pagination`, form controls) take `Props`.
- templ keeps one space where the source has a line break between text and an element or `if` (HTML
  whitespace normalisation; there is no `{{- -}}`-style trim, see a-h/templ#1205). Where that matters
  (punctuation), put the punctuation right after the element on the same line, build the sentence in
  Go, or write an intended space as `{ " " }`.
- Generated `*_templ.go` files are committed, so the module works with a plain `go get`.

## Content-Security-Policy

Every `<script>` and `<style>` the packages render carries templ's nonce, set with `templ.WithNonce` (e.g. in
a middleware that also sends the header). Without a nonce they render as before. The packages use no inline
event handlers (`onclick=` …), so scripts need no `'unsafe-inline'`. Apps should not either: a question before a
form is sent is `data-kit-confirm="…"` on the form or button (`rowedit.Script`), not `onsubmit="return confirm(…)"`,
which the policy blocks and htmx's `hx-boost` passes over; a typed confirmation is `detail.TypedConfirm`.
With `htmx.Setup` on the page, `hx-confirm` and `hx-prompt` are asked in the kit's dialog (`#htmx-confirm`, a `<dialog>`,
so it also works inside an open modal) instead of the browser's `confirm()` and `prompt()`: the texts come from
`kit.Messages` (`ConfirmTitle`, `Confirm`, `Cancel`, `TypeToConfirm`), Esc and Cancel drop the request, the focus goes
into the dialog and back, and it works with `shell.Boost`. Per element (or an ancestor):
`data-kit-confirm-variant="danger"` (a Tabler color for the button, default primary), `data-kit-confirm-title`,
`data-kit-confirm-label`, and with `hx-prompt` `data-kit-confirm-match="acme"`: the button stays disabled until that
text is typed ("type the name to confirm"). The answer of a prompt is sent as `HX-Prompt`, as before. Without
`Setup` (or a browser without `<dialog>`), htmx's native dialogs stay. Plain forms keep `data-kit-confirm`.
`csp_test.go` fails on an inline handler in the packages and examples.

```go
nonce := newNonce() // random, new per response
w.Header().Set("Content-Security-Policy", "script-src 'nonce-"+nonce+"' https://cdn.jsdelivr.net; "+
	"style-src 'self' https://cdn.jsdelivr.net https://fonts.googleapis.com 'unsafe-inline'")
next.ServeHTTP(w, r.WithContext(templ.WithNonce(r.Context(), nonce)))
```

The reference app (`examples/reference`) sends such a policy with a new nonce per request and serves everything
itself, so it has no external origin at all (`reference.Policy`); `scripts/reference.sh` fails on any violation.

`htmx.Setup` and the policy: a script in swapped content carries the nonce of the response that delivered it, which
the page's policy does not allow. `Setup` reads the nonce from the response's own `Content-Security-Policy` header
(`script-src 'nonce-…'`) and replaces exactly that nonce with the page's, so only scripts the server nonced for that
response run; markup injected without it stays blocked (htmx's `inlineScriptNonce` is not used, it would nonce
everything). No header or no nonce: nothing changes. `Setup` also turns the history cache off
(`historyCacheSize = 0`, `refreshOnHistoryMiss = true`): Back and Forward to a page htmx pushed reload that URL as a
whole page, with a fresh nonce and fresh data, and no page HTML sits in `sessionStorage`.

Styles still need `'unsafe-inline'`: some components and blocks set `style=` attributes (widths, colors,
images), and Tabler's and ECharts' scripts add styles at run time. (With a nonce in `style-src`, browsers
ignore `'unsafe-inline'`, so leave the nonce out of `style-src` for now.) `csp_test.go` checks that every
script and style of the packages goes through `internal/csp`. With `static.WithKitCSS()` the kit's own CSS
comes from a file instead (see "Serve Tabler yourself").

## Theming

The kit never hardcodes colors, radii or fonts. All appearance comes from Tabler's CSS:

1. **Tabler's themes.** Accent color, gray base, font and corner radius, as in Tabler 1.7's theme settings.
   Load `tabler-themes.css` (`assets.Props{Themes: true}`) and set them on the page:

   ```go
   layout.PageProps{Theme: "dark", Appearance: theme.Settings{Primary: theme.Teal, Base: theme.Zinc,
       Font: theme.Serif, Radius: theme.Radius2}}
   ```

   `auth.PageProps` and `signin.Props` take the same `Theme` and `Appearance`, so sign-in matches the app.
2. **Let users choose.** `layout.ThemeSettings` is Tabler's settings panel: a floating button (or
   `ThemeSettingsToggle` on any button, e.g. in the user menu) opens an offcanvas with color scheme, accent
   color, font, base, radius and, optionally, the layout. Choices apply at once and are saved in the browser.
   Tabler's theme script (`assets.Theme()`, in the head) applies them on every page before it paints. It also
   makes `layout.ThemeToggle` (dark/light) stick. Pass your own `Sections` to translate the panel, or only
   `layout.AppearanceSection()` for an app with one layout.
   **Share the color mode between apps.** `assets.Theme()` (and `static.Theme`) also renders `theme.Script`,
   which keeps the choice in a cookie `tabler-theme` (`light`, `dark`, `auto`; Path=/, SameSite=Lax, one
   year, Secure on https) next to localStorage. By default the cookie is host-only, which is shared by every
   port of a host (`localhost:8400` and `localhost:8480`); apps without configuration behave as before, they
   only also write the cookie. On the server read it for the first paint, without flicker:

   ```go
   ck := theme.Cookie{Domain: "example.com"}   // Name defaults to "tabler-theme"; Domain "" = host-only
   props.Theme = ck.PageTheme(r)               // ?theme= before the cookie, ignores invalid values; "" = auto
   props.HTMLAttributes = ck.Attrs()           // tells the script name and domain (empty for the defaults)
   ck.Set(w, r, "dark")                        // for apps that save the choice on the server
   ```

   `?theme=` in the address wins over the cookie and is written to it. For a link to an app on another
   host name (`127.0.0.1` instead of `localhost`, where cookies are not shared) add `theme.Carry()` to its
   attributes (`data-kit-theme-carry`): on click the script appends the current mode as `?theme=`.
3. **Ready-made themes.** Package `themes` has 13 looks in the spirit of shadcn/ui (below).
4. **Tabler's custom properties.** Override `--tblr-primary`, `--tblr-border-radius`, `--tblr-body-bg`,
   `--tblr-font-sans-serif` … in your own stylesheet loaded after Tabler. This restyles every component.
5. **Your own classes.** `Class` on any component (e.g. `card.Card(card.Props{Class: "island"})`) for app
   specific looks, styled in your CSS.

### Ready-made themes

Every theme sets an accent color, a gray base, a font and a corner radius for light and dark mode. The
markup stays Tabler's; a theme only sets Tabler's CSS custom properties.

- **Tabler's own settings:** Tabler, Zinc (shadcn/ui's black and white), Slate, Ocean, Forest and Paper
  combine them.
- **Own palette and font:** Rose, Violet, Amber, Emerald, Graphite, Sunset and Midnight bring a palette
  from Tailwind CSS's colors (the ones shadcn uses, generated by `internal/tools/twcolors`) and a variable
  web font from Fontsource on jsDelivr.
- **A look of its own:** Arcade is the gamification look of chat and game apps: dark by default, blue-violet on
  night-blue grays, set in Rubik, with `Rules` beyond the custom properties — a dotted page ground, glowing
  primary buttons and progress bars as a blue-to-violet gradient (an XP bar). An app's own theme can bring rules
  the same way: `Rules: "& body{…}"`, where `&` is the theme's selector.
- **Control Room** (`themes.ControlRoom`, name `control-room`) is the look of operations consoles: dark by default,
  near-black surfaces, one turquoise accent, square corners, 1px hairlines instead of card shadows, labels
  (subheaders, pretitles, table heads) in uppercase JetBrains Mono, metric figures in JetBrains Mono, tabular digits
  in tables, body in Inter. Light mode keeps the same structure on white with a dark teal accent.

```go
props := layout.PageProps{Title: "Orders", Head: head(), …}
themes.Rose.Apply(&props)                 // the look, its CSS and fonts; ApplyShell, ApplyAuth, ApplySignin, ApplyMarketing for the others
themes.Rose.Fixed().ApplyShell(&shellProps) // users do not switch: only Rose's fonts and CSS, no panel script
```

`Fixed()` returns a copy, so apply it once where the app keeps its theme (`var look = themes.Graphite.Fixed()`) and
use `look.ApplyShell`, `look.ApplyAuth` … everywhere. The `Apply…` methods put the theme's Tabler settings on
`<html>` as `data-bs-theme-*` attributes, leaving out Tabler's defaults (base Neutral, primary Blue, radius 1). An
app that set only the theme's attribute before gets the other settings too when it moves to `ApplyShell`: a theme
with its own base (Amber: Stone) then shows that gray where it did not.

`themes.Section()` adds the themes to `layout.ThemeSettings`, so users can pick one; the choice is saved in
the browser and applied before the page paints. Their own accent color, base, font or radius still wins
over the theme's. A theme of your own is a `themes.Theme` value (e.g. `Primary: themes.Tailwind("teal", 600)`,
`Grays: themes.TailwindGrays("olive")`, `Font: &themes.Inter`). The demo shows all of them at `/themes`, and
`cmd/new -theme violet` starts an app with one.

![The ready-made themes in light and dark mode](docs/screenshots/themes.png)

## Gamification

`blocks/game` renders what a community, game or learning app shows about progress. The app owns the numbers: it
counts XP, decides the level and the state of a quest, and passes them in. The kit has **no level helper** on
purpose, because every app has its own level curve. Texts, plurals and numbers come from the locale (English
and German; German says "Level", "XP", "Aufgaben" and "Bestenliste").

| Block | What it shows |
|---|---|
| `Level`, `LevelBadge`, `AvatarRing` | The level badge, rank, XP bar and what is left (sizes small to large, the top level with a full bar, `LevelUp` pops the badge); the badge alone for a user menu; an avatar with a progress ring and the level in its corner |
| `Leaderboard` | An ordered list with medals for the top three, rank changes, the viewer's own row (`Self`, tinted and `aria-current`, pinned below a gap when not in the list), an optional podium and a period switch |
| `Streak`, `Week` | The day count with a week strip: done, missed, frozen, today, still to do; `Week` builds the seven days with the weekdays of the locale |
| `Achievements`, `AchievementTile` | Tiles by rarity (common, rare, epic, legendary) as earned, locked with progress, secret or new; `Compact` is an icon row for a profile |
| `Quests`, `QuestItem` | Quests with progress, reward and time left, as open, completed (with a claim button), claimed or expired; the claim is a POST form (`Hidden` carries your CSRF field), with optional htmx |
| `Reward`, `RewardBody` | The toast after a claim: the XP gained, optionally with a level bar |
| `Celebrate` | A win, a level-up, an achievement or a birthday on a card gradient, with optional confetti; `metric.Gradient` is the matching stat card |

```go
@game.Level(game.LevelProps{Level: 12, XP: 1250, Need: 2000, From: 1000, Total: 12500, Title: "Night Owl"})
@game.Streak(game.StreakProps{Count: 12, Best: 30, Card: true,
	Days: game.Week(locale.From(ctx), time.Now(), func(d time.Time) game.DayState { return stateOf(d) })})
@game.Quests(game.QuestsProps{Card: true, HTMX: true, Hidden: csrfField, Now: time.Now()}, quests)
@game.Leaderboard(game.LeaderboardProps{Card: true}, entries)
```

![A community home in Arcade: channels, level, streak, quests, activity, leaderboard and achievements](docs/screenshots/gamification-community.png)

The demo shows every block at `/gamification` and the blocks together as a Discord-style community home at
`/gamification/community`, built only from kit components (best with `?theme-pack=arcade&theme=dark`).

**Theming:**

- The blocks work in every theme. Arcade adds a glow (`--kit-game-glow`) and a shine on legendary
  achievements (`--kit-game-shine`); a theme of your own can set the two custom properties the same way.
- The tier colours (`--kit-tier-gold`, `-silver`, `-bronze`, `-epic`, each with `-text` and `-on`) are set by
  `themes.SignalCSS`. Load `themes.SignalStyles()` in the page so they apply in dark mode too; they keep AA
  contrast in light and dark.
- Reduced motion: the XP bar does not grow, the badge does not pop, the shine and the confetti stay off.
- Without JavaScript everything is plain HTML: the claim form posts and redirects, the reward toast is part of
  the next page.

## Texts and languages

The kit renders only a few texts itself (aria-labels such as "Close", "Previous page", the buttons and
messages of its blocks). Package `locale` bundles them with what else a language needs: the `<html lang>`
tag, number, percent, money and date formats, month and weekday names, plural forms. English is the default
and renders exactly as before; `locale.German` is the second built-in language. German writes `1.234,5`,
`12,5 %`, `1.234,56 €`, `02.01.2026` and addresses the reader with "Sie".

### Setting the language per request

```go
// once per request, in a handler ...
ctx := locale.With(r.Context(), locale.German)

// ... or for every request, with the language picked from the request
mux := locale.Middleware(func(r *http.Request) locale.Locale {
	return locale.Match(r.Header.Get("Accept-Language"), locale.English, locale.German) // the first one is the fallback
})(appMux)
```

`locale.From(ctx)` returns the locale in components and handlers (English when none was set), and has the
formatting methods for your own code: `Num`, `Number`, `Int`, `Pct`, `Money`, `Cents`, `Date`, `DateTime`,
`Time`, `MonthYear` and `N(plural, n)` for texts with a count. `cmd/demo` is a working example: `?lang=de` (or
the switch in the navbar) shows every page with German kit texts, formats and `<html lang>`; it keeps the
choice in a cookie (`/enterprise` has the language menu).

### Remembering the choice, the language menu

```go
ls := []locale.Locale{locale.English, locale.German} // the first one is the fallback
mux.Handle("POST /language", locale.Switch("lang", ls...))
handler := locale.Middleware(locale.Pick("lang", ls...))(mux)
```

`locale.Pick` chooses per request: the cookie `lang` if its value is the tag of one of the languages, else
`Accept-Language`, else the first one. `locale.SetCookie(w, r, "lang", l)` writes the cookie (Path `/`,
SameSite Lax, one year, `HttpOnly`, `Secure` over TLS); `locale.Lookup(tag, ls...)` checks a tag against the
known ones. `blocks/language` is the menu: `language.Menu(language.Props{Return: r.URL.RequestURI()}, ls...)`
in `shell.Props.HeaderActions` or a navbar. It is a Tabler dropdown of POST buttons (no JavaScript of its own);
`locale.Switch` sets the cookie and redirects back to `Return` (local paths only).

### What wins

Highest first:

1. a component's own prop (`Placeholder`, `Label`, `Format:` ...);
2. an older override: `kit.WithMessages`, `assistant.WithTexts`, `ChartOptions.Format`;
3. the locale in the context (`locale.With`);
4. English, for any field that is still empty.

A field a language leaves empty shows English, so a new kit text never breaks an app with its own language.

### Another language

Copy `locale.German`, change `Tag` and the texts, and pass it to `locale.With` (and to `locale.Match`):

```go
var French = locale.German // a copy; Messages is a struct value
func init() {
	French.Tag = "fr-FR"
	French.Messages.Close = "Fermer"
	French.Number = locale.NumberOf(2, ",", "\u202f")
	// Months, Weekdays, Dates, ... as in locale.German; a language with more plural forms sets PluralRule
}
```

There are no translation files in the kit. An app translates its own texts with whatever it uses, e.g.
go-i18n, and formats numbers and dates with `locale.From(ctx)`.

### Migrating a German app

Before, a German page needed three settings: `kit.WithMessages(ctx, kit.German)`, `assistant.WithTexts(ctx,
assistant.German)` and `Format: chart.German` on every chart and gauge. Now it is one:
`locale.With(ctx, locale.German)` (or `locale.Middleware` around the handler). What changes on a German page
that adds it:

- numbers in trends, charts, gauges, sparklines, progress and the assistant's tables are written `1.234,5`
  instead of `1234.5`; percentages `12,5 %`;
- dates and months (calendar, date picker, deadlines, chart time axes) are German, weeks start on Monday;
- `<html lang>` is `de-DE` unless the page sets `Lang`; screen readers and `Intl` in scripts follow;
- every text the kit renders is German and uses "Sie". `kit.German` used "du" before this release.

The old calls keep working, and a prop still wins. They are deprecated and go away at v1 at the earliest:
`kit.WithMessages` (use `locale.With`), `assistant.WithTexts` (`assistant.Texts` is now `kit.AssistantTexts`,
`assistant.German` is `kit.German.Assistant`), `Format: chart.German` (a zero `Format` now means the
locale's). `kit.WithMessages` alone still changes only the texts, never the number format.

### What stays English

The English-fallback ratchet (`locale/testdata/kit_or_literals.txt`) lists the `kit.Or(prop, "literal")`
calls that remain, 316 in 76 files, for two reasons: the blocks that rebuild a Tabler preview page (maps,
mail, crypto, dashboard, marketing, uptime, plans, messenger, ...) use the preview's sample content as the
default, content the caller replaces and not a text of the kit; and the rest is not text at all (HTML ids,
form field names, CSS classes, icon names, colors, hrefs such as `kit.Or(p.Name, "q")`).

## MCP Apps

Package `mcpapp` renders a page as the UI resource of an [MCP App](https://modelcontextprotocol.io/docs/extensions/apps):
an MCP tool declares a `ui://` resource, and the host shows it in a sandboxed iframe in the conversation. The
page is rendered on the server as always; in the sandbox there is no request to the app (no htmx), so the
elements say what they do and a small script in the document (the bridge) asks the host:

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

```templ
<button class="btn" { mcpapp.Tool("complete_order", map[string]any{"id": o.ID}, mcpapp.Target("#order-"+o.ID, true))... }>Done</button>
<form { mcpapp.Tool("find_orders", nil, mcpapp.Target("#orders", false))... }>…</form>
<button class="btn" { mcpapp.Prompt("Draft a reminder for each overdue order.")... }>Draft reminders</button>
<a href="https://example.com">opens through the host</a>
```

- `Tool` calls a tool (`tools/call`) on click or submit; the HTML in the result's `_meta` goes into `Target`
  (inside or in place). Forms are sent by the bridge, also in a sandbox without `allow-forms`.
- Lists: `listpage.Config{MCPTool: "list_orders"}` makes sorting, paging, page size, search, filters and
  Reset call that tool with the list state as arguments (`listpage.NewFromArgs` reads them back) and swap
  the returned card; `BulkProps.Tool` does the same for the bulk bar. Put `listpage.Scripts()` in the resource.
- `Prompt` writes into the conversation (`ui/message`); links open through the host (`ui/open-link`).
- The view takes the host's light or dark theme; with `Props.HostStyles` also its colors, font and radius.
  It reports its height, so the host sizes the frame.
- `ResourceMeta` declares the origin of `cdn.Base` (jsDelivr) in the resource's CSP; anything else the page
  loads must be declared there too. The package needs no MCP SDK: it gives the strings and `_meta` maps.

The full guide is [docs/mcp-apps.md](docs/mcp-apps.md): the bundle and its size (about 715 KB, 2 MB with
charts), host language and `Props.RefreshOnLocale`, lists, charts and assistant actions, security, and what is
verified (round trips with the Go SDK, the demo's host simulation) and what is not (real Claude Desktop and
other hosts, with steps to try). A runnable server: [examples/mcpserver](examples/mcpserver).

## Serve Tabler yourself

An app that should not depend on jsDelivr (offline, privacy, an intranet, a strict Content-Security-Policy)
serves Tabler itself. Done naively that is slow: Tabler's CSS is 670 KB, the icon webfont 500 KB plus 210 KB of
CSS for 5,000 icons, and without cache headers a phone loads all of it again on every page. Package `static`
and `cmd/static` do it fast:

```sh
go get -tool github.com/mind-vm/tabler-templ/cmd/static  # once: the tool at your tabler-templ version
go tool static -css tabler,tabler-vendors                # writes static/core/… and static/icons/…
```

`cmd/static` fetches Tabler's CSS and JS in the versions the module is built against and cuts the icon
webfont down to the `ti-…` classes your packages and the tabler-templ packages they import name (in Go):
a new app from `cmd/new` has 35 icons, a 5 KB font and 2 KB of CSS. Icons named elsewhere come in with
`-dir templates,config` (every text file there: templates, scripts, configuration in JSON, YAML or HCL),
icons put together at run time with `-keep ti-user,ti-star`; `-icons=all` keeps the
whole webfont. The filled webfont (`static.WithFilledIcons`) is cut down the same way, to the used icons
that have a filled variant (73 KB whole, the reference's 51 icons 5 KB). Run it again after using a new
icon; `go tool static -check` fails when a used icon is missing (CI), and needs no network.

The tool also writes a `.br` and a `.gz` file next to every CSS, JS, SVG, JSON, text and map file in `static/`
(Tabler's, the app's own and what `cmd/vendor` wrote; not fonts or images), where compression pays. They
are embedded with the bundle and sent as they are, so the program links no brotli encoder (the probe app's
stripped binary is 0.55 MB smaller) and the first response after the start is already brotli. Commit them
with the rest. After editing your own CSS or JS, or running `cmd/vendor`, run `go tool static -compress`
(nothing is fetched); `go tool static -check` fails when a file lacks its siblings or they are stale (a
stale one would be sent as the file).

```go
//go:embed all:static
var embedded embed.FS

var files = static.New("/static/", must(fs.Sub(embedded, "static"))) // Tabler (core/, icons/) and your files

mux.Handle("/static/", files)
```

```templ
@layout.Page(layout.PageProps{
	Head:    static.Head(files, assets.Props{Vendors: true}), // like assets.Head, from files
	Scripts: static.Scripts(files),
}) { … }

<link rel="stylesheet" href={ files.URL("app.css") }/>
```

- `files.URL("app.css")` is `/static/v<hash>/app.css`: the hash covers all files of the bundle, so the
  addresses change with any file, and the files are sent with `Cache-Control: public, max-age=31536000,
  immutable`. A repeat visit loads only the page.
- Another version (an old page after a deploy) gets the current file with `no-cache`; an address without
  version (`/static/app.css`) a short cache (5 minutes), or a year with `?v=<hash of the file>`.
- ETag and 304, HEAD, 404 for directories.
- Text goes out precompressed: the `.br` file for clients that accept brotli, else the `.gz` file, else the
  file (`Content-Encoding`, `Vary: Accept-Encoding`, an ETag per encoding). Tabler's CSS goes out as 64 KB,
  its JS as 51 KB. The `.br` and `.gz` files have no address of their own and are not part of the version.
  A text file without siblings (the tool was not run) is compressed with gzip from the standard library on
  first use, never with brotli. Fonts (woff2) are sent as they are. `compress.Handler` leaves the files alone.

Measured in an app with Tabler, the icon subset and one font (phone at 4 Mbit/s, 100 ms RTT): the first
visit went from 1.9 MB in 4.3 s (served without compression or cache headers, the whole webfont) to 185 KB
in 0.7 s, a repeat visit to 12–17 KB (the page) in 0.2 s.

**The kit's own CSS.** The sidebar, the shell, the blocks and the icon sizing bring a little CSS of their
own. By default each part renders it inline, once per page and only where it is used (an empty shell page
carries about 8.6 KB, 2 KB gzipped). `static.WithKitCSS()` puts all of it into the bundle as one file
(`kit/kit.css`), which the browser caches like Tabler's CSS, and switches the inline CSS off.
`static.Head` links the file; a page without `Head` links it with `static.Kit(files)`. The file holds the
CSS of the packages linked into the program, and only those. `kit.css` is built when it is first needed
(its address or the first request), not by `Dir`, `Version` or the URLs of other files, so `cdn.Base =
files.Dir("npm/")` is safe in an `init()`. `files.URL(static.KitCSS)` in an `init()` is not: CSS registered
by packages initialised later is then missing (the kit logs a warning once). `kit.css` is generated at run
time, so it is compressed there, once, with gzip from the standard library (about 54 KB, 9.5 KB gzipped):
the brotli encoder would add 0.5 MB to every program that links `static`, for 1 KB less on one file.

```go
var files = static.New("/static/", must(fs.Sub(embedded, "static")), static.WithKitCSS())
```

**Plugins, charts and theme fonts.** Everything else the packages load in the browser comes from
`cdn.Base` (default jsDelivr):
- ECharts;
- htmx (`htmx.Library`) and Motion;
- the plugins (date picker, select, editor, maps …);
- the theme fonts;
- the filled icon font;
- Plyr's icons.

`cmd/vendor` puts these files into the same bundle, so they are cached and compressed like Tabler:

```sh
go run github.com/mind-vm/tabler-templ/cmd/vendor -out static/npm chart theme:graphite   # -list shows the groups
go run github.com/mind-vm/tabler-templ/cmd/vendor -out static/npm htmx motion            # htmx.org@<htmx.Version>, motion
```

```go
cdn.Base = files.Dir("npm/") // before serving pages: /static/v<hash>/npm/
```

`cmd/vendor` also fetches what the stylesheets refer to (fonts, flags), in the versions the module pins; run it
again after updating tabler-templ. Without package `static`, any file server works:
`cmd/vendor -out static/npm tabler chart` fetches Tabler and the full icon font too, and `cdn.Base =
"/static/npm/"`. `cmd/new -self-host` uses package `static` instead (see above). Map tiles (`mapview`) and video embeds (`player`) still
come from their providers.

## Develop

Agents building an app with the module: [llms.txt](llms.txt), a compact API and conventions reference whose package
lists are generated from the sources (`go run ./internal/catalog/llms`). Agents changing this repository:
[AGENTS.md](AGENTS.md) (`CLAUDE.md` links to it).

```sh
go tool templ generate             # after editing .templ files (templ is a Go tool dependency)
go run ./internal/catalog/roadmap  # after changing a status in internal/catalog
go run ./internal/catalog/llms     # after adding or renaming a package or exported component (llms.txt)
go test ./...          # full suite; CI runs `go test -short ./...`
```

`internal/catalog` holds the checklist (every Tabler component, block and preview page with its status);
ROADMAP.md and the demo index are generated from it, and a test fails when either is out of step; the same goes for
the package lists in llms.txt. Markup
and classes come from Tabler's sources (`shared/ui/*.astro`, `shared/components/**`, `docs/content/ui/**`
in [tabler/tabler](https://github.com/tabler/tabler)); nothing is invented.

## Updating Tabler

The module follows one Tabler release at a time. `versions/versions.go` pins it: Tabler, its commit, the
icons and every plugin library, each at the version Tabler's lockfile resolves. All packages and the demo
read their CDN URLs from there. Users get a new Tabler only with a new release of this module.

```sh
scripts/tabler-update.sh ~/work/tabler v1.8.0
```

The script moves a Tabler checkout to the release and works through the update:

1. It lists what changed in Tabler's components, pages, data and styles (`changes.txt`), and in the upgrade
   notes, which name renamed classes (`upgrade-notes.diff`).
2. It updates the pinned versions (`internal/tools/versions -write`).
3. It regenerates the demo data from Tabler's sources: charts, menu, filled icons, icon names, flags and
   colours.
4. It builds Tabler's preview and compares every rebuilt page with it (`scripts/screenshots/compare-all.mjs`).
   The result, `report.tsv`, lists the pages by how much they differ.

Then: fix the pages at the top of the report (`crop.mjs` shows where), add new components and pages to
`internal/catalog`, note changed markup as "Breaking (look)" in CHANGELOG.md, and release a new minor
version. `go run ./internal/tools/versions <tabler checkout>` alone checks that the pins match a checkout.

The same comparison against the current release is the regression check for any change:

```sh
node scripts/screenshots/compare-all.mjs http://localhost:8080 http://localhost:8081  # demo, preview
```

## License

MIT, see [LICENSE](LICENSE). Tabler and the Tabler icons (also MIT) are not part of this module. tabler-templ is not an official Tabler project.

### License of the chart library

The `chart` package (and everything built on it: `blocks/metric`'s gauge, the chart block of
`blocks/assistant`, `assets.Props{Charts: true}`, `chart` in `cmd/vendor`, `cmd/new` with charts) loads
**Apache ECharts** (`versions.ECharts`, now 6.1.0) under the **Apache License 2.0**: free for any use,
commercial included, with no revenue limit. `cmd/vendor` and `-self-host` copy ECharts into the app; keep its
`LICENSE` and `NOTICE` files with it.

Up to v0.16 the package loaded ApexCharts, which is no longer MIT from 5.1.0 (free only under 2 million USD
annual revenue, an OEM license for charts that users configure); it was replaced by ECharts for that reason
(see the CHANGELOG). For simple charts, `chart/svg` draws them without any library (next section).

### SVG charts without JavaScript

`chart/svg` draws bar, line, area, pie, donut and radial bar charts as inline SVG on the server: no library,
no script, nothing to license. The props carry the names of `chart.Props` (`svg.FromChart` converts one):

```go
@svg.Chart(svg.Props{
	Label: "Umsatz je Monat", Type: chart.Line, Categories: months, Format: svg.German,
	Series: []chart.Serie{{Name: "Umsatz", Data: revenue}}, StrokeCurve: "smooth", Legend: true, Table: true,
})
```

- **Types:** `chart.Bar` (default; `Horizontal`, `Stacked`, negative values, one color per bar with `Colors`),
  `chart.Line` (`StrokeCurve` `"straight"`, `"smooth"` as a monotone curve, `"stepline"`; `StrokeDash`,
  `ShowMarkers`), `chart.Area` (also stacked), mixed by `Serie.Type` (`"column"`, `"line"`, `"area"`),
  `chart.Pie`, `chart.Donut` (`Hollow`) and `chart.RadialBar` (one ring with its value in the middle, or
  several; `StartAngle`/`EndAngle` for a half gauge or Tabler's radial). `Sparkline` drops axes and grid.
- **Look:** Tabler's chart palette and colors as CSS variables, so themes and dark mode apply; axis and value
  labels are HTML over a stretched SVG, so the text keeps its size at any width (on narrow charts up to 4 long
  category labels wrap onto two lines, of more every other one goes); round charts keep their aspect ratio. The chart's CSS (about 2 kB) is rendered
  once per page through `internal/csp` (nonce, or the kit's CSS file with `static`).
- **Reading:** a tooltip per bar, slice and ring, and one per category with all its values (`<title>`, no
  script). The chart is one image for screen readers (`role="img"`, `Label`); `Table` adds the data as a
  visually hidden table.
- **Numbers:** `Format` writes axes, labels, tooltips and table: `svg.English` (12,400.5, default),
  `svg.German` (12.400,5) or `svg.Number(decimals, decimal, group)`; `YFormatter` appends `%` or `K`, and
  `Unit` the values' unit (`95.187,26 €`, also in the table; not with `chart.Percent`). `svg.Format` is
  `chart.Format`, so the same value goes into `chart.Props.Format` (`chart.German`, `chart.Number(…)`) and
  `svg.FromChart` keeps it: the ECharts charts then write their value axes, tooltips, data labels, the
  `thousands`/`suffix-k`/`percent` formatters, pie and gauge percentages and the unit in it too
  (`95.187,26 €`, `100.000 €`); without it they write ECharts' English numbers as before. Dates and month
  names on an ECharts time axis stay ECharts' English.
- **Limits:** at most `svg.MaxSeries` (12) series and `svg.MaxCategories` (400) categories; more are left
  out. No radar, polar area, scatter, bubble, heatmap, treemap, timeline, box plot or candlestick, no
  `Serie.Points`, no zoom, brush, second y axis or x annotations (`svg.Supported` tells). A bar chart of 7
  days with 2 series is about 4 kB of HTML (1 kB gzipped), a gauge 0.6 kB.
- **Switches in the blocks** (default: `chart` with ECharts): `metric.GaugeProps{SVG: true, Format: …}`;
  `assistant.WithChartOptions(ctx, assistant.ChartOptions{SVG: true, Format: svg.German})` draws the chart
  blocks of the request as SVG, with the data table, and shows radar, scatter, bubble and heatmap blocks
  as a table of their data; `Format` alone (`ChartOptions{Format: chart.German}`) writes the numbers of
  the ECharts chart blocks in German. A chart block's payload may carry `"unit": "€"` (`chart.Props.Unit`, written
  after every value) and, for bars, `"horizontal": true`, which reads better with long category names.

Demo at `/charts-svg`.
