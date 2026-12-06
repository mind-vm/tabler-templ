package command

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
)

// DefaultID is the id of a Palette without one; Trigger opens it by default.
const DefaultID = "command-palette"

// DefaultHotkey opens the palette: "mod" is ⌘ on a Mac and Ctrl elsewhere.
const DefaultHotkey = "mod+k"

// ShortcutsHotkey opens Shortcuts.
const ShortcutsHotkey = "mod+/"

// Item is one entry of the palette: a link, a form that is sent, or a button with htmx attributes.
type Item struct {
	Text string
	// Hint is a second, quieter text after Text (a path, a date, the owner). It is searched as well.
	Hint string
	Icon string // "ti-…"
	// Href makes the item a link (a boosted page keeps its partial navigation). Otherwise Action makes it
	// a form that is sent with Method (default POST) and Values as hidden fields, e.g. a CSRF token and the
	// record's id; without both it is a <button type="button"> that Attributes can give hx-post and the like.
	Href   string
	Action string
	Method string
	Values map[string]string
	// Shortcut is a key combination written "mod+shift+n": shown at the right of the item, and pressed
	// anywhere on the page it activates the item. It needs "mod" (⌘ or Ctrl), "ctrl" or "alt" with a key,
	// so typing in a field never triggers it. Plain keys are shown, not bound.
	Shortcut string
	// Keywords are more words the filter finds the item by.
	Keywords string
	// NoRecent keeps a link out of the "Recent" list.
	NoRecent   bool
	Attributes templ.Attributes // on the option
}

// Group is a heading with its items. A group without Label lists its items without one; a Source's
// response is groups as well (Results).
type Group struct {
	Label string
	Items []Item
}

// Props are the properties of a Palette.
type Props struct {
	ID string // default DefaultID
	// Groups are the static entries (pages, actions, recent records), filtered in the browser while the
	// user types: every word of the query must be found in an item's text, hint or keywords, ignoring case
	// and accents.
	Groups []Group
	// Source is the URL htmx asks for records while the user types (hx-get, 150 ms after the last key, an
	// earlier request is dropped). It gets the query as SourceParam (default "q") and answers with the
	// markup of Results: 200 with the groups, or an empty body (or 204) for nothing. The answer is shown
	// after the static groups. Without htmx on the page the static items still work.
	Source      string
	SourceParam string
	// SourceOnOpen asks the Source with an empty query when the palette opens, for suggestions.
	SourceOnOpen bool
	// Hotkey opens (and closes) the palette; default DefaultHotkey. NoHotkey leaves it to Trigger.
	Hotkey   string
	NoHotkey bool
	// Placeholder and Label default to the language's texts (kit.Messages.Command).
	Placeholder string
	Label       string
	// Recent lists the links opened last when the field is empty, kept in the browser's localStorage
	// under RecentKey (default the ID): put the user in the key on a shared computer. RecentMax is how
	// many (default 5); NoRecent turns it off.
	RecentKey string
	RecentMax int
	NoRecent  bool
	Class     string
	// Attributes are set on the <dialog>.
	Attributes templ.Attributes
}

// TriggerProps are the properties of a Trigger.
type TriggerProps struct {
	For  string // the palette's ID, default DefaultID
	Text string // default the placeholder of the language
	// Keys is the hotkey shown at the right, default DefaultHotkey; NoKeys hides it.
	Keys       string
	NoKeys     bool
	Class      string
	Attributes templ.Attributes
}

// Shortcut is a line of the shortcut help.
type Shortcut struct {
	Keys string // "mod+k"
	Text string
}

// ShortcutGroup is a heading with its shortcuts.
type ShortcutGroup struct {
	Label     string
	Shortcuts []Shortcut
}

// ShortcutsProps are the properties of Shortcuts.
type ShortcutsProps struct {
	ID     string // default "command-shortcuts"
	Title  string // default the language's text
	Groups []ShortcutGroup
	// NoDefaults leaves out the first lines, which name the hotkeys of the palette and of this help.
	NoDefaults bool
	// PaletteHotkey is the palette's hotkey for the first line, default DefaultHotkey.
	PaletteHotkey string
	// Hotkey opens the help, default ShortcutsHotkey; NoHotkey leaves it to Open.
	Hotkey     string
	NoHotkey   bool
	Class      string
	Attributes templ.Attributes
}

