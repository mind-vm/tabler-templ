// Package frame is the shell of Kontor: the sidebar with the four areas, the header, the page head with the
// self-hosted Tabler, the error pages and the empty state of an area that is not built yet. Every page of
// the app is rendered through Frame.Render, so the frame is the one place that knows the navigation.
//
// What a page gets for free from Render: the user menu at the foot of the sidebar (sign out), the language
// menu in the header, the flash message of the last redirect (shell.SetFlash, taken from the cookie) and,
// for the read-only role, the notice above the content. What a page does itself: Frame.Allow (or Require) on
// every route that changes something, and Render with its Area.
//
// A-3 .. A-7: a page fills its area by registering routes (Register(mux, frame)) and calling Render; the
// empty state in this package goes away when the page exists.
package frame

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/blocks/errorpage"
	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/accounts"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/i18n"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/meta"
	"github.com/mind-vm/tabler-templ/static"
)

// Area is a section of the sidebar. A page names its area in Page.Key to mark the entry.
type Area string

const (
	AreaDashboard Area = "dashboard"
	AreaOrders    Area = "orders"
	AreaProducts  Area = "products"
	AreaCustomers Area = "customers"
)

// Paths of the areas; the pages register themselves below them.
const (
	PathDashboard = "/"
	PathOrders    = "/orders"
	PathProducts  = "/products"
	PathCustomers = "/customers"
	PathStatic    = "/static/"
	PathSignIn    = "/signin"
	PathSignOut   = "/signout"
	PathLanguage  = "/language"
)

// Frame renders pages. Create it once with New and give it to every web package.
type Frame struct {
	Files *static.Files
	Store shop.Store
	Log   *slog.Logger
	// Today is the app's clock ("today" is fixed by the -today flag); the pages of A-3 .. A-7 read time here
	// and nowhere else.
	Today func() time.Time
}

// New returns a Frame that serves its assets from files and counts open orders in store.
func New(files *static.Files, store shop.Store, log *slog.Logger) *Frame {
	if log == nil {
		log = slog.Default()
	}
	return &Frame{Files: files, Store: store, Log: log, Today: time.Now}
}

// Page is what a handler tells the frame.
type Page struct {
	Area         Area            // marks the sidebar entry; empty on pages that belong to none
	Title        string          // <title> and the meta title (meta.With); default Heading
	Heading      string          // page heading; default Title
	Crumbs       []shell.Crumb   // breadcrumbs; the frame prepends the dashboard
	Actions      templ.Component // the page's main action(s), top right
	HeadingExtra templ.Component // e.g. a status badge
	Flash        *shell.Flash    // default: the message shell.SetFlash left for this page (shell.TakeFlash)
	Notice       templ.Component // default: the read-only notice when the signed-in role may change nothing
}

