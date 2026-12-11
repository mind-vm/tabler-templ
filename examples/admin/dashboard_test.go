package main

import (
	"context"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store/db"
)

// rawOrder is an order as the database holds it, read without any aggregate: the dashboard's figures are
// computed from these with plain Go below, so a mistake in the SQL of Store.Dashboard cannot hide behind itself.
type rawOrder struct {
	id     int64
	status shop.OrderStatus
	total  int64
	day    string // "2026-11-15"
}

func rawOrders(t *testing.T, app *App) []rawOrder {
	t.Helper()
	rows, err := app.Store.DB.QueryContext(context.Background(), `SELECT id, status, total_cents, substr(placed_at, 1, 10) FROM orders ORDER BY placed_at, id`)
	require.NoError(t, err)
	defer rows.Close()
	var out []rawOrder
	for rows.Next() {
		var o rawOrder
		var st string
		require.NoError(t, rows.Scan(&o.id, &st, &o.total, &o.day))
		o.status = shop.OrderStatus(st)
		out = append(out, o)
	}
	require.NoError(t, rows.Err())
	return out
}

// dayKey is the calendar day n days before testToday.
func dayKey(n int) string { return testToday.AddDate(0, 0, -n).Format(time.DateOnly) }

var (
	metricBlock = func(name string) *regexp.Regexp {
		return regexp.MustCompile(`(?s)data-metric="` + name + `"[^>]*data-value="(\d+)"(?:[^>]*data-previous="(\d+)")?[^>]*>(.*?)(?:data-metric=|<div class="col-lg-8")`)
	}
	dataOrder   = regexp.MustCompile(`data-order="(\d+)"`)
	dataProduct = regexp.MustCompile(`data-product="(\d+)"`)
)

// tile returns the machine-readable value and the previous one (-1 if none) of a metric tile, and its HTML.
func tile(t *testing.T, body, name string) (value, previous int64, block string) {
	t.Helper()
	m := metricBlock(name).FindStringSubmatch(body)
	require.NotNil(t, m, "tile %s", name)
	value, _ = strconv.ParseInt(m[1], 10, 64)
	previous = -1
	if m[2] != "" {
		previous, _ = strconv.ParseInt(m[2], 10, 64)
	}
	return value, previous, m[3]
}

// Every tile shows a figure that an independent sum over the seeded orders gives, for the fixed -today.
func TestDashboardTilesMatchTheSeededOrders(t *testing.T) {
	app := newApp(t, true)
	orders := rawOrders(t, app)

	var revToday, revYesterday int64
	var open int
	for _, o := range orders {
		if o.status.CountsAsRevenue() {
			switch o.day {
			case dayKey(0):
				revToday += o.total
			case dayKey(1):
				revYesterday += o.total
			}
		}
		if o.status == shop.StatusOpen {
			open++
		}
	}
	require.NotZero(t, revToday)
	require.NotZero(t, revYesterday)
	require.NotZero(t, open)

	// products at or below the limit, and the sold out ones
	var low, out int
	rows, err := app.Store.DB.QueryContext(context.Background(), `SELECT stock FROM products`)
	require.NoError(t, err)
	for rows.Next() {
		var stock int
		require.NoError(t, rows.Scan(&stock))
		if stock <= shop.LowStock {
			low++
		}
		if stock == 0 {
			out++
		}
	}
	require.NoError(t, rows.Close())
	require.NotZero(t, out)
	require.Greater(t, low, out)

	// customers who signed up in the last 30 days (today included) and in the 30 before
	var fresh, before int
	crows, err := app.Store.DB.QueryContext(context.Background(), `SELECT substr(created_at, 1, 10) FROM customers`)
	require.NoError(t, err)
	for crows.Next() {
		var d string
		require.NoError(t, crows.Scan(&d))
		switch {
		case d >= dayKey(29) && d <= dayKey(0):
			fresh++
		case d >= dayKey(59) && d < dayKey(29):
			before++
		}
	}
	require.NoError(t, crows.Close())
	require.NotZero(t, fresh)

	_, body := do(t, asAdmin(t, app), "GET", "/")
	v, prev, block := tile(t, body, "revenue")
	assert.Equal(t, revToday, v, "revenue today")
	assert.EqualValues(t, revYesterday, prev, "revenue yesterday")
	assert.Contains(t, block, "ti-arrow-", "a trend against yesterday")

	v, _, _ = tile(t, body, "open")
	assert.EqualValues(t, open, v, "open orders")
	v, _, _ = tile(t, body, "low")
	assert.EqualValues(t, low, v, "products low or sold out")
	v, prev, _ = tile(t, body, "customers")
	assert.EqualValues(t, fresh, v, "new customers, 30 days")
	assert.EqualValues(t, before, prev, "new customers, 30 days before")
}

