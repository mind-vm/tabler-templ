package main

import (
	"net/http"

	"github.com/mind-vm/tabler-templ/locale"
)

const langCookie = "demo-lang"

// demoLocales are the languages the demo can show every page in.
var demoLocales = []locale.Locale{locale.English, locale.German}

// pickLocale chooses the language of a request: ?lang=de (remembered in a cookie so the next page
// follows), then the cookie, else English. Only the demo's own pages use it; the reference app is German
// by design and sets its own locale.
func pickLocale(w http.ResponseWriter) func(*http.Request) locale.Locale {
	return func(r *http.Request) locale.Locale {
		if q := r.URL.Query().Get("lang"); q != "" {
			l := locale.Match(q, demoLocales...)
			if w != nil {
				http.SetCookie(w, &http.Cookie{Name: langCookie, Value: l.Tag[:2], Path: "/", MaxAge: 31536000, SameSite: http.SameSiteLaxMode})
			}
			return l
		}
		if c, err := r.Cookie(langCookie); err == nil {
			return locale.Match(c.Value, demoLocales...)
		}
		return locale.English
	}
}

// withLocale puts the request's language into its context. Middleware has no ResponseWriter for pick, so
// the cookie is set here.
func withLocale(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		locale.Middleware(pickLocale(w))(next).ServeHTTP(w, r)
	})
}
