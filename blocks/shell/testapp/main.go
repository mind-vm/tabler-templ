// Command testapp is a tiny app for scripts/screenshots/shell-boost.mjs: a few pages in the shell behind
// shell.Boost, under a strict nonce Content-Security-Policy, to try partial navigation in a browser.
//
//	go run ./blocks/shell/testapp -addr 127.0.0.1:8399
package main

import (
	"crypto/rand"
	"encoding/base64"
	"flag"
	"log"
	"net/http"
	"strings"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/htmx"
)

const nav = `<a id="to-a" href="/a">A</a> <a id="to-b" href="/b">B</a> <a id="to-full" href="/full">Full</a>
<a id="to-frame" href="/frame">Frame</a> <a id="to-own" href="/own">Own</a> <a id="to-plain" href="/a" hx-boost="false">Plain</a>`

func main() {
	addr := flag.String("addr", "127.0.0.1:8399", "listen address")
	flag.Parse()
	mux := http.NewServeMux()
	page := func(title string, edit func(*shell.Props), body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var sb strings.Builder
			for i := 0; i < 40; i++ {
				sb.WriteString(`<div><a href="/a?i=` + string(rune('a'+i%26)) + `">entry</a></div>`)
			}
			p := shell.Props{Title: title, AppName: "Test", Lang: "en",
				Head:           htmx.Library(),
				Scripts:        htmx.Setup(),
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
	mux.HandleFunc("GET /full", page("Full", func(p *shell.Props) { p.FullLoad = true }, `<p id="body">Full load page</p>`))
	mux.HandleFunc("GET /frame", page("Frame", func(p *shell.Props) {
		p.Head = templ.Join(htmx.Library(), templ.Raw(`<meta name="other" content="head">`))
	}, `<p id="body">Other frame</p>`))
	mux.HandleFunc("GET /own", page("Own", nil, `<div id="own-box"><button id="own" hx-get="/fragment" hx-swap="innerHTML">load</button></div>
<form id="post" method="post" action="/post"><button id="post-go">post</button></form>
<form id="bad" method="post" action="/invalid"><button id="bad-go">invalid</button></form>`))
	mux.HandleFunc("GET /fragment", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`<b id="loaded">loaded</b>`)) })
	// PRG: the POST redirects, htmx follows and pushes the final URL.
	mux.HandleFunc("POST /post", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/b", http.StatusSeeOther) })
	invalid := page("Invalid", nil, `<p id="body">Form with errors</p>`)
	mux.HandleFunc("POST /invalid", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		invalid(w, r)
	})
	mux.HandleFunc("GET /missing", func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })

	h := shell.Boost(mux)
	log.Fatal(http.ListenAndServe(*addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		nonce := base64.RawStdEncoding.EncodeToString(b)
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'nonce-"+nonce+"' https://cdn.jsdelivr.net; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' https://cdn.jsdelivr.net; connect-src 'self'; object-src 'none'; base-uri 'self'")
		h.ServeHTTP(w, r.WithContext(templ.WithNonce(r.Context(), nonce)))
	})))
}
