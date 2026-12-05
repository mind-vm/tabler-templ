package htmx

import (
	"strings"
	"testing"
)

func TestCheckSelectors(t *testing.T) {
	for _, c := range []struct {
		name string
		html string
		errs []string // substrings, one per expected error, in order
	}{
		{"clean", `<div id="a" hx-get="/x" hx-target="#a" hx-include="#f, closest form"><form id="f"></form></div>`, nil},
		{"duplicate id", `<p id="a"></p><span id="a"></span><i id="a"></i>`, []string{`id "a" appears 3 times`}},
		{"missing target", `<button hx-target="#nope">x</button>`, []string{`hx-target="#nope": no element with id "nope"`}},
		{"data- prefix", `<button data-hx-indicator="#spin">x</button>`, []string{`data-hx-indicator="#spin": no element with id "spin"`}},
		{"each part of a list", `<i id="b"></i><input hx-include="#b,#c">`, []string{`no element with id "c"`}},
		{"relative selectors are skipped", `<a hx-target="closest tr" hx-include="this, find input, next .x, previous p, body"></a>`, nil},
		{"compound selector checks its id", `<i id="t"></i><a hx-target="#t .row" hx-disabled-elt="#u > button"></a>`, []string{`no element with id "u"`}},
		{"class selector is not checked", `<a hx-target=".somewhere"></a>`, nil},
		{"oob with a selector", `<div hx-swap-oob="beforeend:#toasts"></div>`, []string{`hx-swap-oob="beforeend:#toasts": no element with id "toasts"`}},
		{"oob without a selector", `<div id="x" hx-swap-oob="true"></div><div id="y" hx-swap-oob="outerHTML"></div>`, nil},
		{"template content is inert", `<i id="a"></i><template><i id="a"></i><b hx-target="#gone"></b></template>`, nil},
		{"script text is not markup", `<script>var s = '<i id="a"></i><b hx-target="#gone">';</script><i id="a"></i>`, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeT{}
			CheckSelectors(f, c.html)
			if len(f.errs) != len(c.errs) {
				t.Fatalf("got %d errors %q, want %d", len(f.errs), f.errs, len(c.errs))
			}
			for i, want := range c.errs {
				if !strings.Contains(f.errs[i], want) {
					t.Errorf("error %d = %q, want it to contain %q", i, f.errs[i], want)
				}
			}
		})
	}
}
