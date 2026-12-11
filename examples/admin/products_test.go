package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/htmx"
)

const staffEmail, viewerEmail = "grace@kontor.test", "alan@kontor.test"

var productFieldIDs = map[string]string{"name": "product-name", "sku": "product-sku", "price": "product-price", "stock": "product-stock"}

// productInputTag is the <input> of a field of the product form.
func productInputTag(t *testing.T, body, field string) string {
	t.Helper()
	m := regexp.MustCompile(`<input[^>]*\bid="` + productFieldIDs[field] + `"[^>]*>`).FindString(body)
	require.NotEmpty(t, m, "input %s", field)
	return m
}

// productFormMarkup is the product form alone, without the sidebar's own forms.
func productFormMarkup(t *testing.T, body string) string {
	t.Helper()
	m := regexp.MustCompile(`(?s)<form[^>]*kit-create.*?</form>`).FindString(body)
	require.NotEmpty(t, m)
	return m
}

// invalidFields are the fields of the form that are marked invalid; each one must point at an element that
// exists (aria-describedby), and no other field may be marked.
func invalidFields(t *testing.T, body string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for field := range productFieldIDs {
		tag := productInputTag(t, body, field)
		invalid := strings.Contains(tag, `aria-invalid="true"`)
		out[field] = invalid
		if invalid {
			d := regexp.MustCompile(`aria-describedby="([^"]+)"`).FindStringSubmatch(tag)
			require.NotNil(t, d, "%s is invalid and linked to its message: %s", field, tag)
			for _, id := range strings.Fields(d[1]) {
				assert.Contains(t, body, `id="`+id+`"`, "%s points at #%s", field, id)
			}
			assert.Contains(t, tag, "is-invalid", field)
		} else {
			assert.NotContains(t, tag, "is-invalid", field)
		}
	}
	return out
}

func allProducts(t *testing.T, app *App) []shop.StoredProduct {
	t.Helper()
	rows, _, err := app.Store.Products(context.Background(), shop.ProductQuery{Limit: 1000})
	require.NoError(t, err)
	return rows
}

func productCount(t *testing.T, app *App) int {
	t.Helper()
	var n int
	require.NoError(t, app.Store.DB.QueryRow("SELECT COUNT(*) FROM products").Scan(&n))
	return n
}

// productByName reads a product directly, bypassing the code under test.
func productBySKU(t *testing.T, app *App, sku string) (id, price, stock int64, name string, found bool) {
	t.Helper()
	err := app.Store.DB.QueryRow("SELECT id, price_cents, stock, name FROM products WHERE sku = ?", sku).Scan(&id, &price, &stock, &name)
	return id, price, stock, name, err == nil
}

var productRowLink = regexp.MustCompile(`<a href="/products/(\d+)"`)

func listedProductIDs(body string) []string {
	var ids []string
	for _, m := range productRowLink.FindAllStringSubmatch(body, -1) {
		ids = append(ids, m[1])
	}
	return ids
}

func productForm(name, sku, price, stock string) url.Values {
	return url.Values{"name": {name}, "sku": {sku}, "price": {price}, "stock": {stock}}
}

// The list shows one page, the stock levels match the database (counted independently), the sort puts the
// dearest first, and a state from the URL that means nothing (unknown sort, page far out) is not an error.
func TestProductsList(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)

	total := productCount(t, app)
	_, body := do(t, h, "GET", "/products")
	assert.Len(t, listedProductIDs(body), 10, "one page of ten")
	assert.Contains(t, body, fmt.Sprint(total), "the range says how many there are")

	for level, where := range map[string]string{"ok": "stock > 10", "low": "stock BETWEEN 1 AND 10", "out": "stock = 0"} {
		var want int
		require.NoError(t, app.Store.DB.QueryRow("SELECT COUNT(*) FROM products WHERE "+where).Scan(&want))
		require.Positive(t, want, level)
		rows, n, err := app.Store.Products(context.Background(), shop.ProductQuery{Level: shop.StockLevel(level), Limit: 1000})
		require.NoError(t, err)
		assert.Equal(t, want, n, level)
		assert.Len(t, rows, want, level)
		_, body := do(t, h, "GET", "/products?stock="+level+"&size=50")
		assert.Len(t, listedProductIDs(body), want, "the %s filter lists exactly those", level)
	}

	var dearest, cheapest int64
	require.NoError(t, app.Store.DB.QueryRow("SELECT id FROM products ORDER BY price_cents DESC, id LIMIT 1").Scan(&dearest))
	require.NoError(t, app.Store.DB.QueryRow("SELECT id FROM products ORDER BY price_cents, id LIMIT 1").Scan(&cheapest))
	_, body = do(t, h, "GET", "/products?sort=-price")
	assert.Equal(t, fmt.Sprint(dearest), listedProductIDs(body)[0])
	_, body = do(t, h, "GET", "/products?sort=price")
	assert.Equal(t, fmt.Sprint(cheapest), listedProductIDs(body)[0])

	// What the URL says is only ever looked up, never run: an unknown sort is the default order.
	w, def := do(t, h, "GET", "/products")
	assert.Equal(t, 200, w.Code)
	w, odd := do(t, h, "GET", "/products?sort=name%3BDROP%20TABLE%20products&stock=%27%20OR%201%3D1")
	assert.Equal(t, 200, w.Code)
	assert.NotEmpty(t, listedProductIDs(odd))
	assert.Equal(t, listedProductIDs(def)[:3], listedProductIDs(odd)[:3], "unknown sort and filter fall back")
	w, last := do(t, h, "GET", "/products?page=99")
	assert.Equal(t, 200, w.Code)
	assert.NotEmpty(t, listedProductIDs(last), "a page beyond the last shows the last")
	assert.Equal(t, total, productCount(t, app))
}

