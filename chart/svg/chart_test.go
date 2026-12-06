package svg

import (
	"bytes"
	"context"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/chart"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var b bytes.Buffer
	if err := c.Render(templ.InitializeContext(context.Background()), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

var (
	months = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}
	solved = []float64{12, 19, 8, 15, 22, 18}
	opened = []float64{5, 7, 4, 9, 6, -3}
	two    = []chart.Serie{{Name: "Solved", Data: solved}, {Name: "Opened", Data: opened}}
	slices = []chart.Serie{{Name: "Direct", Data: []float64{40}}, {Name: "Search", Data: []float64{25}}, {Name: "Social", Data: []float64{35}}}
)

// goldens are the charts whose SVG is checked byte for byte against testdata/<name>.golden; run
// go test ./chart/svg -update after a deliberate change and look at the diff.
var goldens = map[string]Props{
	"bar":       {ID: "bar", Label: "Tickets", Categories: months, Series: two, Legend: true, Table: true},
	"bar-stack": {Label: "Tickets", Categories: months, Series: two, Stacked: true, DataLabels: true},
	"bar-horiz": {Label: "Tickets", Categories: months, Series: two[:1], Horizontal: true, DataLabels: true, Colors: []string{"green", "red", "#123456"}},
	"bar-horiz-unit": {Label: "Open days", Categories: []string{"Berichte erstellen", "Rechnungen prüfen", "Angebote nachfassen"}, Series: []chart.Serie{{Name: "Open days", Data: []float64{312, 148, 95}}},
		Horizontal: true, Unit: " Tage", Format: German},
	"line":       {Label: "Revenue", Type: chart.Line, Categories: months, Series: []chart.Serie{{Name: "Revenue", Data: []float64{1200.5, 1900, 800, 1500, 2200, 1800}}}, StrokeCurve: "smooth", ShowMarkers: true, Format: German, AnnotationsY: []chart.Annotation{{Value: 1000.0, Label: "Target"}}},
	"area-stack": {Label: "Storage", Type: chart.Area, Categories: months, Series: []chart.Serie{{Name: "Media", Data: solved}, {Name: "Backups", Data: solved[:4]}}, Stacked: true, YFormatter: chart.SuffixK},
	"sparkline":  {Label: "Trend", Type: chart.Area, Sparkline: true, Size: chart.SizeSmall, Series: two[:1]},
	"donut":      {Label: "Traffic", Type: chart.Donut, Series: slices, Legend: true, DataLabels: true, Table: true},
	"pie":        {Label: "Traffic", Type: chart.Pie, Series: slices[:2]},
	"radial":     {Label: "Done", Type: chart.RadialBar, Series: []chart.Serie{{Name: "Done", Data: []float64{72.5}}}, Format: German},
	"gauge":      {Label: "Load", Type: chart.RadialBar, StartAngle: -90, EndAngle: 90, Series: []chart.Serie{{Name: "Load", Color: "orange", Data: []float64{42}}}},
	"rings":      {Label: "Goals", Type: chart.RadialBar, Series: slices, Legend: true},
}

func TestGolden(t *testing.T) {
	for name, p := range goldens {
		t.Run(name, func(t *testing.T) {
			got := render(t, Chart(p))
			// The sheet is the same for every chart; the goldens hold the markup.
			got = strings.Replace(got, "<style>"+CSS+"</style>", "", 1)
			path := filepath.Join("testdata", name+".golden")
			if *update {
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("%s differs from %s (go test ./chart/svg -update):\n%s", name, path, got)
			}
		})
	}
}

// A value-axis label of a horizontal chart with a unit does not run into its neighbour on a 320 px chart (#191).
// The model: the plot is the chart box (320 px) minus its insets, a character is 7 px wide (12 px text), the
// plot is narrow (labels with chart-svg-alt are hidden) below 24rem.
func TestHorizontalValueAxisFitsAt320(t *testing.T) {
	const box, ch = 320.0, 7.0
	insets := regexp.MustCompile(`class="chart-svg-plot" style="left:calc\((\d+)ch \+ \.5rem\);right:(\d+)ch;`)
	x := regexp.MustCompile(`<span class="(chart-svg-x[^"]*)" style="left:([\d.]+)%;">([^<]*)</span>`)
	for _, c := range []struct {
		name string
		p    Props
		last string
	}{
		{"bar-horiz-unit", goldens["bar-horiz-unit"], "400 Tage"},
		{"data labels", Props{Categories: []string{"A", "B"}, Series: []chart.Serie{{Name: "n", Data: []float64{950, 40}}}, Horizontal: true, Unit: " Tage", DataLabels: true}, "1,000 Tage"},
		{"long unit", Props{Categories: []string{"Kurz", "Länger"}, Series: []chart.Serie{{Name: "n", Data: []float64{70, 40}}}, Horizontal: true, Unit: " Arbeitstage"}, ""},
	} {
		html := render(t, Chart(c.p))
		m := insets.FindStringSubmatch(html)
		if m == nil {
			t.Fatalf("%s: no plot in\n%s", c.name, html)
		}
		left, _ := strconv.ParseFloat(m[1], 64)
		right, _ := strconv.ParseFloat(m[2], 64)
		plot := box - left*ch - 8 - right*ch
		type span struct{ from, to float64 }
		var shown []span
		var texts []string
		for _, s := range x.FindAllStringSubmatch(html, -1) {
			if strings.Contains(s[1], "chart-svg-alt") && plot < 24*16 {
				continue
			}
			pct, _ := strconv.ParseFloat(s[2], 64)
			w := float64(utf8.RuneCountInString(s[3])) * ch
			mid := left*ch + 8 + plot*pct/100
			shown = append(shown, span{mid - w/2, mid + w/2})
			texts = append(texts, s[3])
		}
		if len(shown) < 2 {
			t.Errorf("%s: only %v shown", c.name, texts)
		}
		for i := 1; i < len(shown); i++ {
			if shown[i].from < shown[i-1].to {
				t.Errorf("%s: %q and %q overlap (%v)", c.name, texts[i-1], texts[i], texts)
			}
		}
		if last := shown[len(shown)-1]; last.to > box {
			t.Errorf("%s: the last label %q ends at %.0f px, past the chart (%.0f)", c.name, texts[len(texts)-1], last.to, box)
		}
		if first := shown[0]; first.from < 0 {
			t.Errorf("%s: the first label starts at %.0f px", c.name, first.from)
		}
		if c.last != "" && texts[len(texts)-1] != c.last {
			t.Errorf("%s: the last label is %q, want %q (%v)", c.name, texts[len(texts)-1], c.last, texts)
		}
	}
}

func TestNoScriptOneSheet(t *testing.T) {
	html := render(t, templ.Join(Chart(goldens["bar"]), Chart(goldens["donut"])))
	if strings.Contains(html, "<script") {
		t.Error("an SVG chart renders a script")
	}
	if n := strings.Count(html, "<style>"); n != 1 {
		t.Errorf("the sheet is rendered %d times", n)
	}
	for _, want := range []string{`id="chart-bar"`, `role="img" aria-label="Tickets"`, `<title>Jan` + "\n" + `Solved: 12` + "\n" + `Opened: 5</title>`,
		`--s0: var(--tblr-chart-1, var(--tblr-primary));`, `<table class="visually-hidden"><caption>Tickets</caption>`, `<td>-3</td>`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestNumber(t *testing.T) {
	for _, c := range []struct {
		f    Format
		in   float64
		want string
	}{
		{English, 12400.5, "12,400.5"}, {German, 12400.5, "12.400,5"}, {German, -1234567.126, "-1.234.567,13"},
		{English, 0.1 + 0.2, "0.3"}, {English, -0.001, "0"}, {Number(0, ",", " "), 999999.6, "1 000 000"}, {English, 100, "100"},
	} {
		if got := c.f.Format(c.in); got != c.want {
			t.Errorf("%v: got %q, want %q", c.in, got, c.want)
		}
	}
}

func TestScale(t *testing.T) {
	s := niceScale(0, 22, 5, nil, nil)
	if s.lo != 0 || s.hi != 30 || s.step != 10 {
		t.Errorf("0..22 → %+v", s)
	}
	s = niceScale(-3, 41, 5, nil, nil)
	if s.lo != -10 || s.hi != 50 || s.step != 10 {
		t.Errorf("-3..41 → %+v", s)
	}
	m := 100.0
	if s = niceScale(0, 0, 5, nil, &m); s.hi != 100 || s.lo != 0 {
		t.Errorf("YMax → %+v", s)
	}
}

// The limits hold: series and categories past them are not drawn.
func TestLimits(t *testing.T) {
	var series []chart.Serie
	data := make([]float64, MaxCategories+50)
	for range MaxSeries + 3 {
		series = append(series, chart.Serie{Name: "s", Data: data})
	}
	v := Props{Type: chart.Line, Series: series, Table: true}.view()
	if v.Colors != MaxSeries || len(v.Rows) != MaxCategories {
		t.Errorf("%d series, %d rows", v.Colors, len(v.Rows))
	}
}

func TestFromChartAndSupported(t *testing.T) {
	p := FromChart(chart.Props{ID: "x", Type: chart.Bar, Funnel: true, Legend: true, Series: two, Format: chart.German})
	if !p.Horizontal || !p.Legend || p.ID != "x" || len(p.Series) != 2 || p.Format != German {
		t.Errorf("FromChart: %+v", p)
	}
	if !Supported(chart.Donut) || Supported(chart.Heatmap) {
		t.Error("Supported")
	}
}

// A few long category names wrap on a narrow chart instead of losing every other one (#58).
func TestFewLongLabelsKept(t *testing.T) {
	names := []string{"Mayer Dosch", "Korbinian Taubert", "A. Stöckner GmbH"}
	p := Props{Label: "Umsatz", Categories: names, Series: []chart.Serie{{Name: "Umsatz", Data: []float64{12, 30, 8}}}}
	v := p.view()
	if len(v.XTicks) != len(names) {
		t.Fatalf("%d labels, want %d", len(v.XTicks), len(names))
	}
	for i, x := range v.XTicks {
		if x.Text != names[i] || x.Alt || x.Width <= 0 {
			t.Errorf("label %d: %+v", i, x)
		}
	}
	html := strings.Replace(render(t, Chart(p)), "<style>"+CSS+"</style>", "", 1)
	if strings.Contains(html, "chart-svg-alt") || strings.Count(html, "chart-svg-wrap") != len(names) {
		t.Error("a label is hidden on narrow charts")
	}
	// Many categories still drop every other label.
	many := make([]string, 12)
	for i := range many {
		many[i] = "Category " + string(rune('A'+i))
	}
	v = Props{Categories: many, Series: []chart.Serie{{Name: "n", Data: make([]float64, 12)}}}.view()
	if !v.XTicks[1].Alt || v.XTicks[1].Width != 0 {
		t.Errorf("many labels: %+v", v.XTicks[1])
	}
}

// Unit follows the formatted number on the value axis, in tooltips, labels and the table; Percent has its own.
func TestUnit(t *testing.T) {
	c := chart.Props{Label: "Kosten", Categories: []string{"A GmbH", "B AG"}, Series: []chart.Serie{{Name: "Kosten", Data: []float64{95187.26, 40000}}},
		Horizontal: true, DataLabels: true, Unit: "€"}
	p := FromChart(c)
	p.Format, p.Table = German, true
	html := render(t, Chart(p))
	for _, want := range []string{
		`<span class="chart-svg-y" style="top:25%;">A GmbH</span>`, // categories on the left
		`>100.000 €</span>`, // the value axis, below
		`<title>A GmbH` + "\n" + `Kosten: 95.187,26 €</title>`,                                    // tooltip
		`<span class="chart-svg-v chart-svg-end" style="left:95.19%;top:25%;">95.187,26 €</span>`, // data label
		`<td>95.187,26 €</td>`, // table
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in\n%s", want, html)
		}
	}
	for _, c := range []struct {
		p    Props
		want string
	}{
		{Props{Unit: "€", YFormatter: chart.SuffixK}, "12,400.5K €"},
		{Props{Unit: "€", YFormatter: chart.Percent}, "12,400.5%"},
		{Props{Unit: " "}, "12,400.5"},
	} {
		if got := c.p.format(12400.5); got != c.want {
			t.Errorf("%+v: got %q, want %q", c.p, got, c.want)
		}
	}
}
