package listpage_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/htmx"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/table"
)

func renderCard(t *testing.T, ctx context.Context, target string, cfg listpage.Config) string {
	t.Helper()
	cfg.Columns = tcols
	cfg.PageSize = 2
	l := newList(target, cfg)
	rows := listpage.Paginate(l, make([]int, 5), nil)
	var sb strings.Builder
	p := listpage.TableProps{Props: table.Props{Mobile: "md"}, Caption: "Customers", BulkForm: "bulk",
		Rows: listpage.Rows(rows, func(int) listpage.Row {
			return listpage.Row{ID: "1", Label: "Ada", Cells: []templ.Component{templ.Raw("<a href=\"/c/1\">Ada</a>")}}
		})}
	c := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := listpage.BulkBar(l, listpage.BulkProps{ID: "bulk", Action: "/bulk"}).Render(ctx, w); err != nil {
			return err
		}
		return listpage.Table(l, p).Render(ctx, w)
	})
	require.NoError(t, listpage.Card(l).Render(templ.WithChildren(ctx, c), &sb))
	return sb.String()
}

func TestHTMXAttributesOnlyWhenOptedIn(t *testing.T) {
	off := renderCard(t, t.Context(), "/x?sort=name", listpage.Config{})
	for _, s := range []string{"hx-", "data-kit-list ", `class="kit-list-progress"`, "aria-busy", `id="list"`} {
		assert.NotContains(t, off, s, "without HTMX")
	}

	on := renderCard(t, t.Context(), "/x?sort=name&theme=dark", listpage.Config{HTMX: true})
	assert.Contains(t, on, `id="list"`)
	assert.Contains(t, on, `data-kit-list`)
	assert.Contains(t, on, `class="kit-list-progress"`)
	assert.Contains(t, on, `hx-target="#list"`)
	assert.Contains(t, on, `hx-select="#list"`)
	assert.Contains(t, on, `hx-swap="outerHTML"`)
	assert.Contains(t, on, `hx-indicator="#list"`)
	assert.Contains(t, on, `hx-push-url="true"`)
	assert.Contains(t, on, `hx-post="/bulk"`)
	// Boosted: the search form, the head, the footer (pages, sizes). Not the card, not the body.
	assert.Equal(t, 3, strings.Count(on, `hx-boost="true"`), on)
	assert.Regexp(t, `<form[^>]*role="search"[^>]*hx-boost="true"`, on)
	assert.Regexp(t, `<thead[^>]*hx-boost="true"`, on)
	assert.Regexp(t, `<div class="kit-list-footer"[^>]*hx-boost="true"`, on)
	tbody := on[strings.Index(on, "<tbody"):strings.Index(on, "</tbody>")]
	assert.NotContains(t, tbody, "hx-", "row links are not boosted (GSO-49)")
	assert.NotContains(t, on, "hx-trigger", "no live search, no lazy load")
	// The card carries no scripts: they sit before it, outside what a swap takes.
	card := on[strings.Index(on, `<div class="card kit-list`):]
	assert.NotContains(t, card, "<script")
	assert.Contains(t, on[:strings.Index(on, `<div class="card kit-list`)], "<script")
	// An own id without HTMX only names the card.
	named := renderCard(t, t.Context(), "/x", listpage.Config{ID: "customers"})
	assert.Contains(t, named, `id="customers"`)
	assert.NotContains(t, named, "hx-")
}

func TestLiveAndLazy(t *testing.T) {
	live := renderCard(t, t.Context(), "/x?q=a", listpage.Config{HTMX: true, Live: true, ID: "kunden"})
	assert.Contains(t, live, `hx-trigger="input changed delay:300ms"`)
	assert.Contains(t, live, `hx-include="closest form"`)
	assert.Contains(t, live, `hx-get="/x"`)
	assert.Contains(t, live, `hx-target="#kunden"`)

	// Live does nothing without HTMX.
	assert.NotContains(t, renderCard(t, t.Context(), "/x", listpage.Config{Live: true}), "hx-")

	lazy := renderCard(t, t.Context(), "/x?q=a&sort=-name", listpage.Config{HTMX: true, Lazy: true})
	assert.Contains(t, lazy, `hx-get="/x?q=a&amp;sort=-name"`)
	assert.Contains(t, lazy, `hx-trigger="load"`)
	assert.Contains(t, lazy, `aria-busy="true"`)
}

