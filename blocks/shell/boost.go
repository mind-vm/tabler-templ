package shell

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/htmx"
)

// RegionID is the id of the region partial navigation swaps: the shell's .page element (sidebar, header,
// page header and content). It is also the HX-Target of a navigation request.
const RegionID = htmx.RegionTarget

type ctxKey int

const (
	boostKey ctxKey = iota
	partialKey
)

const vary = "HX-Request, HX-Target, HX-History-Restore-Request"

// Boost switches partial navigation on: wrap the app's handler with it (one line per product). Without it
// the shell renders whole pages and behaves as before.
//
// With it, Page boosts the links and forms inside the region (hx-boost), answers a navigation request
// (htmx, HX-Target "kit-page") with the title and the region alone, and carries what the client needs to
// tell that the frame around the region (stylesheets, scripts, <html> attributes) is still the same. Every
// response gets "Vary: HX-Request, HX-Target, HX-History-Restore-Request", and an htmx request answered
// with status 400 or above gets "HX-Push-Url: false", so a form page with errors never lands in the
// history under the URL of its POST. Without JavaScript (or htmx) every URL still answers with the whole
// page.
func Boost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), boostKey, true)
		if navigation(r) {
			ctx = context.WithValue(ctx, partialKey, true)
		}
		w.Header().Add("Vary", vary)
		if r.Header.Get("HX-Request") == "true" {
			w = &pushGuard{ResponseWriter: w}
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func navigation(r *http.Request) bool {
	return htmx.IsHTMX(r) && r.Header.Get("HX-Target") == RegionID
}

// Partial reports whether the request wants only the region: Boost is on, the request comes from htmx (not a
// history restore) and targets #kit-page. shell.Page renders the partial by itself; a handler can use this
// to skip work the partial does not show.
func Partial(r *http.Request) bool {
	return boosted(r.Context()) && navigation(r)
}

func boosted(ctx context.Context) bool {
	on, _ := ctx.Value(boostKey).(bool)
	return on
}

func partial(ctx context.Context) bool {
	on, _ := ctx.Value(partialKey).(bool)
	return on && boosted(ctx)
}

// pushGuard sets HX-Push-Url: false on an error status unless the handler chose a push itself.
type pushGuard struct {
	http.ResponseWriter
}

func (g *pushGuard) WriteHeader(status int) {
	if status >= 400 && g.Header().Get("HX-Push-Url") == "" {
		g.Header().Set("HX-Push-Url", "false")
	}
	g.ResponseWriter.WriteHeader(status)
}

// Flush keeps streaming responses (SSE) working.
func (g *pushGuard) Flush() {
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap lets http.ResponseController reach the real writer (Flush, deadlines, Hijack).
func (g *pushGuard) Unwrap() http.ResponseWriter { return g.ResponseWriter }

// frameCtx hides the render state of ctx (templ's once handles) behind a fresh one, so the frame can be
// rendered for its hash without marking anything as rendered for the real page.
type frameCtx struct {
	context.Context
	fresh context.Context
}

func (c frameCtx) Value(k any) any {
	if v := c.fresh.Value(k); v != nil {
		return v
	}
	return c.Context.Value(k)
}

// frame is the signature of what lies outside the region: Head, Scripts and the <html> attributes, rendered
// without a nonce. The partial carries it on the region, the full page on <body>; the client loads the
// whole page when the two differ.
func frame(ctx context.Context, p Props) string {
	ctx = templ.WithNonce(frameCtx{Context: ctx, fresh: templ.InitializeContext(context.Background())}, "")
	h := sha256.New()
	for _, c := range []templ.Component{p.Head, p.Scripts} {
		if c != nil {
			_ = c.Render(ctx, h)
		}
		h.Write([]byte{0})
	}
	a, _ := json.Marshal(htmlAttrs(ctx, p))
	h.Write(a)
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// bodyJSON is the body's attributes as the client applies them.
func bodyJSON(p Props) string {
	b, _ := json.Marshal(bodyAttrs(p))
	return string(b)
}

func regionAttrs(ctx context.Context, p Props) templ.Attributes {
	a := templ.Attributes{"id": RegionID}
	if boosted(ctx) {
		a["hx-boost"] = "true"
		if partial(ctx) {
			a["data-kit-body"] = bodyJSON(p)
			a["data-kit-frame"] = frame(ctx, p)
		}
	}
	if p.FullLoad {
		a["data-kit-full-load"] = true
	}
	return a
}

// pageBodyAttrs are the body's attributes; with Boost on also the frame signature and the attributes
// as data, which the client compares and replaces on the next navigation.
func pageBodyAttrs(ctx context.Context, p Props) templ.Attributes {
	a := bodyAttrs(p)
	if boosted(ctx) {
		a["data-kit-body"] = bodyJSON(p)
		a["data-kit-frame"] = frame(ctx, p)
	}
	return a
}
