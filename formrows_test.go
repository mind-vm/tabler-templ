package tablertempl_test

import (
	"context"
	"io"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"

	"github.com/mind-vm/tabler-templ/form"
	"github.com/mind-vm/tabler-templ/locale"
)

// all returns every element with the tag name in the parsed HTML.
func all(n *html.Node, tag string) (out []*html.Node) {
	if n.Type == html.ElementNode && n.Data == tag {
		out = append(out, n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		out = append(out, all(c, tag)...)
	}
	return out
}

func hasAttr(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}

func parse(t *testing.T, h string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(h))
	require.NoError(t, err)
	return doc
}

func TestTimeInputIsNativeWithoutScript(t *testing.T) {
	h := render(t, context.Background(), form.TimeInput(form.TimeInputProps{ID: "t", Name: "start", Value: "09:30",
		Min: "08:00", Max: "18:00", Step: 15 * time.Minute, Required: true}))
	in := all(parse(t, h), "input")[0]
	assert.Equal(t, "time", nodeAttr(in, "type"), "progressive enhancement: the browser's own field")
	assert.Equal(t, "start", nodeAttr(in, "name"))
	assert.Equal(t, "09:30", nodeAttr(in, "value"))
	assert.Equal(t, "08:00", nodeAttr(in, "min"))
	assert.Equal(t, "18:00", nodeAttr(in, "max"))
	assert.Equal(t, "900", nodeAttr(in, "step"), "the native step is in seconds")
	assert.True(t, hasAttr(in, "required"))
	assert.Contains(t, nodeAttr(in, "class"), "form-control")
}

func TestTimeInputDropsInvalidValue(t *testing.T) {
	// A value that is no time must not reach the field: the browser would show it empty and post "".
	h := render(t, context.Background(), form.TimeInput(form.TimeInputProps{Name: "x", Value: "25:99"}))
	assert.False(t, hasAttr(all(parse(t, h), "input")[0], "value"))
}

func TestTimeInputSecondsAndStep(t *testing.T) {
	in := func(p form.TimeInputProps) *html.Node {
		return all(parse(t, render(t, context.Background(), form.TimeInput(p))), "input")[0]
	}
	n := in(form.TimeInputProps{Name: "a", Seconds: true})
	assert.Equal(t, "1", nodeAttr(n, "step"), "seconds without a step: one second")
	assert.True(t, hasAttr(n, "data-time-seconds"))
	n = in(form.TimeInputProps{Name: "a", Step: 30 * time.Second})
	assert.True(t, hasAttr(n, "data-time-seconds"), "a step under a minute shows seconds")
	n = in(form.TimeInputProps{Name: "a"})
	assert.False(t, hasAttr(n, "step"), "the browser's default (one minute) is left alone")
	assert.False(t, hasAttr(n, "data-time-seconds"))
}

func TestTimeInputClockFollowsLocale(t *testing.T) {
	h24 := func(ctx context.Context, c form.Clock) bool {
		in := all(parse(t, render(t, ctx, form.TimeInput(form.TimeInputProps{Name: "a", Clock: c}))), "input")[0]
		return hasAttr(in, "data-time-24")
	}
	de := locale.With(context.Background(), locale.German)
	assert.True(t, h24(de, form.ClockAuto), "German writes 24 hours")
	assert.False(t, h24(context.Background(), form.ClockAuto), "English keeps the browser's field")
	assert.True(t, h24(context.Background(), form.Clock24))
	assert.False(t, h24(de, form.ClockNative))
}

func TestTimeInputMessagesFollowLocale(t *testing.T) {
	cfg := func(ctx context.Context) string {
		in := all(parse(t, render(t, ctx, form.TimeInput(form.TimeInputProps{Name: "a"}))), "input")[0]
		return nodeAttr(in, "data-time-config")
	}
	assert.NotEqual(t, cfg(context.Background()), cfg(locale.With(context.Background(), locale.German)))
}

