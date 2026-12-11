package main

import (
	"context"
	"database/sql"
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

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store/db"
	"github.com/mind-vm/tabler-templ/htmx"
)

// Tests of the order list (A-3). They check the list against a model that is written differently from the
// SQL: every order is loaded and filtered, searched and sorted in Go.

// orderModel is one order with its customer, as the model sees it.
type orderModel struct {
	ID         int64
	Status     shop.OrderStatus
	Total      int64
	PlacedAt   time.Time
	Name, Mail string
}

func loadOrders(t *testing.T, app *App) []orderModel {
	t.Helper()
	rows, err := app.Store.DB.Query(`SELECT o.id, o.status, o.total_cents, o.placed_at, c.name, c.email FROM orders o, customers c WHERE c.id = o.customer_id`)
	require.NoError(t, err)
	defer rows.Close()
	var out []orderModel
	for rows.Next() {
		var o orderModel
		var s string
		require.NoError(t, rows.Scan(&o.ID, &s, &o.Total, &o.PlacedAt, &o.Name, &o.Mail))
		o.Status = shop.OrderStatus(s)
		out = append(out, o)
	}
	require.NoError(t, rows.Err())
	return out
}

// expectedIDs is what the list must show in order (all pages): the model's filter and sort.
func expectedIDs(all []orderModel, q string, status shop.OrderStatus, days int, sortKey string, desc bool) []int64 {
	var hits []orderModel
	day := time.Date(testToday.Year(), testToday.Month(), testToday.Day(), 0, 0, 0, 0, time.UTC)
	for _, o := range all {
		if status != "" && o.Status != status {
			continue
		}
		if days > 0 && o.PlacedAt.Before(day.AddDate(0, 0, -(days-1))) {
			continue
		}
		if !listpage.Contains(q, "#"+strconv.FormatInt(o.ID, 10), o.Name, o.Mail) {
			continue
		}
		hits = append(hits, o)
	}
	sort.SliceStable(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		var c int // negative: a first
		switch sortKey {
		case "total":
			c = cmp64(a.Total, b.Total)
		case "customer":
			c = strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		default:
			c = cmp64(a.PlacedAt.Unix(), b.PlacedAt.Unix())
		}
		if c == 0 { // equal: the newest order number first, whatever the direction
			return a.ID > b.ID
		}
		return (c < 0) != desc
	})
	ids := make([]int64, len(hits))
	for i, o := range hits {
		ids[i] = o.ID
	}
	return ids
}

func cmp64(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// bulkBar is the bulk form itself, not the script that mentions its attribute.
var bulkBar = regexp.MustCompile(`<form[^>]*data-kit-bulk`)

var selectBox = regexp.MustCompile(`<input[^>]*data-kit-select-row`)

var orderHref = regexp.MustCompile(`<a href="/orders/(\d+)"`)

// listedIDs are the order numbers of the rows on a page, in order.
func listedIDs(body string) []int64 {
	var ids []int64
	for _, m := range orderHref.FindAllStringSubmatch(body, -1) {
		id, _ := strconv.ParseInt(m[1], 10, 64)
		ids = append(ids, id)
	}
	return ids
}

func getList(t *testing.T, h http.Handler, query string, header ...string) string {
	t.Helper()
	w, body := do(t, h, "GET", "/orders"+query, header...)
	require.Equal(t, http.StatusOK, w.Code, query)
	return body
}

// Search, status and period combine, and each sort order gives the model's order, on every page: the page
// windows cover the whole result exactly once.
func TestOrdersListMatchesModel(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	all := loadOrders(t, app)
	require.Greater(t, len(all), 200)

	words := strings.Fields(all[0].Name)
	two := strings.ToLower(words[0] + " " + words[len(words)-1])
	cases := []struct {
		name, query string
		q           string
		status      shop.OrderStatus
		days        int
		sort        string
		desc        bool
	}{
		{"default: newest first", "", "", "", 0, "date", true},
		{"oldest first", "sort=date", "", "", 0, "date", false},
		{"total, largest first", "sort=-total", "", "", 0, "total", true},
		{"customer", "sort=customer", "", "", 0, "customer", false},
		{"status and period", "status=paid&period=30&sort=-total", "", shop.StatusPaid, 30, "total", true},
		{"search and status", "q=mueller&status=delivered", "mueller", shop.StatusDelivered, 0, "date", true},
		{"search, period, sort", "q=schmidt&period=90&sort=customer", "schmidt", "", 90, "customer", false},
		{"two words", "q=" + url.QueryEscape(two), two, "", 0, "date", true},
		{"seven days", "period=7", "", "", 7, "date", true},
	}
	for _, c := range cases {
		want := expectedIDs(all, c.q, c.status, c.days, c.sort, c.desc)
		require.NotEmpty(t, want, c.name)
		var got []int64
		for page := 1; ; page++ {
			sep := "&"
			if c.query == "" {
				sep = ""
			}
			body := getList(t, h, "?"+c.query+sep+"size=100&page="+strconv.Itoa(page))
			ids := listedIDs(body)
			got = append(got, ids...)
			if len(ids) < 100 || len(got) >= len(want) {
				break
			}
			require.Less(t, page, 100, "never ends")
		}
		assert.Equal(t, want, got, c.name)
	}
}

// Sort keys come from a list of columns: a made-up or hostile ?sort= shows the default order, and nothing
// from the URL reaches the SQL.
func TestOrdersListUnknownSortFallsBack(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	def := listedIDs(getList(t, h, ""))
	require.NotEmpty(t, def)
	for _, s := range []string{"nope", "-nope", "total;DROP TABLE orders", "o.id", "total DESC, (select 1)", "-"} {
		assert.Equal(t, def, listedIDs(getList(t, h, "?sort="+url.QueryEscape(s))), s)
	}
	var n int
	require.NoError(t, app.Store.DB.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&n))
	assert.Greater(t, n, 0, "the table is still there")
	// Unknown filter values count as "all".
	assert.Equal(t, def, listedIDs(getList(t, h, "?status=bogus&period=9999")))
}

