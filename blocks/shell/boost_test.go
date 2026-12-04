package shell_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/kit"
)

func props() shell.Props {
	return shell.Props{Lang: "de", Title: "Kunden", AppName: "Acme", Theme: "dark", Compact: true,
		BodyAttributes: templ.Attributes{"data-page": "kunden"},
		Head:           templ.Raw(`<link rel="stylesheet" href="/tabler.css">`),
		Scripts:        templ.Raw(`<script src="/tabler.js"></script>`),
		Sidebar:        templ.Raw(`<aside id="sidebar" class="kit-sidebar"></aside>`),
		Breadcrumbs:    []shell.Crumb{{Text: "Ablauf"}, {Text: "Kunden"}},
		Subtitle:       templ.Raw("6 Kunden"),
	}
}

// The page without Boost is what it always was: the golden file is the output of origin/main before partial
// navigation existed, with the one addition of id="kit-page" on .page. UPDATE_GOLDEN=1 rewrites it.
func TestPageGolden(t *testing.T) {
	var b strings.Builder
	ctx := kit.WithMessages(context.Background(), kit.German)
	require.NoError(t, shell.Page(props()).Render(templ.WithChildren(ctx, templ.Raw("<p>Inhalt</p>")), &b))
	got := b.String()
	const file = "testdata/page.golden.html"
	if os.Getenv("UPDATE_GOLDEN") != "" {
		require.NoError(t, os.WriteFile(file, []byte(got), 0o644))
	}
	want, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, string(want), got)
	assert.NotContains(t, got, "hx-boost")
	assert.NotContains(t, got, "data-kit-frame")
	assert.NotContains(t, got, "shell-boost")
}

// serve renders the shell page behind Boost for one request.
func serve(t *testing.T, p shell.Props, hdr map[string]string, nonce string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	h := shell.Boost(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := templ.WithChildren(r.Context(), templ.Raw("<p>Inhalt</p>"))
		if nonce != "" {
			ctx = templ.WithNonce(ctx, nonce)
		}
		_ = shell.Page(p).Render(ctx, w)
	}))
	r := httptest.NewRequest("GET", "/kunden", nil)
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w, w.Body.String()
}

var navHeaders = map[string]string{"HX-Request": "true", "HX-Target": "kit-page"}

func TestBoostFullPage(t *testing.T) {
	w, h := serve(t, props(), nil, "")
	assert.Contains(t, h, `<div class="page" hx-boost="true" id="kit-page">`)
	assert.True(t, strings.HasPrefix(h, "<!doctype html>"))
	assert.Regexp(t, `<body[^>]* data-kit-frame="[0-9a-f]{16}"`, h)
	assert.Contains(t, h, `data-kit-body=`)
	assert.Contains(t, h, `"once:shell-boost"`)
	assert.Equal(t, []string{"HX-Request, HX-Target, HX-History-Restore-Request"}, w.Header().Values("Vary"))
}

func TestBoostPartial(t *testing.T) {
	p := props()
	p.Panel = templ.Raw(`<aside id="kit-sidepanel">Notizen</aside>`)
	_, h := serve(t, p, navHeaders, "")
	assert.True(t, strings.HasPrefix(h, "<title>Kunden · Acme</title><div class=\"page\""), h[:80])
	assert.NotContains(t, h, "<html")
	assert.NotContains(t, h, "<body")
	assert.NotContains(t, h, "tabler.js", "no scripts in the partial")
	assert.NotContains(t, h, "shell-boost")
	assert.Contains(t, h, "<p>Inhalt</p>")
	assert.Contains(t, h, `<aside id="kit-sidepanel">Notizen</aside></div>`, "the panel inside the region")
	assert.Regexp(t, `data-kit-frame="[0-9a-f]{16}"`, h)
	assert.Contains(t, h, `data-kit-body="{&#34;class&#34;:&#34;kit-compact&#34;,&#34;data-page&#34;:&#34;kunden&#34;}"`)
	assert.NotContains(t, h, "data-kit-full-load")

	p.FullLoad = true
	_, h = serve(t, p, navHeaders, "")
	assert.Contains(t, h, "data-kit-full-load")
}

func TestBoostPartialNeedsTheTargetAndNotAHistoryRestore(t *testing.T) {
	for _, hdr := range []map[string]string{
		{"HX-Request": "true"},
		{"HX-Request": "true", "HX-Target": "other"},
		{"HX-Request": "true", "HX-Target": "kit-page", "HX-History-Restore-Request": "true"},
		{"HX-Target": "kit-page"},
	} {
		_, h := serve(t, props(), hdr, "")
		assert.True(t, strings.HasPrefix(h, "<!doctype html>"), "%v", hdr)
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("HX-Request", "true")
	r.Header.Set("HX-Target", "kit-page")
	assert.False(t, shell.Partial(r), "without Boost")
	shell.Boost(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { assert.True(t, shell.Partial(r)) })).ServeHTTP(httptest.NewRecorder(), r)
}