// Search finds by name and SKU, ignores case and umlauts in both directions, and takes % and _ literally.
func TestProductsSearch(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	res, _ := post(t, h, "/products", productForm("Äpfel Kuchenform", "APF-100", "9,90", "5"))
	require.Equal(t, http.StatusSeeOther, res.StatusCode)
	res, _ = post(t, h, "/products", productForm("Ölkännchen", "OEL-100", "9,90", "5"))
	require.Equal(t, http.StatusSeeOther, res.StatusCode)
	apf, _, _, _, _ := productBySKU(t, app, "APF-100")

	for _, q := range []string{"aepfel", "ÄPFEL", "äpfel kuchen", "apf-1", "kuchenform apf"} {
		_, body := do(t, h, "GET", "/products?q="+url.QueryEscape(q))
		assert.Contains(t, listedProductIDs(body), fmt.Sprint(apf), "%q finds the product", q)
	}
	_, body := do(t, h, "GET", "/products?q=oelk")
	assert.Len(t, listedProductIDs(body), 1, "Ölkännchen is found by oelk")
	_, body = do(t, h, "GET", "/products?q="+url.QueryEscape("%"))
	assert.Empty(t, listedProductIDs(body), "a percent sign is a character, not a wildcard")
	_, body = do(t, h, "GET", "/products?q=zzzzzz")
	assert.Empty(t, listedProductIDs(body))
}

// htmx asks for the card alone (and the answer varies by it); everything else gets the page. Both are valid
// for the htmx contract: every target exists, every id is unique.
func TestProductsListHTMX(t *testing.T) {
	h := asAdmin(t, newApp(t, true))
	w, page := do(t, h, "GET", "/products?q=a")
	assert.Contains(t, page, "<html")
	htmx.CheckSelectors(t, page)

	w, part := do(t, h, "GET", "/products?q=a", "HX-Request", "true", "HX-Target", "products")
	assert.Equal(t, 200, w.Code)
	assert.NotContains(t, part, "<html", "a partial answer is the card only")
	assert.Contains(t, part, `id="products"`)
	assert.Contains(t, strings.ToLower(strings.Join(w.Header().Values("Vary"), ",")), "hx-target")
	assert.Equal(t, listedProductIDs(page), listedProductIDs(part), "the same rows as the page")
}

