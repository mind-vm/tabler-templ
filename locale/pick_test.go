package locale_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/locale"
)

func req(cookie, accept string) *http.Request {
	r := httptest.NewRequest("GET", "/", nil)
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: "lang", Value: cookie})
	}
	if accept != "" {
		r.Header.Set("Accept-Language", accept)
	}
	return r
}

func TestPickOrder(t *testing.T) {
	pick := locale.Pick("lang", locale.English, locale.German)
	for _, c := range []struct {
		name, cookie, accept, want string
	}{
		{"cookie beats header", "en", "de", "en"},
		{"cookie beats header, other way", "de-DE", "en", "de-DE"},
		{"header without cookie", "", "de-AT,de;q=0.9", "de-DE"},
		{"nothing: first locale", "", "", "en"},
		{"header names an unsupported language: first locale", "", "fr", "en"},
		{"unknown cookie falls through to header", "fr", "de", "de-DE"},
		{"garbage cookie falls through to the first", "<script>", "", "en"},
		{"bare primary tag is not a known tag", "de", "en", "en"},
		{"cookie tag is case-insensitive", "DE-de", "en", "de-DE"},
	} {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, pick(req(c.cookie, c.accept)).Tag)
		})
	}
}

func TestPickFirstOfLsIsFallback(t *testing.T) {
	pick := locale.Pick("lang", locale.German, locale.English)
	assert.Equal(t, "de-DE", pick(req("", "")).Tag)
	assert.Equal(t, "en", pick(req("en", "")).Tag)
}

func TestLookup(t *testing.T) {
	l, ok := locale.Lookup("de-de", locale.English, locale.German)
	assert.True(t, ok)
	assert.Equal(t, "de-DE", l.Tag)
	for _, tag := range []string{"", " ", "fr", "de", "en;q=1"} {
		_, ok := locale.Lookup(tag, locale.English, locale.German)
		assert.False(t, ok, tag)
	}
}

func TestSetCookieAttributes(t *testing.T) {
	set := func(r *http.Request) *http.Cookie {
		w := httptest.NewRecorder()
		locale.SetCookie(w, r, "lang", locale.German)
		cs := w.Result().Cookies()
		require.Len(t, cs, 1)
		return cs[0]
	}
	c := set(httptest.NewRequest("GET", "http://x/", nil))
	assert.Equal(t, "lang", c.Name)
	assert.Equal(t, "de-DE", c.Value)
	assert.Equal(t, "/", c.Path)
	assert.Equal(t, http.SameSiteLaxMode, c.SameSite)
	assert.Greater(t, c.MaxAge, 30*24*60*60, "long-lived")
	assert.True(t, c.HttpOnly)
	assert.False(t, c.Secure, "plain HTTP")

	assert.True(t, set(httptest.NewRequest("GET", "https://x/", nil)).Secure, "TLS")
	proxied := httptest.NewRequest("GET", "http://x/", nil)
	proxied.Header.Set("X-Forwarded-Proto", "https")
	assert.True(t, set(proxied).Secure, "behind a TLS proxy")
}

func TestCookieRoundTrip(t *testing.T) {
	w := httptest.NewRecorder()
	locale.SetCookie(w, httptest.NewRequest("GET", "/", nil), "lang", locale.German)
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(w.Result().Cookies()[0])
	assert.Equal(t, "de-DE", locale.Pick("lang", locale.English, locale.German)(r).Tag)
}

func post(h http.Handler, form url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/language", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestSwitch(t *testing.T) {
	h := locale.Switch("lang", locale.English, locale.German)

	w := post(h, url.Values{"lang": {"de-DE"}, "return": {"/orders?page=2"}})
	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Equal(t, "/orders?page=2", w.Header().Get("Location"))
	require.Len(t, w.Result().Cookies(), 1)
	assert.Equal(t, "de-DE", w.Result().Cookies()[0].Value)

	// An unknown language sets nothing, but still returns.
	w = post(h, url.Values{"lang": {"fr"}, "return": {"/x"}})
	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Empty(t, w.Result().Cookies())

	// Redirects never leave the site.
	for _, ret := range []string{"//evil.example", "https://evil.example/", "/\\evil.example", "javascript:alert(1)", ""} {
		w = post(h, url.Values{"lang": {"en"}, "return": {ret}})
		assert.Equal(t, "/", w.Header().Get("Location"), ret)
	}

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/language", nil))
	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
	assert.Empty(t, w.Result().Cookies())
}
