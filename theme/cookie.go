package theme

import (
	"net/http"
	"net/url"

	"github.com/a-h/templ"
)

// CookieName is the default name of the cookie that holds the color mode.
const CookieName = "tabler-theme"

// cookieMaxAge is one year, in seconds.
const cookieMaxAge = 365 * 24 * 60 * 60

// Modes of the color scheme: the values of the cookie, of ?theme= and of localStorage tabler-theme.
const (
	Light = "light"
	Dark  = "dark"
	Auto  = "auto" // follows the browser's preference
)

// Valid reports whether mode is "light", "dark" or "auto".
func Valid(mode string) bool { return mode == Light || mode == Dark || mode == Auto }

// Cookie shares the color mode (light, dark or auto) between apps: a cookie the apps read on the server
// (Mode) and keep in step in the browser (Script, part of assets.Theme and static.Theme). The zero value
// is the default: the cookie "tabler-theme", host-only. A host-only cookie is sent to every port of the
// host (cookies do not know ports), so apps on localhost:8400 and localhost:8480 share it. Set Domain
// (e.g. "example.com") to share it between subdomains, and put Attrs on <html> so the script uses the
// same name and domain.
type Cookie struct {
	Name   string // default CookieName
	Domain string // empty: host-only; "example.com" also covers its subdomains
}

func (c Cookie) name() string {
	if c.Name == "" {
		return CookieName
	}
	return c.Name
}

// Mode is the color mode a request asks for: "light", "dark" or "auto" from ?theme=, else from the
// cookie; "" when neither holds a valid value (invalid values are ignored).
func (c Cookie) Mode(r *http.Request) string {
	if m := r.URL.Query().Get("theme"); Valid(m) {
		return m
	}
	if ck, err := r.Cookie(c.name()); err == nil && Valid(ck.Value) {
		return ck.Value
	}
	return ""
}

// PageTheme is Mode as a value for PageProps.Theme (data-bs-theme): "light" or "dark", and "" for auto
// and for no choice, which leaves the decision to the browser's preference and Tabler's theme script.
func (c Cookie) PageTheme(r *http.Request) string {
	if m := c.Mode(r); m == Light || m == Dark {
		return m
	}
	return ""
}

// Set stores mode in the cookie, for apps that save the choice on the server. It returns false and
// writes nothing when mode is not "light", "dark" or "auto". The cookie is readable by the script
// (no HttpOnly), lasts a year, and is Secure when the request came over https.
func (c Cookie) Set(w http.ResponseWriter, r *http.Request, mode string) bool {
	if !Valid(mode) {
		return false
	}
	http.SetCookie(w, &http.Cookie{
		Name:     c.name(),
		Value:    mode,
		Path:     "/",
		Domain:   c.Domain,
		MaxAge:   cookieMaxAge,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	})
	return true
}

// Attrs are the attributes for <html> that tell the script the cookie's name and domain; the defaults
// are left out. Merge them into PageProps.HTMLAttributes (or shell.Props, auth.Props).
func (c Cookie) Attrs() templ.Attributes {
	a := templ.Attributes{}
	if c.Name != "" && c.Name != CookieName {
		a["data-kit-theme-cookie"] = c.Name
	}
	if c.Domain != "" {
		a["data-kit-theme-domain"] = c.Domain
	}
	return a
}

// Carry are the attributes for a link to another app whose address differs in the host (127.0.0.1 instead
// of localhost, where no cookie is shared): on click the script appends the current mode as ?theme= to
// the target, keeping its query.
func Carry() templ.Attributes {
	return templ.Attributes{"data-kit-theme-carry": true}
}

// CarryHref is href with theme set to mode in its query, for links built on the server. It returns href
// unchanged when it does not parse or mode is not valid.
func CarryHref(href, mode string) string {
	u, err := url.Parse(href)
	if err != nil || !Valid(mode) {
		return href
	}
	q := u.Query()
	q.Set("theme", mode)
	u.RawQuery = q.Encode()
	return u.String()
}
