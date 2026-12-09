package main

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/locale"
)

// Tests of the order page (A-4). Orders that a test changes are made for it (placeOrder), so the seed is only
// read, and what the right answer is comes from the tables below, written out by hand, not from shop.

const (
	detailStaffEmail  = "grace@kontor.test"
	detailViewerEmail = "alan@kontor.test"
)

// placeOrder inserts an order in status s with two known lines and the event that placed it, and returns its
// number and total.
func placeOrder(t *testing.T, app *App, s shop.OrderStatus) (id, total int64) {
	t.Helper()
	db := app.Store.DB
	_, err := db.Exec(`INSERT OR IGNORE INTO customers (name, email, city, country, created_at) VALUES ('Test Kunde', 'kunde@test.test', 'Teststadt', 'DE', '2026-01-01 00:00:00')`)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT OR IGNORE INTO products (sku, name, price_cents, stock, created_at) VALUES ('TEST-1', 'Testprodukt', 1999, 5, '2026-01-01 00:00:00')`)
	require.NoError(t, err)
	var customer, product int64
	require.NoError(t, db.QueryRow(`SELECT id FROM customers ORDER BY id LIMIT 1`).Scan(&customer))
	require.NoError(t, db.QueryRow(`SELECT id FROM products ORDER BY id LIMIT 1`).Scan(&product))
	total = 2*1999 + 1*450
	res, err := db.Exec(`INSERT INTO orders (customer_id, status, total_cents, ship_to, placed_at) VALUES (?, ?, ?, 'Testweg 1, 12345 Teststadt', '2026-11-14 09:30:00')`, customer, string(s), total)
	require.NoError(t, err)
	id, _ = res.LastInsertId()
	_, err = db.Exec(`INSERT INTO order_items (order_id, product_id, quantity, unit_price_cents) VALUES (?, ?, 2, 1999), (?, ?, 1, 450)`, id, product, id, product)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO order_events (order_id, user_id, at, from_status, to_status) VALUES (?, NULL, '2026-11-14 09:30:00', NULL, 'open')`, id)
	require.NoError(t, err)
	return id, total
}

func orderStatusOf(t *testing.T, app *App, id int64) shop.OrderStatus {
	t.Helper()
	var s string
	require.NoError(t, app.Store.DB.QueryRow(`SELECT status FROM orders WHERE id = ?`, id).Scan(&s))
	return shop.OrderStatus(s)
}

func orderEventCount(t *testing.T, app *App, id int64) int {
	t.Helper()
	var n int
	require.NoError(t, app.Store.DB.QueryRow(`SELECT count(*) FROM order_events WHERE order_id = ?`, id).Scan(&n))
	return n
}

var moveButtonRe = regexp.MustCompile(`data-move="([a-z]+)"`)

// offeredMoves are the statuses of the buttons on a page, sorted as they appear.
func offeredMoves(body string) []string {
	var out []string
	for _, m := range moveButtonRe.FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}
	return out
}

func postMove(t *testing.T, h http.Handler, id int64, from, to string, header ...string) (*http.Response, string) {
	t.Helper()
	return post(t, h, "/orders/"+strconv.FormatInt(id, 10)+"/status", url.Values{"from": {from}, "to": {to}}, header...)
}

// The page shows the order's data, and the total is what the lines add up to, computed here from the database
// by its own query rather than read from the stored total.
func TestOrderPageShowsTheOrder(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	var id int64
	require.NoError(t, app.Store.DB.QueryRow(`SELECT id FROM orders WHERE status = 'paid' ORDER BY id LIMIT 1`).Scan(&id))
	var sum, lines int64
	var customer int64
	var name, email string
	require.NoError(t, app.Store.DB.QueryRow(`SELECT sum(quantity * unit_price_cents), count(*) FROM order_items WHERE order_id = ?`, id).Scan(&sum, &lines))
	require.NoError(t, app.Store.DB.QueryRow(`SELECT c.id, c.name, c.email FROM customers c JOIN orders o ON o.customer_id = c.id WHERE o.id = ?`, id).Scan(&customer, &name, &email))

	w, body := do(t, h, "GET", fmt.Sprintf("/orders/%d", id))
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, body, fmt.Sprintf("<title>Order #%d", id), "the meta title names the order")
	assert.Contains(t, body, fmt.Sprintf(`href="/customers/%d"`, customer), "the customer is a link")
	assert.Contains(t, body, name)
	assert.Contains(t, body, email)
	assert.Contains(t, body, `data-status="paid"`, "the status badge")
	assert.Equal(t, int(lines), strings.Count(body, "<tr><td data-label="), "one table row per line")
	assert.Contains(t, body, `data-total>`+locale.English.Cents(sum, "EUR")+`<`, "the total is the lines added up")

	// German: the same page in German, money in German format.
	_, de := do(t, h, "GET", fmt.Sprintf("/orders/%d", id), "Accept-Language", "de-DE")
	assert.Contains(t, de, fmt.Sprintf("<title>Bestellung #%d", id))
	assert.Contains(t, de, `data-total>`+locale.German.Cents(sum, "EUR")+`<`)
}

