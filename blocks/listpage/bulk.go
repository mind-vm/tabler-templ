package listpage

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/mind-vm/tabler-templ/kit"
)

const (
	// SelectParam is the name of the posted row checkboxes; Selected reads it.
	SelectParam = "id"
	// ReturnParam is the hidden field of the bulk form with the list's address; Return reads it.
	ReturnParam = "return"
)

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// selectLabel is the accessible name of a row's checkbox: "Select row: Ada".
func selectLabel(ctx context.Context, label string) string {
	s := kit.T(ctx).SelectRow
	if label != "" {
		s += ": " + label
	}
	return s
}

// Selected returns the ids of the rows ticked in the bulk form, from the posted form: in order,
// without duplicates and blanks. It reads only the body of a POST (not the query string), so a link
// cannot select rows.
func Selected(r *http.Request) []string {
	if r.ParseForm() != nil {
		return nil
	}
	var ids []string
	seen := map[string]bool{}
	for _, id := range r.PostForm[SelectParam] {
		if id = strings.TrimSpace(id); id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

// LocalPath reports whether s is a path on this site ("/customers?page=2"): it starts with one slash and
// has no scheme, host, backslash or control character (browsers read "//evil.com", "/\evil.com" and
// "/<tab>/evil.com" as another site). It returns s unchanged when it is local.
func LocalPath(s string) (string, bool) {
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

// Return redirects (303 See Other) back to the list the bulk form was posted from, the address in its
// hidden "return" field, so the visitor lands on the same page, sort and search. Only local paths are
// followed: anything else (an absolute or protocol-relative URL, a made-up value) goes to fallback, which
// is the app's own address and not checked.
func Return(w http.ResponseWriter, r *http.Request, fallback string) {
	to := fallback
	if p, ok := LocalPath(r.PostFormValue(ReturnParam)); ok {
		to = p
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}
