package accounts

import (
	"net/http"
	"net/url"

	"github.com/mind-vm/authit/authithttp"
)

// Middleware is the auth layer: it finds the user of the request's session and puts them in the context
// (From). A request without a session goes on only when public says it may (the sign-in page, the static
// files); otherwise a GET or HEAD is sent to signInPath with the page it wanted in ?next= (a local path only,
// authithttp.SafeReturnTo), any other method to signInPath alone, with 303 so the browser asks again with GET.
// failed answers when the session could not be checked at all (the database): signed out is not the same as
// unknown.
func (s *Service) Middleware(signInPath string, public func(*http.Request) bool, failed func(http.ResponseWriter, *http.Request, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok, err := s.Lookup(r)
			switch {
			case err != nil:
				failed(w, r, err)
			case ok:
				next.ServeHTTP(w, r.WithContext(With(r.Context(), u)))
			case public(r):
				next.ServeHTTP(w, r)
			default:
				to := signInPath
				if r.Method == http.MethodGet || r.Method == http.MethodHead {
					if back := authithttp.SafeReturnTo(r.URL.RequestURI(), ""); back != "" && back != "/" {
						to += "?next=" + url.QueryEscape(back)
					}
				}
				w.Header().Set("Cache-Control", "no-store")
				http.Redirect(w, r, to, http.StatusSeeOther)
			}
		})
	}
}

// SafeNext returns next when it is a path on this site (no "//host", no scheme, no control characters) and
// fallback otherwise: where to go after signing in. next comes from the browser, so anyone can put anything
// in it.
func SafeNext(next, fallback string) string { return authithttp.SafeReturnTo(next, fallback) }
