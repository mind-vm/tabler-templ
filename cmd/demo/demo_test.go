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
