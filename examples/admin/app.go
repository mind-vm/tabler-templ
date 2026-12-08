package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/cdn"
	"github.com/mind-vm/tabler-templ/compress"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/accounts"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/i18n"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store"
	appstatic "github.com/mind-vm/tabler-templ/examples/admin/static"
	"github.com/mind-vm/tabler-templ/examples/admin/web/customers"
	"github.com/mind-vm/tabler-templ/examples/admin/web/dashboard"
	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
	"github.com/mind-vm/tabler-templ/examples/admin/web/orders"
	"github.com/mind-vm/tabler-templ/examples/admin/web/products"
	"github.com/mind-vm/tabler-templ/examples/admin/web/signin"
	"github.com/mind-vm/tabler-templ/locale"
	"github.com/mind-vm/tabler-templ/meta"
	"github.com/mind-vm/tabler-templ/static"
)

// Config is what main reads from its flags and tests set directly.
type Config struct {
	DBPath string    // the SQLite file
	Reset  bool      // delete the file first (-reset)
	Seed   bool      // fill an empty database with the demo data (-seed)
	Today  time.Time // the day "today" stands for (-today); the zero value is the real day
	Log    *slog.Logger
}

// App is Kontor: the database, the sign-in, the frame and the routes.
type App struct {
	Store    *store.Store
	Accounts *accounts.Service
	Frame    *frame.Frame
	Log      *slog.Logger
	now      func() time.Time
	mux      *http.ServeMux
}

// New opens the database (migrating it, seeding it when it is empty and cfg.Seed is set) and builds the routes.
func New(ctx context.Context, cfg Config) (*App, error) {
	log := cfg.Log
	if log == nil {
		log = slog.Default()
	}
	now := time.Now
	if !cfg.Today.IsZero() {
		fixed := time.Date(cfg.Today.Year(), cfg.Today.Month(), cfg.Today.Day(), 12, 0, 0, 0, time.UTC)
		now = func() time.Time { return fixed }
	}
	if cfg.Reset {
		if err := store.Reset(cfg.DBPath); err != nil {
			return nil, err
		}
	}
	s, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		return nil, err
	}
	if empty, err := s.Empty(ctx); err != nil {
		s.Close()
		return nil, err
	} else if empty && cfg.Seed {
		if err := s.Seed(ctx, now()); err != nil {
			s.Close()
			return nil, fmt.Errorf("seed: %w", err)
		}
		log.Info("seeded the database", "days", store.SeedDays, "today", now().Format(time.DateOnly))
	}

	acc, err := accounts.New(ctx, s, accounts.Options{Log: log, Now: now})
	if err == nil {
		err = acc.BindDemoUsers(ctx)
	}
	if err != nil {
		s.Close()
		return nil, err
	}

	files := static.New(frame.PathStatic, appstatic.FS(), static.WithFilledIcons())
	cdn.Base = files.Dir("npm/") // htmx: go run github.com/mind-vm/tabler-templ/cmd/vendor -out static/npm htmx
	f := frame.New(files, s, log)
	f.Today = now

	mux := http.NewServeMux()
	mux.Handle("GET "+frame.PathStatic, files)
	mux.Handle("POST "+frame.PathLanguage, locale.Switch(i18n.LangCookie, i18n.Locales...))
	signin.Register(mux, f, acc)
	dashboard.Register(mux, f)
	orders.Register(mux, f)
	products.Register(mux, f)
	customers.Register(mux, f)
	// Everything else is a 404 with the error page (any method, so "POST /nowhere" is not a plain-text 405).
	mux.HandleFunc("/", f.NotFound)
	return &App{Store: s, Accounts: acc, Frame: f, Log: log, now: now, mux: mux}, nil
}

// Close closes the database.
func (a *App) Close() error { return a.Store.Close() }

// Handler is the app with its middleware, outermost first:
//
//	compress -> CrossOriginProtection -> CSP -> locale -> meta -> recover -> auth -> routes
//
// The auth layer lets only the sign-in page, the language switch and the static files through without a
// session; everything else (also a path that does not exist) sends the signed out to /signin.
func (a *App) Handler() http.Handler {
	var h http.Handler = a.mux
	h = a.Accounts.Middleware(frame.PathSignIn, isPublic, a.Frame.ServerError)(h)
	h = a.Frame.Recover(h)
	h = pageMeta(h)
	h = meta.Middleware(meta.Page{
		TitleTemplate: "%s · Kontor",
		Robots:        meta.Robots{NoIndex: true, NoFollow: true}, // a back office is not for search engines
		OpenGraph:     meta.OpenGraph{SiteName: "Kontor"},
	})(h)
	// The language: the menu's cookie, else Accept-Language, else English.
	h = locale.Middleware(locale.Pick(i18n.LangCookie, i18n.Locales...))(h)
	h = vary("Accept-Language", vary("Cookie", h))
	h = securityHeaders(h)
	h = http.NewCrossOriginProtection().Handler(h)
	return compress.Handler(h)
}

// isPublic is what a request may reach without a session.
func isPublic(r *http.Request) bool {
	switch r.URL.Path {
	case frame.PathSignIn:
		return r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodPost
	case frame.PathLanguage:
		return r.Method == http.MethodPost
	}
	return (r.Method == http.MethodGet || r.Method == http.MethodHead) && strings.HasPrefix(r.URL.Path, frame.PathStatic)
}

// pageMeta adds the description in the language of the request, a layer above the app's defaults.
func pageMeta(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := meta.With(r.Context(), meta.Page{Description: i18n.T(r.Context()).Description})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func vary(header string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", header)
		next.ServeHTTP(w, r)
	})
}

// Policy is the Content-Security-Policy of every response: scripts run only with the response's nonce (no
// 'unsafe-inline', no origin but the app's own: Tabler, icons and htmx are served from static/). Styles stay
// 'self' plus 'unsafe-inline': components set style= attributes and Tabler adds styles at run time (a nonce in
// style-src would make browsers ignore 'unsafe-inline'). Same as examples/reference.
func Policy(nonce string) string {
	return "default-src 'self'; script-src 'nonce-" + nonce + "'; style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'"
}

// securityHeaders sends the policy with a new nonce per request and puts the nonce in the context, where
// templ.WithNonce makes every kit script and style carry it.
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