func TestTimeInputInField(t *testing.T) {
	h, byID := inField(t, form.FieldProps{Label: "Start", For: "s", Hint: "Local time", Error: "Required"},
		form.TimeInput(form.TimeInputProps{ID: "s", Name: "s"}))
	_ = h
	in := byID["s"]
	require.NotNil(t, in)
	assert.Equal(t, "s-error s-hint", nodeAttr(in, "aria-describedby"))
	assert.Equal(t, "true", nodeAttr(in, "aria-invalid"))
}

func TestTimeRangeFields(t *testing.T) {
	h := render(t, context.Background(), form.TimeRange(form.TimeRangeProps{ID: "open", Name: "open", From: "09:00", To: "17:30", Label: "Opening hours"}))
	doc := parse(t, h)
	ins := all(doc, "input")
	require.Len(t, ins, 2)
	assert.Equal(t, "open.from", nodeAttr(ins[0], "name"))
	assert.Equal(t, "open.to", nodeAttr(ins[1], "name"))
	assert.Equal(t, "09:00", nodeAttr(ins[0], "value"))
	assert.Equal(t, "17:30", nodeAttr(ins[1], "value"))
	assert.Equal(t, "open", nodeAttr(ins[0], "id"))
	assert.Equal(t, "open-to", nodeAttr(ins[1], "id"))
	assert.NotEmpty(t, nodeAttr(ins[0], "aria-label"), "each field is named")
	assert.NotEqual(t, nodeAttr(ins[0], "aria-label"), nodeAttr(ins[1], "aria-label"))
	assert.True(t, hasAttr(ins[0], "data-time-from"))
	assert.True(t, hasAttr(ins[1], "data-time-to"))
	g := all(doc, "div")[0]
	assert.Equal(t, "group", nodeAttr(g, "role"))
	assert.Equal(t, "Opening hours", nodeAttr(g, "aria-label"))

	// Own names replace the prefix.
	h = render(t, context.Background(), form.TimeRange(form.TimeRangeProps{FromName: "von", ToName: "bis"}))
	ins = all(parse(t, h), "input")
	assert.Equal(t, "von", nodeAttr(ins[0], "name"))
	assert.Equal(t, "bis", nodeAttr(ins[1], "name"))
}

func TestParseTime(t *testing.T) {
	ok := map[string]time.Duration{
		"00:00": 0, "09:30": 9*time.Hour + 30*time.Minute, "23:59": 23*time.Hour + 59*time.Minute,
		"12:00:30": 12*time.Hour + 30*time.Second,
	}
	for in, want := range ok {
		got, valid := form.ParseTime(in)
		assert.True(t, valid, in)
		assert.Equal(t, want, got, in)
	}
	for _, in := range []string{"", "24:00", "9:30", "12:60", "12:00:60", "ab:cd", "12", "12:30:00:00", "-1:30", "12:3"} {
		_, valid := form.ParseTime(in)
		assert.False(t, valid, in)
	}
	// Midnight is told from no time at all by the second result.
	d, valid := form.ParseTime("00:00")
	assert.True(t, valid)
	assert.Zero(t, d)
}

func TestFormatTimeRoundTrips(t *testing.T) {
	for _, s := range []string{"00:00", "07:05", "23:59"} {
		d, ok := form.ParseTime(s)
		require.True(t, ok)
		assert.Equal(t, s, form.FormatTime(d, false))
	}
	d, _ := form.ParseTime("01:02:03")
	assert.Equal(t, "01:02:03", form.FormatTime(d, true))
}

func TestParseTimeRange(t *testing.T) {
	r, ok := form.ParseTimeRange(url.Values{"o.from": {"09:00"}, "o.to": {"17:00"}}, "o")
	assert.True(t, ok)
	assert.Equal(t, 8*time.Hour, r.To-r.From)
	_, ok = form.ParseTimeRange(url.Values{"o.from": {"17:00"}, "o.to": {"09:00"}}, "o")
	assert.False(t, ok, "the end before the start")
	_, ok = form.ParseTimeRange(url.Values{"o.from": {"09:00"}}, "o")
	assert.False(t, ok, "a missing end")
	_, ok = form.ParseTimeRange(url.Values{"o.from": {"09:00"}, "o.to": {"09:00"}}, "o")
	assert.True(t, ok, "an empty range is allowed")
}

