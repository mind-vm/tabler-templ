package tablertempl_test

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/button"
	"github.com/mind-vm/tabler-templ/colorpicker"
	"github.com/mind-vm/tabler-templ/dropdown"
	"github.com/mind-vm/tabler-templ/form"
	"github.com/mind-vm/tabler-templ/inputmask"
	"github.com/mind-vm/tabler-templ/legend"
	"github.com/mind-vm/tabler-templ/sidebar"
)

var (
	tagRe  = regexp.MustCompile(`<([a-zA-Z][a-zA-Z0-9-]*)((?:"[^"]*"|'[^']*'|[^>"'])*)>`)
	attrRe = regexp.MustCompile(`([^\s=/"'<>]+)(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+))?`)
)

// duplicateAttrs lists "<tag> name" for every element that carries an attribute name twice.
func duplicateAttrs(html string) []string {
	var dups []string
	for _, m := range tagRe.FindAllStringSubmatch(html, -1) {
		seen := map[string]bool{}
		for _, a := range attrRe.FindAllStringSubmatch(m[2], -1) {
			name := strings.ToLower(a[1])
			if seen[name] {
				dups = append(dups, "<"+m[1]+"> "+name)
			}
			seen[name] = true
		}
	}
	return dups
}

func TestDuplicateAttrsHelper(t *testing.T) {
	assert.Equal(t, []string{"<button> type"}, duplicateAttrs(`<button type="button" class="a" type="submit">x</button>`))
	assert.Empty(t, duplicateAttrs(`<button type="submit" class="a" disabled>x</button>`))
}

// An attribute you pass wins over a default (README convention): the output has it once, with the passed value.
func TestPassedAttributesWin(t *testing.T) {
	ctx := context.Background()
	a := func(kv ...string) templ.Attributes {
		m := templ.Attributes{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	cases := []struct {
		name string
		c    templ.Component
		want []string
	}{
		{"dropdown.Item", dropdown.Item(dropdown.ItemProps{Attributes: a("type", "submit")}), []string{`type="submit"`}},
		{"dropdown.Toggle", dropdown.Toggle(button.Props{Attributes: a("type", "submit", "id", "t1", "title", "T")}), []string{`type="submit"`, `id="t1"`, `title="T"`}},
		{"button.Button", button.Button(button.Props{ID: "b0", Type: "button", Attributes: a("type", "submit", "id", "b1", "title", "T")}), []string{`type="submit"`, `id="b1"`, `title="T"`}},
		{"button.Check", button.Check(button.CheckProps{ID: "c0", Attributes: a("id", "c1")}), []string{`id="c1"`}},
		{"legend.Legend", legend.Legend(legend.Props{Button: true, Text: "x", Attributes: a("type", "submit")}), []string{`type="submit"`}},
		{"form.AddonButton", form.AddonButton(form.AddonButtonProps{Label: "L", Attributes: a("type", "submit", "title", "T")}), []string{`type="submit"`, `title="T"`}},
		{"colorpicker.Input", colorpicker.Input(colorpicker.Props{ID: "p0", Attributes: a("type", "color", "id", "p1")}), []string{`type="color"`, `id="p1"`}},
		{"inputmask.Input", inputmask.Input(inputmask.Props{ID: "m0", Mask: "00", Attributes: a("type", "tel", "id", "m1")}), []string{`type="tel"`, `id="m1"`}},
		{"sidebar.Item", sidebar.Item(sidebar.ItemProps{Href: "/", Label: "L", ID: "s0", Attributes: a("id", "s1", "title", "T")}), []string{`id="s1"`, `title="T"`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := render(t, ctx, tc.c)
			assert.Empty(t, duplicateAttrs(h), h)
			for _, w := range tc.want {
				assert.Equal(t, 1, strings.Count(h, " "+w), h)
			}
		})
	}
}
