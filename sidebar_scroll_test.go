package tablertempl_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/dropdown"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/sidebar"
)

// Issue #186: Top stays in place, Scroll is the one scrolling part. Scroll is a .kit-sidebar-content, so
// shell.Boost keeps its scroll position across swaps (its SCROLL selector; boosted position: scripts/screenshots).
func TestSidebarTopAndScroll(t *testing.T) {
	ctx := context.Background()
	top := render(t, ctx, mit(sidebar.Top(), `<a class="btn" href="/new">New chat</a>`))
	assert.Equal(t, `<div class="kit-sidebar-top"><a class="btn" href="/new">New chat</a></div>`, top)
	sc := render(t, ctx, mit(sidebar.Scroll(sidebar.SectionProps{Attributes: templ.Attributes{"aria-label": "Chats"}}), "<ul></ul>"))
	assert.Equal(t, `<nav class="kit-sidebar-content kit-sidebar-scroll" aria-label="Chats"><ul></ul></nav>`, sc)

	full := render(t, ctx, sidebar.Sidebar(sidebar.Props{ID: "sb"}))
	for _, want := range []string{
		".kit-sidebar-top{display:flex;flex:0 0 auto", // the fixed part does not shrink
		".kit-sidebar-header{flex:0 0 auto", ".kit-sidebar-footer{flex:0 0 auto",
		".kit-sidebar-content{display:flex;flex-direction:column;flex:1 1 auto;min-height:0;overflow-x:hidden;overflow-y:auto}",
	} {
		assert.Contains(t, full, want)
	}
}

func TestSidebarItemActions(t *testing.T) {
	ctx := context.Background()
	items := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return mit(dropdown.Item(dropdown.ItemProps{Icon: "ti-pencil"}), "Rename").Render(ctx, w)
	})
	h := render(t, ctx, sidebar.Item(sidebar.ItemProps{Href: "/c/1", Label: "Trip plan", Active: true, Actions: items}))
	for _, want := range []string{
		`<li class="kit-sidebar-item">`,
		`<a href="/c/1" class="kit-sidebar-link active" aria-current="page"`,
		`<div class="dropdown kit-sidebar-actions">`,
		`class="kit-sidebar-actions-button"`,
		`data-bs-toggle="dropdown"`,
		`aria-expanded="false"`,
		`aria-label="More actions: Trip plan"`,
		`<div class="dropdown-menu dropdown-menu-end">`,
		"Rename",
	} {
		assert.Contains(t, h, want)
	}
	// The link and the button are separate tab stops: the button is not inside the link, it follows it.
	link := h[strings.Index(h, "<a "):strings.Index(h, "</a>")]
	assert.NotContains(t, link, "<button")
	assert.Less(t, strings.Index(h, "</a>"), strings.Index(h, "<button"))

	// Own label, German default.
	h = render(t, ctx, sidebar.Item(sidebar.ItemProps{Href: "/c/1", Label: "Reise", Actions: items, ActionsLabel: "Chat verwalten"}))
	assert.Contains(t, h, `aria-label="Chat verwalten"`)
	h = render(t, kit.WithMessages(ctx, kit.German), sidebar.Item(sidebar.ItemProps{Href: "/c/1", Label: "Reise", Actions: items}))
	assert.Contains(t, h, `aria-label="Weitere Aktionen: Reise"`)

	// Without Actions the item is what it was.
	plain := render(t, ctx, sidebar.Item(sidebar.ItemProps{Href: "/c/1", Label: "Trip plan"}))
	assert.True(t, strings.HasPrefix(plain, `<li><a `), plain)
	assert.NotContains(t, plain, "kit-sidebar-actions")

	// The CSS: shown on hover and focus, always on touch screens, hidden when collapsed.
	css := render(t, ctx, sidebar.Styles())
	for _, want := range []string{
		".kit-sidebar-item:hover .kit-sidebar-actions-button,.kit-sidebar-item:focus-within .kit-sidebar-actions-button,.kit-sidebar-actions-button[aria-expanded=true]{opacity:1}",
		"@media (hover:none),(pointer:coarse){.kit-sidebar-actions-button{opacity:1}}",
		".kit-sidebar[data-collapsed] .kit-sidebar-actions{display:none}",
		// An open menu lifts its item above the following ones (#199); the class is the fallback without :has.
		".kit-sidebar-item:has(.dropdown-menu.show),.kit-sidebar-item.kit-sidebar-item-open{z-index:5}",
	} {
		assert.Contains(t, css, want)
	}
}

