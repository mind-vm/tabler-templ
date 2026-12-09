package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/accounts"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store"
)

// post sends a form like a browser on the same site; header is key, value pairs. It returns the response and
// its body.
func post(t *testing.T, h http.Handler, path string, form url.Values, header ...string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	res := w.Result()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

func cookieNamed(res *http.Response, name string) *http.Cookie {
	for _, c := range res.Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// A request without a session never reaches a page: GET goes to the sign-in page with the page it wanted in
// ?next= (not for the dashboard, which is where signing in leads anyway), a POST to the bare sign-in page (its
// body is lost on a redirect anyway), an unknown path too (it does not tell who may look). The sign-in page and
// the static files stay open.
func TestSignedOutIsSentToSignIn(t *testing.T) {
	h := newApp(t, true).Handler()
	for _, c := range []struct{ method, path, want string }{
		{"GET", "/orders", "/signin?next=%2Forders"},
		{"GET", "/orders?status=open&q=a%26b", "/signin?next=%2Forders%3Fstatus%3Dopen%26q%3Da%2526b"},
		{"GET", "/", "/signin"},
		{"GET", "/gibt-es-nicht", "/signin?next=%2Fgibt-es-nicht"},
		{"POST", "/orders", "/signin"},
	} {
		w, _ := do(t, h, c.method, c.path, "Sec-Fetch-Site", "same-origin")
		assert.Equal(t, http.StatusSeeOther, w.Code, "%s %s", c.method, c.path)
		assert.Equal(t, c.want, w.Header().Get("Location"), "%s %s", c.method, c.path)
	}
	for _, path := range []string{"/signin", "/static/kontor.css"} {
		w, _ := do(t, h, "GET", path)
		assert.Equal(t, http.StatusOK, w.Code, "%s is open", path)
	}
	// What the redirect carries is a local path whatever the request looked like.
	w, _ := do(t, h, "GET", "//evil.example/x")
	assert.NotContains(t, w.Header().Get("Location"), "evil.example/x?", "the location is /signin, not the other host")
	assert.True(t, strings.HasPrefix(w.Header().Get("Location"), "/signin"))
}

// A wrong password gives the form back with 422, the address kept, the password not, the error under the
// address field and linked to it (aria-describedby), and no session. The same text for an address nobody has.
func TestWrongPassword(t *testing.T) {
	h := newApp(t, true).Handler()
	for _, email := range []string{"ada@kontor.test", "nobody@kontor.test"} {
		res, body := post(t, h, "/signin", url.Values{"email": {email}, "password": {"not the password"}, "next": {"/orders"}})
		assert.Equal(t, http.StatusUnprocessableEntity, res.StatusCode, email)
		assert.Nil(t, cookieNamed(res, accounts.CookieName), "no session after a failure: %s", email)
		assert.Contains(t, body, `value="`+email+`"`, "the address stays")
		assert.NotContains(t, body, "not the password")
		assert.Contains(t, body, `name="next" value="/orders"`, "the way on stays")

		m := regexp.MustCompile(`<input[^>]*\bid="signin-email"[^>]*>`).FindString(body)
		require.NotEmpty(t, m)
		assert.Contains(t, m, `aria-invalid="true"`)
		desc := regexp.MustCompile(`aria-describedby="([^"]+)"`).FindStringSubmatch(m)
		require.NotNil(t, desc, "the error is linked to the field: %s", m)
		linked := regexp.MustCompile(`id="` + desc[1] + `"[^>]*>([^<]+)<`).FindStringSubmatch(body)
		require.NotNil(t, linked, "the element aria-describedby points to exists")
		assert.NotEmpty(t, strings.TrimSpace(linked[1]))
	}
	// Both unknown address and wrong password say the same: nobody learns which addresses have an account.
	_, a := post(t, h, "/signin", url.Values{"email": {"ada@kontor.test"}, "password": {"x"}})
	_, b := post(t, h, "/signin", url.Values{"email": {"nobody@kontor.test"}, "password": {"x"}})
	msg := regexp.MustCompile(`id="signin-email-error"[^>]*>([^<]+)<`)
	assert.Equal(t, msg.FindStringSubmatch(a)[1], msg.FindStringSubmatch(b)[1])

	// Empty fields are 422 too, with a message per field.
	res, body := post(t, h, "/signin", url.Values{"email": {""}, "password": {""}})
	assert.Equal(t, http.StatusUnprocessableEntity, res.StatusCode)
	assert.Equal(t, 2, strings.Count(body, "is-invalid"), "both fields are marked")
}

// Signing in sets an HttpOnly session cookie and a flash message, leads to the page asked for, and the
// message shows once, on that page. Everything the signed-in person is shown comes from the account.
func TestSignInSetsSessionAndFlash(t *testing.T) {
	h := newApp(t, true).Handler()
	res, _ := post(t, h, "/signin", url.Values{"email": {"Grace@Kontor.test "}, "password": {store.DemoPassword}, "next": {"/orders"}})
	require.Equal(t, http.StatusSeeOther, res.StatusCode)
	assert.Equal(t, "/orders", res.Header.Get("Location"))
	session := cookieNamed(res, accounts.CookieName)
	require.NotNil(t, session)
	assert.True(t, session.HttpOnly, "scripts cannot read the session")
	assert.Equal(t, http.SameSiteLaxMode, session.SameSite)
	assert.Equal(t, "/", session.Path)
	assert.Positive(t, session.MaxAge)
	flash := cookieNamed(res, "flash")
	require.NotNil(t, flash)

	cookies := session.Name + "=" + session.Value + "; " + flash.Name + "=" + flash.Value
	w, body := do(t, h, "GET", "/orders", "Cookie", cookies)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, body, "Grace Staff", "the person is in the sidebar")
	assert.Contains(t, body, "grace@kontor.test")
	assert.Contains(t, body, `class="alert alert-success`, "the flash shows")
	assert.Contains(t, body, `action="/signout"`)
	cleared := cookieNamed(w.Result(), "flash")
	require.NotNil(t, cleared)
	assert.Negative(t, cleared.MaxAge, "the flash is taken: the cookie is deleted")

	_, again := do(t, h, "GET", "/orders", "Cookie", session.Name+"="+session.Value)
	assert.NotContains(t, again, `class="alert alert-success`, "without the flash cookie there is no message")
}

// The way on after signing in is a path on this site and nothing else: a link with ?next=//evil.example would
// otherwise send a fresh sign-in to the attacker.
func TestSignInNextIsLocalOnly(t *testing.T) {
	h := newApp(t, true).Handler()
	for next, want := range map[string]string{
		"/orders?status=open":  "/orders?status=open",
		"":                     "/",
		"//evil.example":       "/",
		"/\\evil.example":      "/",
		"https://evil.example": "/",
		"javascript:alert(1)":  "/",
		"orders":               "/",
	} {
		res, _ := post(t, h, "/signin", url.Values{"email": {adminEmail}, "password": {store.DemoPassword}, "next": {next}})
		require.Equal(t, http.StatusSeeOther, res.StatusCode, next)
		assert.Equal(t, want, res.Header.Get("Location"), "next=%q", next)
	}
	// The form does not carry an unsafe value either.
	w, body := do(t, h, "GET", "/signin?next=//evil.example")
	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotContains(t, body, "evil.example")
	_, body = do(t, h, "GET", "/signin?next=/orders")
	assert.Contains(t, body, `name="next" value="/orders"`)
}

// After signing out the old cookie is worth nothing: the session ended on the server, not only in the browser.
func TestSignOutEndsTheSession(t *testing.T) {
	h := newApp(t, true).Handler()
	cookie := signIn(t, h, adminEmail)
	w, _ := do(t, h, "GET", "/orders", "Cookie", cookie)
	require.Equal(t, http.StatusOK, w.Code)

	res, _ := post(t, h, "/signout", nil, "Cookie", cookie)
	assert.Equal(t, http.StatusSeeOther, res.StatusCode)
	assert.Equal(t, "/signin", res.Header.Get("Location"))
	cleared := cookieNamed(res, accounts.CookieName)
	require.NotNil(t, cleared)
	assert.Negative(t, cleared.MaxAge, "the browser is told to drop it")

	w, _ = do(t, h, "GET", "/orders", "Cookie", cookie) // someone kept a copy
	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.True(t, strings.HasPrefix(w.Header().Get("Location"), "/signin"), "the copied cookie leads to sign-in")

	// The message after signing out is on the sign-in page.
	flash := cookieNamed(res, "flash")
	require.NotNil(t, flash)
	_, body := do(t, h, "GET", "/signin", "Cookie", flash.Name+"="+flash.Value)
	assert.Contains(t, body, `class="alert alert-success`)

	// A forged or truncated cookie is no session.
	for _, bad := range []string{accounts.CookieName + "=abc", accounts.CookieName + "=", accounts.CookieName + "=" + strings.Repeat("a", 64)} {
		w, _ = do(t, h, "GET", "/orders", "Cookie", bad)
		assert.Equal(t, http.StatusSeeOther, w.Code, bad)
	}
}

// Someone who is signed in does not see the sign-in form: it leads on.
func TestSignedInSkipsSignIn(t *testing.T) {
	h := asAdmin(t, newApp(t, true))
	w, _ := do(t, h, "GET", "/signin?next=/products")
	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Equal(t, "/products", w.Header().Get("Location"))
}

// The server decides what a role may do, on every route that changes something: the matrix of the three roles
// and the five actions, as the product rules say it (admin everything, staff all but refunding, viewer nothing).
// Routes for the test are mounted on the app's mux the way a page's Register does it.
func TestRoleMatrixOnProtectedPosts(t *testing.T) {
	app := newApp(t, true)
	for _, a := range shop.Actions {
		app.mux.Handle("POST /test/"+string(a), app.Frame.Allow(a, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})))
	}
	allowed := map[string]map[shop.Action]bool{
		"ada@kontor.test":   {shop.ActionAdvanceOrder: true, shop.ActionCancelOrder: true, shop.ActionRefundOrder: true, shop.ActionCreateProduct: true, shop.ActionEditProduct: true},
		"grace@kontor.test": {shop.ActionAdvanceOrder: true, shop.ActionCancelOrder: true, shop.ActionCreateProduct: true, shop.ActionEditProduct: true},
		"alan@kontor.test":  {},
	}
	for email, may := range allowed {
		h := asUser(t, app, email)
		for _, a := range shop.Actions {
			res, body := post(t, h, "/test/"+string(a), nil)
			if may[a] {
				assert.Equal(t, http.StatusNoContent, res.StatusCode, "%s may %s", email, a)
			} else {
				assert.Equal(t, http.StatusForbidden, res.StatusCode, "%s may not %s", email, a)
				assert.Contains(t, body, ">403<", "the 403 page")
			}
		}
	}
	// Without a session it is not even a 403: the sign-in page.
	res, _ := post(t, app.Handler(), "/test/"+string(shop.ActionAdvanceOrder), nil)
	assert.Equal(t, http.StatusSeeOther, res.StatusCode)
}

