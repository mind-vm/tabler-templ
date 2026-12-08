// Package language holds the language menu: a Tabler dropdown in the navbar or the page header that lists
// the languages of an app and posts the chosen one, so the page reloads in it. It needs no JavaScript of
// its own: the entries are submit buttons of a plain form (Tabler's dropdown script only opens the menu),
// and the choice is remembered in a cookie by locale.Switch, read per request by locale.Pick. Tabler has
// no language menu; the markup is its dropdown with a nav-link toggle.
package language

import "github.com/a-h/templ"

// Props configure Menu.
type Props struct {
	ID         string // default "language-menu"
	Class      string
	Attributes templ.Attributes
	// Action is where the form posts, e.g. "/language" served by locale.Switch. Default "/language".
	Action string
	// Return is the path to come back to after switching, usually the current page (r.URL.RequestURI());
	// locale.Switch only follows a path on this site. Default "/".
	Return string
	// Fields are put into the form, e.g. a CSRF token.
	Fields templ.Component
	// End opens the menu towards the start of the page's end side (dropdown-menu-end); set it for a menu
	// at the right edge.
	End bool
	// Label is the button's aria-label; default kit.Messages.Language ("Language").
	Label string
}

// orDefault is s, or d when s is empty. The defaults are paths and ids, not texts.
func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}
