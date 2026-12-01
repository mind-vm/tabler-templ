package locale_test

import (
	"encoding/json"
	"html"
	"regexp"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/calendar"
	"github.com/mind-vm/tabler-templ/chart"
	"github.com/mind-vm/tabler-templ/datepicker"
	"github.com/mind-vm/tabler-templ/deadline"
	"github.com/mind-vm/tabler-templ/locale"
	"github.com/mind-vm/tabler-templ/motion"
	"github.com/mind-vm/tabler-templ/progress"
)

// The numbers, dates and widgets of locale PR 4 join the German sweep.
func init() {
	due := time.Date(2026, 3, 9, 14, 30, 0, 0, time.UTC)
	for name, c := range map[string]templ.Component{
		"progress bar":      progress.Progress(progress.Props{Value: 12.5, ShowValue: true}),
		"progress multi":    progress.Multi(progress.Props{}, []progress.Bar{{Value: 30}, {Value: 20}}),
		"progress stacked":  progress.Stacked(progress.Props{}, []progress.Bar{{Value: 30}, {Value: 20}}),
		"progress bg":       progress.Background(progress.BackgroundProps{Value: 40, ShowValue: true}),
		"deadline":          deadline.Deadline(deadline.Props{Due: due, Now: due.Add(-time.Hour)}),
		"motion counter":    motion.Counter(motion.CounterProps{To: 1234.5, Decimals: 1}),
		"calendar":          calendar.Calendar(calendar.Props{ID: "c"}),
		"datepicker inline": datepicker.Input(datepicker.Props{Inline: true}),
		"chart donut": chart.Chart(chart.Props{ID: "d", Type: chart.Donut, DataLabels: true,
			Series: []chart.Serie{{Name: "A", Data: []float64{1}}, {Name: "B", Data: []float64{3}}}}),
	} {
		sweepCases[name] = c
	}
}

var jsonAttr = regexp.MustCompile(`data-tabler-calendar="([^"]*)"`)

func TestGermanNumbersAndDates(t *testing.T) {
	de, en := locale.With(t.Context(), locale.German), t.Context()
	due := time.Date(2026, 3, 9, 14, 30, 0, 0, time.UTC)

	// progress: the printed value follows the locale, the CSS width and aria-valuenow do not.
	bar := progress.Progress(progress.Props{Value: 12.5, ShowValue: true})
	out := renderIn(t, de, bar)
	assert.Contains(t, out, "12,5 %</div>")
	assert.Contains(t, out, `style="width: 12.5%;"`)
	assert.Contains(t, out, `aria-valuenow="12.5"`)
	assert.Contains(t, out, "aria-label=\"12,5\u00a0% abgeschlossen\"")
	out = renderIn(t, en, bar)
	assert.Contains(t, out, "12.5%</div>")
	assert.Contains(t, out, `aria-label="12.5% Complete"`)
	assert.Contains(t, renderIn(t, de, progress.Stacked(progress.Props{}, []progress.Bar{{Value: 20}})), "20 % vom Ganzen")
	assert.Contains(t, renderIn(t, en, progress.Stacked(progress.Props{}, []progress.Bar{{Value: 20}})), `aria-label="20% of total"`)
	assert.Contains(t, renderIn(t, de, progress.Description(progress.DescriptionProps{Label: "L", Value: 7.25})), "7,25 %")

	// motion: the text before the animation is the number the script ends on.
	counter := motion.Counter(motion.CounterProps{To: 1234.5, Decimals: 1, Prefix: "~"})
	out = renderIn(t, de, counter)
	assert.Contains(t, out, ">~1.234,5<")
	assert.Contains(t, out, `data-motion-lang="de-DE"`)
	out = renderIn(t, en, counter)
	assert.Contains(t, out, ">~1234.5<")
	assert.NotContains(t, out, "data-motion-lang")

	// deadline: the exact time in the title.
	d := deadline.Deadline(deadline.Props{Due: due, Now: due.Add(-time.Hour)})
	assert.Contains(t, renderIn(t, de, d), `title="09.03.2026, 14:30 Uhr"`)
	assert.Contains(t, renderIn(t, en, d), `title="2026-03-09 14:30"`)
	// A layout with month names reads them in the locale.
	d = deadline.Deadline(deadline.Props{Due: due, Now: due, Layout: "2 Jan 2006"})
	assert.Contains(t, renderIn(t, de, d), `title="9 März 2026"`)
	assert.Contains(t, renderIn(t, en, d), `title="9 Mar 2026"`)

	// datepicker: the language and the first weekday of the locale; English adds nothing.
	pick := datepicker.Input(datepicker.Props{ID: "d"})
	out = renderIn(t, de, pick)
	assert.Contains(t, out, `data-bs-locale="de-DE"`)
	assert.Contains(t, out, `data-bs-first-weekday="1"`)
	out = renderIn(t, en, pick)
	assert.NotContains(t, out, "data-bs-locale")
	assert.NotContains(t, out, "data-bs-first-weekday")
	one := 0
	assert.Contains(t, renderIn(t, de, datepicker.Input(datepicker.Props{ID: "d", FirstWeekday: &one})), `data-bs-first-weekday="0"`)
	sunday := locale.German
	sunday.FirstWeekday = time.Sunday
	assert.Contains(t, renderIn(t, locale.With(t.Context(), sunday), pick), `data-bs-first-weekday="0"`)

	// calendar: locale, first day and the texts of the buttons; English leaves FullCalendar's own.
	cal := calendar.Calendar(calendar.Props{ID: "c"})
	opts := func(out string) map[string]any {
		m := jsonAttr.FindStringSubmatch(out)
		require.NotNil(t, m)
		return jsonMap(t, html.UnescapeString(m[1]))
	}
	got := opts(renderIn(t, de, cal))
	assert.Equal(t, "de-DE", got["locale"])
	assert.EqualValues(t, 1, got["firstDay"])
	assert.Equal(t, "Heute", got["buttonText"].(map[string]any)["today"])
	assert.Equal(t, "Ganztägig", got["allDayText"])
	got = opts(renderIn(t, en, cal))
	for _, k := range []string{"locale", "firstDay", "buttonText", "allDayText", "noEventsText", "moreLinkText"} {
		assert.NotContains(t, got, k)
	}
	// An option of the caller wins.
	over := calendar.Calendar(calendar.Props{ID: "c", Options: map[string]any{"firstDay": 0}})
	assert.EqualValues(t, 0, opts(renderIn(t, de, over))["firstDay"])
}

func jsonMap(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	require.NoError(t, json.Unmarshal([]byte(s), &m))
	return m
}