// An invalid form comes back 422 with every field as typed, and exactly the wrong fields marked and linked to
// their message, with and without htmx. Nothing is saved.
func TestProductFormErrors(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	before := productCount(t, app)

	cases := []struct {
		name string
		in   url.Values
		bad  []string
	}{
		{"all four", productForm("", "xx", "abc", "-1"), []string{"name", "sku", "price", "stock"}},
		{"price only", productForm("Tee & <Kanne>", "TEE-100", "1.2.3", "4"), []string{"price"}},
		{"stock only", productForm("Tee", "TEE-100", "4,50", "viel"), []string{"stock"}},
	}
	for _, c := range cases {
		for _, htmxReq := range []bool{false, true} {
			var header []string
			if htmxReq {
				header = []string{"HX-Request", "true", "HX-Target", "product-form"}
			}
			res, body := post(t, h, "/products", c.in, header...)
			label := fmt.Sprintf("%s (htmx %v)", c.name, htmxReq)
			assert.Equal(t, http.StatusUnprocessableEntity, res.StatusCode, label)
			assert.Equal(t, htmxReq, !strings.Contains(body, "<html"), "%s: htmx gets the region, a browser the page", label)
			assert.Contains(t, body, `id="product-form"`, label)

			got := invalidFields(t, body)
			for field, invalid := range got {
				assert.Equal(t, slicesContains(c.bad, field), invalid, "%s: %s", label, field)
			}
			// Every input keeps what was typed (escaped), not a cleaned-up version.
			for field, id := range productFieldIDs {
				tag := productInputTag(t, body, field)
				want := c.in.Get(field)
				assert.Contains(t, tag, `value="`+htmlEscape(want)+`"`, "%s: %s keeps its input (%s)", label, field, id)
			}
		}
	}
	assert.Equal(t, before, productCount(t, app), "nothing was saved")
}

func slicesContains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// htmlEscape is how templ writes an attribute value.
func htmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;", "'", "&#39;").Replace(s)
}

// Prices are read the way the person writes them: "12,50" in German and "12.50" in English both make 1250
// cents. A valid form is saved, answers 303 to the list with the flash message once, and the list writes the
// price in the language's format.
func TestProductCreate(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	for _, c := range []struct{ lang, price, sku, shown string }{
		{"de", "12,50", "NEU-001", "12,50\u00a0€"},
		{"en", "12.50", "NEU-002", "€12.50"},
	} {
		before := productCount(t, app)
		res, _ := post(t, h, "/products", productForm("  Neuer Tee ", "neu-"+c.sku[4:], c.price, " 7 "), "Accept-Language", c.lang)
		require.Equal(t, http.StatusSeeOther, res.StatusCode, c.lang)
		assert.Equal(t, "/products", res.Header.Get("Location"))
		flash := cookieNamed(res, "flash")
		require.NotNil(t, flash, "a flash message is left for the list")
		assert.Equal(t, before+1, productCount(t, app))

		_, price, stock, name, found := productBySKU(t, app, c.sku)
		require.True(t, found, "the SKU is saved upper-case")
		assert.EqualValues(t, 1250, price, c.lang)
		assert.EqualValues(t, 7, stock)
		assert.Equal(t, "Neuer Tee", name, "spaces around are dropped")

		w, body := do(t, h, "GET", "/products?q="+c.sku, "Accept-Language", c.lang, "Cookie", flash.Name+"="+flash.Value)
		assert.Equal(t, 200, w.Code)
		assert.Contains(t, body, "Neuer Tee")
		assert.Contains(t, body, c.shown, "the price in the language's format")
		assert.Contains(t, body, `class="alert alert-success`, "the message shows once, on the list")
		if gone := cookieNamed(w.Result(), "flash"); assert.NotNil(t, gone, "the list clears the message") {
			assert.Negative(t, gone.MaxAge, "so it shows once")
		}
	}

	// With htmx the browser is sent on with HX-Redirect (a full page load that shows the flash).
	res, _ := post(t, h, "/products", productForm("Dritter Tee", "NEU-003", "3", "1"), "HX-Request", "true", "HX-Target", "product-form")
	assert.Equal(t, "/products", res.Header.Get("HX-Redirect"))
	assert.NotNil(t, cookieNamed(res, "flash"))
	_, _, _, _, found := productBySKU(t, app, "NEU-003")
	assert.True(t, found)
}

