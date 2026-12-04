// Package kit holds the small helpers every tabler-templ component shares: joining CSS classes and
// merging attribute maps. Components emit plain Tabler classes, so theming happens in CSS through
// Tabler's --tblr-* custom properties, never in Go.
package kit

import (
	"strings"

	"github.com/a-h/templ"
)

// Classes joins class lists, drops empty entries and duplicates, and keeps the first occurrence's order.
// Each argument may itself contain several space-separated classes.
func Classes(parts ...string) string {
	seen := map[string]bool{}
	var out []string
	for _, p := range parts {
		for _, c := range strings.Fields(p) {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	return strings.Join(out, " ")
}

// If returns class when cond holds, otherwise "".
func If(cond bool, class string) string {
	if cond {
		return class
	}
	return ""
}

// Attrs merges attribute maps left to right; later maps win. Nil maps are skipped.
func Attrs(maps ...templ.Attributes) templ.Attributes {
	out := templ.Attributes{}
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// Has reports whether the caller passed key in a, so a component can skip its own default and the passed value wins.
func Has(a templ.Attributes, key string) bool {
	_, ok := a[key]
	return ok
}

// Default sets key to value unless the caller already set it, so callers can override every default.
func Default(a templ.Attributes, key string, value any) templ.Attributes {
	if a == nil {
		a = templ.Attributes{}
	}
	if _, ok := a[key]; !ok {
		a[key] = value
	}
	return a
}

// First returns the first props value or the zero value; components take ...Props so a bare call works.
func First[P any](props []P) P {
	var p P
	if len(props) > 0 {
		p = props[0]
	}
	return p
}

// ID returns the id an element renders: the component's own id when it has one, otherwise the id the caller
// passed in a. Pair it with Without(a, "id") so only one id attribute is rendered.
func ID(id string, a templ.Attributes) string {
	if id != "" {
		return id
	}
	s, _ := a["id"].(string)
	return s
}

// Without returns a without the given keys, for components that decide those attributes themselves
// (a prop wins over the same attribute passed in Attributes). It copies only when it has to.
func Without(a templ.Attributes, keys ...string) templ.Attributes {
	found := false
	for _, k := range keys {
		if _, ok := a[k]; ok {
			found = true
		}
	}
	if !found {
		return a
	}
	out := make(templ.Attributes, len(a))
	for k, v := range a {
		out[k] = v
	}
	for _, k := range keys {
		delete(out, k)
	}
	return out
}

// WithoutID returns a without "id" when the component renders its own non-empty id (a prop wins over
// Attributes), for elements that write id only when the prop is set.
func WithoutID(id string, a templ.Attributes) templ.Attributes {
	if id == "" {
		return a
	}
	return Without(a, "id")
}
