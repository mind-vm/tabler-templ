package tablertempl_test

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/accordion"
	"github.com/mind-vm/tabler-templ/alert"
	"github.com/mind-vm/tabler-templ/button"
	"github.com/mind-vm/tabler-templ/colorpicker"
	"github.com/mind-vm/tabler-templ/datatable"
	"github.com/mind-vm/tabler-templ/dropdown"
	"github.com/mind-vm/tabler-templ/form"
	"github.com/mind-vm/tabler-templ/inputmask"
	"github.com/mind-vm/tabler-templ/legend"
	"github.com/mind-vm/tabler-templ/modal"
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
		{"button.Button", button.Button(button.Props{ID: "b0", Type: "button", Attributes: a("type", "submit", "id", "b1", "title", "T")}), []string{`type="submit"`, `id="b0"`, `title="T"`}},
		{"button.Check", button.Check(button.CheckProps{ID: "c0", Attributes: a("id", "c1")}), []string{`id="c0"`}},
		{"legend.Legend", legend.Legend(legend.Props{Button: true, Text: "x", Attributes: a("type", "submit")}), []string{`type="submit"`}},
		{"form.AddonButton", form.AddonButton(form.AddonButtonProps{Label: "L", Attributes: a("type", "submit", "title", "T")}), []string{`type="submit"`, `title="T"`}},
		{"colorpicker.Input", colorpicker.Input(colorpicker.Props{ID: "p0", Attributes: a("type", "color", "id", "p1")}), []string{`type="color"`, `id="p0"`}},
		{"inputmask.Input", inputmask.Input(inputmask.Props{ID: "m0", Mask: "00", Attributes: a("type", "tel", "id", "m1")}), []string{`type="tel"`, `id="m0"`}},
		{"sidebar.Item", sidebar.Item(sidebar.ItemProps{Href: "/", Label: "L", ID: "s0", Attributes: a("id", "s1", "title", "T")}), []string{`id="s0"`, `title="T"`}},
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

// When both Props.ID and Attributes["id"] are set, the prop wins and only one id is rendered; with only
// the attribute, the component uses it consistently (the accordion derives its child ids from it).
func TestPropIDWinsOverAttribute(t *testing.T) {
	ctx := context.Background()
	both := templ.Attributes{"id": "attr"}

	h := render(t, ctx, accordion.Accordion(accordion.Props{ID: "acc", Attributes: both}, []accordion.Item{{Key: "a", Title: "A"}}))
	assert.Empty(t, duplicateAttrs(h), h)
	assert.Contains(t, h, `id="acc"`)
	assert.Contains(t, h, `id="acc-a"`)
	assert.NotContains(t, h, `attr`)

	h = render(t, ctx, accordion.Accordion(accordion.Props{Attributes: both}, []accordion.Item{{Key: "a", Title: "A"}}))
	assert.Empty(t, duplicateAttrs(h), h)
	assert.Contains(t, h, `id="attr"`)
	assert.Contains(t, h, `id="attr-a"`)
	assert.Contains(t, h, `data-bs-parent="#attr"`)

	h = render(t, ctx, modal.Modal(modal.Props{ID: "m", Title: "T", Attributes: both}))
	assert.Empty(t, duplicateAttrs(h), h)
	assert.Contains(t, h, `id="m"`)
	assert.NotContains(t, h, `attr`)

	h = render(t, ctx, modal.Modal(modal.Props{Title: "T", Attributes: both}))
	assert.Empty(t, duplicateAttrs(h), h)
	assert.Contains(t, h, `id="attr"`)
	assert.Contains(t, h, `aria-labelledby="attr-title"`)

	h = render(t, ctx, datatable.Table(datatable.Props{ID: "d", Attributes: both}))
	assert.Empty(t, duplicateAttrs(h), h)
	assert.Contains(t, h, `id="d"`)
	assert.NotContains(t, h, `attr`)
}

// A Radio prop decides the input type: a passed type is dropped, never rendered twice.
func TestRadioPropWinsOverType(t *testing.T) {
	ctx := context.Background()
	at := templ.Attributes{"type": "text"}
	for name, c := range map[string]templ.Component{
		"form.SelectItem": form.SelectItem(form.SelectItemProps{Radio: true, Attributes: at}),
		"form.ImageCheck": form.ImageCheck(form.ImageCheckProps{Radio: true, Attributes: at}),
		"form.ColorCheck": form.ColorCheck(form.ColorCheckProps{Radio: true, Attributes: at}),
		"form.Check":      form.Check(form.CheckProps{Radio: true, Attributes: at}),
		"dropdown.Check":  dropdown.Check(dropdown.CheckProps{Radio: true, Attributes: at}),
		"button.Check":    button.Check(button.CheckProps{Radio: true, Attributes: at}),
	} {
		h := render(t, ctx, c)
		assert.Empty(t, duplicateAttrs(h), name+": "+h)
		assert.Contains(t, h, `type="radio"`, name)
		assert.NotContains(t, h, `type="text"`, name)
	}
}

// A passed role replaces the component's default role.
func TestPassedRoleWins(t *testing.T) {
	ctx := context.Background()
	h := render(t, ctx, alert.Alert(alert.Props{Attributes: templ.Attributes{"role": "status"}}))
	assert.Contains(t, h, `role="status"`)
	assert.NotContains(t, h, `role="alert"`)
	assert.Empty(t, duplicateAttrs(h), h)
}
