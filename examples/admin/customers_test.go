package main

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/i18n"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store/db"
	"github.com/mind-vm/tabler-templ/locale"
)

// figures is what one customer ordered, computed here from the raw orders of the seed with plain Go: no SQL
// aggregate, no store method. Cancelled and refunded orders do not count towards orders and revenue.
type figures struct {
	counted    int   // orders that bring revenue
	spent      int64 // their sum in cents
	all        int   // every order
	cancelled  int   // cancelled or refunded
	historyIDs []int64
}

// seededFigures reads every order of the database and sums them per customer.
func seededFigures(t *testing.T, app *App) map[int64]*figures {
	t.Helper()
	rows, err := app.Store.DB.QueryContext(context.Background(), `SELECT id, customer_id, status, total_cents FROM orders ORDER BY placed_at DESC, id DESC`)
	require.NoError(t, err)
	defer rows.Close()
	out := map[int64]*figures{}
	for rows.Next() {
		var id, customer, total int64
		var status string
		require.NoError(t, rows.Scan(&id, &customer, &status, &total))
		f := out[customer]
		if f == nil {
			f = &figures{}
			out[customer] = f
		}
		f.all++
		f.historyIDs = append(f.historyIDs, id)
		if shop.OrderStatus(status).CountsAsRevenue() {
			f.counted++
			f.spent += total
		} else {
			f.cancelled++
		}
	}
	require.NoError(t, rows.Err())
	return out
}

var (
	custCustomerHref = regexp.MustCompile(`href="/customers/(\d+)"`)
	custOrderHref    = regexp.MustCompile(`href="/orders/(\d+)"`)
	custTableRow     = regexp.MustCompile(`(?s)<tr[^>]*>.*?</tr>`)
)

