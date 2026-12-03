package assistant

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/chart"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

func renderIn(t *testing.T, ctx context.Context, b Block) string {
	t.Helper()
	out, err := Fragment(ctx, BlockView(b))
	assert.NoError(t, err)
	return out
}

func TestTextsAreTheKitGroup(t *testing.T) {
	assert.Equal(t, kit.English.Assistant, English)
	assert.Equal(t, kit.German.Assistant, German)
	var _ kit.AssistantTexts = Texts{}
	assert.Equal(t, "Senden", T(locale.With(context.Background(), locale.German)).Send)
	assert.Equal(t, "Send", T(context.Background()).Send)
}

// Precedence: an app's own text for the field, then the locale, then English.
func TestTextsPrecedence(t *testing.T) {
	ctx := locale.With(context.Background(), locale.German)
	ctx = WithTexts(ctx, Texts{Send: "Abschicken"})
	assert.Equal(t, "Abschicken", T(ctx).Send)
	assert.Equal(t, "arbeitet", T(ctx).Working, "a field WithTexts leaves empty follows the locale")

	// A locale with a field left empty shows English.
	l := locale.German
	l.Messages.Assistant = kit.AssistantTexts{Send: "Los"}
	ctx = locale.With(context.Background(), l)
	assert.Equal(t, "Los", T(ctx).Send)
	assert.Equal(t, "working", T(ctx).Working)

	// kit.WithMessages alone sets the texts, as WithTexts did.
	ctx = kit.WithMessages(context.Background(), kit.Messages{Assistant: kit.AssistantTexts{Send: "Senden"}})
	assert.Equal(t, "Senden", T(ctx).Send)
	assert.Equal(t, "Thinking", T(ctx).Thinking)
}

func TestGermanLocaleStatsAndTable(t *testing.T) {
	ctx := locale.With(context.Background(), locale.German)
	stats := Block{Type: "stats", Payload: payload(t,
		`{"items":[{"label":"Umsatz","value":1234567.5,"unit":"EUR","delta":0.125},{"label":"B","value":2,"delta":-0.1},{"label":"C","value":"1234","delta":0}]}`)}
	out := renderIn(t, ctx, stats)
	for _, want := range []string{"1.234.567,5 EUR", "Gestiegen um", "Gesunken um", "Unverändert,", "12 %", "-10 %"} {
		assert.Contains(t, out, want)
	}
	assert.NotContains(t, out, "Increased by")

	tbl := Block{Type: "table", Payload: payload(t,
		`{"columns":["a","b"],"rows":[{"a":"x","b":12345.25},{"a":"y","b":-0.5}],"truncated":true,"totalRows":10000}`)}
	out = renderIn(t, ctx, tbl)
	assert.Contains(t, out, "12345,25")
	assert.Contains(t, out, "-0,5")
	assert.Contains(t, out, "10.000 Zeilen")
	assert.NotContains(t, out, "12.345,25")
	assert.Contains(t, renderIn(t, context.Background(), tbl), "12345.25")
}

// An explicit ChartOptions.Format wins over the locale; unset it follows the locale; English is as before.
func TestChartFormatFollowsLocale(t *testing.T) {
	b := Block{Type: "chart", ChartID: "c1", Payload: payload(t,
		`{"variant":"bar","x":"m","series":["v"],"data":[{"m":"a","v":1234.5}]}`)}
	const german = `&#34;number&#34;:{&#34;decimals&#34;:2,&#34;decimal&#34;:&#34;,&#34;,&#34;group&#34;:&#34;.&#34;}`
	const english = `&#34;number&#34;:{&#34;decimals&#34;:2,&#34;decimal&#34;:&#34;.&#34;,&#34;group&#34;:&#34;,&#34;}`
	de := locale.With(context.Background(), locale.German)
	assert.Contains(t, renderIn(t, de, b), german)
	assert.NotContains(t, renderIn(t, context.Background(), b), `&#34;number&#34;`)
	explicit := WithChartOptions(de, ChartOptions{Format: chart.English})
	assert.Contains(t, renderIn(t, explicit, b), english)

	svgDe := WithChartOptions(de, ChartOptions{SVG: true})
	assert.Contains(t, renderIn(t, svgDe, b), "1.234,5")
	svgEn := WithChartOptions(de, ChartOptions{SVG: true, Format: chart.English})
	assert.Contains(t, renderIn(t, svgEn, b), "1,234.5")
}

func TestLocalCellEnglishIsCell(t *testing.T) {
	ctx := context.Background()
	for _, v := range []any{1234567.5, -3.0, 0.1, "12", nil, true, 1e21} {
		assert.Equal(t, cell(v), localCell(ctx, v, true))
	}
	de := locale.With(ctx, locale.German)
	assert.Equal(t, "-1.234", localCell(de, -1234.0, true))
	assert.Equal(t, "999", localCell(de, 999.0, true))
	assert.True(t, strings.HasPrefix(localCell(de, 1.5, true), "1,5"))
}

// A table cell has the decimal separator but no grouping: years, IDs and order numbers arrive as numbers.
func TestGermanCellsAreNotGrouped(t *testing.T) {
	ctx := locale.With(context.Background(), locale.German)
	assert.Equal(t, "2024", cellText(ctx, 2024.0))
	assert.Equal(t, "1234,5", cellText(ctx, 1234.5))
	assert.Equal(t, "95187,26", cellText(ctx, 95187.26))
	assert.Equal(t, "1.234", localCell(ctx, 1234.0, true), "a stat value is grouped")
}
