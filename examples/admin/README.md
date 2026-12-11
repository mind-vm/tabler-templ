# Kontor: a back office built with tabler-templ

Kontor is the back office of an online shop, seen from the inside: staff sign in, work through orders, edit
products, look at customers and watch a dashboard. It is the example that shows how the blocks of this
module work **together** on a real database: `shell`, `sidebar`, `listpage`, `detail`, `form`, `locale`,
`meta`, a strict Content-Security-Policy, German and English.

![The dashboard](docs/screenshots/dashboard-desktop.png)

The plan and the decisions are in [issue #214](https://github.com/mind-vm/tabler-templ/issues/214). The app was
built in small pull requests; all of them are done.

| Done | Part |
|---|---|
| A-1 | Module, schema, domain rules, seed, frame, error pages (this README) |
| A-2 | Sign-in (authit, sessions in SQLite), roles, read-only notice, language menu |
| A-3 | Order list: search, status and period filters, sorting, pages, bulk status changes |
| A-4 | Order page: lines, history, status changes with optimistic concurrency (409) |
| A-6 | Customers: list with totals, detail with order history |
| A-5 | Products: list, edit and create forms |
| A-7 | Dashboard: four figures against the previous period, revenue and status charts (SVG), what waits for you, what is low, refreshed every 30 s; this README, the full browser run |

It is a **nested Go module** (own `go.mod`, `replace` to the repository root), like `examples/mcpserver`: the
SQLite driver and sqlc stay out of the library's `go.mod`. So `go test ./...` at the repository root does not
build it, and `go run github.com/mind-vm/tabler-templ/examples/admin@latest` does not work (the `replace`): clone
the repository.

## Run it

```sh
cd examples/admin
go run .                                  # http://127.0.0.1:8390, data/kontor.db with 120 days of demo data
go run . -today 2026-11-15 -reset         # a fixed "today": the same figures and screenshots every day
go run . -addr 0.0.0.0:8390               # reachable from other machines
go run . -seed=false -reset               # an empty shop: shows the empty states
```

| Flag | Meaning |
|---|---|
| `-addr` | address to listen on, default `127.0.0.1:8390` |
| `-db` | SQLite file, default `data/kontor.db` (`data/` is not in git) |
| `-reset` | delete the database first |
| `-seed` | fill an **empty** database with the demo data, default on |
| `-today` | the day to treat as today (`YYYY-MM-DD`). The seed ends on that day, and so will the dashboard |

The seed is deterministic: the same `-today` gives the same customers, products and orders. Without the flag the
orders end on the real day, so the dashboard looks alive; tests and screenshots always set it.

Demo accounts (also listed on the sign-in page; the password is `kontor-demo-2026`, authit wants 12 characters at least):

| Account | Role | May |
|---|---|---|
| `ada@kontor.test` | admin | everything, including refunds |
| `grace@kontor.test` | staff | move orders forward, cancel, edit and create products |
| `alan@kontor.test` | viewer | look, change nothing |

## Where to look (Wo nachsehen)

A test (`readme_test.go`) checks that every path in the first column exists.

| Path | What is there |
|---|---|
| `main.go` | flags (`-addr`, `-db`, `-reset`, `-seed`, `-today`), start and shutdown |
| `app.go` | `Config`, `New`, the routes and the middleware chain, the Content-Security-Policy |
| `internal/shop/status.go` | the order status machine (`OrderStatus.Next`, `CanMoveTo`) and `shop.Store`, the interface the handlers use |
| `internal/shop/role.go` | roles and what each may do (`Role.Can`, `Role.CanMove`) |
| `internal/shop/product.go` | product validation and reading prices (`ProductInput.Validate`, `ParseCents`) |
| `internal/store/migrations/` | the schema, forward-only SQL files, applied at start |
| `internal/store/migrate.go` | the migration runner (`schema_migrations`) |
| `internal/store/queries/` | the fixed queries, one file per area; sqlc turns them into Go |
| `internal/store/products.go` | the product queries: sqlc for one product, hand-written for the list (search, stock level, sort) |
| `internal/store/db/` | the generated sqlc code: do not edit, run `go tool sqlc generate` |
| `internal/accounts/` | sign-in with authit: password check, server-side sessions (cookie `kontor_session`), `From(ctx)` for the signed-in user, the auth middleware; binds the demo accounts |
| `web/signin/` | the sign-in page with the demo accounts, `POST /signin`, `POST /signout` |
| `internal/store/seed.go` | the deterministic demo data and the demo accounts |
| `internal/store/store.go` | opening SQLite (WAL, foreign keys), `Store` implements `shop.Store` |
| `internal/i18n/i18n.go` | all texts of the app in English and German, and the test that none is missing |
| `sqlc.yaml` | the sqlc configuration (engine `sqlite`, no shared interface) |
| `web/frame/frame.templ` | the frame: head, sidebar with the areas, the empty state of an area |
| `web/frame/frame.go` | `Frame.Render` (user menu, flash, read-only notice, language menu), `Allow`/`Require` (role check), the 404, 403 and 500 pages, panic recovery |
| `web/dashboard/routes.go` | the dashboard (A-7): `GET /`, the page or, for htmx, the region alone (`htmx.Respond`, `Vary`), the helpers of the charts |
| `web/dashboard/dashboard.templ` | the four `metric.Card`s, the `chart/svg` charts, the two tables with their empty states, `hx-trigger="every 30s"` on the region |
| `web/dashboard/texts.go` | the texts of the dashboard in English and German, with their completeness test |
| `internal/store/dashboard.go` | `Store.Dashboard`: per-day revenue, status counts, new customers, the waiting and the low lists, all in SQL from the real rows, relative to the app's today |
| `internal/shop/dashboard.go` | the dashboard's types, `DashboardStore` and `Change` (percent against the previous period, none without a base) |
| `dashboard_test.go` | every figure against sums computed in Go from the seeded orders for a fixed `-today`, the previous-period trend, the lists' rules, the htmx partial, viewer, empty shop |
| `web/orders/routes.go` | orders: the routes (list, bulk, order page, status change) |
| `web/orders/list.go` | the order list: state in the URL, `Store.ListOrders`, the bulk status change (`POST /orders/bulk`, role check, flash, `listpage.Return`) |
| `web/orders/detail.go`, `detail.templ` | the order page `/orders/{id}`: `Store.GetOrder`, buttons per role (`Role.CanMove`), `POST /orders/{id}/status` (403, 422, 404, 409, flash + 303), the history from `order_events` (`blocks/history`) |
| `internal/store/order_detail.go` | `GetOrder` and `MoveOrder`: one transaction, `UPDATE ... WHERE id = ? AND status = ?`, 0 rows is `ErrConflict` |
| `web/orders/list.templ` | the list card: filters, bulk bar, table, status badge, empty and no-results states |
| `web/orders/texts.go` | the texts of the order pages in English and German, with their completeness test |
| `internal/store/orders.go` | the hand-written list query (`FoldSQL`/`LikePattern`, `OrderSQL` allow-list, `Window`) and `MoveOrders` (status + event in one transaction) |
| `orders_list_test.go` | the list against a model in Go, search escaping, bulk rules and roles |
| `web/products/routes.go` | products: the list, the edit and create forms, 422 with errors and 303 with flash (A-5) |
| `web/products/products.templ` | the product list card and the form (`form.Field` with `For`, `create.Form`) |
| `web/products/texts.go` | the texts of the product pages in English and German, with their completeness test |
| `web/customers/routes.go` | customers (A-6): the list with search, sort and totals, the detail page with the order history; the history has URL parameters of its own |
| `web/customers/texts.go` | the texts of the customer pages in English and German, with their own completeness test |
| `internal/store/customers.go` | the hand-written customer list (search with `FoldSQL`/`LikePattern`, sort from an allow-list, totals in one `LEFT JOIN`) |
| `internal/shop/customer.go` | the customer types and `CustomerStore`, the interface the customer pages use |
| `static/` | Tabler, the icon subset and `kontor.css`, served by the app itself |
| `../../scripts/admin.sh` | the browser check: both widths, no sideways scroll, no console errors, nothing from outside |

## The dashboard

Everything on it is computed from the orders, customers and products in the database, relative to the app's
"today" (`-today`, else the real day):

| Figure | Rule |
|---|---|
| Revenue today | orders placed today that are not cancelled and not refunded, trend against yesterday (none when yesterday had none) |
| Open orders | orders in status `open`, the same number as the badge in the sidebar |
| Low stock | products with at most `shop.LowStock` (10) in stock, with how many are sold out |
| New customers | signed up in the last 30 days, today included, against the 30 days before |
| Revenue chart, status chart | the last 30 days; the donut counts every order by its status now, cancelled and refunded included |
| Waiting for you | open and paid orders, oldest first, eight of them, each linked to its page |
| Low in stock | the emptiest products first, eight of them, each linked to its form |

The region refreshes itself every 30 seconds (`hx-get` on the page's own address, answered with the region alone).
An empty shop (`-seed=false`) shows the empty states.

## Screenshots

`scripts/admin.sh` takes them (German, desktop 1280 px and phone 390 px, at twice the pixel density) in
`docs/screenshots/`; it runs the same walk in English too and fails on sideways scroll, browser errors, CSP
violations and anything loaded from outside.

| | Desktop | Phone |
|---|---|---|
| Dashboard | ![](docs/screenshots/dashboard-desktop.png) | ![](docs/screenshots/dashboard-phone.png) |
| Dashboard, dark | ![](docs/screenshots/dashboard-dark-desktop.png) | ![](docs/screenshots/dashboard-dark-phone.png) |
| Orders | ![](docs/screenshots/orders-filtered-desktop.png) | ![](docs/screenshots/orders-filtered-phone.png) |
| Order | ![](docs/screenshots/order-detail-desktop.png) | ![](docs/screenshots/order-detail-phone.png) |
| Products | ![](docs/screenshots/products-low-desktop.png) | ![](docs/screenshots/products-low-phone.png) |
| Product form with errors | ![](docs/screenshots/products-errors-desktop.png) | ![](docs/screenshots/products-errors-phone.png) |
| Customers | ![](docs/screenshots/customers-desktop.png) | ![](docs/screenshots/customers-phone.png) |
| Customer | ![](docs/screenshots/customer-desktop.png) | ![](docs/screenshots/customer-phone.png) |

## Layout

```
main.go, app.go            flags, routes, middleware
internal/shop/             the rules, no SQL, no HTTP (tested without a database)
internal/store/            SQLite: migrations, sqlc queries, seed
internal/i18n/             the texts, en and de
web/frame/                 the shell around every page, error pages
web/<area>/                one package per area, each with Register(mux, frame)
static/                    self-hosted Tabler and icons
```

Every request goes through: compress, cross-origin protection (CSRF), Content-Security-Policy with a nonce,
language (the menu's cookie, else `Accept-Language`), page metadata, panic recovery and sign-in (the auth layer).

## Work on it

**Change the schema.** Add `internal/store/migrations/0002_<what>.sql`; never edit an applied file. The runner
applies new files at start and records them in `schema_migrations`. Then add or change a query in
`internal/store/queries/` and run `go tool sqlc generate`.

**Dynamic lists** (filters, sort) are written by hand over `Store.DB` in the PRs that need them, because sqlc cannot
express a `WHERE` and `ORDER BY` that change per request. `listpage.OrderSQL` takes an allow-list, which is
the protection against SQL injection.

**Texts.** Add the field to `i18n.Texts` and set it in both languages; `TestComplete` fails when one is empty
and `TestGermanIsTranslated` when German is a copy of English.

**Self-hosted files.** After using an icon that the bundle does not have yet:

```sh
go tool static -out static -css tabler ./...     # fetches Tabler, cuts the icon font to the icons used
go tool static -check -out static ./...          # fails when a used icon is missing, no network
```

**Generated code.** Run `go tool templ generate` at the **repository root** (CI does; the generated files name their
source relative to the root, so running it inside `examples/admin` rewrites those names) and `go tool sqlc generate`
in `examples/admin`; both must leave no diff.

## Checks

```sh
# repository root
go tool templ generate && git diff --exit-code -- '*_templ.go'
go vet ./... && go test ./...
# examples/admin
go tool sqlc generate && go tool sqlc diff
go vet ./... && go test ./...
scripts/admin.sh                                  # browser check from the root; Node and Chromium (CHROMIUM=/path)
```

CI builds, vets and tests the module (`cd examples/admin && go vet ./... && go test ./...`); the generated-code
and browser checks run locally.
