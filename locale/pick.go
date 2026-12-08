package locale

import (
	"net/http"
	"net/url"
	"strings"
)

// CookieMaxAge is how long the language cookie lives: one year.
const CookieMaxAge = 365 * 24 * 60 * 60

// Lookup returns the locale of ls whose Tag is tag (case-insensitive, exact: "de-DE", not "de"). The
// second result is false for an empty or unknown tag, so a value from a cookie or a form is never
// trusted before it has been found here.
func Lookup(tag string, ls ...Locale) (Locale, bool) {
	if tag = strings.TrimSpace(tag); tag != "" {
		for _, l := range ls {
			if strings.EqualFold(l.Tag, tag) {
				return l, true
			}
		}
	}
	return Locale{}, false
}

// Pick returns the function that chooses a request's language from ls, for Middleware:
//
//	locale.Middleware(locale.Pick("lang", locale.English, locale.German))
//
// Order: the cookie of that name (set by SetCookie or Switch) if its tag is one of ls, else the
// Accept-Language header (Match), else the first of ls, which is the fallback. A cookie with an unknown
// tag is ignored. Without ls it is English only.
func Pick(cookie string, ls ...Locale) func(*http.Request) Locale {
	if len(ls) == 0 {
		ls = []Locale{English}
	}
	return func(r *http.Request) Locale {
		if c, err := r.Cookie(cookie); err == nil {
			if l, ok := Lookup(c.Value, ls...); ok {
				return l
			}
		}
		return Match(r.Header.Get("Accept-Language"), ls...)
	}
}

// SetCookie remembers l's language in the cookie of that name: Path "/", SameSite Lax, a year, not
// readable by scripts, and Secure when the request came over TLS (or a proxy says so with
// X-Forwarded-Proto). The value is l.Tag.
func SetCookie(w http.ResponseWriter, r *http.Request, cookie string, l Locale) {
	http.SetCookie(w, &http.Cookie{
		Name: cookie, Value: l.Tag, Path: "/", MaxAge: CookieMaxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
	})
}

// Switch is the handler a language menu posts to (blocks/language): it reads the form field "lang",
// and when that is the tag of one of ls it remembers it with SetCookie; an unknown tag changes
// nothing. It then redirects (303) to the field "return" if that is a path on this site, else to "/".
// Only POST is allowed.
func Switch(cookie string, ls ...Locale) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		if l, ok := Lookup(r.PostFormValue("lang"), ls...); ok {
			SetCookie(w, r, cookie, l)
		}
		http.Redirect(w, r, LocalPath(r.PostFormValue("return")), http.StatusSeeOther)
	})
}

// LocalPath returns p when it is a path on this site ("/a?b=c"), else "/". Protocol-relative
// ("//host"), backslash and absolute URLs are refused, so a redirect to it cannot leave the site.
func LocalPath(p string) string {
	if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") || strings.ContainsAny(p, "\\\r\n") {
		return "/"
	}
	if u, err := url.Parse(p); err != nil || u.Host != "" || u.Scheme != "" {
		return "/"
	}
	return p
}
