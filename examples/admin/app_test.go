package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/accounts"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store"
)

var testToday = time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)

func newApp(t *testing.T, seed bool) *App {
	t.Helper()
	app, err := New(context.Background(), Config{
		DBPath: filepath.Join(t.TempDir(), "kontor.db"), Seed: seed, Today: testToday,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	require.NoError(t, err)
	t.Cleanup(func() { app.Close() })
	if !seed { // an empty shop still has its three accounts, so that the pages can be reached
		for _, u := range store.DemoUsers {
			_, err := app.Accounts.Create(context.Background(), u.Name, u.Email, u.Role, store.DemoPassword)
			require.NoError(t, err)
		}
	}
	return app
}

const adminEmail = "ada@kontor.test"

// asAdmin is the app's handler with the session of the admin on every request.
func asAdmin(t *testing.T, app *App) http.Handler { return asUser(t, app, adminEmail) }

// asUser is the app's handler with the session of the demo account email on every request.
func asUser(t *testing.T, app *App, email string) http.Handler {
	t.Helper()
	h := app.Handler()
	cookie := signIn(t, h, email)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if have := r.Header.Get("Cookie"); have != "" {
			r.Header.Set("Cookie", have+"; "+cookie)
		} else {
			r.Header.Set("Cookie", cookie)
		}
		h.ServeHTTP(w, r)
	})
}

