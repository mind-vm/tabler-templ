package shell

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/mind-vm/tabler-templ/alert"
)

// FlashCookie is the name of the cookie that carries a flash message across a redirect.
const FlashCookie = "flash"

const (
	flashMaxAge    = 60   // seconds the message survives; it is meant for the very next page
	flashMaxCookie = 1024 // bytes of the encoded value; larger cookies are never written and ignored when read
)

// flashWire is the cookie's content (base64url of this JSON). Short keys keep the cookie small.
type flashWire struct {
	Variant  string `json:"v,omitempty"`
	Icon     string `json:"i,omitempty"`
	Text     string `json:"t"`
	Next     string `json:"n,omitempty"`
	NextHref string `json:"h,omitempty"`
}

var flashIcon = regexp.MustCompile(`^ti-[a-z0-9-]{1,40}$`)

// SetFlash stores f for the next page: call it before redirecting (post/redirect/get), then read it
// there with TakeFlash. The message travels in a short-lived cookie (HttpOnly, SameSite=Lax, Path=/,
// 60 seconds, Secure when r came over TLS or through a proxy that says so with X-Forwarded-Proto:
// https). It is not signed: it can only change the text of a message the page shows to its own user,
// and the text is escaped when rendered. An empty Text sets nothing.
//
// The encoded cookie is limited to 1 KiB. A longer message is cut at the end of its text (with "…")
// and loses its Next link, so a page never fails because of a long error message.
func SetFlash(w http.ResponseWriter, r *http.Request, f Flash) {
	if f.Text == "" {
		return
	}
	v := flashWire{Variant: string(f.Variant), Icon: f.Icon, Text: f.Text, Next: f.Next, NextHref: f.NextHref}
	enc := encodeFlash(v)
	if len(enc) > flashMaxCookie {
		v.Next, v.NextHref = "", ""
		for enc = encodeFlash(v); len(enc) > flashMaxCookie && v.Text != ""; enc = encodeFlash(v) {
			v.Text = cutRunes(v.Text, len([]rune(v.Text))*9/10-1)
		}
	}
	if v.Text == "" {
		return
	}
	http.SetCookie(w, flashCookie(r, enc, flashMaxAge))
}

// TakeFlash returns the message SetFlash stored and removes the cookie, so the message shows once. It
// returns nil when there is none, and also for a cookie that is too large, undecodable, without text
// or otherwise broken (that cookie is removed as well). Pass the result to Props.Flash.
//
// Only what the shell can render safely is returned: a known Variant (else the default), an icon
// named "ti-…" (else the default icon), and a NextHref that is a local path (the rule of listpage.LocalPath), else
// Next and NextHref are dropped.
func TakeFlash(w http.ResponseWriter, r *http.Request) *Flash {
	c, err := r.Cookie(FlashCookie)
	if err != nil {
		return nil
	}
	http.SetCookie(w, flashCookie(r, "", -1))
	if len(c.Value) > flashMaxCookie {
		return nil
	}
	b, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil {
		return nil
	}
	var v flashWire
	if json.Unmarshal(b, &v) != nil || v.Text == "" || !utf8.ValidString(v.Text) {
		return nil
	}
	f := &Flash{Text: v.Text}
	switch alert.Variant(v.Variant) {
	case alert.VariantInfo, alert.VariantSuccess, alert.VariantWarning, alert.VariantDanger:
		f.Variant = alert.Variant(v.Variant)
	}
	if flashIcon.MatchString(v.Icon) {
		f.Icon = v.Icon
	}
	if href, ok := localPath(v.NextHref); ok && v.Next != "" && utf8.ValidString(v.Next) {
		f.Next, f.NextHref = v.Next, href
	}
	return f
}

// localPath accepts only an address on this site: a path starting with one "/", no scheme, host,
// backslash or control character. It is the rule of listpage.LocalPath; the shell keeps its own copy
// because listpage cannot be imported here (import cycle through static's tests).
func localPath(s string) (string, bool) {
	if len(s) == 0 || s[0] != '/' || strings.HasPrefix(s, "//") {
		return "", false
	}
	for _, c := range s {
		if c < 0x20 || c == 0x7f || c == '\\' {
			return "", false
		}
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil {
		return "", false
	}
	return s, true
}

func encodeFlash(v flashWire) string {
	b, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(b)
}

func cutRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n]) + "…"
}

func flashCookie(r *http.Request, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: FlashCookie, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
	}
}