// The read-only role is told so above every page, and nobody else is.
func TestReadOnlyNotice(t *testing.T) {
	app := newApp(t, true)
	for email, readOnly := range map[string]bool{"alan@kontor.test": true, "grace@kontor.test": false, "ada@kontor.test": false} {
		h := asUser(t, app, email)
		for _, path := range []string{"/", "/orders"} {
			_, body := do(t, h, "GET", path)
			assert.Equal(t, readOnly, strings.Contains(body, `data-notice="read-only"`), "%s %s", email, path)
		}
	}
}

// The language menu is in the frame and on the sign-in page; choosing a language is remembered in a cookie and
// beats the browser's Accept-Language, also for someone who is not signed in. A return address on another site
// is not followed.
func TestLanguageMenuPersists(t *testing.T) {
	app := newApp(t, true)
	h := app.Handler()
	for _, path := range []string{"/signin"} {
		_, body := do(t, h, "GET", path, "Accept-Language", "en")
		assert.Contains(t, body, `action="/language"`, path)
	}
	_, body := do(t, asAdmin(t, app), "GET", "/orders", "Accept-Language", "en")
	assert.Contains(t, body, `action="/language"`, "the frame has the menu")
	assert.Contains(t, body, `name="return" value="/orders"`, "it comes back to this page")

	res, _ := post(t, h, "/language", url.Values{"lang": {"de-DE"}, "return": {"/orders?status=open"}})
	assert.Equal(t, http.StatusSeeOther, res.StatusCode)
	assert.Equal(t, "/orders?status=open", res.Header.Get("Location"))
	lang := cookieNamed(res, "lang")
	require.NotNil(t, lang, "the choice is a cookie")

	w, page := do(t, h, "GET", "/signin", "Accept-Language", "en", "Cookie", lang.Name+"="+lang.Value)
	assert.Equal(t, 200, w.Code)
	assert.Contains(t, page, `<html lang="de`, "the cookie wins over the browser")
	_, page = do(t, asAdmin(t, app), "GET", "/orders", "Accept-Language", "en", "Cookie", lang.Name+"="+lang.Value)
	assert.Contains(t, page, `<html lang="de`)
	assert.Contains(t, page, `aria-current="true"`, "the active language is marked in the menu")

	res, _ = post(t, h, "/language", url.Values{"lang": {"en"}, "return": {"//evil.example"}})
	assert.Equal(t, "/", res.Header.Get("Location"))
	res, _ = post(t, h, "/language", url.Values{"lang": {"tlh"}, "return": {"/"}})
	assert.Nil(t, cookieNamed(res, "lang"), "a language the app does not have changes nothing")
}