// signIn posts the sign-in form like a browser on the same site and returns the session cookie ("name=value").
func signIn(t *testing.T, h http.Handler, email string) string {
	t.Helper()
	req := httptest.NewRequest("POST", "/signin", strings.NewReader(url.Values{"email": {email}, "password": {store.DemoPassword}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, http.StatusSeeOther, w.Code, "sign in as %s", email)
	for _, c := range w.Result().Cookies() {
		if c.Name == accounts.CookieName {
			return c.Name + "=" + c.Value
		}
	}
	require.Fail(t, "no session cookie")
	return ""
}

func do(t *testing.T, h http.Handler, method, path string, header ...string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	body, _ := io.ReadAll(w.Result().Body)
	return w, string(body)
}

var (
	scriptOrStyle = regexp.MustCompile(`<(?:script|style)\b[^>]*>`)
	nonceAttr     = regexp.MustCompile(`\bnonce="([^"]*)"`)
	headerNonce   = regexp.MustCompile(`script-src 'nonce-([^']+)'`)
	inlineHandler = regexp.MustCompile(`(?i)<[a-z][^>]*\son[a-z]+\s*=`)
	external      = regexp.MustCompile(`(?:src|href|action)="(?:https?:)?//`)
)

// The four areas render inside the frame with their own entry marked in the sidebar, and each page knows
// which entry it is: a page that marked the wrong one (or none) would fail here.
func TestFrameAreas(t *testing.T) {
	h := asAdmin(t, newApp(t, false))
	areas := map[string]string{"/": "dashboard", "/orders": "orders", "/products": "products", "/customers": "customers"}
	built := map[string]bool{"/": true, "/orders": true, "/products": true, "/customers": true} // areas with a real page (the others still show their empty state); add yours
	for path, area := range areas {
		w, body := do(t, h, "GET", path)
		require.Equal(t, 200, w.Code, path)
		assert.Contains(t, w.Header().Get("Content-Type"), "text/html")
		assert.Contains(t, body, `data-area="`+area+`"`, path)
		if !built[path] {
			assert.Contains(t, body, `data-empty="soon"`, "%s: an area without a page shows its empty state", path)
		}
		for other := range areas {
			href := regexp.MustCompile(`<a[^>]*href="` + regexp.QuoteMeta(other) + `"[^>]*>`)
			links := href.FindAllString(body, -1)
			require.NotEmpty(t, links, "%s: sidebar link to %s", path, other)
			marked := false
			for _, l := range links {
				marked = marked || regexp.MustCompile(`aria-current="page"`).MatchString(l)
			}
			assert.Equal(t, other == path, marked, "%s: marker on the entry for %s", path, other)
		}
		assert.Equal(t, path != "/", regexp.MustCompile(`class="breadcrumb`).MatchString(body), "%s: breadcrumbs below the dashboard only", path)
		assert.Contains(t, body, `data-kit-theme`, "%s: theme toggle", path)
	}
}

// Every response carries the strict policy with a new nonce, and that nonce is on every script and style of the
// page: a script without it would not run, a reused nonce would be no protection (AD-15).
func TestCSPOnEveryResponse(t *testing.T) {
	h := asAdmin(t, newApp(t, false))
	seen := map[string]bool{}
	for _, path := range []string{"/", "/orders", "/products", "/customers", "/nowhere", "/static/kontor.css", "/signin"} {
		w, body := do(t, h, "GET", path)
		policy := w.Header().Get("Content-Security-Policy")
		m := headerNonce.FindStringSubmatch(policy)
		require.NotNil(t, m, "%s: no nonce in %q", path, policy)
		nonce := m[1]
		assert.Equal(t, Policy(nonce), policy, path)
		assert.NotRegexp(t, `script-src[^;]*'unsafe-inline'`, policy, path)
		assert.NotContains(t, policy, "unsafe-eval", path)
		assert.NotRegexp(t, `https?://`, policy, "%s: no foreign origin", path)
		assert.False(t, seen[nonce], "%s: nonce reused", path)
		seen[nonce] = true
		for _, tag := range scriptOrStyle.FindAllString(body, -1) {
			n := nonceAttr.FindStringSubmatch(tag)
			if assert.NotNil(t, n, "%s: no nonce on %s", path, tag) {
				assert.Equal(t, nonce, n[1], "%s: %s", path, tag)
			}
		}
		assert.False(t, inlineHandler.MatchString(body), "%s: inline event handler", path)
		assert.False(t, external.MatchString(body), "%s: loads from another origin: %s", path, external.FindString(body))
	}
	_, body := do(t, h, "GET", "/")
	assert.NotEmpty(t, scriptOrStyle.FindAllString(body, -1), "the frame has scripts (else the nonce check above proves nothing)")
}

// An unknown path answers 404 with the error page, whatever the method; the page has the policy too.
func TestNotFound(t *testing.T) {
	h := asAdmin(t, newApp(t, false))
	for _, method := range []string{"GET", "POST"} {
		w, body := do(t, h, method, "/gibt-es-nicht", "Sec-Fetch-Site", "same-origin")
		assert.Equal(t, http.StatusNotFound, w.Code, method)
		assert.Contains(t, body, "empty-header", "%s: the error page, not a plain text", method)
		assert.Contains(t, body, ">404<")
		assert.Contains(t, body, `href="/"`, "a way back")
		assert.NotEmpty(t, w.Header().Get("Content-Security-Policy"))
	}
}

// A panic in a page becomes the 500 page and says nothing about the cause.
func TestServerError(t *testing.T) {
	app := newApp(t, false)
	h := securityHeaders(app.Frame.Recover(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("secret detail: password=hunter2")
	})))
	w, body := do(t, h, "GET", "/")
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, body, ">500<")
	assert.NotContains(t, body, "hunter2", "the error page must not leak the cause")
	assert.NotEmpty(t, w.Header().Get("Content-Security-Policy"))
}

// The language follows Accept-Language: German for German, English as the fallback, the html lang with it.
func TestLanguage(t *testing.T) {
	h := asAdmin(t, newApp(t, false))
	for _, c := range []struct{ header, lang, orders string }{
		{"de-DE,de;q=0.9,en;q=0.5", "de-DE", "Bestellungen"},
		{"fr-FR,fr;q=0.9", "en", "Orders"},
		{"", "en", "Orders"},
	} {
		w, body := do(t, h, "GET", "/orders", "Accept-Language", c.header)
		assert.Contains(t, body, fmt.Sprintf(`<html lang="%s"`, c.lang), c.header)
		assert.Contains(t, body, c.orders, c.header)
		assert.Contains(t, w.Header().Values("Vary"), "Accept-Language", "caches must not mix languages")
		_, notFound := do(t, h, "GET", "/nowhere", "Accept-Language", c.header)
		assert.Contains(t, notFound, fmt.Sprintf(`<html lang="%s"`, c.lang), "the error page speaks the language too: %s", c.header)
	}
}