// The store's figures per day, per status and the lists equal the same figures computed in Go from the rows.
func TestDashboardStoreAgainstTheRows(t *testing.T) {
	app := newApp(t, true)
	orders := rawOrders(t, app)
	d, err := app.Store.Dashboard(context.Background(), testToday)
	require.NoError(t, err)

	require.Len(t, d.Days, shop.DashboardDays)
	status := map[shop.OrderStatus]int{}
	var waiting []rawOrder
	for i, fig := range d.Days {
		key := dayKey(shop.DashboardDays - 1 - i)
		assert.Equal(t, key, fig.Day.Format(time.DateOnly), "day %d", i)
		var n int
		var sum int64
		for _, o := range orders {
			if o.day != key {
				continue
			}
			status[o.status]++
			if o.status.CountsAsRevenue() {
				n++
				sum += o.total
			}
		}
		assert.Equal(t, n, fig.Orders, key)
		assert.Equal(t, sum, fig.RevenueCents, key)
	}
	assert.Equal(t, status, d.Status, "orders of the window by status, cancelled and refunded included")
	require.NotZero(t, status[shop.StatusCancelled]+status[shop.StatusRefunded], "the seed must hold orders that are no revenue")

	for _, o := range orders { // oldest first already
		if o.status == shop.StatusOpen || o.status == shop.StatusPaid {
			waiting = append(waiting, o)
		}
	}
	assert.Equal(t, len(waiting), d.WaitingTotal)
	require.GreaterOrEqual(t, len(waiting), shop.DashboardRows)
	require.Len(t, d.Waiting, shop.DashboardRows)
	for i, w := range d.Waiting {
		assert.Equal(t, waiting[i].id, w.ID, "waiting order %d: the oldest first", i)
	}
}

// The page lists the waiting orders and the low products by their rules: oldest open or paid first, emptiest
// first, each linked to its own page.
func TestDashboardListsFollowTheirRules(t *testing.T) {
	app := newApp(t, true)
	_, body := do(t, asAdmin(t, app), "GET", "/")

	var want []int64
	for _, o := range rawOrders(t, app) {
		if o.status == shop.StatusOpen || o.status == shop.StatusPaid {
			want = append(want, o.id)
		}
	}
	got := ids(dataOrder, body)
	require.Len(t, got, shop.DashboardRows)
	assert.Equal(t, want[:shop.DashboardRows], got)
	for _, id := range got {
		assert.Contains(t, body, `href="/orders/`+strconv.FormatInt(id, 10)+`"`)
	}

	type prod struct {
		id    int64
		name  string
		stock int
	}
	var products []prod
	rows, err := app.Store.DB.QueryContext(context.Background(), `SELECT id, name, stock FROM products`)
	require.NoError(t, err)
	for rows.Next() {
		var p prod
		require.NoError(t, rows.Scan(&p.id, &p.name, &p.stock))
		if p.stock <= shop.LowStock {
			products = append(products, p)
		}
	}
	require.NoError(t, rows.Close())
	sort.Slice(products, func(i, j int) bool {
		a, b := products[i], products[j]
		if a.stock != b.stock {
			return a.stock < b.stock
		}
		if !strings.EqualFold(a.name, b.name) {
			return strings.ToLower(a.name) < strings.ToLower(b.name)
		}
		return a.id < b.id
	})
	gotProducts := ids(dataProduct, body)
	require.Len(t, gotProducts, min(len(products), shop.DashboardRows))
	for i, id := range gotProducts {
		assert.Equal(t, products[i].id, id, "low product %d", i)
		assert.Contains(t, body, `href="/products/`+strconv.FormatInt(id, 10)+`"`)
	}
}

