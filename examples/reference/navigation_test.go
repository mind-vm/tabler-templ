package reference

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// getAs sends a GET with the headers of a navigation request (htmx, HX-Target: kit-page) when partial is set.
func (c *client) getAs(path string, partial bool) (*http.Response, string) {
	c.t.Helper()
	req, err := http.NewRequest(http.MethodGet, c.srv.URL+path, nil)
	require.NoError(c.t, err)
	if partial {
		req.Header.Set("HX-Request", "true")
		req.Header.Set("HX-Target", "kit-page")
	}
	res, err := c.c.Do(req)
	require.NoError(c.t, err)
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

// By default the reference loads whole pages: no hx-boost, no htmx on a page without a list, and a navigation
// request is answered with the whole page too.
func TestNavigation_OffByDefault(t *testing.T) {
	c := newClient(t)
	res, body := c.getAs(pathStart, false)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.NotContains(t, body, "hx-boost")
	assert.NotContains(t, body, `id="htmx-dialog"`)
	assert.Contains(t, body, `<option value="ganz" selected>Navigation: ganze Seite</option>`)
	_, body = c.getAs(pathStart, true)
	assert.True(t, strings.HasPrefix(body, "<!doctype html>"), "whole page without Boost")
}

// With ?navigation=teil (kept in a cookie) every route answers a navigation request with the title and the region
// alone, the whole page with htmx, its client and the panel inside the region, and an error status stays an error
// status.
func TestNavigation_PartialsForEveryRoute(t *testing.T) {
	c := newClient(t)
	res, body := c.getAs(Home+"?navigation=teil", false)
	require.Equal(t, http.StatusOK, res.StatusCode)
	assert.Contains(t, body, `<option value="teil" selected>Navigation: Teilseite</option>`)
	assert.Contains(t, body, `hx-boost="true"`)
	assert.Contains(t, body, `id="htmx-dialog"`, "htmx.Setup on a page that has no list")
	assert.Contains(t, body, `name="htmx-config"`, "htmx in the head of every page")
	for p, want := range pages {
		// the pages that decide by themselves (external, with a cookie) are in the table too
		res, body := c.getAs(p, true)
		assert.Equal(t, want, res.StatusCode, p)
		assert.Contains(t, res.Header.Get("Vary"), "HX-Target", p)
		assert.True(t, strings.HasPrefix(body, "<title>"), "%s: a partial starts with the title: %.60s", p, body)
		assert.Contains(t, body, `id="kit-page"`, p)
		assert.NotContains(t, body, "<html", p)
		assert.NotContains(t, body, "<!doctype", p)
		if want >= 400 {
			assert.Equal(t, "false", res.Header.Get("HX-Push-Url"), p+": an error is not pushed")
		}
		// the whole page of the same route is complete, and its panel sits in the region
		res, whole := c.getAs(p, false)
		assert.Equal(t, want, res.StatusCode, p)
		assert.True(t, strings.HasPrefix(whole, "<!doctype html>"), p)
		assert.Contains(t, whole, `hx-boost="true"`, p)
		if !strings.HasPrefix(p, pathExternal) {
			assert.Contains(t, whole, `id="kit-sidepanel"`, p)
			assert.Contains(t, body, `id="kit-sidepanel"`, p+": the panel follows the page")
			assert.Greater(t, strings.Index(whole, `id="kit-sidepanel"`), strings.Index(whole, `id="kit-page"`), p+": the panel is inside the region")
		}
	}
	// back to whole pages
	_, body = c.getAs(Home+"?navigation=ganz", false)
	assert.NotContains(t, body, "hx-boost")
	_, body = c.getAs(pathStart, true)
	assert.True(t, strings.HasPrefix(body, "<!doctype html>"))
}

// The posts of the reference keep working under Boost: a failed save answers 422 with the page, and a save
// redirects (303 for the navigation request, so htmx follows it and pushes the final URL).
func TestNavigation_PostsUnderBoost(t *testing.T) {
	c := newClient(t)
	c.getAs(Home+"?navigation=teil", false)
	req, err := http.NewRequest(http.MethodPost, c.srv.URL+customerURL("K-1001")+"/stammdaten", strings.NewReader("name=&street=x&zip=12345&city=y"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	req.Header.Set("HX-Target", "kit-page")
	res, err := c.c.Do(req)
	require.NoError(t, err)
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	assert.Equal(t, http.StatusUnprocessableEntity, res.StatusCode)
	assert.True(t, strings.HasPrefix(string(b), "<title>"), "the failed save answers with the region")
	assert.Equal(t, "false", res.Header.Get("HX-Push-Url"))
}
