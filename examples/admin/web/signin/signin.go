// Package signin is the way in and out of Kontor: the sign-in page (blocks/auth with the demo accounts below
// the form), the POST that checks the password and starts a session, and the POST that ends it. The checking is
// internal/accounts (authit); this package is the pages and the redirects around it.
//
//	GET  /signin    the form; ?next= is where to go afterwards (a local path), ?email= fills in the address
//	POST /signin    wrong -> the form again with 422 and the error on the e-mail field; right -> cookie,
//	                flash "Signed in as ..." and 303 to next or the dashboard
//	POST /signout   ends the session, 303 to the sign-in page with the flash "You are signed out."
package signin

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/mind-vm/tabler-templ/alert"
	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/accounts"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/i18n"
	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
)

// Register mounts the routes. They are public: the auth layer lets them through without a session.
func Register(mux *http.ServeMux, f *frame.Frame, acc *accounts.Service) {
	h := &handler{f: f, acc: acc}
	mux.HandleFunc("GET "+frame.PathSignIn, h.form)
	mux.HandleFunc("POST "+frame.PathSignIn, h.submit)
	mux.HandleFunc("POST "+frame.PathSignOut, h.signOut)
}

type handler struct {
	f   *frame.Frame
	acc *accounts.Service
}

// next is the ?next= or next field of the request when it is a local path, else "".
func next(r *http.Request) string {
	return accounts.SafeNext(r.FormValue("next"), "")
}

func (h *handler) render(w http.ResponseWriter, r *http.Request, status int, v View) {
	t := i18n.T(r.Context())
	back := frame.PathSignIn // the language menu comes back here, with the way on kept
	if v.Next != "" {
		back += "?" + url.Values{"next": {v.Next}}.Encode()
	}
	h.f.Centered(w, r, status, t.Auth.Title, page(v, back))
}

func (h *handler) form(w http.ResponseWriter, r *http.Request) {
	if _, ok := accounts.From(r.Context()); ok { // signed in already
		http.Redirect(w, r, accounts.SafeNext(r.FormValue("next"), frame.PathDashboard), http.StatusSeeOther)
		return
	}
	h.render(w, r, 0, View{Email: strings.TrimSpace(r.FormValue("email")), Next: next(r), Flash: shell.TakeFlash(w, r)})
}

func (h *handler) submit(w http.ResponseWriter, r *http.Request) {
	t := i18n.T(r.Context())
	email, password := strings.TrimSpace(r.PostFormValue("email")), r.PostFormValue("password")
	v := View{Email: email, Next: next(r)}
	if email == "" || password == "" {
		v.Errors = map[string]string{}
		if email == "" {
			v.Errors["email"] = t.Auth.EmailRequired
		}
		if password == "" {
			v.Errors["password"] = t.Auth.PasswordRequired
		}
		h.render(w, r, http.StatusUnprocessableEntity, v)
		return
	}
	token, u, err := h.acc.SignIn(r.Context(), email, password, r)
	switch {
	case errors.Is(err, accounts.ErrInvalid):
		v.Errors = map[string]string{"email": t.Auth.Invalid}
		h.render(w, r, http.StatusUnprocessableEntity, v)
		return
	case errors.Is(err, accounts.ErrLocked):
		v.Errors = map[string]string{"email": t.Auth.Locked}
		h.render(w, r, http.StatusTooManyRequests, v)
		return
	case err != nil:
		h.f.ServerError(w, r, err)
		return
	}
	if err := h.acc.SetCookie(w, r, token); err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	shell.SetFlash(w, r, shell.Flash{Variant: alert.VariantSuccess, Text: fmt.Sprintf(t.Auth.SignedIn, u.Name)})
	http.Redirect(w, r, accounts.SafeNext(r.PostFormValue("next"), frame.PathDashboard), http.StatusSeeOther)
}

func (h *handler) signOut(w http.ResponseWriter, r *http.Request) {
	if err := h.acc.SignOut(w, r); err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	shell.SetFlash(w, r, shell.Flash{Variant: alert.VariantSuccess, Text: i18n.T(r.Context()).Auth.SignedOut})
	http.Redirect(w, r, frame.PathSignIn, http.StatusSeeOther)
}