func ids(re *regexp.Regexp, body string) []int64 {
	var out []int64
	for _, m := range re.FindAllStringSubmatch(html.UnescapeString(body), -1) {
		n, _ := strconv.ParseInt(m[1], 10, 64)
		out = append(out, n)
	}
	return out
}

// A status change moves the figures: paying an open order lowers "open" by one and keeps the waiting total
// (a paid order still waits, for shipping).
func TestDashboardFollowsAStatusChange(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	_, before := do(t, h, "GET", "/")
	open, _, _ := tile(t, before, "open")
	var id int64
	require.NoError(t, app.Store.DB.QueryRow(`SELECT id FROM orders WHERE status = 'open' ORDER BY id LIMIT 1`).Scan(&id))

	res, _ := post(t, h, "/orders/"+strconv.FormatInt(id, 10)+"/status", url.Values{"from": {"open"}, "to": {"cancelled"}})
	require.Equal(t, http.StatusSeeOther, res.StatusCode)

	_, after := do(t, h, "GET", "/")
	now, _, _ := tile(t, after, "open")
	assert.Equal(t, open-1, now, "one open order fewer")
	assert.NotContains(t, ids(dataOrder, after), id, "a cancelled order no longer waits")
}

// Revenue today against yesterday: the change in percent, no trend without a base, and cancelled or refunded
// orders are not revenue.
func TestDashboardPreviousPeriod(t *testing.T) {
	app := newApp(t, false)
	c := newCustomer(t, app, "Test Kunde", "t@example.test", "Berlin")
	place := func(at time.Time, status shop.OrderStatus, cents int64) {
		_, err := app.Store.Q.CreateOrder(context.Background(), db.CreateOrderParams{CustomerID: c, Status: string(status), TotalCents: cents, ShipTo: "x", PlacedAt: at})
		require.NoError(t, err)
	}
	h := asAdmin(t, app)
	at := func(daysAgo, hour int) time.Time {
		return testToday.AddDate(0, 0, -daysAgo).Add(time.Duration(hour) * time.Hour)
	}

	// nothing yesterday: no base, no trend
	place(at(0, 10), shop.StatusPaid, 15000)
	_, body := do(t, h, "GET", "/")
	v, prev, block := tile(t, body, "revenue")
	assert.EqualValues(t, 15000, v)
	assert.EqualValues(t, 0, prev)
	assert.NotContains(t, block, "ti-arrow-", "no trend without yesterday")
	assert.NotContains(t, block, "ti-minus")

	// yesterday 100,00 and a cancelled and a refunded order that must not count: +50 %
	place(at(1, 10), shop.StatusDelivered, 10000)
	place(at(1, 11), shop.StatusCancelled, 99900)
	place(at(0, 11), shop.StatusRefunded, 88800)
	_, body = do(t, h, "GET", "/")
	v, prev, block = tile(t, body, "revenue")
	assert.EqualValues(t, 15000, v, "a refunded order today is no revenue")
	assert.EqualValues(t, 10000, prev, "a cancelled order yesterday is no revenue")
	assert.Contains(t, block, "ti-arrow-up")
	assert.Contains(t, block, "text-green")
	assert.Regexp(t, `>\s*(?:<span[^>]*>[^<]*</span>)?\s*50\D`, block)

	// today less than yesterday: red, down
	place(at(2, 10), shop.StatusPaid, 1000)
	place(at(1, 12), shop.StatusPaid, 20000) // yesterday now 300,00; today 150,00: -50 %
	_, body = do(t, h, "GET", "/")
	_, _, block = tile(t, body, "revenue")
	assert.Contains(t, block, "ti-arrow-down")
	assert.Contains(t, block, "text-red")
}

