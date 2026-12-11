package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/mind-vm/flowit/go/engine"
	"github.com/mind-vm/flowit/go/engine/sse"

	"github.com/mind-vm/tabler-templ/alert"
	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/examples/reference"
	"github.com/mind-vm/tabler-templ/flowit"
	"github.com/mind-vm/tabler-templ/static"
)

// Paths of the app.
const (
	pathStatic = "/static/"
	pathRuns   = "/runs/" // Flowit's Go engine over SSE: POST /runs/, GET /runs/stream, POST /runs/{runId}/{cmd}
	pathReset  = "/reset"
	fieldFlow  = "flow" // the form field of the editor
)

// Options configure the app.
type Options struct {
	Slow time.Duration // how long the node "Wait" takes; 0 is 800ms
	Log  *slog.Logger
}

// App is the editor page, the saved flow and the run server.
type App struct {
	files *static.Files
	runs  *sse.Server
	log   *slog.Logger

	mu   sync.Mutex
	flow flowit.Doc // the saved flow; it lives in memory, a restart starts from startFlow again
}

// New builds the app: the engine with the app's node types behind Flowit's SSE transport.
func New(o Options) *App {
	if o.Slow <= 0 {
		o.Slow = 800 * time.Millisecond
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	runs := sse.New(engine.New(NodeTypes(o.Slow)), sse.Options{
		OnStart: func(r *http.Request, run *engine.Run) { o.Log.Info("run started", "id", run.ID()) },
	})
	return &App{
		// Tabler, its icons and htmx from the bundle of examples/reference: nothing comes from a CDN.
		files: static.New(pathStatic, reference.StaticFS(), static.WithFilledIcons()),
		runs:  runs,
		log:   o.Log,
		flow:  startFlow(),
	}
}

// Handler is the app with its middleware: cross-origin protection (the forms and the run routes take only
// same-origin posts), then the Content-Security-Policy with a nonce per response.
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET "+pathStatic, a.files)
	mux.Handle("GET "+flowit.Prefix, flowit.Handler())
	mux.HandleFunc("GET /{$}", a.page)
	mux.HandleFunc("POST /{$}", a.save)
	mux.HandleFunc("POST "+pathReset, a.reset)
	mux.Handle(pathRuns, http.StripPrefix(pathRuns[:len(pathRuns)-1], a.runs))
	return http.NewCrossOriginProtection().Handler(securityHeaders(mux))
}

// Flow is the saved flow.
func (a *App) Flow() flowit.Doc {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.flow
}

func (a *App) page(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, http.StatusOK, a.Flow(), shell.TakeFlash(w, r))
}

// save keeps the posted flow (checked by flowit.ParseForm) and answers with a redirect and a flash; a broken
// one gets the page again with 422 and the error.
func (a *App) save(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	doc, err := flowit.ParseForm(r, fieldFlow)
	if err != nil {
		var tooBig *http.MaxBytesError
		status := http.StatusUnprocessableEntity
		if errors.As(err, &tooBig) {
			status = http.StatusRequestEntityTooLarge
		}
		a.render(w, r, status, a.Flow(), &shell.Flash{Variant: alert.VariantDanger, Text: "Not saved: " + err.Error()})
		return
	}
	a.mu.Lock()
	a.flow = doc
	a.mu.Unlock()
	shell.SetFlash(w, r, shell.Flash{Variant: alert.VariantSuccess, Text: "Flow saved."})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// reset puts the start flow back.
func (a *App) reset(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	a.flow = startFlow()
	a.mu.Unlock()
	shell.SetFlash(w, r, shell.Flash{Variant: alert.VariantSuccess, Text: "The start flow is back."})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) render(w http.ResponseWriter, r *http.Request, status int, doc flowit.Doc, flash *shell.Flash) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := Page(a.files, doc, flash).Render(r.Context(), w); err != nil {
		a.log.Error("render", "err", err)
	}
}

// Policy is the Content-Security-Policy of every page: scripts run only with the response's nonce (Flowit's core
// passes it on to the plugin files it loads), everything else comes from the app's own origin, the run stream
// and its posts too (connect-src). Styles: 'self' plus 'unsafe-inline' for the style= attributes of Tabler's
// components, as in examples/admin; Flowit itself needs no inline style.
func Policy(nonce string) string {
	return "default-src 'self'; script-src 'nonce-" + nonce + "'; style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'"
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			http.Error(w, "no randomness", http.StatusInternalServerError)
			return
		}
		nonce := base64.RawStdEncoding.EncodeToString(b)
		w.Header().Set("Content-Security-Policy", Policy(nonce))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r.WithContext(templ.WithNonce(r.Context(), nonce)))
	})
}