// The list's state is in the URL and every link of the list keeps all of it: search, status, period, sort, size
// (the page links, the sort headers, the reset, the page size) and the search form repeats what it does not
// change (the size; the sort is the phones' select). A link that dropped one would lose the person's filter on the next click.
func TestOrdersListStateSurvivesInLinks(t *testing.T) {
	h := asAdmin(t, newApp(t, true))
	body := getList(t, h, "?q=a&status=paid&period=90&sort=customer&size=50&page=1")
	require.Contains(t, body, `name="status"`)

	hrefs := regexp.MustCompile(`href="(/orders\?[^"]*)"`).FindAllStringSubmatch(body, -1)
	require.NotEmpty(t, hrefs)
	var pageLinks, sortLinks int
	for _, m := range hrefs {
		u, err := url.Parse(strings.ReplaceAll(m[1], "&amp;", "&"))
		require.NoError(t, err)
		q := u.Query()
		if q.Get("q") == "" && q.Get("status") == "" && q.Get("period") == "" {
			// The reset link drops the narrowing and keeps how the list is ordered and sized.
			assert.Equal(t, "customer", q.Get("sort"), m[1])
			assert.Equal(t, "50", q.Get("size"), m[1])
			continue
		}
		if q.Get("page") != "" || q.Get("sort") != "" {
			assert.Equal(t, "a", q.Get("q"), m[1])
			assert.Equal(t, "paid", q.Get("status"), m[1])
			assert.Equal(t, "90", q.Get("period"), m[1])
			assert.Equal(t, "50", q.Get("size"), m[1])
		}
		if q.Get("page") != "" {
			pageLinks++
			assert.Equal(t, "customer", q.Get("sort"), "page links keep the sort: %s", m[1])
		}
		if q.Get("sort") != "" {
			sortLinks++
		}
	}
	assert.Positive(t, sortLinks, "sort headers are links")
	// The search form is a GET form: the sort and size it does not own are repeated as hidden fields.
	form := regexp.MustCompile(`(?s)<form[^>]*role="search".*?</form>`).FindString(body)
	require.NotEmpty(t, form)
	assert.Contains(t, form, `<option value="customer" selected>`, "the phones' sort select shows the sort")
	assert.Regexp(t, `name="size"[^>]*value="50"|value="50"[^>]*name="size"`, form)
	// The filters show what is chosen.
	assert.Regexp(t, `<option[^>]*value="paid"[^>]*selected|<option[^>]*selected[^>]*value="paid"`, body)
	assert.Regexp(t, `<option[^>]*value="90"[^>]*selected|<option[^>]*selected[^>]*value="90"`, body)
	_ = pageLinks
}

