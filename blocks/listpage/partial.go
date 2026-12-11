package listpage

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/htmx"
	"github.com/mind-vm/tabler-templ/kit"
)

// Partial reports whether the request is htmx asking for this list alone (Config.HTMX, HX-Request and an
// HX-Target that is the card's id; a history restore wants the whole page). The handler then answers with
// the card only; every other request gets the page, from the same handler and the same URL:
//
//	l := listpage.New(r, listpage.Config{HTMX: true, Columns: cols})
//	rows := listpage.Paginate(l, customers, keep)
//	if l.Partial(r) {
//		htmx.Respond(w, r, listpage.Card(l) { … })
//		return
//	}
//	page(l, rows).Render(r.Context(), w)
//
// A handler that always renders the whole page works as well: the swap takes the card out of it
// (hx-select). htmx.Respond sets Vary; a handler that writes the answer itself calls htmx.Vary(w).
func (l *List) Partial(r *http.Request) bool {
	return l.HTMX && htmx.IsHTMX(r) && r.Header.Get("HX-Target") == l.ID
}

// Vary marks the response as depending on what Partial reads, so a cache keeps the card and the page
// apart. htmx.Respond sets HX-Request itself; a handler that chooses between card and page by Partial calls
// this before it writes either.
func (l *List) Vary(w http.ResponseWriter) {
	w.Header().Add("Vary", "HX-Request, HX-Target, HX-History-Restore-Request")
}

// swap are the attributes that make an element of the list swap the card: the answer is cut down to the
// card (hx-select), which replaces the card, with the card dimmed while the request runs. They sit on the
// list's own controls and not on the card, so the buttons and links an app puts in its rows keep their own
// htmx attributes.
func (l *List) swap() templ.Attributes {
	id := "#" + l.ID
	return templ.Attributes{"hx-target": id, "hx-select": id, "hx-swap": "outerHTML", "hx-indicator": id}
}

// SwapAttrs are the htmx attributes of the list's own links and forms, for a control of the app inside the
// card (e.g. a Reset button in a custom empty state, href ResetLink) that should swap the list like the
// built-in ones: target and swap the card, push the URL. Nil without Config.HTMX, where the control is a
// plain link or form.
func (l *List) SwapAttrs() templ.Attributes { return l.boost() }

// boost makes a link or a form of the list a boosted request that pushes its URL, or nothing without HTMX.
func (l *List) boost() templ.Attributes {
	if !l.HTMX {
		return nil
	}
	a := l.swap()
	a["hx-boost"] = "true"
	a["hx-push-url"] = "true"
	return a
}

// rootAttrs are the card's own attributes: its id, the marker the script looks for and, for Lazy, the
// request that fills it once the page has loaded.
func (l *List) rootAttrs() templ.Attributes {
	a := templ.Attributes{}
	if l.HTMX {
		a = l.htmxRootAttrs()
	}
	for k, v := range l.Attributes {
		if k == "class" || (k == "id" && l.cardID() != "") {
			continue
		}
		a[k] = v
	}
	return a
}

// cardClass is the card's class: kit-list and the app's.
func (l *List) cardClass() string {
	c, _ := l.Attributes["class"].(string)
	return kit.Classes("kit-list", c)
}

func (l *List) htmxRootAttrs() templ.Attributes {
	a := templ.Attributes{"data-kit-list": true}
	if l.Lazy {
		for k, v := range l.swap() {
			a[k] = v
		}
		a["hx-get"] = l.Link(l.Page)
		a["hx-trigger"] = "load"
		a["hx-push-url"] = "false"
		a["aria-busy"] = "true"
	}
	return a
}

// bulkAttrs make the bulk form post with htmx: the answer is the card again (and, from the handler, a
// toast). Without htmx on the page it is the plain POST with its redirect.
func (l *List) bulkAttrs(p BulkProps) templ.Attributes {
	if !l.HTMX {
		return nil
	}
	a := l.swap()
	a["hx-post"] = p.Action
	return a
}

// liveAttrs make the search field send the form while typing.
func (l *List) liveAttrs() templ.Attributes {
	if !l.HTMX || !l.Live {
		return nil
	}
	a := l.swap()
	a["hx-get"] = l.Path
	a["hx-include"] = "closest form"
	a["hx-trigger"] = "input changed delay:300ms"
	a["hx-sync"] = "closest form:replace"
	a["hx-push-url"] = "true"
	return a
}