// ---- Repeater

func itemRow(r form.RepeaterRow) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<input class="form-control" name="`+r.Name("name")+`" id="`+r.ID("name")+`" value="`+templ.EscapeString(r.Value("name"))+`">`+
			`<input class="form-control" name="`+r.Name("tags[]")+`" id="`+r.ID("tags[]")+`">`)
		return err
	})
}

func renderRepeater(t *testing.T, ctx context.Context, p form.RepeaterProps) *html.Node {
	t.Helper()
	p.Row = itemRow
	return parse(t, render(t, ctx, form.Repeater(p)))
}

// rowsOf returns the rows in the list and the one in the template.
func rowsOf(doc *html.Node) (rows []*html.Node, tpl *html.Node) {
	if ts := all(doc, "template"); len(ts) > 0 {
		tpl = ts[0]
	}
	for _, d := range all(doc, "div") {
		if hasAttr(d, "data-repeater-row") && !inside(d, tpl) {
			rows = append(rows, d)
		}
	}
	return
}

func namesIn(n *html.Node) (out []string) {
	for _, in := range all(n, "input") {
		out = append(out, nodeAttr(in, "name"))
	}
	return
}

func TestRepeaterRendersRowsAndTemplate(t *testing.T) {
	rows := []url.Values{{"name": {"Pen"}}, {"name": {"Ink"}}}
	doc := renderRepeater(t, context.Background(), form.RepeaterProps{Name: "items", Rows: rows, Min: 1})
	got, tpl := rowsOf(doc)
	require.Len(t, got, 2)
	assert.Equal(t, []string{"items[0].name", "items[0].tags[]"}, namesIn(got[0]), "the documented naming scheme")
	assert.Equal(t, []string{"items[1].name", "items[1].tags[]"}, namesIn(got[1]))
	assert.Equal(t, "Pen", nodeAttr(all(got[0], "input")[0], "value"), "the server's values are rendered")
	assert.Equal(t, "Ink", nodeAttr(all(got[1], "input")[0], "value"))

	require.NotNil(t, tpl, "a <template> for the row the browser adds")
	assert.Equal(t, []string{"items[__INDEX__].name", "items[__INDEX__].tags[]"}, namesIn(tpl))
	for _, in := range all(tpl, "input") {
		assert.Contains(t, nodeAttr(in, "id"), "__KEY__", "ids in the template are made unique by the script")
		assert.False(t, hasAttr(in, "value") && nodeAttr(in, "value") != "", "the template has no values")
	}
	// Ids are unique between the rows.
	ids := map[string]bool{}
	for _, in := range all(doc, "input") {
		if id := nodeAttr(in, "id"); id != "" && !inside(in, tpl) {
			assert.False(t, ids[id], id)
			ids[id] = true
		}
	}
}

func inside(n, anc *html.Node) bool {
	for p := n; p != nil; p = p.Parent {
		if p == anc {
			return true
		}
	}
	return false
}

func TestRepeaterPadsToMinAndCapsAtMax(t *testing.T) {
	rows := func(p form.RepeaterProps) int {
		got, _ := rowsOf(renderRepeater(t, context.Background(), p))
		return len(got)
	}
	assert.Equal(t, 2, rows(form.RepeaterProps{Name: "i", Min: 2}), "empty rows up to Min")
	assert.Equal(t, 2, rows(form.RepeaterProps{Name: "i", Max: 2, Rows: make([]url.Values, 5)}), "never more than Max")
	assert.Equal(t, 0, rows(form.RepeaterProps{Name: "i"}))
}

func findButton(n *html.Node, attr string) *html.Node {
	for _, b := range all(n, "button") {
		if hasAttr(b, attr) {
			return b
		}
	}
	return nil
}

func TestRepeaterButtonsWorkWithoutScript(t *testing.T) {
	doc := renderRepeater(t, context.Background(), form.RepeaterProps{Name: "items", Rows: make([]url.Values, 2), Min: 2, Max: 3})
	rows, _ := rowsOf(doc)
	rm := findButton(rows[1], "data-repeater-remove")
	require.NotNil(t, rm)
	assert.Equal(t, "submit", nodeAttr(rm, "type"), "a submit button: the server applies it")
	assert.Equal(t, form.RepeaterRemoveField, nodeAttr(rm, "name"))
	assert.Equal(t, "items:1", nodeAttr(rm, "value"), "which row")
	assert.True(t, hasAttr(rm, "formnovalidate"), "removing a row must not need valid fields")
	assert.True(t, hasAttr(rm, "disabled"), "at Min a row cannot be removed")
	assert.NotEmpty(t, nodeAttr(rm, "aria-label"))
	assert.NotEqual(t, nodeAttr(findButton(rows[0], "data-repeater-remove"), "aria-label"), nodeAttr(rm, "aria-label"), "each button names its row")

	add := findButton(doc, "data-repeater-add")
	require.NotNil(t, add)
	assert.Equal(t, form.RepeaterAddField, nodeAttr(add, "name"))
	assert.Equal(t, "items", nodeAttr(add, "value"))
	assert.False(t, hasAttr(add, "disabled"))

	// At Max the add button is disabled and says why.
	doc = renderRepeater(t, context.Background(), form.RepeaterProps{Name: "items", Rows: make([]url.Values, 3), Max: 3})
	assert.True(t, hasAttr(findButton(doc, "data-repeater-add"), "disabled"))
	rows, _ = rowsOf(doc)
	assert.False(t, hasAttr(findButton(rows[0], "data-repeater-remove"), "disabled"))
}

func TestRepeaterAnnouncesToScreenReaders(t *testing.T) {
	doc := renderRepeater(t, context.Background(), form.RepeaterProps{Name: "items"})
	var live *html.Node
	for _, d := range all(doc, "div") {
		if hasAttr(d, "data-repeater-status") {
			live = d
		}
	}
	require.NotNil(t, live)
	assert.Equal(t, "polite", nodeAttr(live, "aria-live"))
	assert.Equal(t, "status", nodeAttr(live, "role"))
}

func TestRepeaterSortable(t *testing.T) {
	has := func(p form.RepeaterProps) (list bool, up bool) {
		doc := renderRepeater(t, context.Background(), p)
		for _, d := range all(doc, "div") {
			if hasAttr(d, "data-repeater-rows") {
				list = hasAttr(d, "data-sortable")
			}
		}
		rows, _ := rowsOf(doc)
		up = len(rows) > 0 && findButton(rows[0], "data-repeater-up") != nil
		return
	}
	list, up := has(form.RepeaterProps{Name: "i", Rows: make([]url.Values, 1), Sortable: true})
	assert.True(t, list && up)
	list, up = has(form.RepeaterProps{Name: "i", Rows: make([]url.Values, 1)})
	assert.False(t, list || up, "no reordering unless asked for")
}

func TestRepeaterInGerman(t *testing.T) {
	text := func(ctx context.Context) string {
		doc := renderRepeater(t, ctx, form.RepeaterProps{Name: "i", Rows: make([]url.Values, 1)})
		return nodeText(findButton(doc, "data-repeater-add")) + nodeAttr(findButton(doc, "data-repeater-remove"), "aria-label")
	}
	assert.NotEqual(t, text(context.Background()), text(locale.With(context.Background(), locale.German)))
}

func TestParseRepeaterOrdersByIndex(t *testing.T) {
	v := url.Values{
		"items[10].name": {"c"}, "items[2].name": {"b"}, "items[0].name": {"a"},
		"items[2].tags[]": {"x", "y"}, "other[0].name": {"no"}, "items[x].name": {"bad"}, "items[1]": {"bad"}, "name": {"no"},
	}
	st := form.ParseRepeater(v, "items", 0, 0)
	require.Len(t, st.Rows, 3)
	assert.Equal(t, "a", st.Rows[0].Get("name"))
	assert.Equal(t, "b", st.Rows[1].Get("name"), "2 before 10: numeric, not lexical")
	assert.Equal(t, "c", st.Rows[2].Get("name"))
	assert.Equal(t, []string{"x", "y"}, st.Rows[1]["tags[]"])
	assert.False(t, st.Acted, "a normal save")
}

func TestParseRepeaterAddAndRemove(t *testing.T) {
	base := func() url.Values {
		return url.Values{"items[0].name": {"a"}, "items[1].name": {"b"}, "items[2].name": {"c"}}
	}
	v := base()
	v.Set(form.RepeaterAddField, "items")
	st := form.ParseRepeater(v, "items", 0, 0)
	assert.True(t, st.Acted)
	require.Len(t, st.Rows, 4)
	assert.True(t, form.RowBlank(st.Rows[3]))

	v = base()
	v.Set(form.RepeaterRemoveField, "items:1")
	st = form.ParseRepeater(v, "items", 0, 0)
	assert.True(t, st.Acted)
	require.Len(t, st.Rows, 2)
	assert.Equal(t, "c", st.Rows[1].Get("name"), "the row with index 1 went, not the second one by position")

	// Another repeater's button is not ours.
	v = base()
	v.Set(form.RepeaterAddField, "other")
	v.Set(form.RepeaterRemoveField, "other:0")
	st = form.ParseRepeater(v, "items", 0, 0)
	assert.False(t, st.Acted)
	assert.Len(t, st.Rows, 3)
}

func TestParseRepeaterEnforcesLimits(t *testing.T) {
	v := url.Values{"items[0].name": {"a"}, "items[1].name": {"b"}, "items[2].name": {"c"}}
	assert.Len(t, form.ParseRepeater(v, "items", 0, 2).Rows, 2, "a forged post cannot go past Max")
	assert.Len(t, form.ParseRepeater(url.Values{}, "items", 2, 0).Rows, 2, "padded to Min")

	v = url.Values{"items[0].name": {"a"}, "items[1].name": {"b"}}
	v.Set(form.RepeaterRemoveField, "items:0")
	st := form.ParseRepeater(v, "items", 2, 0)
	assert.Len(t, st.Rows, 2, "a remove below Min does nothing")
	assert.Equal(t, "a", st.Rows[0].Get("name"))

	v = url.Values{"items[0].name": {"a"}, "items[1].name": {"b"}}
	v.Set(form.RepeaterAddField, "items")
	assert.Len(t, form.ParseRepeater(v, "items", 0, 2).Rows, 2, "an add at Max does nothing")
}

func TestRowBlank(t *testing.T) {
	assert.True(t, form.RowBlank(url.Values{}))
	assert.True(t, form.RowBlank(url.Values{"a": {"", "  "}}))
	assert.False(t, form.RowBlank(url.Values{"a": {""}, "b": {"x"}}))
}

// The rows a server renders from ParseRepeater post back under the same names: the scheme round-trips.
func TestRepeaterRoundTrip(t *testing.T) {
	in := []url.Values{{"name": {"Pen"}}, {"name": {"Ink"}}}
	doc := renderRepeater(t, context.Background(), form.RepeaterProps{Name: "items", Rows: in})
	posted := url.Values{}
	got, _ := rowsOf(doc)
	for _, r := range got {
		for _, i := range all(r, "input") {
			if v := nodeAttr(i, "value"); v != "" {
				posted.Add(nodeAttr(i, "name"), v)
			}
		}
	}
	out := form.ParseRepeater(posted, "items", 0, 0).Rows
	require.Len(t, out, 2)
	assert.Equal(t, "Pen", out[0].Get("name"))
	assert.Equal(t, "Ink", out[1].Get("name"))
}