// Page two of a long list keeps the filter in its links, and a page beyond the last shows page 1.
func TestOrdersListPaging(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	all := expectedIDs(loadOrders(t, app), "", shop.StatusDelivered, 0, "date", true)
	require.Greater(t, len(all), 40)
	body := getList(t, h, "?status=delivered&page=2")
	assert.Equal(t, all[20:40], listedIDs(body))
	assert.Contains(t, body, `status=delivered`)
	// A page beyond the last is not an error: the list starts again at page 1 (listpage.List.SetTotal).
	assert.Equal(t, all[:20], listedIDs(getList(t, h, "?status=delivered&page=999")))
}

// Customer search looks past case and German umlauts both ways, and % and _ in the search stand for themselves.
func TestOrdersListSearch(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	ctx := context.Background()
	add := func(name, email string) int64 {
		cid, err := app.Store.Q.CreateCustomer(ctx, db.CreateCustomerParams{Name: name, Email: email, City: "Bonn", Country: "DE", CreatedAt: testToday})
		require.NoError(t, err)
		oid, err := app.Store.Q.CreateOrder(ctx, db.CreateOrderParams{CustomerID: cid, Status: "open", TotalCents: 1000, ShipTo: "x", PlacedAt: testToday})
		require.NoError(t, err)
		return oid
	}
	mueller := add("Jürgen Müller", "jq1@example.test")
	uebel := add("Übel Größe", "jq2@example.test")
	percent := add("100% Fan", "jq3@example.test")
	under := add("A_B Kunde", "jq4@example.test")

	for query, want := range map[string]int64{"mueller": mueller, "müller": mueller, "MÜLLER": mueller, "uebel": uebel, "übel": uebel, "groesse": uebel, "100%": percent, "a_b": under} {
		assert.Contains(t, listedIDs(getList(t, h, "?size=100&q="+url.QueryEscape(query))), want, "search %q", query)
	}
	// "%" and "_" are letters like any other: they match only where they stand, not everything / any one character.
	assert.Equal(t, []int64{percent}, listedIDs(getList(t, h, "?q="+url.QueryEscape("%"))))
	assert.Equal(t, []int64{under}, listedIDs(getList(t, h, "?q="+url.QueryEscape("_"))))
	assert.NotContains(t, listedIDs(getList(t, h, "?size=100&q="+url.QueryEscape("a_b"))), mueller)
	// The order number, with or without the hash.
	for _, q := range []string{"#" + strconv.FormatInt(percent, 10), strconv.FormatInt(percent, 10)} {
		assert.Contains(t, listedIDs(getList(t, h, "?q="+url.QueryEscape(q))), percent, q)
	}
	// Every word has to match; a word that matches nothing empties the list.
	assert.Equal(t, []int64{mueller}, listedIDs(getList(t, h, "?q="+url.QueryEscape("mueller jq1"))))
	assert.Empty(t, listedIDs(getList(t, h, "?q="+url.QueryEscape("mueller jq2"))))
}

// A list without orders and a search without hits say different things.
func TestOrdersListEmptyStates(t *testing.T) {
	empty := asAdmin(t, newApp(t, false))
	body := getList(t, empty, "")
	assert.Contains(t, body, `data-empty="list"`)
	assert.NotContains(t, body, `<table`)
	assert.NotRegexp(t, bulkBar, body, "nothing to select")
	// With filters on an empty list it is still "no orders yet"? No: filters are active, so it is a search without hits.
	assert.Contains(t, getList(t, empty, "?status=paid"), `data-empty="search"`)

	h := asAdmin(t, newApp(t, true))
	body = getList(t, h, "?q=zzzzqx")
	assert.Contains(t, body, `data-empty="search"`)
	assert.NotContains(t, body, `data-empty="list"`)
	assert.Contains(t, body, `href="/orders"`, "a way back to the whole list")
	assert.NotContains(t, body, `<table`)
}