// Which buttons a role sees on an order in each status. The table is the product rule of AD-8 and AD-9 written
// out: admin all moves, staff all but refunding, viewer none.
func TestOrderPageOffersOnlyAllowedMoves(t *testing.T) {
	app := newApp(t, false)
	want := map[string]map[shop.OrderStatus][]string{
		adminEmail: {
			shop.StatusOpen: {"paid", "cancelled"}, shop.StatusPaid: {"shipped", "refunded"}, shop.StatusShipped: {"delivered"},
			shop.StatusDelivered: nil, shop.StatusCancelled: nil, shop.StatusRefunded: nil,
		},
		detailStaffEmail: {
			shop.StatusOpen: {"paid", "cancelled"}, shop.StatusPaid: {"shipped"}, shop.StatusShipped: {"delivered"},
			shop.StatusDelivered: nil, shop.StatusCancelled: nil, shop.StatusRefunded: nil,
		},
		detailViewerEmail: {
			shop.StatusOpen: nil, shop.StatusPaid: nil, shop.StatusShipped: nil,
			shop.StatusDelivered: nil, shop.StatusCancelled: nil, shop.StatusRefunded: nil,
		},
	}
	ids := map[shop.OrderStatus]int64{}
	for _, s := range shop.Statuses {
		ids[s], _ = placeOrder(t, app, s)
	}
	for email, perStatus := range want {
		h := asUser(t, app, email)
		for s, moves := range perStatus {
			w, body := do(t, h, "GET", fmt.Sprintf("/orders/%d", ids[s]))
			require.Equal(t, http.StatusOK, w.Code)
			assert.ElementsMatch(t, moves, offeredMoves(body), "%s sees these moves on a %s order", email, s)
		}
	}
	// A destructive move asks first; an ordinary one does not.
	_, body := do(t, asAdmin(t, app), "GET", fmt.Sprintf("/orders/%d", ids[shop.StatusOpen]))
	assert.Regexp(t, `data-move="cancelled"[^>]*data-kit-confirm=|data-kit-confirm="[^"]*"[^>]*data-move="cancelled"`, body)
	assert.NotRegexp(t, `data-move="paid"[^>]*data-kit-confirm`, body)
}

// Every role x from x to: the server accepts exactly the legal moves the role may make. A move the role may not
// make is 403, a move that does not exist from that status is 409, and in both nothing is written.
func TestOrderMoveMatrix(t *testing.T) {
	app := newApp(t, false)
	legal := map[shop.OrderStatus][]shop.OrderStatus{
		shop.StatusOpen: {shop.StatusPaid, shop.StatusCancelled}, shop.StatusPaid: {shop.StatusShipped, shop.StatusRefunded},
		shop.StatusShipped: {shop.StatusDelivered},
	}
	mayDo := func(email string, to shop.OrderStatus) bool { // by the roles' rules, not by shop.Role
		switch email {
		case adminEmail:
			return true
		case detailStaffEmail:
			return to != shop.StatusRefunded
		}
		return false
	}
	isLegal := func(from, to shop.OrderStatus) bool {
		for _, n := range legal[from] {
			if n == to {
				return true
			}
		}
		return false
	}
	for _, email := range []string{adminEmail, detailStaffEmail, detailViewerEmail} {
		h := asUser(t, app, email)
		for _, from := range shop.Statuses {
			for _, to := range shop.Statuses {
				if to == shop.StatusOpen {
					continue // nothing moves into open; its own test below
				}
				id, _ := placeOrder(t, app, from)
				before := orderEventCount(t, app, id)
				res, body := postMove(t, h, id, string(from), string(to))
				name := fmt.Sprintf("%s: %s -> %s", email, from, to)
				switch {
				case !mayDo(email, to):
					assert.Equal(t, http.StatusForbidden, res.StatusCode, name)
					assert.Contains(t, body, ">403<", name)
				case !isLegal(from, to):
					assert.Equal(t, http.StatusConflict, res.StatusCode, name)
				default:
					assert.Equal(t, http.StatusSeeOther, res.StatusCode, name)
					assert.Equal(t, fmt.Sprintf("/orders/%d", id), res.Header.Get("Location"), name)
					assert.Equal(t, to, orderStatusOf(t, app, id), name)
					assert.Equal(t, before+1, orderEventCount(t, app, id), name)
					continue
				}
				assert.Equal(t, from, orderStatusOf(t, app, id), "%s changed nothing", name)
				assert.Equal(t, before, orderEventCount(t, app, id), "%s wrote no event", name)
			}
		}
	}
}

