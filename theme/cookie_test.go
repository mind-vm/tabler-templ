package theme_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/theme"
)

func req(target, cookie string) *http.Request {
	r := httptest.NewRequest("GET", target, nil)
	if cookie != "" {
		r.Header.Set("Cookie", cookie)
	}
	return r
}

func TestMode(t *testing.T) {
	c := theme.Cookie{}
	assert.Equal(t, "dark", c.Mode(req("/", "tabler-theme=dark")))
	assert.Equal(t, "auto", c.Mode(req("/", "tabler-theme=auto")))
	// The query wins over the cookie.
	assert.Equal(t, "light", c.Mode(req("/?theme=light", "tabler-theme=dark")))
	// Invalid values are ignored: an invalid query falls back to the cookie, an invalid cookie to nothing.
	assert.Equal(t, "dark", c.Mode(req("/?theme=neon", "tabler-theme=dark")))
	assert.Equal(t, "", c.Mode(req("/", "tabler-theme=neon")))
	assert.Equal(t, "", c.Mode(req("/", "")))
	// Another name is read, the default one is not.
	named := theme.Cookie{Name: "mode"}
	assert.Equal(t, "dark", named.Mode(req("/", "mode=dark")))
	assert.Equal(t, "", named.Mode(req("/", "tabler-theme=dark")))
}

func TestPageTheme(t *testing.T) {
	c := theme.Cookie{}
	assert.Equal(t, "dark", c.PageTheme(req("/", "tabler-theme=dark")))
	// auto is not a data-bs-theme value: the browser decides.
	assert.Equal(t, "", c.PageTheme(req("/", "tabler-theme=auto")))
}

func TestSet(t *testing.T) {
	w := httptest.NewRecorder()
	c := theme.Cookie{Name: "mode", Domain: "example.com"}
	require.True(t, c.Set(w, req("/", ""), "dark"))
	ck := w.Result().Cookies()
	require.Len(t, ck, 1)
	assert.Equal(t, "mode", ck[0].Name)
	assert.Equal(t, "dark", ck[0].Value)
	assert.Equal(t, "/", ck[0].Path)
	assert.Equal(t, "example.com", ck[0].Domain)
	assert.Equal(t, http.SameSiteLaxMode, ck[0].SameSite)
	assert.Greater(t, ck[0].MaxAge, 300*24*3600)
	assert.False(t, ck[0].HttpOnly, "the script must read it")
	assert.False(t, ck[0].Secure, "plain http")

	// Round trip: what Set writes, Mode reads.
	r := req("/", "")
	r.AddCookie(ck[0])
	assert.Equal(t, "dark", c.Mode(r))

	// Secure over https, directly or behind a proxy.
	w = httptest.NewRecorder()
	r = req("/", "")
	r.Header.Set("X-Forwarded-Proto", "https")
	theme.Cookie{}.Set(w, r, "light")
	assert.True(t, w.Result().Cookies()[0].Secure)

	// An invalid mode writes nothing.
	w = httptest.NewRecorder()
	assert.False(t, theme.Cookie{}.Set(w, req("/", ""), "neon"))
	assert.Empty(t, w.Result().Cookies())
}

func TestAttrs(t *testing.T) {
	assert.Empty(t, theme.Cookie{}.Attrs(), "defaults are left out")
	assert.Empty(t, theme.Cookie{Name: theme.CookieName}.Attrs())
	a := theme.Cookie{Name: "mode", Domain: "example.com"}.Attrs()
	assert.Equal(t, "mode", a["data-kit-theme-cookie"])
	assert.Equal(t, "example.com", a["data-kit-theme-domain"])
	assert.Contains(t, theme.Carry(), "data-kit-theme-carry")
}

func TestCarryHref(t *testing.T) {
	assert.Equal(t, "http://127.0.0.1:8480/chat?a=1&theme=dark", theme.CarryHref("http://127.0.0.1:8480/chat?a=1", "dark"))
	assert.Equal(t, "/x?theme=light#top", theme.CarryHref("/x?theme=dark#top", "light"))
	assert.Equal(t, "/x", theme.CarryHref("/x", "neon"))
}

func TestScript(t *testing.T) {
	var b strings.Builder
	both := templ.Join(theme.Script(), theme.Script())
	require.NoError(t, both.Render(templ.InitializeContext(t.Context()), &b))
	h := b.String()
	assert.Equal(t, 1, strings.Count(h, "<script"), "once per page")
	// The script reads its configuration from <html>, writes the cookie the server reads, and handles
	// the carry attribute.
	for _, s := range []string{"data-kit-theme-cookie", "data-kit-theme-domain", "SameSite=Lax", "data-kit-theme-carry", "tabler-theme"} {
		assert.Contains(t, h, s)
	}
}