// Open returns the attributes that make any button open the palette (or the shortcut help) with the id.
func Open(id string) templ.Attributes {
	return templ.Attributes{"data-command-open": id}
}

// ShortcutsOf lists the items of groups that have a Shortcut, as a group for Shortcuts.
func ShortcutsOf(label string, groups ...Group) ShortcutGroup {
	g := ShortcutGroup{Label: label}
	for _, gr := range groups {
		for _, it := range gr.Items {
			if it.Shortcut != "" {
				g.Shortcuts = append(g.Shortcuts, Shortcut{Keys: it.Shortcut, Text: it.Text})
			}
		}
	}
	return g
}

func id(s, fallback string) string { return kit.Or(s, fallback) }

// config is what the script needs to know, as a JSON attribute.
type config struct {
	Source  bool        `json:"source,omitempty"`
	Suggest bool        `json:"suggest,omitempty"`
	Recent  int         `json:"recent,omitempty"`
	Key     string      `json:"recentKey,omitempty"`
	Texts   configTexts `json:"texts"`
}

type configTexts struct {
	Recent    string            `json:"recent"`
	Searching string            `json:"searching"`
	Error     string            `json:"error"`
	Results   map[string]string `json:"results"`
}

func configOf(ctx context.Context, p Props) string {
	t := kit.T(ctx).Command
	c := config{Source: p.Source != "", Suggest: p.Source != "" && p.SourceOnOpen, Key: p.RecentKey,
		Texts: configTexts{Recent: t.Recent, Searching: t.Searching, Error: kit.T(ctx).ErrorGeneric, Results: map[string]string{
			"zero": t.Results.Form(kit.PluralZero), "one": t.Results.Form(kit.PluralOne), "two": t.Results.Form(kit.PluralTwo),
			"few": t.Results.Form(kit.PluralFew), "many": t.Results.Form(kit.PluralMany), "other": t.Results.Form(kit.PluralOther)}}}
	if !p.NoRecent {
		c.Recent = p.RecentMax
		if c.Recent <= 0 {
			c.Recent = 5
		}
	}
	b, _ := json.Marshal(c)
	return string(b)
}

// keyLabels are the key names of a combination for a page that is not on a Mac; the script writes the
// Mac's symbols over them.
func keyLabels(ctx context.Context, keys string) []string {
	t := kit.T(ctx).Command
	var out []string
	for _, part := range strings.Split(keys, "+") {
		switch p := strings.ToLower(strings.TrimSpace(part)); p {
		case "":
		case "mod", "ctrl":
			out = append(out, t.KeyCtrl)
		case "shift":
			out = append(out, t.KeyShift)
		case "alt":
			out = append(out, t.KeyAlt)
		case "meta":
			out = append(out, "Meta")
		default:
			out = append(out, strings.ToUpper(p[:1])+p[1:])
		}
	}
	return out
}

// ariaKeys is aria-keyshortcuts for a combination ("mod+k": "Control+K Meta+K").
func ariaKeys(keys string) string {
	parts := strings.Split(keys, "+")
	one := func(mod string) string {
		var out []string
		for _, p := range parts {
			switch p = strings.ToLower(strings.TrimSpace(p)); p {
			case "mod":
				out = append(out, mod)
			case "ctrl":
				out = append(out, "Control")
			case "shift":
				out = append(out, "Shift")
			case "alt":
				out = append(out, "Alt")
			case "meta":
				out = append(out, "Meta")
			case "":
			default:
				out = append(out, strings.ToUpper(p[:1])+p[1:])
			}
		}
		return strings.Join(out, "+")
	}
	if slices.Contains(parts, "mod") {
		return one("Control") + " " + one("Meta")
	}
	return one("")
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func method(m string) string {
	if m = strings.ToLower(m); m != "" {
		return m
	}
	return "post"
}

func param(s string) string {
	if s != "" {
		return s
	}
	return "q"
}

// itemAttrs are the attributes an app may add to an option; the ones that make it an option stay the
// component's.
func itemAttrs(it Item) templ.Attributes {
	return kit.Without(it.Attributes, "role", "type", "tabindex", "aria-selected", "href")
}