// A move writes the event with who and when and from -> to, and the page lists the history newest first, also
// when two events have the same time (the app's clock is fixed in tests), and tells the person with a flash.
func TestOrderMoveWritesEventAndTimeline(t *testing.T) {
	app := newApp(t, false)
	id, _ := placeOrder(t, app, shop.StatusOpen)
	admin, staff := asAdmin(t, app), asUser(t, app, detailStaffEmail)

	res, _ := postMove(t, staff, id, "open", "paid")
	require.Equal(t, http.StatusSeeOther, res.StatusCode)
	flash := cookieNamed(res, "flash")
	require.NotNil(t, flash, "the person is told")
	w, page := do(t, staff, "GET", res.Header.Get("Location"), "Cookie", "flash="+flash.Value)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, page, `class="alert alert-success`)
	res, _ = postMove(t, admin, id, "paid", "shipped")
	require.Equal(t, http.StatusSeeOther, res.StatusCode)

	var who, from, to string
	var at time.Time
	require.NoError(t, app.Store.DB.QueryRow(`SELECT u.email, e.from_status, e.to_status, e.at FROM order_events e JOIN users u ON u.id = e.user_id WHERE e.order_id = ? AND e.to_status = 'paid'`, id).Scan(&who, &from, &to, &at))
	assert.Equal(t, detailStaffEmail, who)
	assert.Equal(t, "open", from)
	assert.Equal(t, "paid", to)
	assert.True(t, at.Equal(time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)), "the time is the app's clock, got %s", at)

	_, page = do(t, admin, "GET", fmt.Sprintf("/orders/%d", id))
	// Names in the history, in the order they appear: the newest event (Ada, shipped) first, then Grace (paid),
	// then the order being placed, which has no name.
	hist := page[strings.Index(page, "kit-history"):]
	ada, grace := strings.Index(hist, "Ada"), strings.Index(hist, "Grace")
	placed := strings.LastIndex(hist, "<li")
	require.True(t, ada > 0 && grace > 0, "both names are in the history")
	assert.Less(t, ada, grace, "newest first")
	assert.Less(t, grace, placed, "the placing event is last")
	assert.Equal(t, 3, strings.Count(hist, "<li class="), "placed, paid, shipped")
}

// Somebody else moved the order first: 409 with the order as it is now, nothing written for this request.
func TestOrderMoveConflict(t *testing.T) {
	app := newApp(t, false)
	id, _ := placeOrder(t, app, shop.StatusOpen)
	other, mine := asUser(t, app, detailStaffEmail), asAdmin(t, app)

	// Both people have the page with the buttons for "open" in front of them. The other one is quicker.
	res, _ := postMove(t, other, id, "open", "paid")
	require.Equal(t, http.StatusSeeOther, res.StatusCode)
	events := orderEventCount(t, app, id)

	res, body := postMove(t, mine, id, "open", "cancelled")
	assert.Equal(t, http.StatusConflict, res.StatusCode)
	assert.Contains(t, body, `class="alert alert-warning`, "a clear message")
	assert.Contains(t, body, `data-status="paid"`, "the current state is shown")
	assert.Contains(t, body, `data-move="shipped"`, "with the buttons that fit it")
	assert.NotContains(t, body, `data-move="cancelled"`)
	assert.Equal(t, shop.StatusPaid, orderStatusOf(t, app, id), "the other change stands")
	assert.Equal(t, events, orderEventCount(t, app, id), "nothing was written")

	// The same request twice (a double click): the second is a conflict, one event only.
	id2, _ := placeOrder(t, app, shop.StatusOpen)
	r1, _ := postMove(t, mine, id2, "open", "paid")
	r2, _ := postMove(t, mine, id2, "open", "paid")
	assert.Equal(t, http.StatusSeeOther, r1.StatusCode)
	assert.Equal(t, http.StatusConflict, r2.StatusCode)
	assert.Equal(t, 2, orderEventCount(t, app, id2), "placed and paid, once")
}

