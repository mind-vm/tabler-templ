package locale_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/chart"
	"github.com/mind-vm/tabler-templ/chart/svg"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
	"github.com/mind-vm/tabler-templ/trending"
)

// The components moved to the locale so far: what a page sees in German, and that English and the
// older single-purpose settings stay as they were.

func TestTrending(t *testing.T) {
	de := locale.With(t.Context(), locale.German)
	out := renderIn(t, de, trending.Trending(trending.Props{Value: 9.5}))
	assert.Contains(t, out, `<span class="visually-hidden">Gestiegen um </span>9,5 %`)
	assert.Contains(t, renderIn(t, de, trending.Trending(trending.Props{Value: -4})), `Gesunken um </span>-4 %`)
	assert.Contains(t, renderIn(t, de, trending.Trending(trending.Props{})), `Unverändert, </span>0 %`)

	out = renderIn(t, t.Context(), trending.Trending(trending.Props{Value: 9.5}))
	assert.Contains(t, out, `<span class="visually-hidden">Increased by </span>9.5%`)

	// Props win over the locale, and kit.WithMessages alone still sets the texts.
	out = renderIn(t, de, trending.Trending(trending.Props{Value: 1, Up: "Plus", Unit: "pt", Text: "+1"}))
	assert.Contains(t, out, `Plus </span>+1pt`)
	out = renderIn(t, kit.WithMessages(t.Context(), kit.German), trending.Trending(trending.Props{Value: 9.5}))
	assert.Contains(t, out, `Gestiegen um </span>9.5%`, "texts only: numbers stay English")
}

func TestSVGChartFollowsLocale(t *testing.T) {
	p := svg.Props{Type: chart.Pie, Legend: true, Table: true, DataLabels: true,
		Series: []chart.Serie{{Name: "A", Data: []float64{12.5}}, {Name: "B", Data: []float64{37.5}}}}
	en := renderIn(t, t.Context(), svg.Chart(p))
	de := renderIn(t, locale.With(t.Context(), locale.German), svg.Chart(p))
	assert.Contains(t, en, "A: 12.5 (25%)")
	assert.Contains(t, de, "A: 12,5 (25 %)")
	assert.NotContains(t, de, "12.5")

	rad := svg.Props{Type: chart.RadialBar, Series: []chart.Serie{{Name: "A", Data: []float64{72.5}}}}
	assert.Contains(t, renderIn(t, t.Context(), svg.Chart(rad)), "72.5%")
	assert.Contains(t, renderIn(t, locale.With(t.Context(), locale.German), svg.Chart(rad)), "72,5 %")

	bar := svg.Props{Type: chart.Bar, Table: true, Categories: []string{"x"}, Series: []chart.Serie{{Name: "A", Data: []float64{1234.5}}}}
	assert.Contains(t, renderIn(t, t.Context(), svg.Chart(bar)), "1,234.5")
	assert.Contains(t, renderIn(t, locale.With(t.Context(), locale.German), svg.Chart(bar)), "1.234,5")

	// A Format set on the chart wins over the locale.
	bar.Format = svg.Number(1, ".", "")
	assert.Contains(t, renderIn(t, locale.With(t.Context(), locale.German), svg.Chart(bar)), "1234.5")
}

func TestChartFollowsLocale(t *testing.T) {
	p := chart.Props{ID: "x", Type: chart.Bar, Categories: []string{"a"}, Series: []chart.Serie{{Name: "A", Data: []float64{1}}}}
	en := renderIn(t, t.Context(), chart.Chart(p))
	assert.NotContains(t, en, "&#34;number&#34;", "English writes no number config: output as before")
	assert.NotContains(t, en, `"number"`)

	de := renderIn(t, locale.With(t.Context(), locale.German), chart.Chart(p))
	assert.Contains(t, de, "number")
	assert.Contains(t, de, "&#34;decimal&#34;:&#34;,&#34;")

	p.Format = chart.Number(0, ".", " ")
	own := renderIn(t, locale.With(t.Context(), locale.German), chart.Chart(p))
	assert.Contains(t, own, "&#34;group&#34;:&#34; &#34;")
	assert.Equal(t, chart.German, locale.German.Number)
}

func TestShellLang(t *testing.T) {
	page := func(p shell.Props) string { return renderIn(t, t.Context(), shell.Page(p)) }
	assert.Contains(t, page(shell.Props{Title: "T"}), `<html lang="en"`)

	de := locale.With(t.Context(), locale.German)
	assert.Contains(t, renderIn(t, de, shell.Page(shell.Props{Title: "T"})), `<html lang="de-DE"`)
	assert.Contains(t, renderIn(t, de, shell.Page(shell.Props{Title: "T", Lang: "de"})), `<html lang="de"`, "the prop wins")
}