// Page metadata: the title is the page's, decorated with the app name; a back office is not indexed.
func TestMeta(t *testing.T) {
	h := asAdmin(t, newApp(t, false))
	_, body := do(t, h, "GET", "/orders", "Accept-Language", "en")
	assert.Regexp(t, `<title>Orders · Kontor</title>`, body)
	assert.Regexp(t, `<meta name="robots" content="noindex`, body)
	assert.Regexp(t, `<meta name="description" content="[^"]+"`, body)
	assert.Equal(t, 1, len(regexp.MustCompile(`<title>`).FindAllString(body, -1)), "one title")
}

// What the pages link to is served by the app itself, with the long cache of versioned files.
func TestStaticFiles(t *testing.T) {
	h := asAdmin(t, newApp(t, false))
	_, body := do(t, h, "GET", "/")
	hrefs := regexp.MustCompile(`(?:href|src)="(/static/[^"]+)"`).FindAllStringSubmatch(body, -1)
	require.GreaterOrEqual(t, len(hrefs), 4, "Tabler css, icons css, kontor.css, tabler.js")
	for _, m := range hrefs {
		w, b := do(t, h, "GET", m[1])
		assert.Equal(t, 200, w.Code, m[1])
		assert.NotEmpty(t, b, m[1])
		assert.Contains(t, w.Header().Get("Cache-Control"), "immutable", m[1])
	}
}

// Writes from another site are refused before any handler runs (CSRF), same-origin ones pass.
func TestCrossSiteWrite(t *testing.T) {
	h := asAdmin(t, newApp(t, false))
	w, _ := do(t, h, "POST", "/orders", "Sec-Fetch-Site", "cross-site")
	assert.Equal(t, http.StatusForbidden, w.Code)
	w, _ = do(t, h, "POST", "/orders", "Sec-Fetch-Site", "same-origin")
	assert.NotEqual(t, http.StatusForbidden, w.Code)
}

// The orders entry shows how many orders are open, and none on an empty database.
func TestOpenOrdersBadge(t *testing.T) {
	app := newApp(t, true)
	want, err := app.Store.OpenOrders(context.Background())
	require.NoError(t, err)
	require.Positive(t, want)
	_, body := do(t, asAdmin(t, app), "GET", "/")
	m := regexp.MustCompile(`(?s)href="/orders".*?<span[^>]*badge[^>]*>\s*(\d+)\s*</span>`).FindStringSubmatch(body)
	require.NotNil(t, m, "a count on the orders entry")
	assert.Equal(t, fmt.Sprint(want), m[1])

	_, empty := do(t, asAdmin(t, newApp(t, false)), "GET", "/")
	assert.NotRegexp(t, `(?s)href="/orders".*?badge`, regexp.MustCompile(`(?s)href="/customers".*`).ReplaceAllString(empty, ""), "no badge without orders")
}

// -seed=false leaves the database empty; -reset starts over.
func TestSeedFlagAndReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "k.db")
	cfg := Config{DBPath: path, Seed: false, Today: testToday, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	app, err := New(context.Background(), cfg)
	require.NoError(t, err)
	empty, err := app.Store.Empty(context.Background())
	require.NoError(t, err)
	assert.True(t, empty)
	app.Close()

	cfg.Seed = true
	app, err = New(context.Background(), cfg)
	require.NoError(t, err)
	empty, _ = app.Store.Empty(context.Background())
	assert.False(t, empty, "seed fills an empty database that exists already")
	app.Close()

	cfg.Seed, cfg.Reset = false, true
	app, err = New(context.Background(), cfg)
	require.NoError(t, err)
	defer app.Close()
	empty, _ = app.Store.Empty(context.Background())
	assert.True(t, empty, "-reset deleted the data")
}