// Many requests for the same move at the same time: exactly one wins, the others get 409, one event is written.
func TestOrderMoveRace(t *testing.T) {
	app := newApp(t, false)
	id, _ := placeOrder(t, app, shop.StatusOpen)
	h := asAdmin(t, app)
	const n = 8
	codes := make([]int, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, _ := postMove(t, h, id, "open", "paid")
			codes[i] = res.StatusCode
		}()
	}
	wg.Wait()
	won, lost := 0, 0
	for _, c := range codes {
		switch c {
		case http.StatusSeeOther:
			won++
		case http.StatusConflict:
			lost++
		}
	}
	assert.Equal(t, 1, won, "codes %v", codes)
	assert.Equal(t, n-1, lost, "codes %v", codes)
	assert.Equal(t, 2, orderEventCount(t, app, id))
}

// A form that names no valid move is 422 and changes nothing; whoever may change nothing gets 403 even then.
func TestOrderMoveBadForm(t *testing.T) {
	app := newApp(t, false)
	id, _ := placeOrder(t, app, shop.StatusOpen)
	admin := asAdmin(t, app)
	for name, form := range map[string]url.Values{
		"to open":      {"from": {"paid"}, "to": {"open"}},
		"unknown to":   {"from": {"open"}, "to": {"lost"}},
		"unknown from": {"from": {"nope"}, "to": {"paid"}},
		"no from":      {"to": {"paid"}},
		"empty":        {},
	} {
		res, body := post(t, admin, fmt.Sprintf("/orders/%d/status", id), form)
		assert.Equal(t, http.StatusUnprocessableEntity, res.StatusCode, name)
		assert.Contains(t, body, `class="alert alert-danger`, name)
	}
	assert.Equal(t, shop.StatusOpen, orderStatusOf(t, app, id))
	assert.Equal(t, 1, orderEventCount(t, app, id))

	res, _ := post(t, asUser(t, app, detailViewerEmail), fmt.Sprintf("/orders/%d/status", id), url.Values{})
	assert.Equal(t, http.StatusForbidden, res.StatusCode, "the viewer is not told about the form")
}

// The viewer's page has no buttons and says so; the others have them. Unknown and malformed numbers are 404 for
// reading and for moving, and each order has one address.
func TestOrderNotFoundAndViewer(t *testing.T) {
	app := newApp(t, false)
	id, _ := placeOrder(t, app, shop.StatusPaid)
	_, body := do(t, asUser(t, app, detailViewerEmail), "GET", fmt.Sprintf("/orders/%d", id))
	assert.Contains(t, body, `data-notice="read-only"`)
	assert.NotContains(t, body, "data-moves")
	assert.NotContains(t, body, "<form method=\"post\" action=\"/orders/")

	admin := asAdmin(t, app)
	for _, bad := range []string{"999999", "0", "-1", "abc", "007", "+7", "1.5", "99999999999999999999", fmt.Sprintf("%d%%20", id)} {
		w, body := do(t, admin, "GET", "/orders/"+bad)
		assert.Equal(t, http.StatusNotFound, w.Code, "GET %s", bad)
		assert.Contains(t, body, ">404<")
		res, _ := post(t, admin, "/orders/"+bad+"/status", url.Values{"from": {"open"}, "to": {"paid"}})
		assert.Equal(t, http.StatusNotFound, res.StatusCode, "POST %s", bad)
	}
	assert.Equal(t, shop.StatusPaid, orderStatusOf(t, app, id))
}

// The list's rows lead to the page.
func TestOrderListLinksToPage(t *testing.T) {
	app := newApp(t, true)
	w, body := do(t, asAdmin(t, app), "GET", "/orders")
	require.Equal(t, http.StatusOK, w.Code)
	m := regexp.MustCompile(`href="(/orders/\d+)"`).FindStringSubmatch(body)
	require.NotNil(t, m)
	w, _ = do(t, asAdmin(t, app), "GET", m[1])
	assert.Equal(t, http.StatusOK, w.Code, m[1])
}
