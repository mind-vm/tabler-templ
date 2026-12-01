package chart

import (
	"bytes"
	"context"
	"encoding/json"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/locale"
)

// inLocale is the config of a chart rendered under l.
func inLocale(t *testing.T, l locale.Locale, p Props) map[string]any {
	t.Helper()
	var b bytes.Buffer
	ctx := locale.With(templ.InitializeContext(context.Background()), l)
	require.NoError(t, Chart(p).Render(ctx, &b))
	m := regexp.MustCompile(`data-tabler-chart="([^"]*)"`).FindStringSubmatch(b.String())
	require.NotNil(t, m)
	var c map[string]any
	require.NoError(t, json.Unmarshal([]byte(html.UnescapeString(m[1])), &c))
	return c
}

func TestLocalePercentAndCalendar(t *testing.T) {
	pie := Props{ID: "p", Type: Donut, DataLabels: true, Series: []Serie{{Name: "a", Data: []float64{1}}, {Name: "b", Data: []float64{3}}}}

	de := inLocale(t, locale.German, pie)
	assert.Equal(t, " %", de["percent"])
	assert.NotNil(t, de["number"])
	names, _ := de["locale"].(map[string]any)
	require.NotNil(t, names)
	assert.Equal(t, "de-DE", names["tag"])
	assert.Equal(t, "März", names["monthsShort"].([]any)[2])
	assert.Equal(t, "Januar", names["months"].([]any)[0])

	// English writes no locale data at all: the output stays as it was.
	en := inLocale(t, locale.English, pie)
	for _, k := range []string{"percent", "number", "locale"} {
		assert.NotContains(t, en, k)
	}
}

func TestLocaleCandlestickMonths(t *testing.T) {
	ms := float64(1773014400000) // 2026-03-09
	p := Props{ID: "c", Type: Candlestick, Series: []Serie{{Name: "s", Points: []Point{{X: ms, Y: []float64{1, 4, 0, 3}}}}}}
	out := func(l locale.Locale) string {
		b, _ := json.Marshal(inLocale(t, l, p)["option"])
		return string(b)
	}
	assert.Contains(t, out(locale.English), "Mar 2026")
	assert.Contains(t, out(locale.German), "März 2026")
}

func TestScriptUsesPercentAndLocale(t *testing.T) {
	out := render(t, Chart(Props{ID: "x"}))
	for _, want := range []string{"+ pc;", "registerLocale", "locale: calendar(d.locale)"} {
		assert.True(t, strings.Contains(out, want), want)
	}
}
