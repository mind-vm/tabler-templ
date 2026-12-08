package language_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/language"
	"github.com/mind-vm/tabler-templ/locale"
)

func render(t *testing.T, l locale.Locale, p language.Props) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, language.Menu(p, locale.English, locale.German).Render(locale.With(t.Context(), l), &b))
	return b.String()
}

var button = regexp.MustCompile(`<button [^>]*name="lang"[^>]*>`)

func TestMenuMarksCurrentLanguage(t *testing.T) {
	for _, l := range []locale.Locale{locale.English, locale.German} {
		bs := button.FindAllString(render(t, l, language.Props{}), -1)
		require.Len(t, bs, 2, "one button per language")
		for _, b := range bs {
			current := strings.Contains(b, `value="`+l.Tag+`"`)
			assert.Equal(t, current, strings.Contains(b, `aria-current="true"`), "%s in %s", b, l.Tag)
			assert.Equal(t, current, strings.Contains(b, "active"), b)
			assert.Contains(t, b, `type="submit"`)
		}
	}
}

func TestMenuIsAPlainForm(t *testing.T) {
	h := render(t, locale.German, language.Props{Action: "/sprache", Return: "/orders?page=2"})
	assert.Contains(t, h, `<form method="post" action="/sprache"`)
	assert.Contains(t, h, `name="return" value="/orders?page=2"`)
	assert.Contains(t, h, `data-bs-toggle="dropdown"`)
	assert.NotContains(t, h, "<script")
	assert.NotRegexp(t, `\son[a-z]+=`, h, "no inline handlers")
	assert.Contains(t, h, "Sprache", "aria-label from kit.Messages.Language")
	assert.Contains(t, h, "Deutsch")
}

func TestMenuDefaultsAndEnd(t *testing.T) {
	h := render(t, locale.English, language.Props{})
	assert.Contains(t, h, `action="/language"`)
	assert.NotContains(t, h, "dropdown-menu-end")
	assert.Contains(t, render(t, locale.English, language.Props{End: true}), "dropdown-menu-end")
}

// The form works as served HTML: its action reaches locale.Switch, which sets the cookie that
// locale.Pick reads on the page the form returns to.
func TestMenuPostsToSwitch(t *testing.T) {
	h := render(t, locale.English, language.Props{Return: "/orders"})
	m := regexp.MustCompile(`action="([^"]+)"`).FindStringSubmatch(h)
	require.NotNil(t, m)

	mux := http.NewServeMux()
	mux.Handle("POST "+m[1], locale.Switch("lang", locale.English, locale.German))
	form := url.Values{"lang": {"de-DE"}, "return": {"/orders"}}
	r := httptest.NewRequest("POST", m[1], strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	require.Equal(t, http.StatusSeeOther, w.Code)
	assert.Equal(t, "/orders", w.Header().Get("Location"))

	next := httptest.NewRequest("GET", "/orders", nil)
	next.AddCookie(w.Result().Cookies()[0])
	assert.Equal(t, "de-DE", locale.Pick("lang", locale.English, locale.German)(next).Tag)
}