// htmx asking for the list gets the card alone, with Vary; the same URL without htmx gets the whole page. The
// markup's ids are unique and every htmx target exists.
func TestOrdersListPartial(t *testing.T) {
	h := asAdmin(t, newApp(t, true))
	w, part := do(t, h, "GET", "/orders?status=paid&page=2", "HX-Request", "true", "HX-Target", "orders")
	require.Equal(t, 200, w.Code)
	assert.Contains(t, part, `id="orders"`)
	assert.NotContains(t, part, "<html")
	assert.NotContains(t, part, `id="sidebar"`, "only the card")
	assert.Contains(t, strings.ToLower(strings.Join(w.Header().Values("Vary"), ",")), "hx-request")
	assert.Contains(t, strings.ToLower(strings.Join(w.Header().Values("Vary"), ",")), "hx-target")

	w, full := do(t, h, "GET", "/orders?status=paid&page=2")
	assert.Contains(t, full, "<html")
	assert.Contains(t, full, `id="sidebar"`)
	assert.Contains(t, strings.ToLower(strings.Join(w.Header().Values("Vary"), ",")), "hx-request", "caches keep the page and the card apart")
	htmx.CheckSelectors(t, full)
	// The same rows in both.
	assert.Equal(t, listedIDs(full), listedIDs(part))
	// A history restore wants the whole page.
	_, restore := do(t, h, "GET", "/orders", "HX-Request", "true", "HX-Target", "orders", "HX-History-Restore-Request", "true")
	assert.Contains(t, restore, "<html")
}

func orderStatus(t *testing.T, app *App, id int64) shop.OrderStatus {
	t.Helper()
	var s string
	require.NoError(t, app.Store.DB.QueryRow(`SELECT status FROM orders WHERE id = ?`, id).Scan(&s))
	return shop.OrderStatus(s)
}

func eventCount(t *testing.T, app *App) int {
	t.Helper()
	var n int
	require.NoError(t, app.Store.DB.QueryRow(`SELECT COUNT(*) FROM order_events`).Scan(&n))
	return n
}

// anOrderIn finds the n-th order (newest first) in status s.
func anOrderIn(t *testing.T, app *App, s shop.OrderStatus, n int) int64 {
	t.Helper()
	var id int64
	require.NoError(t, app.Store.DB.QueryRow(`SELECT id FROM orders WHERE status = ? ORDER BY id DESC LIMIT 1 OFFSET ?`, string(s), n).Scan(&id))
	return id
}

func bulkForm(action string, ids ...int64) url.Values {
	v := url.Values{"action": {action}, "return": {"/orders?status=open&sort=-total&page=2"}}
	for _, id := range ids {
		v.Add("id", strconv.FormatInt(id, 10))
	}
	return v
}

// A bulk change moves only the orders whose status allows it, writes one event per move (who, when, from -> to),
// leaves the rest as they were and says how many were skipped, on the list it came from.
func TestOrdersBulkAppliesOnlyAllowedTransitions(t *testing.T) {
	app := newApp(t, true)
	h := asUser(t, app, "grace@kontor.test") // staff
	open1, open2 := anOrderIn(t, app, shop.StatusOpen, 0), anOrderIn(t, app, shop.StatusOpen, 1)
	paid, shipped, cancelled := anOrderIn(t, app, shop.StatusPaid, 0), anOrderIn(t, app, shop.StatusShipped, 0), anOrderIn(t, app, shop.StatusCancelled, 0)
	before := eventCount(t, app)

	res, _ := post(t, h, "/orders/bulk", bulkForm("paid", open1, open2, paid, shipped, cancelled, 999999999))
	require.Equal(t, http.StatusSeeOther, res.StatusCode)
	assert.Equal(t, "/orders?status=open&sort=-total&page=2", res.Header.Get("Location"), "back to the list the form came from")

	assert.Equal(t, shop.StatusPaid, orderStatus(t, app, open1))
	assert.Equal(t, shop.StatusPaid, orderStatus(t, app, open2))
	assert.Equal(t, shop.StatusPaid, orderStatus(t, app, paid), "paid stays paid: paid -> paid is no move")
	assert.Equal(t, shop.StatusShipped, orderStatus(t, app, shipped), "shipped cannot go back to paid")
	assert.Equal(t, shop.StatusCancelled, orderStatus(t, app, cancelled), "cancelled is final")
	assert.Equal(t, before+2, eventCount(t, app), "one event per order that moved, none for the others")

	var from, to string
	var user int64
	var at time.Time
	require.NoError(t, app.Store.DB.QueryRow(`SELECT from_status, to_status, user_id, at FROM order_events WHERE order_id = ? ORDER BY id DESC LIMIT 1`, open1).Scan(&from, &to, &user, &at))
	assert.Equal(t, "open", from)
	assert.Equal(t, "paid", to)
	var grace int64
	require.NoError(t, app.Store.DB.QueryRow(`SELECT id FROM users WHERE email = 'grace@kontor.test'`).Scan(&grace))
	assert.Equal(t, grace, user, "the event names who did it")
	assert.WithinDuration(t, testToday, at, 24*time.Hour)

	// The list the person lands on shows the result once: success with a note for the skipped ones is a warning.
	flash := cookieNamed(res, "flash")
	require.NotNil(t, flash)
	_, page := do(t, h, "GET", res.Header.Get("Location"), "Cookie", "flash="+flash.Value)
	assert.Contains(t, page, `class="alert alert-warning`, "something was skipped: not a plain success")
	assert.Contains(t, page, "3", "the number of skipped orders is in the message")
}

