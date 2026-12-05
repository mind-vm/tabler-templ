package htmx

import (
	"maps"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// selectorAttrs are the htmx attributes whose value names elements of the page the request starts from.
// hx-select and hx-select-oob are left out: they name elements of the response.
var selectorAttrs = []string{"hx-target", "hx-include", "hx-indicator", "hx-disabled-elt", "hx-swap-oob"}

// CheckSelectors is a contract test for rendered markup: every id must be unique, and every #id that
// hx-target, hx-include, hx-indicator, hx-disabled-elt or hx-swap-oob (with a selector, as in
// "beforeend:#toasts") names must belong to an element in html. It catches a target that a rename left
// behind and two components rendered with the same instance id. Relative selectors (this, closest …,
// find …, next …, previous …) and selectors without an id are not checked. The content of <template>
// is inert and skipped.
//
// Check the whole page, not a fragment: a fragment's targets usually lie outside it (htmx.Setup's
// toasts and dialog, the list a form refreshes).
//
//	func TestPage(t *testing.T) {
//		w := httptest.NewRecorder()
//		mux.ServeHTTP(w, httptest.NewRequest("GET", "/todos", nil))
//		htmx.CheckSelectors(t, w.Body.String())
//	}
func CheckSelectors(t TB, markup string) {
	t.Helper()
	type ref struct{ attr, value, id string }
	ids := map[string]int{}
	var refs []ref
	z := html.NewTokenizer(strings.NewReader(markup))
	inTemplate := 0
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		tok := z.Token()
		if tok.Data == "template" {
			switch tt {
			case html.StartTagToken:
				inTemplate++
			case html.EndTagToken:
				inTemplate = max(0, inTemplate-1)
			}
			continue
		}
		if inTemplate > 0 || (tt != html.StartTagToken && tt != html.SelfClosingTagToken) {
			continue
		}
		for _, a := range tok.Attr {
			if a.Key == "id" {
				if a.Val != "" {
					ids[a.Val]++
				}
				continue
			}
			name := strings.TrimPrefix(a.Key, "data-")
			if !slices.Contains(selectorAttrs, name) {
				continue
			}
			for _, id := range selectorIDs(name, a.Val) {
				refs = append(refs, ref{a.Key, a.Val, id})
			}
		}
	}
	for _, r := range refs {
		if ids[r.id] == 0 {
			t.Errorf("htmx: %s=%q: no element with id %q", r.attr, r.value, r.id)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(ids)) {
		if n := ids[id]; n > 1 {
			t.Errorf("htmx: id %q appears %d times", id, n)
		}
	}
}

// selectorIDs returns the ids that the selectors in an attribute's value start with.
func selectorIDs(attr, value string) []string {
	if attr == "hx-swap-oob" {
		// "true" or a swap style swaps by the element's own id; "style:selector" names a target.
		_, sel, ok := strings.Cut(value, ":")
		if !ok {
			return nil
		}
		value = sel
	}
	var out []string
	for part := range strings.SplitSeq(value, ",") {
		part = strings.TrimSpace(part)
		if !strings.HasPrefix(part, "#") {
			continue // this, closest …, find …, a class or tag selector
		}
		id := part[1:]
		if i := strings.IndexAny(id, " \t\n.[:>+~"); i >= 0 {
			id = id[:i]
		}
		if id != "" {
			out = append(out, id)
		}
	}
	return out
}
