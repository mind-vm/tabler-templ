package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/htmx"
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

// No page of the demo has a duplicate id or an htmx target that points nowhere.
func TestSelectors(t *testing.T) {
	paths := []string{"/", "/crud", "/mcpapp"}
	for name := range pages {
		paths = append(paths, "/"+name)
	}
	for _, p := range paths {
		t.Run(p, func(t *testing.T) { htmx.CheckSelectors(t, get(t, p).Body.String()) })
	}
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
	// The quests.
	assert.Contains(t, en.Body.String(), "Claim reward")
	assert.Contains(t, de.Body.String(), "Belohnung abholen")
	assert.Contains(t, de.Body.String(), "Aufgaben")
}

// The community home puts the blocks together, in both languages; a claim without JavaScript comes back to it.
func TestCommunityPage(t *testing.T) {
	en := get(t, "/gamification/community")
	assert.Equal(t, http.StatusOK, en.Code)
	for _, want := range []string{"Arcade Guild", "1,250 of 2,000 XP", "12,500 XP", "Recent achievements", `aria-label="Channels"`, "Claim reward"} {
		assert.Contains(t, en.Body.String(), want)
	}
	de := get(t, "/gamification/community?lang=de")
	assert.Equal(t, http.StatusOK, de.Code)
	for _, want := range []string{"1.250 von 2.000 XP", "12.500 XP", "Bestenliste", "Belohnung abholen", "Aufgaben"} {
		assert.Contains(t, de.Body.String(), want)
	}
	assert.Contains(t, get(t, "/gamification").Body.String(), `href="/gamification/community"`)

	gameQuestReset(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/gamification/reset", nil))
	defer gameQuestReset(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/gamification/reset", nil))
	req := httptest.NewRequest(http.MethodPost, "/gamification/claim", strings.NewReader(url.Values{"quest": {"q-login"}, "csrf": {gameCSRF}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", "http://example.test/gamification/community?lang=de")
	w := httptest.NewRecorder()
	handler().ServeHTTP(w, req)
	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Contains(t, w.Header().Get("Location"), "/gamification/community?")
	assert.Contains(t, w.Header().Get("Location"), "claimed=q-login")
	assert.Contains(t, get(t, "/gamification/community?claimed=q-login").Body.String(), `role="status"`)
}

func postClaim(t *testing.T, id string, htmx bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/gamification/claim", strings.NewReader(url.Values{"quest": {id}, "csrf": {gameCSRF}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if htmx {
		req.Header.Set("HX-Request", "true")
	}
	w := httptest.NewRecorder()
	handler().ServeHTTP(w, req)
	return w
}

// The quests' claim form is a POST: without htmx the answer is a redirect (Post/Redirect/Get) to a page that
// shows the reward toast; with htmx it is the changed quest and a toast out of band. The CSRF field is checked.
func TestQuestClaimRoundTrip(t *testing.T) {
	gameQuestReset(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/gamification/reset", nil))
	defer gameQuestReset(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/gamification/reset", nil))
	page := get(t, "/gamification").Body.String()
	assert.Contains(t, page, `action="/gamification/claim"`)
	assert.Contains(t, page, `name="csrf" value="demo-token"`)

	bad := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/gamification/claim", strings.NewReader("quest=q-login"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler().ServeHTTP(bad, req)
	assert.Equal(t, http.StatusForbidden, bad.Code)

	w := postClaim(t, "q-login", false)
	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Contains(t, w.Header().Get("Location"), "/gamification?claimed=q-login")
	after := get(t, "/gamification?claimed=q-login").Body.String()
	assert.Contains(t, after, `role="status"`)
	assert.Contains(t, after, "+20 XP")
	assert.Equal(t, http.StatusUnprocessableEntity, postClaim(t, "q-login", false).Code, "claimed once")

	h := postClaim(t, "h-threads", true)
	assert.Equal(t, http.StatusOK, h.Code)
	assert.Contains(t, h.Body.String(), "kit-quest-done")
	assert.Contains(t, h.Body.String(), `hx-swap-oob="beforeend:#htmx-toasts"`)
	assert.Contains(t, h.Body.String(), "+80 XP")
	assert.Contains(t, strings.Join(h.Header().Values("Vary"), ","), "HX-Request")
}