// Render writes the page with the frame around body. status 0 means 200.
func (f *Frame) Render(w http.ResponseWriter, r *http.Request, status int, p Page, body templ.Component) {
	ctx := r.Context()
	t := i18n.T(ctx)
	if p.Title == "" {
		p.Title = p.Heading
	}
	if p.Heading == "" {
		p.Heading = p.Title
	}
	ctx = meta.With(ctx, meta.Page{Title: p.Title})
	open, err := f.Store.OpenOrders(ctx)
	if err != nil {
		f.Log.Error("count open orders", "err", err)
	}
	user, signedIn := accounts.From(ctx)
	if p.Flash == nil {
		p.Flash = shell.TakeFlash(w, r)
	}
	if p.Notice == nil && signedIn && user.Role.ReadOnly() {
		p.Notice = shell.Notice(shell.NoticeProps{Text: t.ReadOnly, Icon: "ti-eye", Attributes: templ.Attributes{"data-notice": "read-only"}})
	}
	crumbs := p.Crumbs
	if len(crumbs) > 0 {
		crumbs = append([]shell.Crumb{{Text: t.Nav.Dashboard, Href: PathDashboard}}, crumbs...)
	}
	props := shell.Props{
		AppName:        t.AppName,
		Title:          p.Title,
		Head:           head(f),
		Scripts:        static.Scripts(f.Files),
		Sidebar:        sidebarOf(f, p.Area, open, user, signedIn),
		Brand:          brand(),
		Breadcrumbs:    crumbs,
		HeaderActions:  headerActions(r),
		Heading:        p.Heading,
		HeadingExtra:   p.HeadingExtra,
		Actions:        p.Actions,
		Flash:          p.Flash,
		Notice:         p.Notice,
		BodyAttributes: templ.Attributes{"data-area": string(p.Area)},
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if status != 0 {
		w.WriteHeader(status)
	}
	if err := shell.Page(props).Render(templ.WithChildren(ctx, body), w); err != nil {
		f.Log.Error("render page", "path", r.URL.Path, "err", err)
	}
}

// errorPage renders an error page without the frame: it must work when the frame itself fails (no database)
// and for people who are not signed in.
func (f *Frame) errorPage(w http.ResponseWriter, r *http.Request, status int, code, title, text string) {
	t := i18n.T(r.Context())
	ctx := meta.With(r.Context(), meta.Page{Title: title})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	err := errorpage.Page(errorpage.Props{Title: title, Head: head(f)},
		errorpage.Error{Code: code, Title: title, Text: text, HomeHref: PathDashboard, HomeText: t.Errors.Home}).Render(ctx, w)
	if err != nil {
		f.Log.Error("render error page", "status", status, "err", err)
	}
}

// NotFound answers 404 with the error page. Register it for "/" so it catches every unknown path.
func (f *Frame) NotFound(w http.ResponseWriter, r *http.Request) {
	t := i18n.T(r.Context())
	f.errorPage(w, r, http.StatusNotFound, "404", t.Errors.NotFoundTitle, t.Errors.NotFoundText)
}

// Forbidden answers 403 with the error page, when a role may not do what it asked for (see Allow).
func (f *Frame) Forbidden(w http.ResponseWriter, r *http.Request) {
	t := i18n.T(r.Context())
	f.errorPage(w, r, http.StatusForbidden, "403", t.Errors.ForbiddenTitle, t.Errors.ForbiddenText)
}

// Require returns the signed-in user when their role may do a, and otherwise answers 403 and returns false.
// A handler that changes something calls it first and returns on false. The server decides here; the buttons
// a page hides from a role (shop.Role.Can) are a courtesy, not the protection.
func (f *Frame) Require(w http.ResponseWriter, r *http.Request, a shop.Action) (shop.User, bool) {
	u, ok := accounts.From(r.Context())
	if !ok || !u.Role.Can(a) {
		f.Forbidden(w, r)
		return shop.User{}, false
	}
	return u, true
}

// Allow wraps a handler so that it only runs for a role that may do a (Require).
func (f *Frame) Allow(a shop.Action, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := f.Require(w, r, a); ok {
			next.ServeHTTP(w, r)
		}
	})
}

// Centered renders a page without navigation (sign-in) with the app's head, scripts and brand around body.
// status 0 means 200.
func (f *Frame) Centered(w http.ResponseWriter, r *http.Request, status int, title string, body templ.Component) {
	ctx := meta.With(r.Context(), meta.Page{Title: title})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if status != 0 {
		w.WriteHeader(status)
	}
	if err := centered(f).Render(templ.WithChildren(ctx, body), w); err != nil {
		f.Log.Error("render centered page", "path", r.URL.Path, "err", err)
	}
}

// ServerError logs err and answers 500 with the error page. The text names no detail: it must not leak.
func (f *Frame) ServerError(w http.ResponseWriter, r *http.Request, err error) {
	f.Log.Error("server error", "method", r.Method, "path", r.URL.Path, "err", err)
	t := i18n.T(r.Context())
	f.errorPage(w, r, http.StatusInternalServerError, "500", t.Errors.ServerTitle, t.Errors.ServerText)
}

// Recover turns a panic of a handler into the 500 page, so a bug in one page does not drop the connection.
func (f *Frame) Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil && v != http.ErrAbortHandler {
				f.ServerError(w, r, panicError{v})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type panicError struct{ v any }

func (p panicError) Error() string { return fmt.Sprint("panic: ", p.v) }

// Placeholder serves the empty state of an area that is not built yet, with its sidebar entry marked.
// A-3 .. A-7 replace the call in their package's Register with the real handler.
func (f *Frame) Placeholder(area Area) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		at := i18n.T(r.Context()).Area(string(area))
		p := Page{Area: area, Title: at.Heading}
		if area != AreaDashboard {
			p.Crumbs = []shell.Crumb{{Text: at.Heading}}
		}
		f.Render(w, r, 0, p, soon(areaIcon(area), at.Empty))
	}
}