func TestLoading(t *testing.T) {
	l := newList("/x", listpage.Config{Columns: tcols, HTMX: true})
	var sb strings.Builder
	require.NoError(t, listpage.Loading(l, listpage.TableProps{}, 3).Render(t.Context(), &sb))
	h := sb.String()
	assert.Contains(t, h, `role="status">Loading …</span>`)
	assert.Equal(t, 3, strings.Count(h, "<tr>")-1) // the head's row is the other
	assert.Equal(t, 12, strings.Count(h, `class="placeholder col-`))
	assert.Contains(t, h, `<tbody class="placeholder-glow" aria-hidden="true">`)

	sb.Reset()
	require.NoError(t, listpage.Loading(l, listpage.TableProps{}, 0).Render(kit.WithMessages(t.Context(), kit.German), &sb))
	assert.Contains(t, sb.String(), "Wird geladen …")
	assert.Equal(t, 5*4, strings.Count(sb.String(), `class="placeholder col-`))
}

func TestPartial(t *testing.T) {
	req := func(h map[string]string) *http.Request {
		r := httptest.NewRequest("GET", "/x?sort=name", nil)
		for k, v := range h {
			r.Header.Set(k, v)
		}
		return r
	}
	on := listpage.New(req(nil), listpage.Config{HTMX: true})
	off := listpage.New(req(nil), listpage.Config{})
	named := listpage.New(req(nil), listpage.Config{HTMX: true, ID: "kunden"})

	for name, tc := range map[string]struct {
		l    *listpage.List
		h    map[string]string
		want bool
	}{
		"plain request":        {on, nil, false},
		"htmx for the list":    {on, map[string]string{"HX-Request": "true", "HX-Target": "list"}, true},
		"boosted":              {on, map[string]string{"HX-Request": "true", "HX-Boosted": "true", "HX-Target": "list"}, true},
		"htmx for another":     {on, map[string]string{"HX-Request": "true", "HX-Target": "other"}, false},
		"htmx without target":  {on, map[string]string{"HX-Request": "true"}, false},
		"history restore":      {on, map[string]string{"HX-Request": "true", "HX-Target": "list", "HX-History-Restore-Request": "true"}, false},
		"htmx off in Config":   {off, map[string]string{"HX-Request": "true", "HX-Target": "list"}, false},
		"own id":               {named, map[string]string{"HX-Request": "true", "HX-Target": "kunden"}, true},
		"own id, default sent": {named, map[string]string{"HX-Request": "true", "HX-Target": "list"}, false},
	} {
		assert.Equal(t, tc.want, tc.l.Partial(req(tc.h)), name)
	}
}

// handler is how an app uses Partial: the card alone for htmx, the page otherwise.
func handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l := listpage.New(r, listpage.Config{HTMX: true, Columns: tcols, PageSize: 2})
		listpage.Paginate(l, make([]int, 5), nil)
		card := listpage.Card(l)
		l.Vary(w)
		if l.Partial(r) {
			htmx.Respond(w, r, card)
			return
		}
		_ = templ.ComponentFunc(func(ctx context.Context, w2 io.Writer) error {
			_, _ = w2.Write([]byte("<html><body>"))
			if err := card.Render(ctx, w2); err != nil {
				return err
			}
			_, err := w2.Write([]byte("</body></html>"))
			return err
		}).Render(r.Context(), w)
	})
}

func TestPartialHandler(t *testing.T) {
	do := func(h map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/x?sort=name&page=2", nil)
		for k, v := range h {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		handler().ServeHTTP(w, r)
		return w
	}

	frag := do(map[string]string{"HX-Request": "true", "HX-Target": "list"})
	assert.Equal(t, 200, frag.Code)
	assert.NotContains(t, frag.Body.String(), "<html")
	assert.Contains(t, frag.Body.String(), `id="list"`)
	assert.Contains(t, frag.Header().Get("Vary"), "HX-Request")
	assert.Contains(t, frag.Header().Get("Vary"), "HX-Target")

	page := do(nil)
	assert.Contains(t, page.Body.String(), "<html")
	assert.Contains(t, page.Body.String(), `id="list"`)
	assert.Contains(t, page.Header().Get("Vary"), "HX-Request")
	assert.Contains(t, page.Header().Get("Vary"), "HX-Target")

	restore := do(map[string]string{"HX-Request": "true", "HX-Target": "list", "HX-History-Restore-Request": "true"})
	assert.Contains(t, restore.Body.String(), "<html", "a history restore gets the whole page")
}
