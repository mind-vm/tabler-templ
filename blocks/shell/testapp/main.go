// Command testapp is a tiny app for scripts/screenshots/shell-boost.mjs: a few pages in the shell behind
// shell.Boost, under a strict nonce Content-Security-Policy, to try partial navigation in a browser.
//
//	go run ./blocks/shell/testapp -addr 127.0.0.1:8399
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"flag"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/blocks/detail"
	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/cdn"
	kitchat "github.com/mind-vm/tabler-templ/chat"
	"github.com/mind-vm/tabler-templ/examples/reference"
	"github.com/mind-vm/tabler-templ/htmx"
	"github.com/mind-vm/tabler-templ/sidebar"
	"github.com/mind-vm/tabler-templ/static"
)

const nav = `<a id="to-a" href="/a">A</a> <a id="to-b" href="/b">B</a> <a id="to-full" href="/full">Full</a>
<a id="to-frame" href="/frame">Frame</a> <a id="to-own" href="/own">Own</a> <a id="to-plain" href="/a" hx-boost="false">Plain</a>
<a id="to-dialog" href="/dialog">Dialog</a> <a id="to-dlg" href="/dlg">Dlg</a> <a id="to-long" href="/long">Long</a> <a id="to-missing" href="/missing">Missing</a>`

func main() {
	addr := flag.String("addr", "127.0.0.1:8399", "listen address")
	flag.Parse()
	// Tabler, htmx and the icons come from the kit's embedded bundle (no CDN).
	files := static.New("/static/", reference.StaticFS())
	cdn.Base = files.Dir("npm/")
	mux := http.NewServeMux()
	mux.Handle("GET /static/", files)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	page := func(title string, edit func(*shell.Props), body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var sb strings.Builder
			for i := 0; i < 40; i++ {
				sb.WriteString(`<div><a href="/a?i=` + string(rune('a'+i%26)) + `">entry</a></div>`)
			}
			p := shell.Props{Title: title, AppName: "Test", Lang: "en",
				Head:           templ.Join(static.Head(files), htmx.Library()),
				Scripts:        templ.Join(static.Scripts(files), htmx.Setup(), detail.Script(detail.ScriptConfig{})),
				Sidebar:        templ.Raw(`<aside id="sidebar"><div class="kit-sidebar-content" style="height:120px;overflow:auto">` + nav + sb.String() + `</div></aside>`),
				BodyAttributes: templ.Attributes{"data-page": strings.ToLower(title)},
			}
			if edit != nil {
				edit(&p)
			}
			ctx := templ.WithChildren(r.Context(), templ.Raw(body))
			if err := shell.Page(p).Render(ctx, w); err != nil {
				log.Println(err)
			}
		}
	}
	mux.HandleFunc("GET /a", page("A", nil, `<p id="body">Page A</p>`))
	mux.HandleFunc("GET /b", page("B", func(p *shell.Props) {
		p.Compact = true
		p.Panel = templ.Raw(`<aside id="notes">Notes of B</aside>`)
	}, `<p id="body">Page B</p>`))
	// A full-height page with an inner scroll area (a chat history) and a composer pinned below it.
	var chat strings.Builder
	for i := 0; i < 120; i++ {
		chat.WriteString(`<p class="mb-2">Message ` + strconv.Itoa(i) + `</p>`)
	}
	// The kit's own sidebar, as an app renders it: ?collapsed=1 renders the desktop sidebar as icons.
	kitSidebar := func(collapsed bool) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			var items strings.Builder
			for i := 0; i < 40; i++ {
				_ = sidebar.Item(sidebar.ItemProps{Href: "/fullheight?i=" + strconv.Itoa(i), Icon: "ti-point", Label: "Entry " + strconv.Itoa(i)}).Render(ctx, &items)
			}
			inner := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				if err := sidebar.Header().Render(templ.WithChildren(ctx, templ.Raw("<span>Test</span>")), w); err != nil {
					return err
				}
				return sidebar.Content().Render(templ.WithChildren(ctx, templ.Raw(items.String())), w)
			})
			return sidebar.Sidebar(sidebar.Props{ID: "sidebar", Collapsed: collapsed, Label: "Navigation"}).Render(templ.WithChildren(ctx, inner), w)
		})
	}
	mux.HandleFunc("GET /fullheight", func(w http.ResponseWriter, r *http.Request) {
		collapsed := r.URL.Query().Get("collapsed") != ""
		page("Fullheight", func(p *shell.Props) {
			p.NoPageHeader = true
			p.FullHeight = true
			p.Collapsed = collapsed
			p.Sidebar = kitSidebar(collapsed)
		}, `<div id="history" class="kit-shell-scroll">`+chat.String()+`</div><div id="composer" class="py-2"><input class="form-control" aria-label="Message"></div>`)(w, r)
	})
	// kitchat.ScrollAnchor (#190): a history in the shell's scroll area ("/chat") or in the window ("/chatwindow"), with
	// buttons that append a message and grow the last one (a simulated stream) through htmx, like an SSE append would.
	var sent atomic.Int32
	msg := func(n int) string {
		return `<p class="mb-3 msg">Message ` + strconv.Itoa(n) + `<br>second line<br>third line</p>`
	}
	// card: a scrollable card body without a height of its own, so the window scrolls and the anchor must follow that.
	chatBody := func(ctx context.Context, window, card bool) string {
		var inner strings.Builder
		inner.WriteString(`<div id="log">`)
		for i := 0; i < 60; i++ {
			inner.WriteString(msg(i))
		}
		inner.WriteString(`</div><div id="stream" class="mb-3 msg">Streamed:</div>`)
		props := kitchat.ScrollAnchorProps{Window: window}
		if window || card {
			props.Inset = "#composer"
		}
		var sb strings.Builder
		_ = kitchat.ScrollAnchor(props).Render(templ.WithChildren(ctx, templ.Raw(inner.String())), &sb)
		controls := `<div id="composer" class="py-2 d-flex gap-2 align-items-center` + map[bool]string{true: ` bg-body position-sticky bottom-0`}[window || card] + `">
<button type="button" id="append" class="btn" hx-post="/chat/append" hx-target="#log" hx-swap="beforeend">Append</button>
<button type="button" id="grow" class="btn" hx-post="/chat/grow" hx-target="#stream" hx-swap="beforeend">Grow</button>
<input id="field" class="form-control" aria-label="Message"></div>`
		if window {
			return sb.String() + controls
		}
		if card {
			return `<div class="card"><div id="history" class="card-body scrollable">` + sb.String() + `</div></div>` + controls
		}
		return `<div id="history" class="kit-shell-scroll">` + sb.String() + `</div>` + controls
	}
	mux.HandleFunc("GET /chat", func(w http.ResponseWriter, r *http.Request) {
		page("Chat", func(p *shell.Props) { p.NoPageHeader = true; p.FullHeight = true }, chatBody(r.Context(), false, false))(w, r)
	})
	mux.HandleFunc("GET /chatwindow", func(w http.ResponseWriter, r *http.Request) {
		page("Chat window", func(p *shell.Props) { p.NoPageHeader = true }, chatBody(r.Context(), true, false))(w, r)
	})
	mux.HandleFunc("GET /chatcard", func(w http.ResponseWriter, r *http.Request) {
		page("Chat card", func(p *shell.Props) { p.NoPageHeader = true }, chatBody(r.Context(), false, true))(w, r)
	})
	mux.HandleFunc("POST /chat/append", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(msg(int(100 + sent.Add(1)))))
	})
	mux.HandleFunc("POST /chat/grow", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(` more text of the stream, long enough to wrap over a line or two in a narrow column. `))
	})
	mux.HandleFunc("GET /full", page("Full", func(p *shell.Props) { p.FullLoad = true }, `<p id="body">Full load page</p>`))
	mux.HandleFunc("GET /frame", page("Frame", func(p *shell.Props) {
		p.Head = templ.Join(static.Head(files), htmx.Library(), templ.Raw(`<meta name="other" content="head">`))
	}, `<p id="body">Other frame</p>`))
	mux.HandleFunc("GET /own", page("Own", nil, `<div id="own-box"><button id="own" hx-get="/fragment" hx-swap="innerHTML">load</button></div>
<form id="post" method="post" action="/post"><button id="post-go">post</button></form>
<form id="bad" method="post" action="/invalid"><button id="bad-go">invalid</button></form>
<form id="boom" method="post" action="/boom"><input id="note" name="note" value="kept"><button id="boom-go">boom</button></form>`))
	mux.HandleFunc("GET /fragment", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`<b id="loaded">loaded</b>`)) })
	// PRG: the POST redirects, htmx follows and pushes the final URL.
	mux.HandleFunc("POST /post", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/b", http.StatusSeeOther) })
	invalid := page("Invalid", nil, `<p id="body">Form with errors</p>`)
	mux.HandleFunc("POST /invalid", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		invalid(w, r)
	})
	mux.HandleFunc("POST /boom", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", http.StatusInternalServerError) })
	// The app's error page: a whole shell page with its real status.
	missing := page("Not found", func(p *shell.Props) { p.Heading = "Not found" }, `<p id="body">Nothing here</p>`)
	mux.HandleFunc("GET /missing", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		missing(w, r)
	})
	// A dialog open on the page, a tooltip, and a link inside the dialog.
	const modal = `<div class="modal modal-blur fade" id="m1" tabindex="-1" aria-hidden="true"><div class="modal-dialog"><div class="modal-content"><div class="modal-body">
<a id="modal-link" href="/b">Leave</a></div></div></div></div>`
	mux.HandleFunc("GET /dialog", page("Dialog", nil, `<button id="open-m1" class="btn" data-bs-toggle="modal" data-bs-target="#m1">open</button>
<button id="tip" class="btn" data-bs-toggle="tooltip" title="A tip">tip</button>`+modal))
	// Scroll and anchors.
	mux.HandleFunc("GET /long", page("Long", nil, `<p id="body">Long</p><a id="to-target" href="/anchor#target">to target</a>`))
	mux.HandleFunc("GET /anchor", page("Anchor", nil, `<p id="body">Anchor</p><div style="height:2500px"></div><h3 id="target">Target</h3><div style="height:1500px"></div>`))
	// A dialog with a form: a 422 answers the page again with detail's state, which reopens the dialog.
	dlgBody := func(msg string) string {
		s := `<button id="open-dlg" class="btn" data-bs-toggle="modal" data-bs-target="#dlg">open</button>
<div class="modal modal-blur fade" id="dlg" data-kit-dialog tabindex="-1" aria-hidden="true"><div class="modal-dialog"><div class="modal-content"><form id="dlg-form" method="post" action="/dlg"><div class="modal-body">`
		if msg != "" {
			s += `<div id="dlg-error" class="alert alert-danger">` + msg + `</div>`
		}
		return s + `<div class="mb-3"><input id="dlg-title" name="title" class="form-control"><button id="dlg-save" class="btn btn-primary">Save</button></div></div></form></div></div></div>`
	}
	mux.HandleFunc("GET /dlg", page("Dlg", nil, dlgBody("")))
	mux.HandleFunc("POST /dlg", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.WriteHeader(http.StatusUnprocessableEntity)
		page("Dlg", func(p *shell.Props) {
			p.Panel = detail.StateScript(detail.State{ID: "dlg", Error: "Title missing", Values: r.PostForm})
		}, dlgBody("Title missing"))(w, r)
	})

	h := shell.Boost(mux)
	log.Fatal(http.ListenAndServe(*addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		nonce := base64.RawStdEncoding.EncodeToString(b)
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'nonce-"+nonce+"'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'")
		h.ServeHTTP(w, r.WithContext(templ.WithNonce(r.Context(), nonce)))
	})))
}
