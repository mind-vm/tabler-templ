package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/internal/catalog"
)

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

// The catalog's status and the demo's pages must agree: a page counts as rebuilt only if it is served.
func TestPagesMatchCatalog(t *testing.T) {
	for _, p := range catalog.Pages {
		_, served := pages[p.Name]
		assert.Equal(t, p.Status != catalog.Open, served, p.Name)
	}
	for name := range pages {
		_, ok := catalog.Find(name)
		assert.True(t, ok, name)
	}
}

func TestServe(t *testing.T) {
	w := get(t, "/")
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `href="/buttons"`)
	for name := range pages {
		w := get(t, "/"+name)
		assert.Equal(t, http.StatusOK, w.Code, name)
	}
	assert.Equal(t, http.StatusNotFound, get(t, "/no-such-page").Code)
}

// ?lang=de shows every page in German and is remembered in a cookie; without either it is English.
func TestLanguageSwitch(t *testing.T) {
	assert.Contains(t, get(t, "/buttons").Body.String(), `lang="en"`)
	w := get(t, "/buttons?lang=de")
	assert.Contains(t, w.Body.String(), `lang="de-DE"`)
	cookies := w.Result().Cookies()
	if assert.Len(t, cookies, 1) {
		assert.Equal(t, "de", cookies[0].Value)
		r := httptest.NewRequest(http.MethodGet, "/buttons", nil)
		r.AddCookie(cookies[0])
		w2 := httptest.NewRecorder()
		handler().ServeHTTP(w2, r)
		assert.Contains(t, w2.Body.String(), `lang="de-DE"`)
	}
	for name := range pages {
		assert.Equal(t, http.StatusOK, get(t, "/"+name+"?lang=de").Code, name)
	}
}

// The gamification demo page renders in both languages, with the numbers of the locale.
func TestGamificationPage(t *testing.T) {
	en := get(t, "/gamification")
	assert.Equal(t, http.StatusOK, en.Code)
	assert.Contains(t, en.Body.String(), "1,250 of 2,000 XP")
	de := get(t, "/gamification?lang=de")
	assert.Equal(t, http.StatusOK, de.Code)
	assert.Contains(t, de.Body.String(), "1.250 von 2.000 XP")
	assert.Contains(t, de.Body.String(), "Höchstes Level")
	assert.Contains(t, en.Body.String(), "Hidden achievement")
	assert.Contains(t, en.Body.String(), "5 of 10 earned")
	assert.Contains(t, de.Body.String(), "Geheimer Erfolg")
	assert.Contains(t, de.Body.String(), "von 10 erreicht")
	assert.Contains(t, get(t, "/").Body.String(), `href="/gamification"`)
	// The leaderboard: the own row is announced, the pinned one sits below a gap, the numbers follow the locale.
	assert.Contains(t, en.Body.String(), `aria-current="true"`)
	assert.Contains(t, en.Body.String(), `kit-game-gap`)
	assert.Contains(t, en.Body.String(), "12,500 XP")
	assert.Contains(t, de.Body.String(), "12.500 XP")
	assert.Contains(t, de.Body.String(), "Bestenliste")
}