func TestSidebarGroupRemember(t *testing.T) {
	ctx := context.Background()
	item := render(t, ctx, sidebar.Item(sidebar.ItemProps{Href: "/r", Label: "Volume"}))
	group := func(states sidebar.GroupStates, p sidebar.GroupProps) string {
		sb := sidebar.Sidebar(sidebar.Props{ID: "sb", Groups: states})
		inner := mit(sidebar.Group(p), item)
		h := render(t, ctx, templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return sb.Render(templ.WithChildren(ctx, inner), w)
		}))
		return h[strings.Index(h, "<aside"):] // without the sheet, which names data-closed too
	}
	p := sidebar.GroupProps{Label: "Today", Collapsible: true, Open: true, Remember: true}

	// Nothing remembered: Open decides; the group carries the key for the script.
	h := group(nil, p)
	assert.Contains(t, h, `data-kit-remember="kit-sidebar-group-today"`)
	assert.NotContains(t, h, "data-closed")

	// A remembered state wins over Open, either way.
	h = group(sidebar.GroupStates{"kit-sidebar-group-today": false}, p)
	assert.Contains(t, h, "data-closed")
	assert.Contains(t, h, `aria-expanded="false"`)
	p.Open = false
	h = group(sidebar.GroupStates{"kit-sidebar-group-today": true}, p)
	assert.NotContains(t, h, "data-closed")
	assert.Contains(t, h, `aria-expanded="true"`)

	// Without Remember the cookie is ignored and the attribute is not written.
	p.Remember = false
	h = group(sidebar.GroupStates{"kit-sidebar-group-today": true}, p)
	assert.Contains(t, h, "data-closed")
	assert.NotContains(t, h, "data-kit-remember")
}

func TestSidebarGroupsCookie(t *testing.T) {
	req := func(v string) *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		if v != "" {
			r.AddCookie(&http.Cookie{Name: sidebar.GroupsCookieName, Value: v})
		}
		return r
	}
	assert.Nil(t, sidebar.Groups(req("")))
	assert.Nil(t, sidebar.Groups(req("%zz")))
	// What the script writes: encodeURIComponent of "kit-sidebar-group-today=0&projects=1".
	g := sidebar.Groups(req("kit-sidebar-group-today%3D0%26projects%3D1"))
	assert.Equal(t, sidebar.GroupStates{"kit-sidebar-group-today": false, "projects": true}, g)
}

// The script is rendered once per page, however often (also in swapped content), has no inline handler,
// and starts again after an htmx swap, so the new list's current item is scrolled into view too.
func TestSidebarScriptGuard(t *testing.T) {
	ctx := templ.WithNonce(templ.InitializeContext(context.Background()), "n0nce")
	h := render(t, ctx, templ.Join(sidebar.Script(), sidebar.Script()))
	assert.Equal(t, 2, strings.Count(h, "<script"), "the toggle script and the start script, once each per render")
	assert.Equal(t, 1, strings.Count(h, `if (k["once:sidebar"]) return;`))
	assert.Equal(t, 1, strings.Count(h, `if (k["start:sidebar"]) return;`), "guarded per page: no second listener after a swap")
	assert.Equal(t, 2, strings.Count(h, `<script nonce="n0nce">`))
	for _, want := range []string{`document.addEventListener('htmx:afterSettle'`, `DOMContentLoaded`, `[aria-current=page]`, sidebar.GroupsCookieName} {
		assert.Contains(t, h, want)
	}
	assert.NotContains(t, h, "onclick=")
}