func frameOf(t *testing.T, h string) string {
	t.Helper()
	m := regexp.MustCompile(`data-kit-frame="([0-9a-f]+)"`).FindStringSubmatch(h)
	require.NotNil(t, m, h)
	return m[1]
}

func nonceAttr(ctx context.Context) string {
	if n := templ.GetNonce(ctx); n != "" {
		return ` nonce="` + n + `"`
	}
	return ""
}

// The frame hash of the partial equals the full page's, and neither depends on the nonce; another head,
// scripts or <html> attribute changes it.
func TestBoostFrameHash(t *testing.T) {
	_, full := serve(t, props(), nil, "")
	_, part := serve(t, props(), navHeaders, "")
	assert.Equal(t, frameOf(t, full), frameOf(t, part))

	p := props()
	p.Head = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<style`+nonceAttr(ctx)+`>a{}</style><script`+nonceAttr(ctx)+`>x()</script>`)
		return err
	})
	wa, a := serve(t, p, navHeaders, "n1")
	_, b := serve(t, p, navHeaders, "n2")
	_, c := serve(t, p, nil, "n3")
	assert.NotContains(t, wa.Body.String(), `nonce=`, "the partial has no head, so no nonce either")
	assert.Equal(t, frameOf(t, a), frameOf(t, b), "the nonce is not part of the frame")
	assert.Equal(t, frameOf(t, a), frameOf(t, c))
	assert.NotEqual(t, frameOf(t, a), frameOf(t, part), "another head")

	for name, f := range map[string]func(*shell.Props){
		"scripts": func(p *shell.Props) { p.Scripts = templ.Raw(`<script src="/v2.js"></script>`) },
		"theme":   func(p *shell.Props) { p.Theme = "light" },
		"lang":    func(p *shell.Props) { p.Lang = "en" },
	} {
		q := props()
		f(&q)
		_, o := serve(t, q, navHeaders, "")
		assert.NotEqual(t, frameOf(t, part), frameOf(t, o), name)
	}
	q := props()
	q.Title = "Anders"
	q.Sidebar = nil
	_, o := serve(t, q, navHeaders, "")
	assert.Equal(t, frameOf(t, part), frameOf(t, o), "title and sidebar are not part of the frame")
}

// Rendering the frame for its hash must not use up the once-handles of the real page.
func TestBoostFrameKeepsOnceHandles(t *testing.T) {
	once := templ.NewOnceHandle()
	p := props()
	p.Head = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return once.Once().Render(templ.WithChildren(ctx, templ.Raw("<i>once</i>")), w)
	})
	_, h := serve(t, p, nil, "")
	assert.Equal(t, 1, strings.Count(h, "<i>once</i>"))
}

func TestBoostVaryOnEveryResponse(t *testing.T) {
	h := shell.Boost(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Header().Add("Vary", "Cookie") }))
	for _, hdr := range []map[string]string{nil, navHeaders} {
		r := httptest.NewRequest("GET", "/", nil)
		for k, v := range hdr {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		assert.Equal(t, []string{"HX-Request, HX-Target, HX-History-Restore-Request", "Cookie"}, w.Header().Values("Vary"))
	}
}

func TestBoostPushUrlOnErrors(t *testing.T) {
	push := func(code int, htmxReq bool, pre string) string {
		h := shell.Boost(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if pre != "" {
				w.Header().Set("HX-Push-Url", pre)
			}
			w.WriteHeader(code)
		}))
		r := httptest.NewRequest("POST", "/", nil)
		if htmxReq {
			r.Header.Set("HX-Request", "true")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Header().Get("HX-Push-Url")
	}
	assert.Equal(t, "false", push(422, true, ""))
	assert.Equal(t, "false", push(500, true, ""))
	assert.Equal(t, "", push(200, true, ""))
	assert.Equal(t, "", push(303, true, ""))
	assert.Equal(t, "", push(422, false, ""), "not an htmx request")
	assert.Equal(t, "/x", push(422, true, "/x"), "the handler's own choice stays")
}

type flushRecorder struct {
	*httptest.ResponseRecorder
	flushed int
}

func (f *flushRecorder) Flush() { f.flushed++ }

func TestBoostWriterKeepsFlushAndUnwrap(t *testing.T) {
	rec := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	h := shell.Boost(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, ok := w.(http.Flusher)
		assert.True(t, ok, "http.Flusher")
		f.Flush()
		assert.NoError(t, http.NewResponseController(w).Flush(), "ResponseController via Unwrap")
		assert.Same(t, rec, w.(interface{ Unwrap() http.ResponseWriter }).Unwrap())
	}))
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("HX-Request", "true")
	h.ServeHTTP(rec, r)
	assert.Equal(t, 2, rec.flushed)
}
