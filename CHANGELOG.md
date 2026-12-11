# Changelog

## v0.42.0

The selected node of a `chart.Graph` is ECharts' own select state, and the server can steer it.
No API breaks. Breaking (look): the selected node is no longer drawn larger.

- **Changed behaviour, `chart.Graph` selection (#260):** the graph series has `selectedMode: 'single'` and a `select` state (ring in the text color, stronger glow, label shown); `Selected` marks the data point `selected` instead of styling it, so the choice looks the same whether the server or a click made it, and nothing is redrawn. The symbol is no longer enlarged. A node's ECharts `name` is now its ID (ECharts selects by name, so nodes with the same label were selected together); the label is drawn by its own formatter and `ClickEvent`'s `detail.name` stays the label.
- **New, `chart.SelectEvent` and `chart.SelectDetail` (#260):** `kit:chart-select` with `detail.id` on a chart's element selects that node (others deselected, an empty or unknown id selects none); it is remembered when the chart is not drawn yet. `htmx.Trigger(chart.SelectEvent, chart.SelectDetail("star", id))` lets a handler steer the choice.
- **Changed behaviour, `chart.Graph` click (#260):** a click on a node selects it at once and a second click keeps it; `ClickInput` is written only for nodes (not for edges or pulses); `ClickEvent` still fires for everything, `detail.dataType` tells them apart.

## v0.41.0

Gaps in the list and create blocks closed while building Kontor, and Kontor's dashboard, which completes the back-office example (#214).
No API breaks. Behaviour change: a list without an active sort no longer sorts a search by its first column.

- **New, `listpage.FoldSQLite` (#233):** folds Ä, Ö, Ü and ẞ before `FoldSQL`, since SQLite's `lower()` is ASCII-only, so "mueller", "müller" and "MÜLLER" find Müller on SQLite too.
- **New, `(*listpage.List).SwapAttrs` (#233):** the htmx attributes of the list's own boost (target, select, swap, indicator, push-url) for controls of your own, e.g. a Reset button in an empty state; nil without htmx.
- **New, `listpage.Config.NoSearch` and `listpage.OrderSQL` (#233):** `Card` without the search bar; `OrderSQL(sort, desc, allow, tiebreak...)` builds the ORDER BY without a `List`, `(*List).OrderSQL` delegates to it.
- **New, `create.FooterProps.NoSubmit` (#233):** a footer with Cancel and hint but no submit button, for read-only forms.
- **Fix, `listpage` sort in the search form (#233):** with no sort active the sort select had no selected option, so a search sorted by the first column; a disabled placeholder is now selected and nothing is sent.
- **New, Kontor's dashboard (#234):** four metric cards with trend and sparkline, a revenue chart and a status donut (inline SVG), "Waiting for you" and "Low in stock" lists, refreshed every 30 s by htmx; figures from real orders. The example README, root README and `AGENTS.md` describe the finished example; `scripts/admin.sh` walks the dashboard.

## v0.40.0

Modern alerts, text contrast after WCAG 2.1 AA in every theme with a browser check, and network charts: `chart.Graph` with a star layout, pulses and a click that reaches the server through htmx. ECharts 6.1.0.
No API breaks. Breaking (look): alerts look different everywhere `alert.Alert` renders; apps that load `themes.SignalStyles` get darker secondary text, darker signal fills and black or white text on fills, whichever reaches AA.

- **Breaking (look), `alert`, a modern look (#247, #248):** one tint of the variant colour instead of Tabler's twice-mixed pastel (8 % light, 12 % dark), a border in the variant colour, larger corners, a hairline shadow, a semibold heading and the description in the alert's colour. Important alerts stay filled, with black or white text, whichever reaches AA; minor ones stay on the surface. A CSS sheet through `internal/csp`; markup and classes stay Tabler's.
- **Breaking (look), `themes.SignalCSS`, AA contrast on every element (#249, #250):** the text on fills of every Tabler colour and gray is black or white by WCAG luminance (Tabler switches at an OKLCH lightness of 0.669, where white has about 3:1, and sets `--tblr-gray-*-fg` to the gray itself). Signal fills (filled badges, buttons, important alerts) take the dark text tone in both modes with white text. Secondary gray, the text tones in dark mode, the active page of a pagination, ribbons, the description of a price and form validation reach AA. The demo and Kontor load `SignalStyles`.
- **New, `themes.On` and `themes.FgColors` (#250):** `On(c)` is the CSS of black or white text on the colour `c`, whichever reaches AA; it follows `light-dark()`.
- **New, `scripts/contrast.sh`, a contrast check (#250):** starts the demo and measures every text against the ground it is painted on, in every theme, light and dark (`--pages`, `--themes`); known cases of the Tabler preview are listed with their reason. 0 failures on 660 pages.
- **Fix, `themes.Graphite` (#250):** without its `PrimaryFg`, which gave white on near-white in dark mode.
- **New, `chart.Graph`, a network chart (#251):** an ECharts graph on hidden axes with `GraphNode` (kind hub, group or item, Tabler colour, tooltip lines, `Href`), `GraphEdge`, `GraphPulse` (dots along a path of nodes) and layouts fixed, force and circular. `chart.StarLayout(hub, groups)` places a hub, groups on an oval and their items in fans. Hovering shows a node's neighbours; with `prefers-reduced-motion` the pulses stand still.
- **New, `chart.ClickEvent` and `Props.ClickInput` (#252, #257):** a click on a point, slice, node or edge dispatches `kit:chart-click` (it bubbles) with the item's id; `ClickInput` names an input the id is written to first, so a form with `hx-trigger="kit:chart-click"` sends it without script.
- **New, `chart.Graph` options (#252, #257):** `GraphEdge.Label` and `Tooltip`, `GraphPulse.Period`, `GraphProps.Curve`, `Arrows` and `Selected`. Every edge has the id `from>to`. The demo has a page `/topology` with a network and a star map whose side panel the server sends on a click (example values).
- **Changed, ECharts 6.1.0 (#254, #255):** `versions.ECharts` 6.0.0 → 6.1.0. Apps that vendor ECharts themselves update their copy.

## v0.39.0

A color mode shared between apps: light, dark or auto in a cookie, so apps on other ports or subdomains of the same site show the same mode.
No API breaks. Behaviour change: `assets.Theme` and `static.Theme` render a small script before Tabler's theme script that keeps localStorage `tabler-theme` in step with the cookie `tabler-theme` (host-only by default); `layout.ThemeToggle` and `layout.ThemeSettings` write the cookie too.

- **New, `theme.Cookie`, shared color mode (#245):** `Mode(r)` (`?theme=` before the cookie), `PageTheme(r)` for `PageProps.Theme` without a flash, `Set(w, r, mode)` for apps that store the choice on the server, `Attrs()` for a custom name or a `Domain` (e.g. `example.com`, shared by its subdomains). Modes `theme.Light`, `theme.Dark`, `theme.Auto`, `theme.Valid`.
- **New, `theme.Script` and `window.kitTheme` (#245):** at load `?theme=` wins and is written to the cookie, then the cookie, then localStorage; `kitTheme.save`, `clear` and `mode`.
- **New, `theme.Carry` and `theme.CarryHref` (#245):** links to an app on another host (e.g. `127.0.0.1` instead of `localhost`) get the current mode as `?theme=` on click, keeping their query.

## v0.38.0

A new package for Flowit's node and blueprint editor, and Control Room set in IBM Plex.
No API breaks. Behaviour change: `themes.ControlRoom` is set in IBM Plex Sans and IBM Plex Mono instead of Inter and JetBrains Mono; apps that bundle the theme's fonts fetch `theme:control-room` again (`cmd/vendor`).

- **New, `flowit`, node and blueprint editor (#238, #240, #242):** Flowit's `<flowit-editor>` web component (v0.2.0, MIT), its release files embedded and served by `flowit.Handler` (no CDN, SRI from the embedded bytes). `flowit.Editor` renders it with the start document, plugins, height, blueprint mode and pin types; `Doc`, `Node`, `Edge` and `BlueprintData` with `Parse`, `ParseForm` and `Validate`. `Library()` loads the core and the plugins an editor uses on demand, `LibraryAll()` the whole bundle; plugins `LOD`, `Status` and `Layout` (auto layout with `Node.Layout`, `PlaceBefore`, `PlaceAfter`, `PlaceBelow`, `RankAt`), culling from 1000 nodes on. Texts in `kit.Messages.FlowEditor`, demo page `/flowit`.
- **Change, `themes.ControlRoom` in IBM Plex (#243):** IBM Plex Sans for the text, IBM Plex Mono for labels and figures.
- **New, `themes.Font` with static weights (#243):** a font with `Weights` loads `@fontsource/<Package>` with one stylesheet per weight, for families Fontsource has no variable font of; `Font.NPM`, `Font.Stylesheets`, `Font.URLs` (`Font.URL` is the first). New fonts `themes.IBMPlexSans` and `themes.IBMPlexMono` (400 to 700).

## v0.37.0

A dark console theme, Control Room, two new form parts (time input and repeater), a generated Markdown page per component for agents, linked field errors in the sign-in and sign-up cards, and more of the example back office "Kontor".
No API breaks. Behaviour change: the font registration of a theme (`cdn` name `theme:<name>`) and `cmd/new -theme` use the theme's `Name`; for all existing themes this is the same as before.

- **New, `themes.ControlRoom`, a dark console look (#235):** dark by default, near-black surfaces, one turquoise accent, square corners, hairlines instead of shadows, labels in uppercase monospace and tabular figures, set in Inter and JetBrains Mono (vendor entry `theme:control-room`). Selected like the other themes (`themes.ControlRoom.ApplyShell`, `themes.Find("control-room")`, `?theme-pack=control-room`, `cmd/new -theme control-room`); contrast tested to WCAG AA in light and dark.
- **New, `form.TimeInput`, `form.TimeRange` and `form.Repeater` (#222):** a time field with steps, min and max and a 24-hour text field per locale (native `<input type="time">` without JavaScript), a range of two times, and repeatable rows with add, remove and reorder that work without JavaScript (`form.ParseRepeater` applies the buttons and enforces min and max on the server). Helpers `form.ParseTime`, `FormatTime`, `ParseTimeRange`; texts in `kit.Messages.Time` and `kit.Messages.Repeater`.
- **New, `docs/components/*.md`, one generated page per package (#218):** import path, props tables, constants, methods, links and screenshots for every package, linked from `llms.txt`, so agents can load the documentation of one component. Generator `go run ./internal/catalog/componentmd`, checked by `TestComponentPagesUpToDate`.
- **Fix, `blocks/auth` (#225):** the password error of `SignInForm` and the terms error of `SignUpCard` are linked to their controls (`aria-describedby`, `aria-invalid`), like the other fields.
- **Example, `examples/admin` "Kontor" (#226, #227, #228, #232):** orders with filters, sorting and bulk status, order detail with status changes, products with form errors, customers with order history.

## v0.36.0

Flash messages across redirects in `blocks/shell`, a remembered language with a language menu, precompressed static files, lighter `cmd/new` apps, the first two parts of the example back office "Kontor", and three fixes that came back from an app built on the kit.
No API breaks. Behaviour changes: `static` serves `.br`/`.gz` siblings built by `go tool static` (no runtime brotli), `themes.Head()` links the fonts of the active theme only, `Charts` no longer implies `Vendors`, and `apikeys` drops the permissions column when no key has scopes.

- **New, `blocks/shell`, flash messages (#219):** `shell.SetFlash(w, r, Flash)` and `shell.TakeFlash(w, r)` carry a one-time message across a redirect in a short-lived cookie (HttpOnly, SameSite=Lax, 60 s, Secure on TLS).
- **New, `locale`, remembered language (#220):** `locale.Lookup`, `locale.Pick(cookie, ...)` for `locale.Middleware` (cookie, then `Accept-Language`, then the first locale), `locale.SetCookie`, `locale.Switch` (POST endpoint), `Locale.Name`; `blocks/language.Menu` is a language menu without JavaScript of its own.
- **Changed behaviour, `static` and `cmd/static`, precompressed files (#217):** `go tool static` writes `.br` and `.gz` next to text files where gzip saves at least 10 %; `-compress` writes only these; `-check` also fails on a missing, stale or orphaned sibling. `static` serves br, then gzip, then identity, with an ETag per encoding, and no longer links the brotli encoder. Run `go tool static -compress` once after upgrading.
- **Changed behaviour, `themes` and `cmd/new` (#221):** `themes.Head()` no longer links the font stylesheets of all themes; the theme script adds them when a theme is applied. `assets.Head`, `static.Head` and `static.Stylesheets`: `Charts` no longer implies `Vendors`. Apps from `cmd/new` load ECharts only on chart pages and make no failed font requests with `-self-host`.
- **Fix, `cmd/static -dir` (#231):** reads every text file in the directory, not only templates and scripts, so icons named in config files (HCL, YAML, JSON) are kept.
- **Fix, `blocks/apikeys` (#230):** no empty permissions column when no key has scopes.
- **Fix, `cmd/new` (#229):** the delete confirmation in the starter uses `data-kit-confirm` instead of an inline handler, so it works under the strict CSP.
- **Example, `examples/admin` "Kontor" (#223, #224):** the skeleton of a back office (SQLite, sqlc, seed, shell frame) with sign-in via authit, sessions, roles and the language menu.

## v0.35.0

Page metadata (`meta`), accessible links between a form field and its hint and error, an assistant with attachments,
reasoning time, task progress and streamed answers, API key management, a workspace switcher, and `llms.txt` and
`AGENTS.md` for agents.
No API breaks; small behaviour changes in `form` (ids and ARIA attributes), `blocks/assistant` (run request with files,
German text) and the page blocks (`<title>` from `meta`).

- **New, `meta`, page metadata (#211):** layouts set defaults, pages override single fields, one component renders the
  tags. `meta.Page` (`Title`, `TitleTemplate`, `Description`, `Canonical`, `Robots`, `OpenGraph`, `Twitter`,
  `ThemeColor`, `Extra`), `meta.With(ctx, Page)` adds a layer, `meta.From(ctx)` returns the merged result,
  `meta.Middleware(defaults)` sets the lowest layer, `meta.Tags()` renders `<title>`, description, canonical, robots,
  theme colour, `og:*`, `twitter:*` and extra tags. Per field a zero value inherits and a later layer wins;
  `OpenGraph.Images` is replaced as a whole, `Extra` accumulates, `Robots` flags only add. `Page.NoDescription` and
  `OpenGraph.NoImages` drop inherited values. `TitleTemplate` (for example `"%s · Acme"`) formats the merged title;
  `"%s"` leaves a page undecorated. Rendered by `shell.Page`, `layout.Page`, `auth.Page`, `errorpage`, `landing.Page`
  and `signin.Page`; used in `cmd/demo` and the `cmd/new` starter.
- **Changed behaviour, page blocks and `meta` (#211):** their own `Title` prop keeps working and is used only when
  `meta` has no title; if it has one, it replaces the prop (exactly one `<title>`), also in the htmx partial of
  `shell`. `landing`'s `Description` is used only when `meta` has none. Without `meta` layers the output is unchanged.
- **Changed behaviour, `form`, hint and error linked to the control (#210):** with `FieldProps.For` set, the hint gets
  the id `<For>-hint` and the error `<For>-error`, and the control with that id gets `aria-describedby` (error first,
  then hint) and `aria-invalid="true"` when `Error` is set, so screen readers announce them. Applies to Input, Select,
  Textarea, Check, Range, NumberInput, OTP and Combobox. No new props. A caller's `aria-describedby` in `Attributes`
  is kept and ours appended; a caller's `aria-invalid` wins. Without `For` nothing changes. Input and OTP no longer
  render `aria-invalid` twice. Valid feedback is not linked. Markup that matched the old feedback elements exactly
  (tests, CSS on ids) sees the new ids.
- **New, `blocks/assistant`, attachments (#213):** `ConversationProps.Attach` (`*AttachOptions`: `Accept`, `MaxSize`,
  `MaxFiles`, `Upload`) adds a file button, drop zone and paste to the composer, with removable chips; sending with
  files only is allowed. `Attachment`, `Attachments(files)`, `TurnWithFiles(msg, files)`, `FileSize`. Without `Upload`,
  a run with files is posted as `multipart/form-data` (part `payload` is the previous JSON plus `attachments`, parts
  `files` are the files); with `Upload`, each file goes to that URL first and its JSON answer lands in `attachments`
  of the (still JSON) run. Runs without files stay JSON, so existing handlers keep working.
- **New, `blocks/assistant`, reasoning time (#213):** `ThinkingProps.Took` and `.Elapsed` (a running duration while
  the model thinks), `FormatDuration`.
- **New, `blocks/assistant`, task progress (#213):** `TaskList.ShowProgress` (block payload `progress: true`) shows
  "3 of 5" and a bar; `TaskList.Finished()` and `Percent()`; status text for screen readers.
- **New, `blocks/assistant`, streamed answers (#213):** `StreamingAnswer`, `StreamingProps`, `Stream.Delta(id, text)`
  and `Stream.StreamText(ctx, slot, id, iter.Seq[string])`. The new SSE event `delta` appends text as a text node
  (never HTML) with a cursor in an `aria-live="polite"` region; the final `Answer` (Markdown) then replaces it. The
  transcript keeps only the final result. New `kit.AssistantTexts` fields (English, German): `Attach`, `RemoveFile`,
  `DropFiles`, `FileTooLarge`, `TooManyFiles`, `Attached`, `TasksDone`, `TaskPending`, `TaskRunning`, `TaskDone`,
  `TaskFailed`, `StreamingNow`. Demo page `/assistant/live`; new icons in the reference static files.
- **Changed behaviour, `blocks/assistant` (#213):** the German `ThoughtFor` reads "Nachgedacht für %s" (was
  "Nachgedacht: %s"). Attachments are not stored in the transcript, and are removed from the composer when a run
  fails.
- **New, `blocks/apikeys`, API keys (#215):** `Key` (`ID`, `Name`, `Prefix`, `Last4`, `Scopes`, `CreatedAt`,
  `LastUsedAt`, `ExpiresAt`; `Masked()` gives `sk_live_…a1b2`), `List(ListProps, []Key)` with name, masked key, scope
  badges, created, last used and expiry (expired badge, soon-to-expire in orange under 7 days) and an empty state,
  `CreateDialog(CreateProps)` (fields `name`, `scopes`, `expires`; `apikeys.Expires30` and others, `Expiries`
  replaceable), `Created(CreatedProps)` shows the full key once with a warning and `clipboard.Button` (the only place a
  full key is rendered), and a confirmation modal per key that posts to `RevokeURL(Key)` (`RevokeAttributes`,
  `Fields` for CSRF). Rows stack on phones. New `kit.Messages.APIKeys` (English, German). Demo page `/apikeys`.
- **New, `layout.WorkspaceSwitcher` (#215):** `layout.WorkspaceSwitcher(props, []Workspace)`, a button with logo or
  initials, name and plan and a menu of workspaces (check mark and `aria-current` on the active one), a search from
  `SearchFrom` entries (default 8, negative never) and a "create workspace" entry (`CreateHref`, `CreateAttributes`).
  `Navbar: true` for the top bar, otherwise full width (sidebar). A switch is a link (`Workspace.Href`) or a POST
  (`Action`, field `workspace`). New `kit.Messages.Layout` texts (English, German). Demo page `/workspace-switcher`.
- **New, `llms.txt` and `AGENTS.md` (#212):** `llms.txt` is a compact reference for agents building apps with
  tabler-templ (install, minimal app, assets, conventions, locale, htmx, themes, CSP, MCP apps, plugins, `cmd/new`).
  Its package lists are generated by `go run ./internal/catalog/llms`; `TestLLMsUpToDate` fails when it is stale.
  `AGENTS.md` guides agents contributing here (`CLAUDE.md` links to it); the README points to both.

## v0.34.0

A searchable combobox, `form.Combobox`, and `chat.ScrollAnchor`, which keeps a chat at its end and offers a
scroll-to-latest button.
No API breaks; one small behaviour change in `blocks/assistant`.

- **New, `form.Combobox`, a searchable picker (#188, #206):** after Tabler 1.8's combobox. A button shows the current
  option (icon and title); a popover with a search field and a listbox opens under it, a full-width sheet at the bottom
  on phones (<= 576 px). `form.ComboboxProps` (`ID`, `Name`, `Value`, `Label`, `Placeholder`, `Compact`, `Disabled`,
  `Required`, `NoSearch`, `Class`, `Attributes`), `form.ComboboxGroup` and `form.ComboboxOption` (`Value`, `Title`,
  `Description`, `Icon`, `Badges`, `Disabled`, `DisabledReason`, `Selected`). Search is on by default
  (`NoSearch` turns it off). Arrows, Home, End, Enter, Esc, typing filters; a choice fires `input` and `change`, so
  `hx-trigger="change"` on a form works. New `kit.Messages.Combobox` (English, German). Without JavaScript it is a
  plain `<select>` and posts as one. `Required` uses native validation (plain and htmx forms alike). Demo page
  `/combobox`; ROADMAP ticked.
- **New, `chat.ScrollAnchor` (#190, #207):** keeps a chat history at its end: it starts at the bottom and follows
  appended and growing content (htmx swap, SSE append, streamed text) while the reader is at the end; once they scroll
  up it leaves them alone and shows a floating "Scroll to latest" button, with a dot while more content arrives.
  `chat.ScrollAnchorProps` (`Window`, `Inset`, `KeepPosition`, `Class`, `Attributes`). The scroll container is the
  nearest scrolling ancestor; if it does not scroll (it grows with its content) the window is used, or force it with
  `Window: true`. `Inset` is a selector for a bottom-sticky bar (a composer) the button floats above. New
  `kit.Messages.ScrollToLatest` (English, German). Dispatch the event `kit:scroll-latest`
  (`chat.ScrollLatestEvent`) on or inside the anchor to scroll from your own code.
- **Changed behaviour, `blocks/assistant`:** a long streamed answer now keeps following while the reader is at the
  bottom, instead of scrolling the start of a new turn into view. For turns shorter than the viewport nothing changes.
  `blocks/messenger` uses the same anchor.

## v0.33.1

Three fixes to what v0.33.0 added: the command palette on macOS in Chromium, the sidebar item menu, and `FullHeight`.
No API breaks; one new CSS class, `kit-shell-scroll`.

- **Fix, `command`, ⌘K in Chromium (#201, #202):** the platform test is now case-insensitive. Chromium reports
  `navigator.userAgentData.platform` as "macOS", which was not recognised, so `mod+k` became Ctrl+K and the trigger
  showed "Strg K". macOS now shows ⌘ and opens on Meta+K; other platforms show Ctrl and open on Ctrl+K.
- **Fix, `sidebar`, item actions menu (#199, #204):** the open menu of an item is no longer covered by the items after
  it. The item with the open menu is lifted above its siblings (`:has(.dropdown-menu.show)`); without `:has`, the
  sidebar script sets `kit-sidebar-item-open` on it while the menu is shown.
- **Fix, `blocks/shell`, `FullHeight` (#200, #203):** the page stays within the viewport, so the window no longer
  scrolls with long content or a phone navbar. New class `kit-shell-scroll` for an inner scroll area: put
  `<div class="kit-shell-scroll">` (a list) directly in the content and, for example, a composer after it. The README
  shows how.

## v0.33.0

App pages without a page header (`main` landmark, `h1`), a sidebar with a fixed top and a scrolling list with
per-item actions, a command palette (⌘K), `hx-confirm`/`hx-prompt` in the kit's dialog, and readable value axes in
narrow horizontal SVG bar charts.

- **`blocks/shell`, app pages (#185):** `Props.NoPageHeader` leaves out `.page-header`; `Props.HeaderTitle` puts the
  title into the sticky header (after the breadcrumbs, before `HeaderActions`); `Props.FullHeight` makes the page
  `100dvh` high, with `.page-body` filling the space below the header.
- **Changed markup, `blocks/shell`:** the page heading is an `<h1 class="page-title">` (was `<h2>`, same look), and
  the page header and `.page-body` sit in `<main class="kit-shell-main" id="kit-content" tabindex="-1">` (the id was on
  `.page-body`). Skip link, `shell.Boost` and focus still target `#kit-content`. Apps that put their own `<h1>` into
  the content now have two, and CSS written for `.page-wrapper > .page-body` no longer matches.
- **`htmx.Setup`, `hx-confirm` and `hx-prompt` in the kit dialog (#192):** a `<dialog id="htmx-confirm">` (`htmx.ConfirmID`)
  asks the question instead of the browser's `confirm()`/`prompt()`, in light and dark. Title, confirm button
  (`SetupProps.ConfirmText`, `data-kit-confirm-label`), `data-kit-confirm-variant` (button and bar color),
  `data-kit-confirm-title`, and for `hx-prompt` an input, with `data-kit-confirm-match` the button waits for the typed
  text. New `kit.Messages` `ConfirmTitle` and `Confirm` (English, German; `Cancel` and `TypeToConfirm` are reused).
  Esc, Cancel and closing drop the request; focus moves in and back; a question inside an open modal does not close it.
- **Changed behaviour, `htmx.Setup`:** an element with `hx-confirm` or `hx-prompt` now shows the kit's dialog instead of
  the native one, on every page with `Setup`. The request still waits for the answer; a prompt's answer is still sent
  as `HX-Prompt`. `Setup` also renders one more element (the closed `<dialog>`) and a small stylesheet.
- **Fix, `chart/svg`:** the value-axis labels of a horizontal bar chart no longer run into each other on a narrow
  chart (a card on a phone) when they carry a `Unit`: the ticks are thinned so the first and the last stay (the
  hidden ones carry `chart-svg-alt`, shown from 24rem), and the first label no longer sticks out to the left (#191).
- **`sidebar`, a long list with actions (#186):** `sidebar.Top` (a fixed area under the header for a "New chat"
  button or a search trigger) and `sidebar.Scroll` (the scrolling `<nav>`, scroll position kept by `shell.Boost`, the
  current item scrolled into view on load and after a swap); `ItemProps.Actions` and `ActionsLabel` (a `⋯` button with
  a dropdown per item: own tab stop, shown on hover and focus and always on touch, hidden when collapsed);
  `GroupProps.Remember`, `Props.Groups`, `sidebar.Groups(r)` and the cookie `kit_sidebar_groups`. The enterprise demo
  uses all of it. No breaking change: an `Item` without `Actions` renders as before.
- **New package `command`, a command palette (#187):** `command.Palette` is a native `<dialog>` with a search field and a
  list, opened by ⌘K / Ctrl+K, `command.Trigger` (a button that looks like a search field, for `sidebar.Top`) or any
  button with `command.Open(id)`. Static `Group`s of `Item`s (icon, text, hint, `Href`, a form `Action` with `Values`,
  or a button with htmx `Attributes`; `Shortcut`, `Keywords`) are filtered in the browser; `Source` is a URL htmx asks
  (`hx-get`, 150 ms after the last key, an earlier request dropped) that answers with `command.Results(groups...)`.
  ARIA combobox and listbox (`aria-activedescendant`), arrows, Home, End, Enter, Esc, the number of results announced,
  recent links kept in `localStorage`, a sheet over the whole screen below 576 px, no inline script (nonce).
  `command.Shortcuts` is the help dialog (⌘/); `ShortcutsOf` lists the palette's shortcuts. New `kit.Messages.Command`
  (English, German). Without htmx the static items still work.

## v0.32.0

Tabler 1.8.1 with its darker colors, and a contract test for the ids and htmx targets of a rendered page.

- **Tabler 1.8.1:** Tabler 1.7.5 → 1.8.1, icons 3.51.0 → 3.55.0, MapLibre 6.18.0, Driver 1.14.0. Tabler's markup
  for the components here is unchanged; an app that bundles its files (`cmd/static`, `cmd/vendor`) runs them again
  (#183).
- **Breaking (look):** Tabler 1.8 darkened azure, pink, red, orange, lime, green, teal and cyan (and with them
  `success` and `warning`), so light text is readable on them. `colorpicker.Swatches` follows the new values
  (#183).
- **Changed behaviour, `themes`:** a theme with `Accent` no longer writes `--tblr-link-color-rgb`; Tabler 1.8
  neither emits nor reads it. CSS of an app that builds a color from it uses `color-mix()` on `--tblr-link-color`
  instead (#183).
- **Catalog and demo:** the 11 new preview pages of Tabler 1.8 (banner, bento grid, cart, code, code block, color
  contrast, combobox, file icon, input mask, phone input, toggler) and its 7 new components are listed as open;
  colors, modals and form elements are partial, as Tabler 1.8 added content to them. The demo rebuilds 146 of 158
  preview pages (#183).
- **`htmx`:** `htmx.CheckSelectors(t, html)`, a contract test next to `CheckRoutes`: every id unique, every `#id` of
  `hx-target`, `hx-include`, `hx-indicator`, `hx-disabled-elt` and `hx-swap-oob` present on the page. It runs on
  every page of the demo, the crud example and the reference (#182).
- **Fixes:** `sidebar.Group` without `Label` no longer renders `id="kit-sidebar-group-"`, which two such groups
  shared; the reference's concept page no longer anchors a rule twice (#182).

No API breaks: `CheckSelectors` is an addition. The colors and the dropped link variable are the only things an app
may notice. Dropzone.js and IMask, which `dropzone` and `inputmask` load, are deprecated in Tabler 1.8 and go away
in 2.0; they keep working in 1.x.

## v0.31.0

Partial navigation in `blocks/shell` as an opt-in, and the fixes and additions that came back from a first app built on
the kit: passed attributes win in every component, a kit.css that no longer freezes early, attributes and field
errors on the auth cards, dialog parts and an SSE extension for htmx.

- **Changed behaviour, passed attributes (#165, #174):** an attribute you pass wins over a default in every component
  (123 cases, guarded by a sweep test), so no element renders one attribute twice. A passed `id` now loses to
  `Props.ID`; a passed `role` replaces the default role; a passed `type` replaces the fixed default of `form.Range`,
  `form.NumberInput`, `datepicker.Input`, `clipboard.Button` and `switchicon`, but the `Radio` prop wins over a passed
  `type` in `form.SelectItem`, `ImageCheck`, `ColorCheck`, `form.Check`, `dropdown.Check` and `button.Check`. Output
  without a conflicting attribute is unchanged. New helpers, used with the existing `kit.Default`: `kit.Has`, `kit.ID`,
  `kit.Without`, `kit.WithoutID` (#170, #176).
- **Changed behaviour, `static`:** kit.css is built on first need instead of on the first `Dir`, `Version` or `URL`, so a
  `Dir` in an early `init()` no longer freezes it before other packages registered their CSS (a sheet registered
  afterwards logs one warning). Its address is now `/static/v<bundle>/kit/kit.css?v=<hash>`, and `Version()` covers
  the other bundle files only (#166, #171).
- **Changed behaviour, `htmx`:** `htmx.Redirect` and `RedirectExternal` answer a navigation (`HX-Target: kit-page`) to a
  local URL with a plain 303 instead of `HX-Redirect`; other requests are unchanged (#179).
- **Changed behaviour, partial navigation:** after a theme change the next boosted navigation is one full load, then
  partial again (the theme is part of the head). Without `shell.Boost` the shell page only gains `id="kit-page"` on
  `.page` (#177, #180).
- **`blocks/shell`, partial navigation (opt-in, #145 parts 4-7):**
  - every kit script survives a swap: `plugin.Once` for what binds to `document` or `window`, `plugin.Start` for
    elements; the Advanced table's settings are a JSON block (#164);
  - `shell.Boost` middleware, `shell.Partial(r)`, `Props.Panel` (the side panel inside the region) and
    `Props.FullLoad`; a navigation swaps `#kit-page` and answers title and region only, with `Vary`, and a changed
    head, scripts, theme or language loads the whole page (#177);
  - dialogs, tooltips and popovers are closed before a swap, then scroll, focus on `#kit-content`, an announcement in
    `#kit-announcer` (`kit.Messages.PageLoaded`, "Page loaded: %s" / "Seite geladen: %s") and a progress bar via the
    style hook `kit-navigating`; a 4xx/5xx on a boosted GET loads the page as a whole, a 422 swaps like a page;
    `htmx.RegionTarget` (#179);
  - the reference app has a switch for it (sidebar foot, `?navigation=teil|ganz`), a browser test and a README
    section "Partial navigation (opt-in)" (#180).
- **`blocks`, feedback from a starter app:** `auth.SignInCard`, `SignInForm`, `SignUpCard`, `ForgotPasswordCard`,
  `LockCard`, `VerifyCard` and `FormCard` take `Class`, `Attributes` and `FormAttributes`; the cards with fields also
  take `Errors` and `Values` (`SignUpCard` now shows field errors); `layout.Page{BodyAttributes}`;
  `listpage.Config.Attributes` (htmx attributes such as `hx-ext` or `hx-trigger` on the list card) (#167, #172).
- **`htmx`:** `DialogHeader`, `DialogBody`, `DialogFooter` and `DialogClose` for the fragment in Setup's dialog;
  `htmx.ErrorLog(w, r, err, logger, rules...)` (`Error` uses `slog.Default()`); `htmx.SSE()`, `SSEURL()` and
  `SSEVersion` for the SSE extension (2.2.4) and the vendor group `htmx-sse` (`go run ./cmd/vendor htmx htmx-sse`);
  the crud example uses the dialog parts (#168, #173).
- **Docs and `cmd/new`:** README "Lists from a database" (sqlc with an allow-list, `OrderSQL`, pages past the end,
  live reload with SSE) and `(*List).SortValue()`; `cmd/new -self-host` now uses `static.New` and `go tool static`,
  `cmd/vendor` only for ECharts and theme fonts (#169, #175).
- **Fixes:** the rowedit delete in `lifecycle.mjs` no longer times out (a stale test, not a kit bug) (#178); the demo
  answers `/favicon.ico` and the reference's head has a favicon, so a full browser logs no console error (#179, #180).

No API breaks: the new fields, functions and packages are additions. The behaviour changes above are the only things
an app may notice.

## v0.30.0

Gamification blocks for community and learning apps, tabler-templ UIs inside AI clients as MCP Apps, and the first
steps toward partial navigation: kit scripts that survive htmx swaps and a strict CSP in the reference app.

- **Changed behaviour, `htmx`:** with `htmx.Setup`, Back and Forward reload the page instead of restoring htmx's
  history snapshot (`historyCacheSize: 0`, `refreshOnHistoryMiss`). This removes the CSP errors on Back/Forward under a
  nonce policy and keeps record data out of sessionStorage; Back costs one full page load. Scripts in a swapped
  response run only when the server nonced them for that response (the nonce is rewritten to the page's) (#150).
- **`blocks/game` (new, #141):** `Level`, `LevelBadge` and `AvatarRing` with an XP bar (#147); `Leaderboard` with
  medals, the own row marked and pinned, rank change and an optional podium (#152); `Achievements` with rarity,
  earned/locked/secret states, progress and share of members (#154); `Streak` with a week strip that starts on the
  locale's first weekday (#155); `Quests` with a claim form (hidden fields, optional htmx) and the `Reward` toast
  (#157); `Celebrate` for a win, level up, achievement or birthday, with optional confetti, and `metric.Gradient`
  (#159); a community home in Arcade at `/gamification/community` and a README section (#160). Medal and rarity
  colours are tested tokens (`themes.Tiers`, `--kit-tier-*`; load `themes.SignalStyles()` for their dark tones);
  every block meets AA in every theme, light and dark, works without JavaScript, animates only without reduced
  motion and takes texts, numbers and plurals from the locale. Arcade adds glow and shine through
  `--kit-game-glow` and `--kit-game-shine`. `progress.Props.ValueText` is new.
- **`mcpapp` (new, #144): tabler-templ UIs as MCP Apps** in AI clients: resources `text/html;profile=mcp-app`, tool
  results with HTML for the view and text for the model, a bridge for tool calls, prompts and links (#92);
  self-contained resources from a `cmd/static` bundle (`UseBundle`, `Props.Bundle`, `Props.CDN`; ~715 KB) (#146);
  the host's language and theme on every tool call (`mcpapp.Context`, `Props.RefreshOnLocale`) (#149); model
  context, display mode, container size and permissions from the stable spec 2026-01-26 (#153); lists with sorting,
  paging, search, filters and bulk actions as tool calls (`listpage.Config.MCPTool`, inline confirmation for
  destructive actions) (#158); charts and assistant result actions in views (`Props.Charts` inlines ECharts, ~2 MB;
  `assistant.ResultActions`) (#161); `examples/mcpserver`, a server with the official Go SDK in its own module
  (#151); docs in `docs/mcp-apps.md` (#162). Not yet tried in a real client; the docs say how.
- **Partial navigation, first steps (#145):** the reference app sends a strict per-request nonce CSP and its browser
  check fails on any violation (#148); `plugin.Once` and a guarded `plugin.Start`; `detail`, `rowedit`, `upload`,
  `sidepanel` and `sidebar` set themselves up once per page and again for swapped content, and the detail state is a
  JSON data block instead of an inline script (#156).

## v0.29.0

German as a first-class language across the kit, and tables for real data: sorting, filtering with the state in the
URL, selection with bulk actions, partial updates with htmx, a sticky header and a phone layout. The fast tests run in
CI again.

- **Changed text, `kit`:** `kit.German` addresses the user with "Sie" instead of "du", like the assistant always did.
  An app that shows German kit texts reads "Sie" after the update (#131).
- **Changed behaviour, `blocks/listpage`:** `List.Link` keeps the page's other query parameters (and sort and page
  size), as `layout.ThemeHref` does; a link built for page 2 no longer drops an app's own parameters (#130).
- **`locale` (new):** one value per request holds the language tag, the texts (`kit.Messages`) and the formats for
  numbers, percent, currency and dates, with plurals. `locale.With(ctx, locale.German)` or `locale.Middleware` makes a
  page German: texts with "Sie", `1.234,56 €`, `12,5 %` (no-break space), `Jan.`, `März`, Monday first.
  Precedence: a component's own prop, then the old per-package override, then the locale, then English. English
  output is unchanged (#131, #129).
- **Locale everywhere:** the assistant (`kit.Messages.Assistant`; `assistant.Texts` is an alias, `assistant.WithTexts`
  is deprecated; table cells without thousands grouping, so years and numbers stay `2024`) (#132); the components'
  texts and aria-labels (#134); datepicker, calendar, the ECharts time axis and percent labels, progress, motion
  counter and deadline (#136); the app blocks (auth, layout, modals, error pages, search, legal, cookie) and
  `<html lang>` from the locale (#138). `chart.Format` is an alias of `locale.NumberFormat`. A German sweep test fails
  on English words in German pages, and a ratchet keeps the remaining English fallbacks from growing (#129).
- **Demo:** the language switch in the navbar works (`?lang=de`, remembered in a cookie); the reference app runs on
  `locale.German` (#140).
- **`blocks/listpage`, tables (#128):**
  - sorting by column (`sort=name`, `sort=-name`), page sizes, links that keep the query; `OrderSQL` takes SQL only
    from the app's allow-list, `SortRows` for lists in memory (#130);
  - `Table`, `Head`, `Rows[T]`: sortable headers with `aria-sort`, number columns, columns hidden on phones, cards
    with labels below a breakpoint and a "Sort by" select there; `table.SortLink`, `table.AriaSort` (#133);
  - row selection for the current page with a bulk bar ("2 of 25 selected"), confirmation for destructive actions,
    `Selected` and `Return` (local paths only); works without JavaScript (#135);
  - opt-in partial updates with htmx (`Config.HTMX`, `Live`, `Lazy`, `l.Partial(r)`, `l.Vary(w)`), a loading state
    with `aria-busy`, focus kept after a swap (#137);
  - an opt-in sticky header in its own scroll box (`TableProps.Sticky`) and a page-size select (#139);
  - the reference app sorts `/kunden` and discards requests in bulk on `/anfragen`; the crud example sorts by header;
    select-all on phones; README "Lists for real data"; GS-53 notes that column sorting is an addition (#142).
- **CI:** build, a check that the generated templ files are current, `go vet` and `go test -short` run on every pull
  request again; the reference app's HTTP tests run locally (#127).

## v0.28.0

Tabler 1.7.5, a light/dark switch without a reload, neutral counts in the sidebar, htmx in the bundle and charts
whose axis labels fit.

- **Tabler 1.7.5:** Tabler 1.7.3 → 1.7.5 (fixes in its CSS and JS: Datepicker, NumberInput, nav-overflow, toasts,
  the sidebar's icon, card-table borders, dark borders), icons 3.49.0 → 3.51.0, MapLibre 6.17.0, Tom Select 2.7.0,
  HugeRTE 1.0.15, Coloris 0.25.1, Driver 1.11.0. No markup changes for the components here; an app that bundles
  its files (`cmd/static`, `cmd/vendor`) runs them again (#125).
- **`blocks/layout`:** `ThemeToggle` switches light and dark in the browser without a reload (sets `data-bs-theme`,
  stores the choice under Tabler's `tabler-theme`), also for toggles swapped in by htmx; the `?theme=` links stay
  as the fallback without JavaScript and keep the page's other query parameters when `ThemeToggleProps.URL` is set
  (`layout.ThemeHref`). The toggle moved to its own file; `layout.ThemeToggleScript` (#118, #124).
- **`sidebar`:** `ItemProps.CountVariant`: `CountDanger` (the red default), `CountSecondary` (neutral) and
  `CountPrimary`, with text at 4.5:1 in every theme and every primary colour of the panel, light and dark (#117,
  #123).
- **`cmd/vendor`:** groups `htmx` and `motion`, also in `all`, so `htmx.Library()` loads from the app's own bundle;
  a test fails when a package registers files that `cmd/vendor` does not know (#116, #122).
- **`chart`:** axis labels are measured in the page's font, and a horizontal value axis gets room for its last
  label: "50 orders" in a horizontal bar chart was cut to "50 ord", category labels on the left lost their first
  letter (#114, #121).

## v0.27.0

Fixes and small additions asked for by the apps: the filled icon font from the bundle with kit.css, extra fields for
the assistant's runs, IDs with underscores, translated trend texts and hidden fields in the sign-in picker.

- **`static`:** with `WithKitCSS` and `WithFilledIcons` together, kit.css loads the filled icon font from the bundle
  instead of jsDelivr (a strict `font-src 'self'` blocked it). kit.css now names the font relative to itself
  (`../icons/fonts/tabler-icons-filled.woff2`); code that reads `icon.FilledFontURL` sees that relative address
  (#105, #112).
- **`blocks/assistant`:** apps add fields to the run POST without a script of their own: `ConversationProps.Extra`
  names CSS selectors of forms, fields or `data-*` elements read at send time, and an `assistant:send` listener may
  extend `event.detail.body`; `message`, `sessionId` and `model` stay as they are (#106, #113).
- **`blocks/assistant`:** catalog IDs (`Params` values, the last segment of page paths) may contain `_`, e.g.
  `artikel_kategorie`; `.` stays refused, so no value forms a `..` segment (#107, #109).
- **`blocks/assistant`, `blocks/metric`:** `Texts.Up`, `Down` and `Same` are the screen-reader texts of a stats
  block's trend, German in `assistant.German`; a metric's value no longer wraps inside a number and unit, and the
  trend moves below it in a narrow tile (#108, #111).
- **`blocks/signin`:** `PickerProps.Hidden` puts hidden fields (a CSRF token, the target) into every row's form;
  `signin.Page` takes `Theme`, `Appearance` and `HTMLAttributes` like `auth.Page`, and `themes.Theme.ApplySignin`
  gives it a ready-made theme (#98, #110).

## v0.26.0

A new ready-made theme for gamified and community apps, and themes that bring CSS rules of their own.

- **`themes`:** `Arcade`, a gamification look for community and game apps in the style of Discord: dark by default,
  blue-violet on night-blue grays, set in Rubik, with a dotted page ground, glowing primary buttons and progress bars
  as a blue-to-violet gradient; text in the primary colour keeps AA contrast in dark mode (GS-07). `Theme.Rules`
  carries CSS rules of a theme's own beyond the custom properties (`&` is the theme's selector); a theme dark by
  default shows its dark surfaces in its swatch (Midnight too) (#103).

## v0.25.0

Charts write German numbers and units on both renderers, and several fixes from the apps: a scatter's x axis, narrow SVG
labels, icon fonts that broke every icon, and section actions on phones.

- **Breaking, `chart`:** `Props.Format` writes the numbers of ECharts charts in German or another format (`chart.German`:
  `95.187,26 €`, `100.000 €`) on value axes, tooltips, data labels, the named formatters, pie, funnel and gauge;
  `svg.Format` is now `chart.Format`, a struct instead of a func (`svg.German(v)` becomes `svg.German.Format(v)`;
  `Format: svg.German` still compiles), so `assistant.ChartOptions.Format` and `metric.GaugeProps.Format` reach the
  ECharts charts too (#99).
- **`blocks/assistant`, `chart`, `chart/svg`:** a chart block's payload takes `"unit": "€"` (`Props.Unit`, written after
  the numbers on the value axis, in tooltips, data labels and the SVG table: `95.187,26 €`) and `"horizontal": true` for
  bars (asked by the archive app, #59).
- **`chart`:** a scatter whose points have numbers as x draws them on a value axis; it was a category axis, which put
  each point at the index its x named (#89).
- **`chart/svg`:** on a narrow chart, up to 4 long category labels wrap onto two lines within their bar instead of
  losing every other one (#58).
- **`cmd/static`:** an icon subset of 31, 63, 127 … icons (a multiple of 32 glyphs with `.notdef`) no longer breaks the
  whole font in browsers (tdewolff's woff2 writer; one more empty glyph avoids it), and the generator and `-check` read
  the fonts back and fail on a broken one (#33, found by Auftragsbutler).
- **`blocks/detail`, `themes`:** several actions in a section head (`detail.Actions`, e.g. a search field and two
  buttons) wrap instead of widening the page on phones, and below 480 px they move under the title; `SignalCSS` gives
  fields 16 px on touch screens and below 1200 px, so iOS does not zoom in on focus (#9, found in auftrag).
- Not yet covered: month and day names on ECharts time axes stay English (ECharts' `i18n/langDE`), the assistant's table
  and stats blocks write raw numbers, and `metric`'s gauge footer is always English.

## v0.24.0

- **`blocks/detail`:** `TypedConfirm` is a typed confirmation in a dialog, for an action that cannot be undone
  (close a month, end a contract, delete for good; GS-44, GSO-26): the field with „Zur Bestätigung „…“ tippen“
  and its error, and with `Script` the form's submit buttons stay disabled until the word matches. The server
  checks with `TypedMatches` (case and spaces do not matter) and `TypedError` (asked by Buchhalter). New texts
  `kit.Messages.TypeToConfirm` and `TypedMismatch`. The reference (B-07) uses it, and its browser check types the name.
- **No inline event handlers:** `csp_test.go` fails on `onclick=`, `onsubmit=` … in the packages and examples; the
  README says to use `data-kit-confirm` instead of `return confirm(…)`, which a Content-Security-Policy blocks and
  `hx-boost` passes over (found by Buchhalter).
- **`themes`:** the README and the docs of `Fixed` and `ApplyShell` say to keep the fixed theme in one variable, and
  that `Apply…` set the theme's base, which an app that set only the theme's attribute did not have (Vergabe).
- The gaps for a partial navigation in `blocks/shell` (option b of GSO-49) are kept in issue #90; nothing is planned.

## v0.23.0

- **`cmd/static`:** cuts the filled icons' webfont down too, to the used icons that have a filled variant
  (whole 73 KB, the reference's 51 icons 5 KB); without such an icon the file is left out. Whether an icon is
  drawn filled is decided at run time, so every used icon with a filled variant is kept (found by Vergabe).
- **`cmd/static -check`** needs no network: the names of all icons are in the program (`names_gen.go`, written
  by `internal/tools/filledicons` with the filled glyphs). It also checks the filled font (asked by Buchhalter).
- **`icon.FilledGlyph`** is the code point of an icon's filled variant.
- **`blocks/shell`:** `Props.Theme`, `Props.Appearance` and `Props.HTMLAttributes` go on `<html>`, as on the
  sign-in pages; `themes.Theme.ApplyShell` sets them. An app's own theme then works through its attribute and
  kit.css, without rewriting its rules for `:root` (asked by Vergabe).
- **`themes`:** `Theme.CSS()` carries the theme's corners (`--tblr-border-radius-scale`), so they hold with
  only the theme's attribute, unless the page sets `data-bs-theme-radius` itself. `Theme.Fixed()` is for apps
  whose users do not switch themes: `Apply…` then link only that theme's fonts (the sign-in pages linked those
  of every theme, 8 links) and leave out the panel's script.
- **`examples/reference`:** concept copy at Gestaltung v0.14.
- **`static`:** the order of `New`'s options no longer matters. With `WithFilledIcons` before `WithKitCSS`, the
  bundle was loaded before it knew about `kit/kit.css`: the stylesheet was missing, its address had no version and
  answered 404, while the inline CSS was already off (found by Vergabe).

## v0.22.0

- **`examples/reference`:** shows how static files are served (GS-09, Gestaltung GSO-48): versioned paths that stay in
  the cache, the icon subset with a test (`cmd/static -check`), and only the active theme's fonts, which the theme
  picker now adds when it switches (it linked the fonts of all themes before). Concept copy at Gestaltung v0.12.
- **`static`:** with `WithKitCSS`, `Head` links `kit/kit.css` after Tabler's stylesheets (it came before, so Tabler
  won over the signal colours, the focus ring and the themes in it; found by Buchhalter). An app that links
  `static.Kit` itself puts it after Tabler too.
- **`blocks/rowedit`:** `ListProps.Mobile` ("sm", "md", "lg") turns every row into a card below that breakpoint:
  each field with its label above it (`rowedit.Cell`), Save and Delete at the bottom, Details foldable, the new
  row a card at the end (GS-56, Gestaltung v0.13). B-05 shows it; the concept copy is at v0.13.
- **`cmd/static`** also writes the filled icons' webfont; **`static.WithFilledIcons`** loads it from the bundle
  instead of cdn.Base.
- **`themes`:** `Styles()` is the CSS of all themes as one of the kit's sheets; `Head()` without arguments renders
  it, so `static.WithKitCSS` puts it into `kit/kit.css` instead of every page (as already for `SignalStyles`).

## v0.21.0

- **`deadline`** (new): a deadline as a traffic light whose word is the time left, „noch 58 Min.“, „überfällig
  seit 20 Std.“ (GS-52 of the design concept); `kit.Messages` gets the words and units and `DateTime`.
- **`examples/reference`:** offers are due at 12:00 and show their deadline (B-02, B-03, B-05); the offers list
  becomes cards below 768 px with `table.Props.Mobile` (GS-54); `scripts/screenshots/reference.mjs` also checks
  1366 and 1280 px (GS-14).
- **`examples/reference`:** B-10 „Vorschlag prüfen“, a work page in three columns where an AI drafts the reply to a
  customer's request and the person changes and sends it or discards it with a reason (GS-34, GS-44; Assistent
  KA-01 to KA-04); requests are a list under „Erledigen“.
- **`examples/reference`:** B-11 „Öffentlich und Externe“, a customer area with the same frame, a short sidebar and
  no panel; signed out „Anmelden“ and „Registrieren“ in the header (GS-16).
- **`upload`** (new): files for an ordinary form without a plugin: a button with the app's own words („Datei
  wählen“, „Foto aufnehmen“ with the camera on phones), the chosen file's name, sending at once, and an area files
  are dropped on, which sends the form or opens its dialog. B-04 shows the dialog „Datei hinzufügen“ in an island
  „Unterlagen“, files dropped on it and „Foto aufnehmen“ on phones (GS-44, Gestaltung v0.9).
- **`blocks/detail`:** a dialog is full screen below lg (GS-14; it was a centered dialog with a margin on phones);
  on phones the footer's hint takes a line of its own, so Cancel and Save stay side by side.
- **`blocks/rowedit`:** the docs of `ListProps.Columns` say to give the columns fixed widths.
- **`blocks/detail`:** in a very narrow island (under 260 px) label and value of `Fields` stand one above the other.

## v0.20.0

- **`blocks/rowedit`:** with an empty list (only the new row) the add button stays in its row; the dialog script
  of `blocks/detail` no longer turns it into a footer.
- **`blocks/detail`:** after a failed save, several fields of one name get their own values back, in order (they all
  got the first). `StateScript`, `State` and `StateValues` render the state of a failed save for the dialog script,
  so apps no longer write their own `window.kitDialogState`. `cmd/new` and the reference app use it.
- **`blocks/detail`:** `data-kit-action` on a button that opens a shared dialog sets the form's action (a path on
  the same site), e.g. one dialog for the rows of a table (`ScriptConfig.ActionAttribute`).
- **`blocks/shell`:** with a sidebar, `Brand` stands next to the menu button below lg, where the sidebar is hidden
  (GS-10).
- **`blocks/rowedit`:** the actions stay at the right while a row scrolls sideways (GS-56); Delete is optional.
  `Details` is an optional second line of a row for long texts, closed and open after an error in it (GS-56,
  Gestaltung v0.7).
- **`examples/reference`:** concept copy at Gestaltung v0.7; B-05 shows a long text per position.
- **`themes`:** links and the focus ring meet WCAG AA in every theme (GS-07): `SignalCSS` draws the focus ring in
  the primary colour in full (Tabler: 50 % over the ground), and `Theme.Accent`/`AccentDark` give links and the
  ring a darker tone where the primary colour is too light. Amber, Emerald, Rose and Sunset take their 700/800
  shade for links; their buttons and areas stay as they were.

## v0.19.0

- **`blocks/listpage`:** `Contains` also ignores German umlauts: ä, ö, ü and ß match ae, oe, ue and ss both ways
  (GS-50 of the design concept). `Fold` is that comparison, for apps that search in SQL. A search can find more
  rows than before ("muehl" finds "Mühlhausen"); it finds none fewer.
- **`examples/reference`** uses `listpage.Contains` instead of its own search.
- **`blocks/listpage`:** `Window`, `Words`, `Patterns` and `SetTotal` let the database do search, filter, page
  and count (GS-51) instead of `Paginate` over every row; `FoldSQL` folds a column like `Fold`, `LikePattern`
  escapes a word for LIKE. `Paginate` is unchanged.
- **`themes`:** `Signals`, `Markings`, `SignalCSS`/`SignalStyles` and `Contrast` (GS-07 of the design concept). The
  signal colours are the same in every theme. Tabler's coloured text (pills, statuses, alerts, `text-*`) and
  coloured buttons use their dark tones, so every pair meets WCAG 2.1 AA, in dark mode too. A test checks every
  pair.
- **`mark`** (new): text from outside and internal notes, marked, escaped, never a link (GS-76).
- **`kit.Messages`:** `MarkExternal`, `MarkInternal`, `SkipToContent`.
- **`blocks/shell`:** a link „Zum Inhalt“ first on the page, a visible focus ring (3 px), and `Props.Notice` with
  `shell.Notice` for a lasting state above the message line: read-only, demo instance, staging (GS-63).
- **`blocks/detail`:** a dialog whose last button is red (an action with a reason, GS-44) also gets the footer with
  Cancel.
- **`examples/reference`:** B-07 shows the demo instance, an action with a required reason and one with a typed
  confirmation.

## v0.18.0

The reference app of the design concept „Gestaltung“ and the blocks it needed (nothing changes for existing code).

- **`examples/reference`** (`/reference` in `cmd/demo`): every pattern of the concept (B-01 frame to B-08 brand
  and form, B-09 the AI assistant in the panel) as a page with German sample data, built from the real blocks, with a
  short text naming the rules. Nothing from a CDN: Tabler, the icons and Geist are embedded. Tests carry the rule's
  number in their name; `scripts/reference.sh` takes the pages at the desktop and on a phone and fails when one
  scrolls sideways. The concepts Gestaltung and Assistent are shown in the app, linked both ways to the pages;
  a picker switches the whole reference between all themes.
- **`blocks/rowedit`** (new): a long list edited in a full-page dialog, one form per row with Save (Enter) and
  Delete after a question, a new row at the bottom, the total, and `Locked` with the reason when the list can no
  longer change.
- **`blocks/sidepanel`** (new): the work area on the right with tabs (notes, assistant …), slides in and out, stays
  open across pages (cookie), a sheet on small screens.
- **`blocks/shell`:** `Flash.Next` and `Flash.NextHref` add the next step as a link to the message.
- **`blocks/assistant`:** `German` texts; the intro's example prompts are plain buttons that wrap (they were
  outlined in the primary colour, which is black in Graphite).
- **`kit.Messages`:** `RowsHint`, `SaveRow`, `DeleteRow`, `AddRow` (English and German).

## v0.17.0

**Breaking:** the charts are drawn with Apache ECharts 6 (Apache-2.0) instead of ApexCharts. ApexCharts
needs a paid license from USD 2M annual revenue (affiliates included), which reached every app built on
tabler-templ.

- **`chart`:** `chart.Props` stays as it was and draws the same charts (line, area, bar, pie, donut, radial
  bar, radar, polar area, heatmap, treemap, timeline, box plot, bubble, scatter, candlestick; sparkline,
  stacked, funnel, two y-axes, annotations, brush, synced groups, legend toggles). `Library` loads
  `echarts@6.0.0`; `versions.ECharts` replaces `versions.ApexCharts`.
- **`Props.Options` and `RawProps`** take ECharts options now; formatter paths follow them, e.g.
  `yAxis.0.axisLabel.formatter`. `chart.Gauge` builds the option of a single percentage ring.
- **`data-tabler-chart`** holds `{"option": …}` instead of `{"config": …}`; `element.tablerChart` is the
  ECharts instance, and `window.tabler_chart` is gone. `window.tablerCharts` (`init`, `flush`, `destroy`)
  is unchanged.
- **Funnel** charts are drawn as a funnel of trapezoids instead of centered bars.
- **`blocks/metric.Gauge`, `chart.Radial`** use `chart.Gauge`.
- **`chart/svg`, `metric.GaugeProps.SVG`, `assistant.ChartOptions.SVG`** stay as they are; without `SVG`
  the blocks draw with ECharts now.
- **README:** "License of the chart library" replaces "License of ApexCharts"; "SVG charts without
  JavaScript" is the new name of the SVG section.

## v0.16.0

Simple charts without ApexCharts: `chart/svg` draws them as SVG on the server (nothing changes for
existing charts).

- **`chart/svg`:** `Chart` draws bar (vertical, horizontal, grouped, stacked, negative values), line
  (straight, monotone smooth, stepped; dashes, markers), area (also stacked), mixed columns and lines, pie,
  donut and radial bar or gauge charts as inline SVG: axes with labels, grid, legend, value labels, y
  target lines, tooltips as `<title>` (per bar, slice, ring and per category), Tabler's color variables
  (themes, dark mode), responsive (stretched plot with HTML labels, round charts by viewBox), `role="img"`
  with `Label` and an optional hidden data table (`Table`). No library, no JavaScript; its CSS is a sheet
  of `internal/csp`. `Props` uses the names of `chart.Props`, `FromChart` converts one, `Supported` names
  the types it draws. `Format` writes the numbers (`English`, `German`, `Number(decimals, decimal,
  group)`). Limits: `MaxSeries` 12, `MaxCategories` 400.
- **`blocks/metric.Gauge`:** `SVG` draws the gauge with `chart/svg` (and `Format` its percentage); the
  default stays ApexCharts.
- **`blocks/assistant`:** `WithChartOptions(ctx, ChartOptions{SVG: true, Format: …})` draws chart blocks with
  `chart/svg` (with the data table); radar, scatter, bubble and heatmap blocks become a table of their data.
  Without it, ApexCharts as before.
- **Demo:** `/charts-svg` shows every variant and the SVG gauge.
- **README:** section "SVG charts without ApexCharts" (types, look, numbers, limits, switches).

- **README, "License of ApexCharts":** `chart` loads ApexCharts 7.0.0 (Tabler's version), which is no
  longer MIT but dual-licensed (free only under 2 million USD annual revenue; OEM license for charts that
  users configure). The section says which packages load it, which versions were MIT (up to 4.7.0) and
  what an app accepts by loading it. No code change; `versions.ApexCharts` stays 7.0.0.
  Options considered: pin on 4.7.0 (last clean MIT; no fixes since April 2025, options untested against it,
  Tabler updates would reset it); a free library behind the same `chart.Props` (ECharts, Apache-2.0, all
  chart types, about 370 kB gzipped; Chart.js, MIT, 71 kB, no treemap/heatmap/candlestick/timeline without
  plugins; uPlot, MIT, 22 kB, time series only; Frappe Charts, MIT, 18 kB, few types); server-rendered SVG
  for the simple cases (radial/gauge, small bar/line/area) without any library.

## v0.15.2

- **`layout.App`:** `Badge` puts a small count or label on the app's logo in `layout.Apps`, like Tabler's
  notification badge on an avatar (e.g. the number of urgent tasks in that app); `BadgeColor` sets its
  color (default `red`), `BadgeLabel` is read out instead of the badge. Apps without a badge render as
  before.
- **Demo:** the app menu of the navigation pages shows two apps with a badge.

## v0.15.1

- **`marketing.FeatureCards`, `marketing.Plans`, `marketing.Team`:** the cards in one row are always equally
  tall; the column is a flex box and the card fills it, so this no longer depends on the marketing sheet or
  on loading it after Tabler. The featured plan's border also holds when the sheet comes before Tabler.

## v0.15.0

A black-and-white landing page in the minimal look of today's component-library sites, built from the
marketing blocks and the Graphite theme.

- **`marketing.Marquee`:** a row of logos, badges or quotes that scrolls endlessly in pure CSS; it pauses on
  hover and focus, can run slow, fast or in reverse, and without motion (`prefers-reduced-motion`) it is a
  centered row. The copy for the loop is `aria-hidden` and `inert`.
- **`marketing.CTABox`:** `Inline` puts the text at the start and the actions at the end of one row;
  `Color: "light"` draws a bordered box without the decorative circle.
- **`marketing.PageProps`:** `Theme` (color mode), `Appearance` and `HTMLAttributes` like `layout.Page`, and
  `themes.Theme.ApplyMarketing` gives a marketing page a ready-made theme.
- **Demo:** `/landing/black-white` (Tasklane: a live issue table in the hero instead of a screenshot, logo
  marquee, feature cards, bento, testimonials, plans with a monthly/yearly switch, inline call to action);
  the landing gallery shows the marquee and the inline call to action.

## v0.14.1

- **`blocks/assistant`:** among several forms of one name, the first form with the action's key is the row
  also when `kitDialog.matchForm` finds none, e.g. because `detail.Script` marks forms with another
  attribute (`data-form`) than `ActionScript` (`WithActionOptions`).

## v0.14.0

The assistant fills in the right form: among several forms of one name it takes the row with the action's
key or the section that shows the fields, focuses the first field once a dialog is open, lets the app
reveal a panel first, and takes another form attribute. Catalogs can require a role for every action.

- **`blocks/assistant`, filling in forms** (lessons from the assistant of auftragsbutler):
  - Several forms of one name: the row `kitDialog.matchForm` picks wins only when it carries the action's
    key (a hidden or read-only field the action names, with the action's value) and shows as many of the
    fields as the best form; otherwise the form that shows most of the fields. Sections of one record that
    carry the other sections' fields hidden no longer get the wrong section. Without `kitDialog` the first
    form with the key is the row, so a list's rows work without `detail.Script`.
  - The first field filled in gets the focus once a dialog is shown (`shown.bs.modal`), not after a fixed
    350 ms; a radio button gets it instead of its label.
  - `assistant:reveal` on the form before it is shown, so the app can open a panel or tab the form sits in.
  - A checkbox is also checked by "an" or by its own value.
  - `WithActionOptions(ctx, ActionOptions{FormAttribute: "data-formular"})`: another attribute than
    `data-form`, like `detail.ScriptConfig.FormAttribute`.
- **`Catalog.RequireRoles`:** every action names its roles; `Problems` reports one without, and `Check`,
  `Names` and `Prompt` do not offer it to anyone (otherwise an action without roles is for everyone).

## v0.13.0

An assistant that acts on the page: a catalog of allowed actions (open a page, fill in a form, point at
an element), a copilot panel that stays open from page to page, the conversation kept on the server, and
Markdown without links and images for a model's answers. With the demo app `/copilot`.

- **`markdown`:** `Strict(src)` and `StrictHTML(src)` render without links and images: a link becomes
  its text, an autolink its address as text, an image its alt text. For a model's answer that must not
  lead to another site or load a file from outside (prompt injection). `Markdown` and `HTML` are
  unchanged.
- **`blocks/assistant`, acting on the page:** an assistant beside an app may open pages, fill in forms
  and point at elements, but never save.
  - `Catalog` is the app's allowlist. `Check` turns an agent's request into an `Action` or refuses it
    (`ErrAction`): unknown names, other roles, fields the form lacks, IDs that are not IDs, paths
    outside `Pages`, sensitive field names and values that look like an IBAN or e-mail address.
    `Problems` checks the catalog in the app's tests; `Prompt` describes it for the model.
  - `Stream.Action` sends the action's card and an `action` event. `ActionScript` runs the actions once
    the stream has ended: it finds `form[data-form]`, opens its dialog, fills in and marks the fields
    and puts a banner over the form; `[data-tour]` elements are highlighted. An action for another
    page runs there after loading. A cancelable `assistant:action` event lets the app take over.
  - `ActionCard`, `ActionRefused`, `AnswerStrict` (Markdown without links and images).
  - `Copilot` and `CopilotButton`: the conversation in an offcanvas at the right, without backdrop,
    open from page to page; on wide screens the page makes room for it.
  - `Transcript` with `Stream.Record` and `Stream.Turn`: the server keeps the conversation and
    `Transcript.View` draws it again, e.g. on the next page.
  - The intro hides once a conversation has turns; the conversation starts at the latest turn.
- **Demo app `/copilot`** (`examples/copilot`): orders and customers with a copilot, offline with a
  scripted agent: an overdue list, a new order filled in, an order set to done on its own page, and
  two refusals (bank details, a prompt injection in an order's note).

## v0.12.0

Interactive apps: package `htmx` for components with their own endpoints and a CRUD demo built from them,
an AI assistant with Markdown, enterprise layouts (list beside detail, sticky action bar, workspace
switcher), animations and sounds, less CSS per page, and htmx 2.0.11.

- **`htmx`, after an architecture review:**
  - `Error` sends the real status (404, 409 …) instead of 200. `Setup` swaps these toasts in and does not
    add a generic error toast. Domain errors map to a status and a message with rules: `htmx.Is(err,
    code, message)`.
  - `Redirect` only goes to local paths and refuses anything else with 500, so no `next` value can lead
    to another site; `LocalPath` checks a path, and `RedirectExternal` is for URLs the app chose itself.
  - `Setup` runs once per page, even when rendered twice or swapped in again. It reads the ids from the Go
    constants, looks the elements up when needed, and warns when Tabler's script is missing.
  - `Vary: HX-Request` on every answer (`Error`, `Redirect` too); `htmx.Vary` for pages written by hand.
  - `Respond` logs render errors itself and returns nothing (breaking for callers that used its error).
  - New: `On(events...)` for hx-trigger, `Frame` with `Page(title)` for `FullPage`. `Vals` and `Query`
    panic on an odd number of arguments.
  - htmx 2.0.11 (was 2.0.4).
- **CRUD demo:** the event names live in `ui/events`, so no component imports another to learn them. The
  error messages live once in `ui/uierr`. A version field that is not a number is a 400.
- **Demo:** the assistant, assistant parts, motion and sound pages load htmx with `htmx.Library` and
  `htmx.Setup` instead of their own copy.
- **`blocks/assistant`:** the diff card builds its `hx-vals` with `htmx.Vals`, which escapes as JSON.

- **`htmx` for components with their own endpoints:**
  - `Route` defines an endpoint once: `Pattern` goes to the mux, `URL` to the markup. `CheckRoutes` is the
    contract test.
  - `ID`, `Target`, `Vals` and `Query` name a component instance's elements and requests.
  - `Respond` writes a fragment with its headers first (`Vary: HX-Request`, status, `HX-Trigger` …).
    Requests without htmx get the whole page (`FullPage`). Toasts and other fragments go out of band.
  - `Error` and `Fail` answer failures as a danger toast, without details for 5xx. `Redirect` does
    Post/Redirect/Get, or `HX-Redirect` for htmx.
  - `Setup` is the page's client:
    - toast container and dialog;
    - 422 responses swapped in, `allowEval` off;
    - toasts when offline or on an error;
    - a toast closes once its action succeeded;
    - tooltips and popovers start, and charts are torn down, around swaps.
  - kit texts `ErrorGeneric` and `Offline`.
- **CRUD demo (`examples/crud`, `/crud` in the demo):** contacts built from six co-located components
  (table, form, inline status, delete with undo, live count, detail page). Each has its own contract,
  handlers and tests, and it works without JavaScript too.
- **Tests:** `TestNonceRendered` renders each package in a fresh context. Before, the once-per-page CSS
  made it fail now and then, depending on the map order.

- **`motion`, enter and leave animations** with Motion (motion.dev, formerly Framer Motion), its build
  without React:
  - `Attrs` make an element fade, slide, zoom or pop in when the page loads, when htmx swaps it in, or
    when it scrolls into view (`InView`). `Stagger` brings its children in one after another, `Bounce`
    uses a spring.
  - `Exit` animates an element out when htmx replaces or deletes it; give the swap a delay
    (`hx-swap="outerHTML swap:200ms"`).
  - `Counter` counts a number up, formatted for the page language.
  - Visitors who ask for reduced motion see everything at once. Motion loads from `cdn.Base`
    (`versions.Motion`), and `cmd/vendor` fetches it.
- **`sound`, interface sounds** made by the browser (Web Audio), with no library or sound file:
  - `Message`, `Notify`, `Success`, `Warning`, `Error` and `Click`; `Config.Files` adds an app's own.
  - Play one on click (`Attrs`), when a fragment is swapped in (`Play`), or from the server with
    `HX-Trigger: {"sound":"message"}`.
  - `Toggle` switches the sounds on and off and keeps the choice in the browser.
- Demo: `/motion` and `/sound`.

- **`blocks/assistant`, more parts** (after the examples on beautifului.dev):
  - `Thinking` folds the agent's trace (reasoning, searches, reads, code) under "Thinking…" or "Thought
    for 4s". `ToolChips` folds tool calls into one line with a chip per call.
  - `Cite`, `Sources` and `FollowUps` go with the answer. A follow-up is sent with one click.
  - New block types for `BlockView`: `code` (line numbers, copy, unified diff), `context` (retrieved
    chunks with their source), `screen` (the agent's screen in a browser frame), `tasks` and `insights`
    (paged without a script, with a sparkline and a follow-up question).
  - Interactive blocks: a Go value holds the state, a method applies the form htmx posts and returns
    the next state, and a templ component draws it. `Recommendation.Decide` with `RecommendationCard`
    (confidence, Accept, alternatives), `Approval.Advance` with `ApprovalCard` (questions one at a time,
    Back, Skip, Continue; the answers travel in the form), `Diff.Resolve` with `DiffCard` (proposed edits,
    accepted or rejected per row or all at once), and `TaskListCard`, which polls while a task runs. The
    package has no handlers and the page loads htmx itself.
  - `Conversation`: a model picker (`Models`, posted as `model`), a toolbar for text selected in an
    answer (`SelectionActions`), and the working line counts seconds. Streamed fragments are passed to
    `htmx.process` when htmx is on the page.
  - New texts in `Texts`, English defaults.
  - Demo: `/assistant/parts` shows every part and runs the interactive ones; `/assistant` uses thinking,
    sources, follow-ups, the model picker, selection actions and a recommendation.

- **Less CSS per page:**
  - The blocks `listpage`, `detail`, `create`, `history` and `stats` render their CSS themselves, where
    they are used and once per page.
  - `shell.Styles` no longer carries their CSS. An empty shell page goes from 13.9 KB to 8.6 KB of inline
    CSS.
  - Their `Styles()` still work, e.g. to put the CSS in `<head>`.
  - `sidebar.Sidebar` renders the sidebar's CSS itself as well.
- **`static.WithKitCSS()`:**
  - Puts the kit's own CSS (sidebar, shell, blocks, icon sizing) into the bundle as `kit/kit.css`,
    cached and compressed like Tabler's CSS, and switches the inline CSS off.
  - `static.Head` links the file; `static.Kit(files)` links it on its own.
  - The file holds only the CSS of the packages the program links.

- **Sidebar:**
  - `sidebar.Switcher` puts a workspace (team, organisation) with a dropdown to switch in place of the
    brand.
  - `GroupProps.Collapsible` and `Open` make a group's label a button that folds its items away. With
    the sidebar collapsed to icons every group shows its items.
- **`blocks/split`:**
  - `Split` lays out a list beside its detail and an inspector on the right (mail, tickets, customers).
  - The panes scroll on their own and fill the window.
  - On small screens the page shows the list or, once an item is open, the detail with a back link.
  - `ListItem` is a row of the list; `AsideToggle` shows and hides the inspector.
- **`blocks/actionbar`:**
  - `Bar` keeps a long form's buttons at the bottom of the window.
  - It says "Unsaved changes" once a field changed and, with `Guard`, asks before the reader leaves the
    page.
- **Shell:** `Props.Tabs` puts tabs below the page heading; `Props.Compact` tightens cards, tables,
  forms, buttons and the sidebar for pages dense with data.
- **kit:** new texts `Back`, `ToggleDetails` and `UnsavedChanges` (English and German).
- **Demo:** `/enterprise`, a small help-desk app with all of the above (`?compact=1` for the compact mode).

- **`markdown`:** renders GitHub-flavoured Markdown in Tabler's prose container. Raw HTML and
  `javascript:` links are dropped, so user input and a language model's answers can be shown as they are.
- **`blocks/assistant`:** the blocks of an AI assistant, moved here from thinking-core's
  `examples/blocks-tabler`:
  - the conversation with composer and example prompts;
  - one turn per message, with steps, questions to the user (`Ask`) and result blocks (markdown, table,
    chart, stats);
  - a Markdown answer and the usage line.
  Everything is rendered on the server and streamed as server-sent events (`Open`, `Stream.Send`). A small
  client script puts each fragment in its slot and replaces a block sent again under its id. Texts can be
  changed per request (`WithTexts`). The demo plays back a scripted run at `/assistant`.

## v0.11.0

Landing pages: ten new sections in `blocks/marketing` and a demo with two complete landing pages, plus a
way to tear down charts in swapped content.

- **`window.tablerCharts.destroy(element)`** tears down the charts in an element before it is removed or
  replaced: the ApexCharts instances, their resize listeners and their `window.tabler_chart` entries, and
  charts still queued to be drawn. For content that is swapped repeatedly, e.g. streamed or polled panels.
- **Landing sections in `blocks/marketing`:** `Announcement` (a pill above a hero title, via the new
  `Announcement` field of `Hero` and `SideHero`), `FeatureCards` (2–4 columns, optionally linked), `Bento`
  (tiles of different widths, heights and colors), `Steps` (numbered, joined by a dashed line), `CTABox`
  (a colored box, centered or with media), `Plans` (plan cards with a monthly/yearly switch in pure CSS),
  `Team`, `Quote` (one big testimonial with stars), `Integrations` and `Contact` (ways to reach you and a
  form). The demo shows every landing block at `/landing` and two complete pages at `/landing/saas` and
  `/landing/app`.

## v0.10.1

- **Tabler 1.7.3** (from 1.7.1): fixes only, no markup changes. Datepicker no longer throws when a range
  start is clicked again; `data-bs-dismiss="offcanvas"` closes responsive offcanvas; table variants in dark
  mode; `.card-table` corners in `.table-responsive-*`; `.modal-header` padding; Tom Select styling; Autosize
  no longer moves the scroll position. Icons stay at 3.49.0, as Tabler pins them.
- **templ v0.3.1100** (from v0.3.1070), with upstream security fixes in attribute and JavaScript escaping.
  Rendered `style` attributes now end with a `;`.

## v0.10.0

Serving Tabler yourself, with nothing loaded from a CDN at runtime:
- **Package `static` and `cmd/static`:** Tabler and the icon webfont, cut down to the icons the app uses,
  with versioned addresses, a one-year cache and gzip/brotli.
- **`cdn.Base` and `cmd/vendor`:** the same for charts, plugins and theme fonts.
- **`cmd/new -self-host`:** a starter app set up this way.
- **CSP nonces:** every script and style carries templ's nonce, for a Content-Security-Policy without
  `'unsafe-inline'`.

**Breaking:** the URL constants of the plugin packages are functions now (see below).

- Self-hosting without a CDN:
  - New package `cdn`: `cdn.Base` (default jsDelivr) is where every file loaded in the browser comes from.
    This covers Tabler, its icons, ApexCharts, the plugins, the theme fonts and Plyr's icons.
  - New command `cmd/vendor` downloads the files of the groups an app needs into a folder, along with
    the fonts and images their stylesheets refer to.
  - `cmd/new -self-host` embeds them in the app.
  - The demo takes `-vendor <dir>`.
  - With package `static`, `cmd/vendor` writes into the same bundle and `cdn.Base = files.Dir("npm/")`
    serves the plugins and fonts versioned, cached and compressed like Tabler (new `Files.Dir`).
- **Breaking:** the URL constants are functions now, so they follow `cdn.Base`:
  - `<plugin>.LibraryURL()` and `StylesheetURL()`;
  - `chart.LibraryURL()`, `mapview.LibraryURL()`;
  - `assets.IconsURL()`;
  - `marketing.TypedLibraryURL()`.

  `icon.FilledFontURL` is empty by default; set it only to override `cdn.Base`. Theme fonts load
  Fontsource's `index.css`.
- Content-Security-Policy: every `<script>` and `<style>` the packages render carries templ's nonce
  (`templ.WithNonce`), not only `sidebar` and `blocks/detail`: `modal`, `chart`, `themes`, `icon`, the
  plugins, `confetti`, `assets`, the blocks (layout settings, tables, modals, maps, marketing, shell …) and
  the `cmd/new` app. Without a nonce the output is unchanged. See README, Content-Security-Policy.
- `invoice.PrintButton` prints through a script instead of an inline `onclick`.
- The demo binary (`demo`, 18 MB) is no longer in the repository; `.gitignore` keeps it and `new` out.
- New package `static`: serves an app's own static files fast, for apps that serve Tabler themselves
  instead of loading it from jsDelivr (#29).
  - `static.New(prefix, fsys)` is an `http.Handler`; `URL(name)` gives an address with a hash over the
    bundle in the path, sent with `Cache-Control: public, max-age=31536000, immutable`. Other versions
    get `no-cache`, addresses without version a short cache (or a year with `?v=<hash>`). ETag and 304, HEAD.
  - Text is compressed once in memory: gzip at once, brotli in the background (new dependency
    `github.com/andybalholm/brotli`, templ's already). woff2 is sent as it is.
  - `static.Head`, `Theme` and `Scripts` are `assets.Head`, `Theme` and `Scripts` from the bundle;
    `Scripts` and `Theme` carry templ's nonce.
- New command `cmd/static` (`go get -tool …/cmd/static`, `go tool static`): fetches Tabler's CSS and JS
  for package `static` and cuts the icon webfont down to the icons the app's packages use (in Go, new
  dependency `github.com/tdewolff/font` for the command only): 35 icons for a `cmd/new` app, 5 KB of font
  and 2 KB of CSS instead of 500 KB and 210 KB. `-check` fails when a used icon is missing.
- Measured in an app with Tabler, the icon subset and one font (phone at 4 Mbit/s): the first visit of a
  page went from 1.9 MB in 4.3 s to 185 KB in 0.7 s, a repeat visit to 12–17 KB in 0.2 s.

## v0.9.0

All of Tabler 1.7 in Go and templ. Every component of the Tabler docs is now a package (66 of 67), and the
composed parts of the preview are blocks. 143 of 146 preview pages are rebuilt in the demo and checked against
the original by screenshot.

New in this release:
- **Pages and starter kit:** dashboards, charts and app pages. `cmd/new` creates a running app.
- **Plugins:** packages for Tabler's plugins (date picker, select, editor, maps …).
- **Themes:** Tabler's theme settings and 13 ready-made themes.
- **Tabler updates:** pinned versions in one place and an update script.
- **Speed:** compressed pages, and charts that load quickly on phones.

Breaking changes are marked below; most change the look to Tabler 1.7's markup, a few change types
(`progress` values, `avatar.ShapeCircle`, `shell.Crumb`).

- `chart` draws much faster on phones. Measured at 4G with a 4× slower CPU: the dashboard's visible charts
  appear after 3.3 s instead of 13.3 s, and 36 charts no longer block a page for 51 s.
  - A chart is drawn when it comes near the screen, one at a time, with a frame for the browser between
    charts. Charts in hidden tabs and dialogs are drawn at their real width when shown.
  - The colors are resolved once per chart instead of once per use inside ApexCharts. Each of those uses
    restyled the whole page.
  - Charts follow theme changes (color mode, accent, settings panel) by redrawing.
  - `window.tablerCharts.flush()` draws all charts at once, e.g. before a screenshot; printing calls it.

- New package `compress`: gzip middleware for an app's pages (standard library only; streams, websockets
  and small or binary responses pass through). The demo and `cmd/new` apps use it; the demo's pages are
  5–6 times smaller on the wire (e.g. `/cards` 196 KB → 31 KB).

- New package `themes`: 13 ready-made looks in the spirit of shadcn/ui.
  - Tabler, Zinc, Slate, Ocean, Forest and Paper combine Tabler's own settings.
  - Rose, Violet, Amber, Emerald, Graphite, Sunset and Midnight bring Tailwind CSS palettes and Fontsource
    variable fonts.
  - `Theme.Apply`/`ApplyAuth` give a page a theme; `Head` loads their CSS and fonts and restores a user's
    pick; `Section()` puts them in the settings panel.
  - Your own themes are `themes.Theme` values.
  - The demo has a gallery at `/themes`, and `cmd/new -theme <name>` starts an app with a theme.
- `layout.PageProps.HTMLAttributes` and `auth.PageProps.HTMLAttributes` add attributes to `<html>`.
  `layout.ThemeOption` takes `SVG` and `Values` for any setting, `layout.ThemeSetting` a `Default`.
- `scripts/screenshots/pages.txt` lines take a viewport width (`themes 1600`).

- Theming: new package `theme` (accent color, gray base, font, corner radius as typed values).
  `layout.PageProps.Appearance` and `auth.PageProps.Appearance`/`Theme` render them, and
  `layout.PageProps.OffcanvasFloating` floats side panels. `assets.Props.Themes` loads `tabler-themes.css`.
- New block `layout.ThemeSettings`, Tabler's theme panel (also with only the appearance section, translated,
  or opened from any button via `ThemeSettingsToggle`). The demo shows it on every page, as the preview does.
- `cmd/new`: the app loads Tabler's theme script, so the dark/light toggle sticks (it did nothing before),
  and it has Appearance in the user menu. `views.Appearance` sets the app's default look.

- New package `versions`: Tabler, its icons and the plugin libraries are pinned in one place; every
  package's `Version` constant reads from it. `scripts/tabler-update.sh` prepares a Tabler update. It
  updates the pins (`internal/tools/versions`), regenerates the demo data (now also the menu,
  `internal/tools/menu`), and compares every page with Tabler's preview (`compare-all.mjs`).
- Demo: the sortable list loads SortableJS 1.15.7 like the `sortable` package, not 1.15.6. Two illustration
  images had the wrong size.

- **Breaking (look):** `form.Field`'s `Hint` renders Tabler 1.6+'s `form-text` instead of the deprecated
  `form-hint` (4px closer to the control). A required field's label carries Tabler's hidden " (required)"
  for screen readers by default (`kit.Messages.Required`; `RequiredLabel: "-"` for none).
- Plugin packages, each loading its library and starting itself (also after htmx swaps): `datepicker`,
  `selectbox`, `inputmask`, `rangeslider`, `wysiwyg`, `dropzone`, `colorpicker`, `signature`, `rating`,
  `calendar`, `datatable`, `sortable`, `tour`, `confetti`, `mapview`, `lightbox`, `player`. Form elements,
  form layout, modals and the mail compose dialog now use them; the plugin pages are rebuilt.
- New blocks `blocks/marketing` (the seven marketing pages) and `blocks/maps` (map cards).
  `pricing.CardProps.Content` replaces a card's feature list.

- New command `cmd/new`: creates a running app (frame, sign-in, dashboard with charts, list with search and
  pages, create page, detail page with edit dialog), with its own test. New package `assets`: Tabler's
  stylesheets and scripts from jsDelivr for a page's Head and Scripts.
- Fix: `blocks/detail`'s dialog script found no modal API with Tabler 1.x (it exposes `window.tabler`, not
  `window.bootstrap`), so dialogs did not reopen after a failed save.

Existing components follow Tabler 1.7's markup and cover the variants of Tabler's own components
(`shared/ui/*.astro`). The demo's buttons, alerts and pagination pages now match the preview.

- **Breaking (look):** `icon.Icon` adds Tabler's `.icon` class, so icons get Tabler's size (1.25rem) and
  spacing in buttons, badges and alerts. New: `Size`, `Color`, `Inline`, `icon.Classes`.
- **Breaking:** `alert.Alert` uses Tabler 1.7's markup (`.alert-icon`) and shows the variant's default icon
  when `Icon` is empty (set `NoIcon` for none; `shell.Flash` follows). The close control is a `<button>`.
  New: `Title` (heading with the children as description), `Important`, `Minor`, `Action`, `Link`, `List`.
- **Breaking:** pagination numbers carry `aria-label="Page n"`; disabled links get `tabindex="-1"` and
  `aria-disabled`. New: `Text`, `FirstLast`, `PrevTitle`, `NextTitle`.
- `button`: `Ghost`, `Pill`, `Square`, `Action`, `Block`, `Loading`, `IconEnd`, `Animate`, `SizeXLarge`;
  `List` and `Actions`. Disabled links get `tabindex="-1"`.
- `badge`: `Outline`, `Size`, `Pill`, `Icon`, `IconEnd`, `IconOnly`, `Dot`, `Notification`, `Blink`; `List`.
- `card`: `Size`, `Href`/`Hover`, `Borderless`, `Dashed`, `Transparent`, `Stacked`, `Active`, `Inactive`,
  `Status`/`StatusEdge`, `Light` header, `Scrollable` body; `Subtitle`, `Stamp`, `Progress`, `Image`.
- `kit.Messages`: new texts for pagination. Empty fields of an app's own `Messages` now fall back to English,
  so new texts never render empty.
- New packages: `dropdown`, `nav` (tabs, pills, overflow nav, tab panels, segmented control), `breadcrumb`,
  `offcanvas`, `toast`, `tooltip`, `popover`, `avatar`, `flag`; block `blocks/tabscard`.
- `blocks/shell`: `Crumb` is now `breadcrumb.Crumb` (same fields); the breadcrumbs render through package
  `breadcrumb`.
- New packages for showing data: `listgroup`, `progress`, `steps`, `status`, `timeline`, `datagrid`, `empty`,
  `ribbon`, `tracking`. `breadcrumb.Crumb` gets `Active` and `Disabled` (breadcrumbs as wizard steps).
- `form`: input groups and icons, password toggle, select groups (pills, boxes), image and color checks,
  floating labels, fieldsets, range, number input, OTP input and password strength meter; sizes, validation
  states (also lite) and more variants on `Input`, `Select`, `Textarea`, `Check`; `Field` gets `Description`,
  `Help` and `Valid`. Invalid inputs carry `aria-invalid`. `button.Group`, `button.Check`, `Floating`.
- `blocks/auth`: Tabler's sign-in and account pages (sign in in four variants, sign up, forgot password,
  account locked, 2-step verification, trial ended, onboarding). `blocks/signin` stays for existing apps.
  New packages `divider` and `iconlist`.
- `blocks/layout`: Tabler's page frame with navbar, sidebar, data-driven menu, navbar actions, page header and
  footer; the layout variants of the preview as props (data-bs-* on <html>). `blocks/errorpage`: error,
  maintenance and loader pages. The demo runs in Tabler's frame with the preview's own menu.
- `modal`: sizes xl and full-width, blur, status line, no header/close, sections, inline display, native
  `Dialog`; the modal gets `role="dialog"` and `aria-modal`. `blocks/modals`: Status, Confirm, ConfirmDelete,
  ChangePassword. `form.SelectItem` boxes with title and description.
- `icon`: filled icons next to outline ones (`Filled`, or names ending in `-filled`): the glyph comes from
  the filled webfont, which `icon.Styles()` loads (`icon.FilledFontURL`).
- New packages: `accordion`, `carousel`, `chat`, `hovergallery`, `imagelabel`, `legend`, `mention`, `mockup`,
  `placeholder`, `pricing`, `shape`, `shimmer`, `signal`, `sparkline`, `spinner`, `switchicon`, `tag`, `trending`,
  `typography`. `avatar.Props.Empty`, `listgroup` as `<ul>` or `<nav>`. `card`:
  gradients, rotation, image places, overlay, cover, card buttons, meta, code, dropdown; `tabscard.Tabs`.
- App and content pages: blocks `settings`, `plans`, `pricing`, `invoice`, `billing`, `legal`, `faq`, `profile`,
  `users`, `gallery`, `search`, `jobs`, `logs`, `cookie`, `cards`, `tables`; packages `payment`, `clipboard`, `prose`,
  `pattern`, `social`, `colorswatch`. `table` covers Tabler's table docs; `form` gets horizontal fields,
  fieldsets as fields, wrapped controls, check descriptions, datalists and more; `nav` overflow helpers and
  link segments; `sparkline` stroke and spot sizes.
- **Breaking:** `progress` values are `float64` (decimals such as 82.54); a `form.Field` without `For` renders its
  label as `<div class="form-label">` like Tabler; `.table-responsive` gets `tabindex="0"`.
- `card.Title` and `pricing.Card` take a heading level; `badge` as a link; `timeline` strong marker colors;
  `accordion` body class; `layout.Navbar` attributes and `layout.Brand` as a link; `typography.Subheader` as
  legend; `mention` as anchor; `form.ColorCheck` with any CSS color.
- `icon.Styles()` / `icon.CSS`: sizes webfont icons where Tabler's CSS only sizes SVG; `shell`, `signin` and
  `landing` include it. **Breaking:** `avatar.ShapeCircle` is now the round shape (`avatar-rounded`), the
  default is `ShapeDefault`.
- Demo: dropdowns, tabs, offcanvas, toasts, avatars, progress, steps, empty, number-input and password-strength pages, the authentication pages and some 40 app,
  content and component pages, checked against the
  preview.
- `scripts/screenshots/compare.mjs` screenshots a rebuilt page next to the Tabler original.
- New package `chart`: Tabler's ApexCharts setup ported to Go (all chart types of the preview, sparklines,
  annotations, brush, synced groups, legend toggles); one script per page starts every chart, also after
  htmx swaps. New block `blocks/metric` with the dashboards' metric, overview and chart cards. The demo
  loads `tabler-vendors.css` (ApexCharts tooltips) and rebuilds the charts pages and the legend charts.
- App pages with charts and apps: the dashboard (also inside every layout-* page), CRM and crypto
  dashboards, widgets, uptime, activity, tracking, tasks, task list, chat, mail inbox, emails, music, wizard.
  New blocks `blocks/dashboard`, `blocks/crm`, `blocks/crypto`, `blocks/activity`, `blocks/uptime`,
  `blocks/tasks`, `blocks/projects`, `blocks/messenger`, `blocks/mail`, `blocks/music`, `blocks/wizard`; more
  cards in `blocks/metric`, `blocks/users` (`Link`, `Profile`, `Cover`, `Follow`) and `blocks/cards` (`Code`,
  `Definitions`). New component `vectormap`. `chat`: `MessageProps.Col`, `Typing`. `chart`: `RawProps`,
  `Props.SerieColor`.

## v0.8.0

- **Breaking:** the module moved from `github.com/mind-vm/tablerkit` to `github.com/mind-vm/tabler-templ`
  (the repository was renamed). Replace the import path; the packages and their API are unchanged.
- `cmd/demo`: rebuilds the Tabler preview page by page (first pages: buttons, alerts, badges, pagination,
  modals, sign-in), with an index of all 146 preview pages.
- `ROADMAP.md`: checklist of every Tabler component, block and preview page, generated from `internal/catalog`.
- `scripts/screenshots.sh`: screenshots of the demo's pages for the README.