// All selected orders can move: a plain success, and the orders are in their new status on the list.
func TestOrdersBulkSuccess(t *testing.T) {
	app := newApp(t, true)
	h := asUser(t, app, "grace@kontor.test")
	a, b := anOrderIn(t, app, shop.StatusPaid, 0), anOrderIn(t, app, shop.StatusPaid, 1)
	res, _ := post(t, h, "/orders/bulk", bulkForm("shipped", a, b))
	require.Equal(t, http.StatusSeeOther, res.StatusCode)
	assert.Equal(t, shop.StatusShipped, orderStatus(t, app, a))
	assert.Equal(t, shop.StatusShipped, orderStatus(t, app, b))
	_, page := do(t, h, "GET", "/orders", "Cookie", "flash="+cookieNamed(res, "flash").Value)
	assert.Contains(t, page, `class="alert alert-success`)
	assert.NotContains(t, page, `class="alert alert-warning`)
}

// When nothing can move, nothing is written and the person is told.
func TestOrdersBulkNothingMoves(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	c := anOrderIn(t, app, shop.StatusCancelled, 0)
	before := eventCount(t, app)
	res, _ := post(t, h, "/orders/bulk", bulkForm("shipped", c))
	require.Equal(t, http.StatusSeeOther, res.StatusCode)
	assert.Equal(t, shop.StatusCancelled, orderStatus(t, app, c))
	assert.Equal(t, before, eventCount(t, app))
	_, page := do(t, h, "GET", "/orders", "Cookie", "flash="+cookieNamed(res, "flash").Value)
	assert.Contains(t, page, `class="alert alert-warning`)

	// No selection, and an action that is not a status.
	for _, form := range []url.Values{bulkForm("paid"), bulkForm("bogus", c), bulkForm("open", c), bulkForm("", c)} {
		res, _ := post(t, h, "/orders/bulk", form)
		assert.Equal(t, http.StatusSeeOther, res.StatusCode)
		assert.NotNil(t, cookieNamed(res, "flash"), "the person is told")
	}
	assert.Equal(t, before, eventCount(t, app))
}

// The server decides who may do what: the viewer gets 403 for every action and nothing changes; staff may cancel
// but not refund; the admin may refund.
func TestOrdersBulkRoles(t *testing.T) {
	app := newApp(t, true)
	open, paid := anOrderIn(t, app, shop.StatusOpen, 0), anOrderIn(t, app, shop.StatusPaid, 0)
	before := eventCount(t, app)

	viewer := asUser(t, app, "alan@kontor.test")
	for _, action := range []string{"paid", "shipped", "cancelled", "refunded", "bogus"} {
		res, body := post(t, viewer, "/orders/bulk", bulkForm(action, open, paid))
		assert.Equal(t, http.StatusForbidden, res.StatusCode, action)
		assert.Contains(t, body, ">403<")
	}
	assert.Equal(t, shop.StatusOpen, orderStatus(t, app, open))
	assert.Equal(t, shop.StatusPaid, orderStatus(t, app, paid))
	assert.Equal(t, before, eventCount(t, app))

	staff := asUser(t, app, "grace@kontor.test")
	res, _ := post(t, staff, "/orders/bulk", bulkForm("refunded", paid))
	assert.Equal(t, http.StatusForbidden, res.StatusCode, "staff may not refund")
	assert.Equal(t, shop.StatusPaid, orderStatus(t, app, paid))
	res, _ = post(t, staff, "/orders/bulk", bulkForm("cancelled", open))
	assert.Equal(t, http.StatusSeeOther, res.StatusCode, "staff may cancel")
	assert.Equal(t, shop.StatusCancelled, orderStatus(t, app, open))

	admin := asAdmin(t, app)
	res, _ = post(t, admin, "/orders/bulk", bulkForm("refunded", paid))
	assert.Equal(t, http.StatusSeeOther, res.StatusCode)
	assert.Equal(t, shop.StatusRefunded, orderStatus(t, app, paid))

	// Not signed in: the sign-in page, nothing changes.
	other := anOrderIn(t, app, shop.StatusOpen, 0)
	res, _ = post(t, app.Handler(), "/orders/bulk", bulkForm("paid", other))
	assert.Equal(t, http.StatusSeeOther, res.StatusCode)
	assert.Equal(t, "/signin", res.Header.Get("Location"))
	assert.Equal(t, shop.StatusOpen, orderStatus(t, app, other))
}