// Every write needs to come from this site: a form on another site cannot sign anybody in, out or change their
// language, with or without a session.
func TestCrossSiteWritesAreRefused(t *testing.T) {
	app := newApp(t, true)
	h := app.Handler()
	cookie := signIn(t, h, adminEmail)
	for _, path := range []string{"/signin", "/signout", "/language"} {
		res, _ := post(t, h, path, url.Values{"email": {adminEmail}, "password": {store.DemoPassword}, "lang": {"de"}},
			"Sec-Fetch-Site", "cross-site", "Cookie", cookie)
		assert.Equal(t, http.StatusForbidden, res.StatusCode, path)
		assert.Empty(t, res.Cookies(), "%s: nothing changed", path)
	}
	// The session survives the refused sign-out.
	w, _ := do(t, h, "GET", "/orders", "Cookie", cookie)
	assert.Equal(t, http.StatusOK, w.Code)
	// An Origin header of another site is refused as well (a client that sends no Sec-Fetch-Site).
	res, _ := post(t, h, "/signin", url.Values{"email": {adminEmail}, "password": {store.DemoPassword}}, "Sec-Fetch-Site", "", "Origin", "https://evil.example")
	assert.Equal(t, http.StatusForbidden, res.StatusCode)
}

// The sign-in page lists the demo accounts and the password, in both languages, and the form accepts what it
// lists.
func TestSignInPageShowsDemoAccounts(t *testing.T) {
	app := newApp(t, true)
	h := app.Handler()
	for _, lang := range []string{"en", "de"} {
		w, body := do(t, h, "GET", "/signin", "Accept-Language", lang)
		require.Equal(t, 200, w.Code)
		assert.Contains(t, body, `<html lang="`+lang)
		assert.Contains(t, body, store.DemoPassword)
		for _, u := range store.DemoUsers {
			assert.Contains(t, body, u.Email, lang)
			assert.Contains(t, body, url.Values{"email": {u.Email}}.Encode(), "%s: a link that fills the address in", u.Email)
		}
	}
	for _, u := range store.DemoUsers {
		cookie := signIn(t, h, u.Email)
		_, body := do(t, h, "GET", "/", "Cookie", cookie)
		assert.Contains(t, body, u.Name, "the account of %s is bound to its staff record", u.Email)
	}
}

// The language of the flash is the language of the request that made it.
func TestFlashLanguage(t *testing.T) {
	h := newApp(t, true).Handler()
	for lang, want := range map[string]string{"en": "Signed in as Ada Admin", "de": "Angemeldet als Ada Admin"} {
		res, _ := post(t, h, "/signin", url.Values{"email": {adminEmail}, "password": {store.DemoPassword}}, "Accept-Language", lang)
		session, flash := cookieNamed(res, accounts.CookieName), cookieNamed(res, "flash")
		require.NotNil(t, flash)
		_, body := do(t, h, "GET", "/", "Accept-Language", lang, "Cookie", fmt.Sprintf("%s=%s; %s=%s", session.Name, session.Value, flash.Name, flash.Value))
		assert.Contains(t, body, want)
	}
}
