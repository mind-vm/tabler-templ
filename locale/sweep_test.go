package locale_test

import (
	"context"
	"html"
	"io"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/chart"
	"github.com/mind-vm/tabler-templ/chart/svg"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
	"github.com/mind-vm/tabler-templ/trending"
)

// The German sweep renders components under locale.German and fails on any English text of the kit
// that is still in the output: a whole text node, or the value of an aria-label, title, placeholder or
// alt attribute. It finds the texts a migration forgot (a fallback written in the template). Each
// migration PR adds its components to sweepCases.

// englishTexts are the texts of kit.English (nested groups and Plural forms included) whose German
// differs; the same text in both languages ("Pages" is not, but a name like "Username") cannot leak.
func englishTexts() map[string]bool {
	en, de := reflect.ValueOf(kit.English), reflect.ValueOf(kit.German)
	out := map[string]bool{}
	var walk func(a, b reflect.Value)
	walk = func(a, b reflect.Value) {
		switch a.Kind() {
		case reflect.String:
			if s := strings.TrimSpace(a.String()); s != "" && s != strings.TrimSpace(b.String()) {
				out[s] = true
			}
		case reflect.Struct:
			for i := range a.NumField() {
				walk(a.Field(i), b.Field(i))
			}
		}
	}
	walk(en, de)
	return out
}

var (
	textNode = regexp.MustCompile(`>([^<>]+)<`)
	attrText = regexp.MustCompile(`\s(?:aria-label|title|placeholder|alt)="([^"]*)"`)
)

// leaks lists the English kit texts that out contains as a whole text node or attribute value.
func leaks(out string, english map[string]bool) []string {
	var found []string
	check := func(s string) {
		s = strings.TrimSpace(html.UnescapeString(s))
		if english[s] {
			found = append(found, s)
		}
	}
	for _, m := range textNode.FindAllStringSubmatch(out, -1) {
		check(m[1])
	}
	for _, m := range attrText.FindAllStringSubmatch(out, -1) {
		check(m[1])
	}
	return found
}

func renderIn(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, c.Render(ctx, &b))
	return b.String()
}

func children(c templ.Component, inner string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(templ.WithChildren(ctx, templ.Raw(inner)), w)
	})
}

func sweepList(target string) *listpage.List {
	return listpage.New(httptest.NewRequest("GET", target, nil), listpage.Config{PageSize: 10, PageSizes: []int{10, 25},
		Columns: []listpage.Column{{Key: "name", Label: "Name", Sort: true}, {Key: "amount", Label: "Betrag", Sort: true, Num: true}}})
}

func listpageTable(target string, rows []listpage.Row) templ.Component {
	return listpage.Table(sweepList(target), listpage.TableProps{Caption: "Kunden", Rows: rows})
}

// listpageCard has a footer with page sizes and the phones' sort select.
func listpageCard() templ.Component {
	l := sweepList("/x?sort=-amount")
	listpage.Paginate(l, make([]int, 40), nil)
	return listpage.Card(l)
}

var sweepCases = map[string]templ.Component{
	"trending up":   trending.Trending(trending.Props{Value: 9.5}),
	"trending down": trending.Trending(trending.Props{Value: -4}),
	"trending same": trending.Trending(trending.Props{}),
	"svg donut": svg.Chart(svg.Props{Type: chart.Donut, DataLabels: true, Table: true, Legend: true,
		Series: []chart.Serie{{Name: "A", Data: []float64{60}}, {Name: "B", Data: []float64{40}}}}),
	"svg bar": svg.Chart(svg.Props{Type: chart.Bar, Table: true, Categories: []string{"x", "y"},
		Series: []chart.Serie{{Name: "A", Data: []float64{1200.5, 3}}}}),
	"listpage table":        listpageTable("/x?sort=-amount&q=zzz", nil),
	"listpage table sorted": listpageTable("/x?sort=name", []listpage.Row{{Cells: []templ.Component{templ.Raw("Ada"), templ.Raw("1")}}}),
	"listpage card":         listpageCard(),
	"shell":                 children(shell.Page(shell.Props{Title: "T"}), "<p>content</p>"),
}

func TestGermanSweep(t *testing.T) {
	english := englishTexts()
	require.NotEmpty(t, english)
	de, en := locale.With(t.Context(), locale.German), t.Context()
	for name, c := range sweepCases {
		t.Run(name, func(t *testing.T) {
			assert.Empty(t, leaks(renderIn(t, de, c), english), "English text on a German page")
			_ = renderIn(t, en, c)
		})
	}
}

// The sweep itself must see an English text, or it proves nothing.
func TestSweepFindsEnglish(t *testing.T) {
	english := englishTexts()
	out := renderIn(t, t.Context(), trending.Trending(trending.Props{Value: 9.5}))
	assert.Equal(t, []string{"Increased by"}, leaks(out, english))
	assert.Contains(t, leaks(`<button aria-label="Close" title="Search">Next</button>`, english), "Close")
	assert.Contains(t, leaks(`<button aria-label="Close" title="Search">Next</button>`, english), "Next")
}