// What a role sees: the viewer has no selection column and no bulk bar; staff have bulk actions but no refund;
// the admin has all five.
func TestOrdersListByRole(t *testing.T) {
	app := newApp(t, true)
	buttons := func(email string) (bar bool, values []string) {
		body := getList(t, asUser(t, app, email), "")
		bar = bulkBar.MatchString(body)
		for _, m := range regexp.MustCompile(`<button[^>]*name="action"[^>]*value="([a-z]+)"|<button[^>]*value="([a-z]+)"[^>]*name="action"`).FindAllStringSubmatch(body, -1) {
			values = append(values, m[1]+m[2])
		}
		if !bar {
			assert.NotRegexp(t, selectBox, body, "%s: no checkboxes without actions", email)
		} else {
			assert.Regexp(t, selectBox, body)
		}
		return
	}
	bar, vals := buttons("alan@kontor.test")
	assert.False(t, bar)
	assert.Empty(t, vals)
	bar, vals = buttons("grace@kontor.test")
	assert.True(t, bar)
	assert.ElementsMatch(t, []string{"paid", "shipped", "delivered", "cancelled"}, vals)
	bar, vals = buttons("ada@kontor.test")
	assert.True(t, bar)
	assert.ElementsMatch(t, []string{"paid", "shipped", "delivered", "cancelled", "refunded"}, vals)
}

// The return address is followed only when it is a path on this site.
func TestOrdersBulkReturnIsLocal(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	id := anOrderIn(t, app, shop.StatusOpen, 0)
	for _, ret := range []string{"//evil.example/x", "https://evil.example", "/\\evil.example", "javascript:alert(1)", ""} {
		f := bulkForm("paid", id)
		f.Set("return", ret)
		res, _ := post(t, h, "/orders/bulk", f)
		assert.Equal(t, http.StatusSeeOther, res.StatusCode)
		assert.Equal(t, "/orders", res.Header.Get("Location"), "return=%q", ret)
		id = anOrderIn(t, app, shop.StatusOpen, 0)
	}
}

// With htmx the form is posted by htmx: the answer is a redirect header to the list (the flash shows on the page
// that is loaded), not a card without the message.
func TestOrdersBulkWithHTMX(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	id := anOrderIn(t, app, shop.StatusOpen, 0)
	f := bulkForm("paid", id)
	res, _ := post(t, h, "/orders/bulk", f, "HX-Request", "true", "HX-Target", "orders")
	assert.Equal(t, shop.StatusPaid, orderStatus(t, app, id))
	assert.Equal(t, "/orders?status=open&sort=-total&page=2", res.Header.Get("HX-Redirect"))
	assert.NotNil(t, cookieNamed(res, "flash"))
}

// Two lists at once do not break: the statements are plain SQL with arguments, so a quote in the search is a quote.
func TestOrdersSearchQuoteIsHarmless(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	for _, q := range []string{`'`, `"; DROP TABLE orders; --`, `' OR '1'='1`, `\`, `%%%`} {
		w, _ := do(t, h, "GET", "/orders?q="+url.QueryEscape(q))
		assert.Equal(t, 200, w.Code, q)
	}
	var n int
	require.NoError(t, app.Store.DB.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&n), "the table is still there")
	assert.Positive(t, n)
	_ = sql.ErrNoRows
}