// Edit shows the stored values in the language's format, saves changes, and a second product's SKU is a
// message at the SKU field (not a 500) both when creating and when editing; keeping one's own SKU is fine.
func TestProductEditAndDuplicateSKU(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	all := allProducts(t, app)
	a, b := all[0], all[1]

	_, body := do(t, h, "GET", fmt.Sprintf("/products/%d", a.ID), "Accept-Language", "de")
	assert.Contains(t, productInputTag(t, body, "price"), fmt.Sprintf(`value="%d,%02d"`, a.PriceCents/100, a.PriceCents%100))
	assert.Contains(t, productInputTag(t, body, "name"), `value="`+htmlEscape(a.Name)+`"`)
	assert.Equal(t, 0, strings.Count(body, "is-invalid"))

	// Save with the own SKU unchanged: fine.
	res, _ := post(t, h, fmt.Sprintf("/products/%d", a.ID), productForm("Umbenannt", a.SKU, "99,99", "0"))
	require.Equal(t, http.StatusSeeOther, res.StatusCode)
	_, price, stock, name, _ := productBySKU(t, app, a.SKU)
	assert.EqualValues(t, 9999, price)
	assert.EqualValues(t, 0, stock)
	assert.Equal(t, "Umbenannt", name)

	// Another product's SKU: 422, the SKU field is marked, nothing changes.
	for _, c := range []struct{ path, label string }{{"/products", "create"}, {fmt.Sprintf("/products/%d", a.ID), "edit"}} {
		res, body := post(t, h, c.path, productForm("Doppelt", strings.ToLower(b.SKU), "1", "1"))
		assert.Equal(t, http.StatusUnprocessableEntity, res.StatusCode, c.label)
		assert.Equal(t, map[string]bool{"name": false, "sku": true, "price": false, "stock": false}, invalidFields(t, body), c.label)
	}
	_, _, _, name, _ = productBySKU(t, app, a.SKU)
	assert.Equal(t, "Umbenannt", name, "the failed edit changed nothing")
}

// A product that is not there is a 404 for every method; so is an id that is no number.
func TestProductNotFound(t *testing.T) {
	h := asAdmin(t, newApp(t, true))
	for _, path := range []string{"/products/999999", "/products/abc", "/products/0", "/products/-1"} {
		w, _ := do(t, h, "GET", path)
		assert.Equal(t, http.StatusNotFound, w.Code, "GET "+path)
		res, _ := post(t, h, path, productForm("X", "XXX-100", "1", "1"))
		assert.Equal(t, http.StatusNotFound, res.StatusCode, "POST "+path)
	}
}

// The viewer sees the list and a read-only form without a way to save, and every write is a 403 that changes
// nothing; staff may create and edit.
func TestProductRoles(t *testing.T) {
	app := newApp(t, true)
	p := allProducts(t, app)[0]
	path := fmt.Sprintf("/products/%d", p.ID)

	viewer := asUser(t, app, viewerEmail)
	w, list := do(t, viewer, "GET", "/products")
	assert.Equal(t, 200, w.Code)
	assert.NotContains(t, list, `href="/products/new"`, "no way to the create form")
	w, body := do(t, viewer, "GET", path)
	assert.Equal(t, 200, w.Code)
	assert.NotContains(t, productFormMarkup(t, body), "<button", "read-only: nothing to save")
	assert.NotContains(t, body, "hx-post")
	for field := range productFieldIDs {
		assert.Contains(t, productInputTag(t, body, field), "readonly", field)
	}
	w, _ = do(t, viewer, "GET", "/products/new")
	assert.Equal(t, http.StatusForbidden, w.Code)
	before := productCount(t, app)
	res, _ := post(t, viewer, path, productForm("Gehackt", p.SKU, "1", "1"))
	assert.Equal(t, http.StatusForbidden, res.StatusCode)
	res, _ = post(t, viewer, "/products", productForm("Neu", "NEU-777", "1", "1"))
	assert.Equal(t, http.StatusForbidden, res.StatusCode)
	_, _, _, name, _ := productBySKU(t, app, p.SKU)
	assert.Equal(t, p.Name, name)
	assert.Equal(t, before, productCount(t, app))

	staff := asUser(t, app, staffEmail)
	_, list = do(t, staff, "GET", "/products")
	assert.Contains(t, list, `href="/products/new"`)
	_, body = do(t, staff, "GET", path)
	assert.Contains(t, productFormMarkup(t, body), "<button")
	assert.NotContains(t, productInputTag(t, body, "name"), "readonly")
	res, _ = post(t, staff, path, productForm("Von Staff", p.SKU, "5", "5"))
	assert.Equal(t, http.StatusSeeOther, res.StatusCode)
}

// The pages with a form are valid for the htmx contract too: the form targets a region that exists.
func TestProductFormSelectors(t *testing.T) {
	app := newApp(t, true)
	h := asAdmin(t, app)
	for _, path := range []string{"/products/new", fmt.Sprintf("/products/%d", allProducts(t, app)[0].ID)} {
		_, body := do(t, h, "GET", path)
		htmx.CheckSelectors(t, body)
		assert.Contains(t, body, `hx-target="#product-form"`)
		assert.Contains(t, body, "novalidate", "the server's messages are the ones people see")
	}
	res, body := post(t, h, "/products", productForm("", "", "", ""))
	assert.Equal(t, http.StatusUnprocessableEntity, res.StatusCode)
	htmx.CheckSelectors(t, body)
}
