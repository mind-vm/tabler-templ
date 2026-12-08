package shell_test

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/alert"
	"github.com/mind-vm/tabler-templ/blocks/shell"
)

// flashApp: POST /save sets the flash and redirects (303) to /list, which takes it and renders the page.
func flashApp(t *testing.T, f shell.Flash) (*httptest.Server, *http.Client) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /save", func(w http.ResponseWriter, r *http.Request) {
		shell.SetFlash(w, r, f)
		http.Redirect(w, r, "/list", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /list", func(w http.ResponseWriter, r *http.Request) {
		p := props()
		p.Flash = shell.TakeFlash(w, r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		require.NoError(t, shell.Page(p).Render(r.Context(), w))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	return srv, &http.Client{Jar: jar}
}

func respBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return string(b)
}

func TestFlashRoundTripShownOnce(t *testing.T) {
	srv, c := flashApp(t, shell.Flash{Variant: alert.VariantDanger, Text: "Gespeichert", Next: "Weiter", NextHref: "/next"})

	resp, err := c.PostForm(srv.URL+"/save", url.Values{}) // follows the redirect with the jar
	require.NoError(t, err)
	h := respBody(t, resp)
	assert.Contains(t, h, "Gespeichert")
	assert.Contains(t, h, "alert-danger")
	assert.Contains(t, h, `href="/next"`)

	resp, err = c.Get(srv.URL + "/list")
	require.NoError(t, err)
	assert.NotContains(t, respBody(t, resp), "Gespeichert", "the message is gone after one page")
	u, _ := url.Parse(srv.URL)
	assert.Empty(t, c.Jar.Cookies(u), "the cookie is removed")
}

func TestFlashCookieAttributes(t *testing.T) {
	for _, tls := range []bool{false, true} {
		r := httptest.NewRequest("POST", "/save", nil)
		if tls {
			r.Header.Set("X-Forwarded-Proto", "https")
		}
		w := httptest.NewRecorder()
		shell.SetFlash(w, r, shell.Flash{Text: "x"})
		cs := w.Result().Cookies()
		require.Len(t, cs, 1)
		c := cs[0]
		assert.True(t, c.HttpOnly)
		assert.Equal(t, http.SameSiteLaxMode, c.SameSite)
		assert.Equal(t, "/", c.Path)
		assert.Positive(t, c.MaxAge)
		assert.Equal(t, tls, c.Secure)
	}
	r := httptest.NewRequest("POST", "https://example.test/save", nil) // NewRequest sets r.TLS for https URLs
	w := httptest.NewRecorder()
	shell.SetFlash(w, r, shell.Flash{Text: "x"})
	assert.True(t, w.Result().Cookies()[0].Secure)
}

func TestFlashTextIsEscaped(t *testing.T) {
	srv, c := flashApp(t, shell.Flash{Text: `<script>alert(1)</script><b>x</b>`})
	resp, err := c.PostForm(srv.URL+"/save", url.Values{})
	require.NoError(t, err)
	h := respBody(t, resp)
	assert.NotContains(t, h, "<script>alert(1)")
	assert.NotContains(t, h, "<b>x</b>")
	assert.Contains(t, h, "&lt;script&gt;")
}

// takeWith runs TakeFlash on a request that carries the given cookie value.
func takeWith(value string) (*shell.Flash, *httptest.ResponseRecorder) {
	r := httptest.NewRequest("GET", "/list", nil)
	r.AddCookie(&http.Cookie{Name: shell.FlashCookie, Value: value})
	w := httptest.NewRecorder()
	return shell.TakeFlash(w, r), w
}

func TestTakeFlashIgnoresBrokenCookies(t *testing.T) {
	for name, v := range map[string]string{
		"not base64":     "%%%",
		"not json":       "bm90IGpzb24",
		"json no text":   "eyJ2Ijoic3VjY2VzcyJ9", // {"v":"success"}
		"wrong type":     "eyJ0IjoxMjN9",         // {"t":123}
		"oversized":      strings.Repeat("A", 5000),
		"empty":          "",
		"truncated json": "eyJ0IjoiYWJj",
	} {
		f, w := takeWith(v)
		assert.Nil(t, f, name)
		cs := w.Result().Cookies()
		require.Len(t, cs, 1, name+": cookie is cleared")
		assert.Negative(t, cs[0].MaxAge, name)
	}
}

func TestTakeFlashWithoutCookie(t *testing.T) {
	w := httptest.NewRecorder()
	assert.Nil(t, shell.TakeFlash(w, httptest.NewRequest("GET", "/", nil)))
	assert.Empty(t, w.Result().Cookies(), "no Set-Cookie when there was nothing to clear")
}

// roundTrip sets f and takes it again like two requests would.
func roundTrip(t *testing.T, f shell.Flash) *shell.Flash {
	t.Helper()
	w := httptest.NewRecorder()
	shell.SetFlash(w, httptest.NewRequest("POST", "/", nil), f)
	cs := w.Result().Cookies()
	require.Len(t, cs, 1)
	got, _ := takeWith(cs[0].Value)
	return got
}

func TestTakeFlashDropsUnsafeLinksAndValues(t *testing.T) {
	for _, href := range []string{"javascript:alert(1)", "//evil.test/x", "https://evil.test/", "/\\evil.test", "next", "/a\nb"} {
		got := roundTrip(t, shell.Flash{Text: "ok", Next: "Go", NextHref: href})
		require.NotNil(t, got, href)
		assert.Equal(t, "ok", got.Text)
		assert.Empty(t, got.Next, href)
		assert.Empty(t, got.NextHref, href)
	}
	got := roundTrip(t, shell.Flash{Text: "ok", Next: "Go", NextHref: "/customers/7?x=1#a"})
	assert.Equal(t, "/customers/7?x=1#a", got.NextHref)
	assert.Equal(t, "Go", got.Next)

	got = roundTrip(t, shell.Flash{Text: "ok", Variant: `x" onclick="1`, Icon: `x" onclick="1`})
	assert.Empty(t, got.Variant, "unknown variants fall back to the default")
	assert.Empty(t, got.Icon, "only ti-… icon names are kept")
	got = roundTrip(t, shell.Flash{Text: "ok", Variant: alert.VariantWarning, Icon: "ti-bell"})
	assert.Equal(t, alert.VariantWarning, got.Variant)
	assert.Equal(t, "ti-bell", got.Icon)
}

func TestSetFlashLimitsSize(t *testing.T) {
	long := strings.Repeat("Müller ", 1000)
	w := httptest.NewRecorder()
	shell.SetFlash(w, httptest.NewRequest("POST", "/", nil), shell.Flash{Text: long, Next: "Go", NextHref: "/x"})
	cs := w.Result().Cookies()
	require.Len(t, cs, 1)
	assert.LessOrEqual(t, len(cs[0].Value), 1024)
	got, _ := takeWith(cs[0].Value)
	require.NotNil(t, got, "a cut message still arrives")
	assert.True(t, strings.HasPrefix(got.Text, "Müller Müller"))
	assert.Less(t, len(got.Text), len(long))
	assert.Empty(t, got.NextHref, "the link goes first when the message is too long")
}

func TestSetFlashEmptyTextSetsNothing(t *testing.T) {
	w := httptest.NewRecorder()
	shell.SetFlash(w, httptest.NewRequest("POST", "/", nil), shell.Flash{})
	assert.Empty(t, w.Result().Cookies())
}