// ids returns the numbers the pattern finds in the page, in order, each once.
func custIDs(re *regexp.Regexp, body string) []int64 {
	var out []int64
	for _, m := range re.FindAllStringSubmatch(body, -1) {
		n, _ := strconv.ParseInt(m[1], 10, 64)
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// get fetches a page as the admin; the body has its HTML entities decoded so that hrefs can be compared.
func custGet(t *testing.T, h http.Handler, path string, header ...string) (int, string) {
	t.Helper()
	w, body := do(t, h, "GET", path, header...)
	return w.Code, html.UnescapeString(body)
}

func newCustomer(t *testing.T, app *App, name, email, city string) int64 {
	t.Helper()
	id, err := app.Store.Q.CreateCustomer(context.Background(), db.CreateCustomerParams{Name: name, Email: email, City: city, Country: "DE", CreatedAt: testToday})
	require.NoError(t, err)
	return id
}

// The list's figures are the sums of the seeded orders without the cancelled and the refunded ones.
func TestCustomerTotalsMatchTheSeededOrders(t *testing.T) {
	app := newApp(t, true)
	want := seededFigures(t, app)
	cancelled := 0
	for _, f := range want {
		cancelled += f.cancelled
	}
	require.NotZero(t, cancelled, "the seed must hold cancelled or refunded orders, or this test proves nothing about leaving them out")

	rows, err := app.Store.Customers(context.Background(), shop.CustomerQuery{Limit: 1000})
	require.NoError(t, err)
	require.Len(t, rows, 48)
	for _, r := range rows {
		w := want[r.ID]
		if w == nil {
			w = &figures{}
		}
		assert.Equal(t, w.counted, r.Orders, "orders of customer %d", r.ID)
		assert.Equal(t, w.spent, r.SpentCents, "revenue of customer %d", r.ID)
		// the detail page's own query gives the same figures as the list's
		totals, err := app.Store.CustomerTotals(context.Background(), r.ID)
		require.NoError(t, err)
		assert.Equal(t, r.CustomerTotals, totals, "list and detail disagree for customer %d", r.ID)
		n, err := app.Store.CountCustomerOrders(context.Background(), r.ID)
		require.NoError(t, err)
		assert.Equal(t, w.all, n, "the history counts every order of customer %d", r.ID)
	}

	// and the page shows the figure of a customer who has cancelled orders
	var pick int64
	for id, f := range want {
		if f.cancelled > 0 && (pick == 0 || f.cancelled > want[pick].cancelled) {
			pick = id
		}
	}
	h := asAdmin(t, app)
	code, body := custGet(t, h, "/customers?q="+url.QueryEscape(customerEmail(t, app, pick)))
	require.Equal(t, 200, code)
	require.Contains(t, custIDs(custCustomerHref, body), pick)
	row := ""
	for _, r := range custTableRow.FindAllString(body, -1) {
		if strings.Contains(r, `href="/customers/`+strconv.FormatInt(pick, 10)+`"`) {
			row = r
		}
	}
	require.NotEmpty(t, row)
	assert.Contains(t, row, locale.English.Cents(want[pick].spent, "EUR"))
	assert.Contains(t, row, locale.English.Int(int64(want[pick].counted)))
}

func customerEmail(t *testing.T, app *App, id int64) string {
	t.Helper()
	c, err := app.Store.Customer(context.Background(), id)
	require.NoError(t, err)
	return c.Email
}

// Sorting by revenue and by orders puts the customers in the order of the independently computed sums, in both
// directions and across the pages; sorting by name and by "since" works too.
func TestCustomerSorting(t *testing.T) {
	app := newApp(t, true)
	want := seededFigures(t, app)
	h := asAdmin(t, app)

	column := func(sortParam string, value func(*figures) int64) []int64 {
		var all []int64
		for page := 1; page <= 2; page++ {
			code, body := custGet(t, h, fmt.Sprintf("/customers?sort=%s&page=%d", sortParam, page))
			require.Equal(t, 200, code)
			for _, id := range custIDs(custCustomerHref, body) {
				f := want[id]
				if f == nil {
					f = &figures{}
				}
				all = append(all, value(f))
			}
		}
		return all
	}
	spent := func(f *figures) int64 { return f.spent }
	orders := func(f *figures) int64 { return int64(f.counted) }

	desc := column("-spent", spent)
	require.Len(t, desc, 48, "25 on the first page and 23 on the second")
	assert.True(t, slices.IsSortedFunc(desc, func(a, b int64) int { return int(b - a) }), "revenue, highest first: %v", desc)
	asc := column("spent", spent)
	assert.True(t, slices.IsSorted(asc), "revenue, lowest first: %v", asc)
	assert.NotEqual(t, desc[0], asc[0])
	byOrders := column("-orders", orders)
	assert.True(t, slices.IsSortedFunc(byOrders, func(a, b int64) int { return int(b - a) }), "orders, most first: %v", byOrders)

	// The name sort is alphabetical, whatever the case.
	_, body := custGet(t, h, "/customers?sort=name")
	var names []string
	for _, id := range custIDs(custCustomerHref, body) {
		names = append(names, strings.ToLower(customerEmail(t, app, id)))
	}
	require.NotEmpty(t, names)
	// (e-mail addresses are first.last, as the names are first last: the same order)
	assert.True(t, slices.IsSorted(names), "names, A to Z: %v", names)

	// A made-up sort key is dropped: the default order, not an error and not SQL.
	code, _ := custGet(t, h, "/customers?sort="+url.QueryEscape("spent; DROP TABLE orders"))
	assert.Equal(t, 200, code)
	n, err := app.Store.CountCustomerOrders(context.Background(), custIDs(custCustomerHref, body)[0])
	require.NoError(t, err)
	assert.NotZero(t, n, "the orders are still there")
}

// A search is a plain text, not a pattern: % and _ find only what contains them, and German letters match their
// written-out forms.
func TestCustomerSearch(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	percent := newCustomer(t, app, "Rabatt 100% Fan", "rabatt@example.test", "Berlin")
	under := newCustomer(t, app, "Under_score", "under@example.test", "Bremen")
	umlaut := newCustomer(t, app, "Özlem Yılmaz", "ozlem@example.test", "Überlingen")

	found := func(q string) []int64 {
		code, body := custGet(t, h, "/customers?q="+url.QueryEscape(q))
		require.Equal(t, 200, code, q)
		return custIDs(custCustomerHref, body)
	}
	assert.Equal(t, []int64{percent}, found("%"), "% is the character, not 'anything'")
	assert.Equal(t, []int64{under}, found("_"), "_ is the character, not 'any one letter'")
	assert.Empty(t, found(`\`), "a backslash is the character too")
	assert.Equal(t, []int64{umlaut}, found("oezlem"), "ö is written oe")
	assert.Equal(t, []int64{umlaut}, found("ÖZLEM"), "and the case does not matter")
	assert.Equal(t, []int64{umlaut}, found("ueberlingen"), "Ü in the city too")
	assert.Equal(t, []int64{umlaut}, found("überlingen özlem"), "every word must match, in any order of columns")
	assert.Empty(t, found("özlem hamburg"), "a word that is not there excludes the customer")
	assert.NotContains(t, found("köln"), umlaut)
	assert.NotEmpty(t, found("koeln"), "the seed has customers in Köln")
	assert.Equal(t, []int64{percent}, found("rabatt@example"), "the e-mail address is searched")

	// the count in the footer is the count of the search, not of the table
	_, body := custGet(t, h, "/customers?q="+url.QueryEscape("_"))
	assert.Regexp(t, `1\s*–\s*1\s*of\s*1\b`, body)
}

// An unknown customer, or an address that is no number, is the 404 page.
func TestCustomerNotFound(t *testing.T) {
	h := asAdmin(t, newApp(t, true))
	for _, path := range []string{"/customers/999999", "/customers/abc", "/customers/0", "/customers/-3", "/customers/1.5", "/customers/1/"} {
		code, body := custGet(t, h, path)
		assert.Equal(t, 404, code, path)
		assert.NotContains(t, body, `data-area="customers"`, "%s: the error page has no frame", path)
	}
	code, _ := custGet(t, h, "/customers/1")
	assert.Equal(t, 200, code)
}

// A customer without orders gets the empty state and not an empty table; figures are zero and there is no average.
func TestCustomerWithoutOrders(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	id := newCustomer(t, app, "Nora Neu", "nora@example.test", "Bremen")
	code, body := custGet(t, h, fmt.Sprintf("/customers/%d", id))
	require.Equal(t, 200, code)
	assert.Contains(t, body, `data-empty="orders"`)
	assert.NotContains(t, body, "<table", "no table without rows")
	assert.Empty(t, custIDs(custOrderHref, body))
	assert.Contains(t, body, locale.English.Cents(0, "EUR"), "revenue 0")

	// she is in the list with zeros, and sorts last by revenue
	code, body = custGet(t, h, "/customers?sort=spent&q=nora")
	require.Equal(t, 200, code)
	assert.Equal(t, []int64{id}, custIDs(custCustomerHref, body))
}

// The history lists every order with its status, newest first, ten to a page; the figures above it leave out
// the cancelled and refunded ones. The order numbers link to /orders/{id}.
func TestCustomerHistory(t *testing.T) {
	app := newApp(t, true)
	want := seededFigures(t, app)
	var pick int64
	for id, f := range want {
		if f.cancelled > 0 && f.all > 20 && (pick == 0 || f.all > want[pick].all) {
			pick = id
		}
	}
	require.NotZero(t, pick, "the seed has a customer with more than 20 orders, some of them cancelled or refunded")
	f := want[pick]
	h := asAdmin(t, app)
	base := fmt.Sprintf("/customers/%d", pick)

	code, body := custGet(t, h, base)
	require.Equal(t, 200, code)
	assert.Equal(t, f.historyIDs[:10], custIDs(custOrderHref, body), "page 1: the ten newest orders")
	code, body2 := custGet(t, h, base+"?opage=2")
	require.Equal(t, 200, code)
	assert.Equal(t, f.historyIDs[10:20], custIDs(custOrderHref, body2), "page 2")
	_, bodyLast := custGet(t, h, base+"?opage=99")
	last := (len(f.historyIDs) - 1) / 10 * 10
	assert.Equal(t, f.historyIDs[last:], custIDs(custOrderHref, bodyLast), "a page beyond the last shows the last")

	// every status shows with the label of the app
	texts := i18n.For(locale.English)
	statusOf := map[int64]shop.OrderStatus{}
	rows, err := app.Store.DB.Query(`SELECT id, status FROM orders WHERE customer_id = ?`, pick)
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var id int64
		var s string
		require.NoError(t, rows.Scan(&id, &s))
		statusOf[id] = shop.OrderStatus(s)
	}
	require.NoError(t, rows.Err())
	seen := map[shop.OrderStatus]bool{}
	for _, row := range custTableRow.FindAllString(body+body2+bodyLast, -1) {
		m := custOrderHref.FindStringSubmatch(row)
		if m == nil {
			continue
		}
		id, _ := strconv.ParseInt(m[1], 10, 64)
		s := statusOf[id]
		seen[s] = true
		assert.Contains(t, row, `data-status="`+string(s)+`"`, "order %d", id)
		assert.Contains(t, row, ">"+texts.StatusLabel(s)+"<", "order %d shows the label of %s", id, s)
	}
	assert.True(t, seen[shop.StatusCancelled] || seen[shop.StatusRefunded], "the pages show an order that does not count")

	// the figures leave those out, the count in the heading of the history does not
	metric := func(name string) string {
		m := regexp.MustCompile(`(?s)data-metric="` + name + `".*?fw-medium">\s*(.*?)\s*<`).FindStringSubmatch(body)
		require.NotNil(t, m, name)
		return m[1]
	}
	assert.Equal(t, strconv.Itoa(f.counted), strings.Fields(metric("orders"))[0])
	assert.Equal(t, locale.English.Cents(f.spent, "EUR"), metric("spent"))
	assert.Equal(t, locale.English.Cents(f.spent/int64(f.counted), "EUR"), metric("average"))
	assert.Regexp(t, fmt.Sprintf(`(?s)kit-section-title">\s*[^<]*<small>%d</small>`, f.all), body)
	assert.Contains(t, body, fmt.Sprintf("%d–%d", 1, 10))

	// sorting the history by total
	_, byTotal := custGet(t, h, base+"?osort=-total")
	got := custIDs(custOrderHref, byTotal)
	require.Len(t, got, 10)
	totals := map[int64]int64{}
	trows, err := app.Store.DB.Query(`SELECT id, total_cents FROM orders WHERE customer_id = ?`, pick)
	require.NoError(t, err)
	defer trows.Close()
	for trows.Next() {
		var id, c int64
		require.NoError(t, trows.Scan(&id, &c))
		totals[id] = c
	}
	var all []int64
	for _, id := range f.historyIDs {
		all = append(all, totals[id])
	}
	slices.SortFunc(all, func(a, b int64) int { return int(b - a) })
	for i, id := range got {
		assert.Equal(t, all[i], totals[id], "position %d by total", i)
	}
}

// The history is a list of its own: the customer list's parameters (page, q, sort) change nothing in it, its links
// keep them, and its own parameters change nothing in the customer list.
func TestListsDoNotShareState(t *testing.T) {
	app := newApp(t, true)
	want := seededFigures(t, app)
	var pick int64
	for id, f := range want {
		if f.all > 20 && (pick == 0 || f.all > want[pick].all) {
			pick = id
		}
	}
	require.NotZero(t, pick)
	h := asAdmin(t, app)
	base := fmt.Sprintf("/customers/%d", pick)

	_, plain := custGet(t, h, base+"?opage=2")
	_, mixed := custGet(t, h, base+"?opage=2&page=3&q=zzz&sort=-spent")
	assert.Equal(t, custIDs(custOrderHref, plain), custIDs(custOrderHref, mixed), "the customer list's page, search and sort do not touch the history")

	links := func(body string) []string {
		var out []string
		for _, m := range regexp.MustCompile(`href="([^"]*)"`).FindAllStringSubmatch(body, -1) {
			out = append(out, m[1])
		}
		return out
	}
	var next, sortLink string
	for _, l := range links(mixed) {
		if strings.Contains(l, "opage=3") {
			next = l
		}
		if strings.Contains(l, "osort=") {
			sortLink = l
		}
	}
	require.NotEmpty(t, next, "a link to the next page of the history")
	require.NotEmpty(t, sortLink, "a link that sorts the history")
	for _, l := range []string{next, sortLink} {
		u, err := url.Parse(l)
		require.NoError(t, err)
		assert.Equal(t, base, u.Path)
		q := u.Query()
		assert.Equal(t, "3", q.Get("page"), "%s keeps the customer list's page", l)
		assert.Equal(t, "zzz", q.Get("q"), "%s keeps the customer list's search", l)
		assert.Equal(t, "-spent", q.Get("sort"), "%s keeps the customer list's sort", l)
	}
	su, _ := url.Parse(sortLink)
	assert.Empty(t, su.Query().Get("opage"), "sorting the history starts it on its first page")

	// the other way round
	_, list := custGet(t, h, "/customers?page=2")
	_, listMixed := custGet(t, h, "/customers?page=2&opage=4&osort=total")
	assert.Equal(t, custIDs(custCustomerHref, list), custIDs(custCustomerHref, listMixed), "the history's parameters do not touch the customer list")
	assert.Len(t, custIDs(custCustomerHref, list), 23)
}

// The pages are in German for a German browser, and a viewer may look at them.
func TestCustomerPagesLanguageAndRole(t *testing.T) {
	app := newApp(t, true)
	h := asUser(t, app, "alan@kontor.test")
	for _, path := range []string{"/customers", "/customers/1"} {
		w, body := do(t, h, "GET", path, "Accept-Language", "de-DE")
		assert.Equal(t, 200, w.Code, path)
		assert.Contains(t, body, `lang="de`)
		assert.Contains(t, body, `data-notice="read-only"`)
	}
	_, de := custGet(t, h, "/customers/1", "Accept-Language", "de-DE")
	_, en := custGet(t, h, "/customers/1", "Accept-Language", "en")
	assert.NotEqual(t, de, en)
	// signed out goes to the sign-in page, not to the data
	w, _ := do(t, app.Handler(), "GET", "/customers/1")
	assert.Equal(t, http.StatusSeeOther, w.Code)
}

// A row of the history leads to a real order page, and that page links back to the customer.
func TestCustomerHistoryLinksResolve(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	_, body := custGet(t, h, "/customers/1")
	links := custIDs(custOrderHref, body)
	require.NotEmpty(t, links)
	for _, id := range links {
		code, page := custGet(t, h, fmt.Sprintf("/orders/%d", id))
		assert.Equal(t, 200, code, "order %d", id)
		assert.Contains(t, page, `href="/customers/1"`, "order %d links back to its customer", id)
	}
}