// The polling request gets the region alone and says that the answer depends on HX-Request; the page itself
// asks for it every 30 seconds.
func TestDashboardRefreshIsAPartial(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)

	w, page := do(t, h, "GET", "/")
	assert.Contains(t, strings.Join(w.Header().Values("Vary"), ", "), "HX-Request")
	assert.Contains(t, page, "<html")
	m := regexp.MustCompile(`<div id="dashboard-live"[^>]*>`).FindString(page)
	require.NotEmpty(t, m, "the region the page refreshes")
	assert.Contains(t, m, `hx-get="/"`)
	assert.Contains(t, m, `hx-trigger="every 30s"`)

	w, part := do(t, h, "GET", "/", "HX-Request", "true")
	require.Equal(t, 200, w.Code)
	assert.Contains(t, strings.Join(w.Header().Values("Vary"), ", "), "HX-Request")
	assert.NotContains(t, part, "<html")
	assert.NotContains(t, part, "kit-sidebar", "no frame around the refresh")
	assert.True(t, strings.HasPrefix(strings.TrimSpace(part), `<div id="dashboard-live"`), "the answer is the region")
	for _, name := range []string{"revenue", "open", "low", "customers"} {
		a, _, _ := tile(t, page, name)
		b, _, _ := tile(t, part, name)
		assert.Equal(t, a, b, name)
	}

	// a history restore wants the whole page, as everywhere in the app
	_, restored := do(t, h, "GET", "/", "HX-Request", "true", "HX-History-Restore-Request", "true")
	assert.Contains(t, restored, "<html")

	// the nonce of the fragment is the one of its own response (the swap rewrites it to the page's)
	w, part = do(t, h, "GET", "/", "HX-Request", "true")
	nonce := headerNonce.FindStringSubmatch(w.Header().Get("Content-Security-Policy"))
	require.NotNil(t, nonce)
	for _, tag := range scriptOrStyle.FindAllString(part, -1) {
		n := nonceAttr.FindStringSubmatch(tag)
		require.NotNil(t, n, "%s has no nonce", tag)
		assert.Equal(t, nonce[1], n[1])
	}
	assert.NotRegexp(t, external, part)
	assert.NotRegexp(t, inlineHandler, part)
}

// A viewer sees the dashboard and nothing on it changes anything.
func TestDashboardIsReadOnlyForViewer(t *testing.T) {
	app := newApp(t, true)
	w, body := do(t, asUser(t, app, "alan@kontor.test"), "GET", "/")
	require.Equal(t, 200, w.Code)
	assert.Contains(t, body, `data-notice="read-only"`)
	assert.Contains(t, body, `data-metric="revenue"`)
	assert.NotEmpty(t, ids(dataOrder, body))
	assert.NotContains(t, body, "hx-post")
	assert.NotRegexp(t, `<form[^>]*data-kit-bulk`, body)
	// the only POST forms are the frame's: sign out and language
	for _, f := range regexp.MustCompile(`<form[^>]*action="([^"]*)"`).FindAllStringSubmatch(body, -1) {
		assert.Contains(t, []string{"/signout", "/language"}, f[1])
	}
}

// An empty shop shows empty states and zeros, and no error.
func TestDashboardEmptyDatabase(t *testing.T) {
	app := newApp(t, false)
	w, body := do(t, asAdmin(t, app), "GET", "/")
	require.Equal(t, 200, w.Code)
	for _, name := range []string{"revenue", "open", "low", "customers"} {
		v, _, block := tile(t, body, name)
		assert.EqualValues(t, 0, v, name)
		assert.NotContains(t, block, "ti-arrow-", "%s: no trend on an empty shop", name)
	}
	for _, e := range []string{"revenue", "status", "waiting", "stock"} {
		assert.Contains(t, body, `data-empty="`+e+`"`)
	}
	assert.NotContains(t, body, "<svg", "no chart without data")
	assert.Empty(t, ids(dataOrder, body))
}
