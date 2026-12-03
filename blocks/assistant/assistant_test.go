package assistant

import (
	"context"
	"encoding/json"
	"html"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/chart"
	"github.com/mind-vm/tabler-templ/chart/svg"
)

func render(t *testing.T, b Block) string {
	t.Helper()
	out, err := Fragment(context.Background(), BlockView(b))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// chartConfig pulls the ECharts option out of a rendered chart block —
// the thing ECharts will actually draw, which is what has to be right.
func chartConfig(t *testing.T, out string) map[string]any {
	t.Helper()
	m := regexp.MustCompile(`data-tabler-chart="([^"]*)"`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no chart in %s", out)
	}
	var cfg struct {
		Option map[string]any `json:"option"`
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &cfg); err != nil {
		t.Fatal(err)
	}
	return cfg.Option
}

func payload(t *testing.T, js string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(js), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// A fragment must not carry the chart start-up script: the page loaded it
// once, and a copy per streamed chart is kilobytes of dead text.
func TestFragmentOmitsChartScript(t *testing.T) {
	out := render(t, Block{Type: "chart", DOMID: "b", ChartID: "c1", Payload: payload(t, `{"variant":"bar","x":"m","series":["v"],"data":[{"m":"Jan","v":1}]}`)})
	if strings.Contains(out, "<script") {
		t.Fatalf("a chart fragment carries a script:\n%s", out)
	}
	if !strings.Contains(out, `id="chart-c1"`) {
		t.Fatalf("chart element not named by ChartID:\n%s", out)
	}
}

func TestBarChartSeriesAndCategories(t *testing.T) {
	cfg := chartConfig(t, render(t, Block{Type: "chart", ChartID: "c", Payload: payload(t,
		`{"variant":"bar","x":"month","series":["revenue","cost"],"data":[{"month":"Jan","revenue":10,"cost":"4"},{"month":"Feb","revenue":12.5,"cost":5}]}`)}))
	cats := cfg["xAxis"].([]any)[0].(map[string]any)["data"].([]any)
	if len(cats) != 2 || cats[0] != "Jan" {
		t.Fatalf("categories = %v", cats)
	}
	series := cfg["series"].([]any)
	if len(series) != 2 {
		t.Fatalf("series = %v", series)
	}
	cost := series[1].(map[string]any)
	// A numeric string is a number: CSV parsed in a script stays text.
	if d := cost["data"].([]any); d[0] != 4.0 || d[1] != 5.0 {
		t.Fatalf("cost data = %v", d)
	}
}

func TestDonutIsOneSlicePerRow(t *testing.T) {
	cfg := chartConfig(t, render(t, Block{Type: "chart", ChartID: "c", Payload: payload(t,
		`{"variant":"donut","x":"product","series":["revenue"],"data":[{"product":"A","revenue":3},{"product":"B","revenue":7}]}`)}))
	pie := cfg["series"].([]any)[0].(map[string]any)
	if pie["type"] != "pie" || pie["radius"].([]any)[0] != "55%" {
		t.Fatalf("series = %v", pie)
	}
	slices := pie["data"].([]any)
	if len(slices) != 2 || slices[1].(map[string]any)["name"] != "B" || slices[1].(map[string]any)["value"] != 7.0 {
		t.Fatalf("slices = %v", slices)
	}
}

func TestCompositeTypesEachSerie(t *testing.T) {
	cfg := chartConfig(t, render(t, Block{Type: "chart", ChartID: "c", Payload: payload(t,
		`{"variant":"composite","x":"m","series":["orders","revenue"],"types":{"revenue":"line"},"data":[{"m":"Jan","orders":3,"revenue":10}]}`)}))
	series := cfg["series"].([]any)
	if series[0].(map[string]any)["type"] != "bar" || series[1].(map[string]any)["type"] != "line" {
		t.Fatalf("series = %v", series)
	}
}

func TestScatterDropsPointsWithoutCoordinates(t *testing.T) {
	cfg := chartConfig(t, render(t, Block{Type: "chart", ChartID: "c", Payload: payload(t,
		`{"variant":"scatter","x":"a","series":["b"],"data":[{"a":1,"b":2},{"a":"n/a","b":3},{"a":4,"b":5}]}`)}))
	pts := cfg["series"].([]any)[0].(map[string]any)["data"].([]any)
	if len(pts) != 2 {
		t.Fatalf("points = %v, want the two with both coordinates", pts)
	}
}

func TestHeatmapIsWeeksByWeekday(t *testing.T) {
	// 2026-01-05 is a Monday, 2026-01-14 a Wednesday of the next week.
	cfg := chartConfig(t, render(t, Block{Type: "chart", ChartID: "c", Payload: payload(t,
		`{"variant":"heatmap","x":"day","series":["n"],"data":[{"day":"2026-01-05","n":2},{"day":"2026-01-14","n":5}]}`)}))
	days := cfg["yAxis"].([]any)[0].(map[string]any)["data"].([]any)
	if len(days) != 7 || days[6] != "Mon" {
		t.Fatalf("rows = %v, want one per weekday, Monday on top", days)
	}
	weeks := cfg["xAxis"].([]any)[0].(map[string]any)["data"].([]any)
	if len(weeks) != 2 || weeks[1] != "2026-01-12" {
		t.Fatalf("weeks = %v", weeks)
	}
	cells := map[[2]float64]any{}
	for _, c := range cfg["series"].([]any)[0].(map[string]any)["data"].([]any) {
		v := c.([]any)
		cells[[2]float64{v[0].(float64), v[1].(float64)}] = v[2]
	}
	if cells[[2]float64{0, 6}] != 2.0 || cells[[2]float64{1, 6}] != "-" { // Monday
		t.Fatalf("Mon = %v, %v", cells[[2]float64{0, 6}], cells[[2]float64{1, 6}])
	}
	if cells[[2]float64{1, 4}] != 5.0 { // Wednesday
		t.Fatalf("Wed = %v", cells[[2]float64{1, 4}])
	}
}

// An unknown variant still draws its numbers.
func TestUnknownVariantDrawsBars(t *testing.T) {
	cfg := chartConfig(t, render(t, Block{Type: "chart", ChartID: "c", Payload: payload(t,
		`{"variant":"treemapish","x":"k","series":["v"],"data":[{"k":"a","v":1}]}`)}))
	if s := cfg["series"].([]any)[0].(map[string]any); s["type"] != "bar" {
		t.Fatalf("series = %v", s)
	}
}

func TestTableCellsAndTruncation(t *testing.T) {
	out := render(t, Block{Type: "table", DOMID: "block-t", Payload: payload(t,
		`{"title":"Overdue","columns":["order","amount"],"rows":[{"order":"A-1","amount":1240.5},{"order":"<b>x</b>","amount":3}],"truncated":true,"totalRows":812}`)})
	for _, want := range []string{`id="block-t"`, "Overdue", "1240.5", "&lt;b&gt;x&lt;/b&gt;", "Showing 2 of 812 rows.", `class="text-end font-monospace"`} {
		if !strings.Contains(out, want) {
			t.Errorf("table lacks %q:\n%s", want, out)
		}
	}
}

func TestNumericStringsAlignAsNumbers(t *testing.T) {
	rs := rows(payload(t, `{"rows":[{"a":"2210.00","b":"West"},{"a":"75.25","b":"North"}]}`), "rows")
	if !numeric(rs, "a") || numeric(rs, "b") {
		t.Fatalf("numeric(a)=%v numeric(b)=%v", numeric(rs, "a"), numeric(rs, "b"))
	}
}

func TestStatsShowsUnitTrendAndHint(t *testing.T) {
	out := render(t, Block{Type: "stats", Payload: payload(t,
		`{"items":[{"label":"Revenue","value":"48,200","unit":"EUR","delta":0.12,"hint":"vs. H2 2025"},{"label":"Orders","value":"24","delta":-0.05}]}`)})
	for _, want := range []string{"Revenue", "48,200 EUR", "12", "ti-arrow-up", "ti-arrow-down", "vs. H2 2025", "col-lg-6"} {
		if !strings.Contains(out, want) {
			t.Errorf("stats lack %q:\n%s", want, out)
		}
	}
}

func TestStatsTrendReadOutUsesTexts(t *testing.T) {
	b := Block{Type: "stats", Payload: payload(t,
		`{"items":[{"label":"A","value":"1","delta":0.1},{"label":"B","value":"2","delta":-0.1},{"label":"C","value":"3","delta":0}]}`)}
	out, err := Fragment(WithTexts(context.Background(), German), BlockView(b))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Gestiegen um ", "Gesunken um ", "Unverändert, "} {
		if !strings.Contains(out, want) {
			t.Errorf("stats lack %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Increased by") {
		t.Errorf("English read-out under German texts:\n%s", out)
	}
	if out := render(t, b); !strings.Contains(out, "Increased by ") || !strings.Contains(out, "No change, ") {
		t.Errorf("English read-out missing by default:\n%s", out)
	}
}

// The model's markdown reaches the page unescaped, so the renderer must be
// the one that removes what a page must not run.
func TestMarkdownDropsRawHTMLAndScriptLinks(t *testing.T) {
	out := render(t, Block{Type: "markdown", Payload: payload(t,
		`{"markdown":"**bold** <script>alert(1)</script> [x](javascript:alert(1))\n\n| a | b |\n|---|---|\n| 1 | 2 |"}`)})
	if strings.Contains(out, "<script>") || strings.Contains(out, "javascript:") {
		t.Fatalf("markdown let active content through:\n%s", out)
	}
	if !strings.Contains(out, "<strong>bold</strong>") || !strings.Contains(out, "<table>") {
		t.Fatalf("markdown not rendered:\n%s", out)
	}
}

func TestUnknownBlockShowsItsJSON(t *testing.T) {
	out := render(t, Block{Type: "processMap", Payload: payload(t, `{"nodes":[1,2]}`)})
	if !strings.Contains(out, "Unrecognised block: processMap") || !strings.Contains(out, "&#34;nodes&#34;") {
		t.Fatalf("unknown block:\n%s", out)
	}
}

func TestRevisedBadge(t *testing.T) {
	if out := render(t, Block{Type: "markdown", Revised: true, Payload: payload(t, `{"markdown":"x"}`)}); !strings.Contains(out, "revised") {
		t.Fatalf("no revised badge:\n%s", out)
	}
}

// goja hands the pack int64s and typed slices; the renderer sees JSON's
// shapes whichever arrived.
func TestNormalizeFlattensGojaShapes(t *testing.T) {
	p := Normalize(map[string]any{"rows": []map[string]any{{"n": int64(3)}}, "columns": []string{"n"}})
	rs := rows(p, "rows")
	if len(rs) != 1 || rs[0]["n"] != 3.0 || len(strs(p, "columns")) != 1 {
		t.Fatalf("normalised = %#v", p)
	}
}

func TestAskFromInProcessQuestions(t *testing.T) {
	r, err := AskFromArgs("Pick", map[string]any{
		"requestId": "r1", "inputType": "questions",
		"questions": []AskQuestion{{ID: "period", Header: "Period", Question: "Which?", Options: []AskOption{{Label: "Q1"}, {Label: "Q2"}}, AllowOther: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Fragment(context.Background(), Ask(r))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`data-ask="r1"`, `data-question="period"`, `value="Q2"`, `data-other="true"`, `name="other-period"`, "Pick"} {
		if !strings.Contains(out, want) {
			t.Errorf("ask form lacks %q:\n%s", want, out)
		}
	}
	ans, _ := Fragment(context.Background(), Answered(r, map[string]any{"period": "Q2"}))
	if !strings.Contains(ans, "Period:") || !strings.Contains(ans, "Q2") || !strings.Contains(ans, `id="ask-r1"`) {
		t.Fatalf("answered:\n%s", ans)
	}
}

func TestStepStates(t *testing.T) {
	ctx := context.Background()
	running, _ := Fragment(ctx, Step(StepProps{ID: "s1", N: 1, Code: "log(1)"}))
	if !strings.Contains(running, `id="s1"`) || !strings.Contains(running, "Script 1") || !strings.Contains(running, "spinner") {
		t.Fatalf("running step:\n%s", running)
	}
	ok, failed := "1", "Error: boom"
	if out, _ := Fragment(ctx, Step(StepProps{ID: "s1", N: 1, Result: &ok})); !strings.Contains(out, "ran") {
		t.Fatalf("finished step:\n%s", out)
	}
	if out, _ := Fragment(ctx, Step(StepProps{ID: "s1", N: 1, Result: &failed})); !strings.Contains(out, "bg-orange-lt") {
		t.Fatalf("failed step:\n%s", out)
	}
}

func TestTexts(t *testing.T) {
	ctx := WithTexts(context.Background(), Texts{Working: "arbeitet"})
	out, _ := Fragment(ctx, Turn("Hallo"))
	if !strings.Contains(out, "arbeitet") || !strings.Contains(out, `data-slot="blocks"`) {
		t.Fatalf("turn:\n%s", out)
	}
	if T(ctx).Send != "Send" {
		t.Fatalf("empty text not filled from English: %q", T(ctx).Send)
	}
}

func TestConversationRendersClientOnce(t *testing.T) {
	var b strings.Builder
	ctx := templ.WithNonce(context.Background(), "n0")
	c := Conversation(ConversationProps{Run: "/run", Reply: "/reply", Title: "Ask", Examples: []string{"Revenue?"}})
	if err := c.Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{`data-run="/run"`, `data-reply="/reply"`, `data-example="Revenue?"`, `nonce="n0"`, "assistant-composer"} {
		if !strings.Contains(out, want) {
			t.Errorf("conversation lacks %q", want)
		}
	}
	if n := strings.Count(out, "[data-assistant]"); n != 1 {
		t.Errorf("client script %d times", n)
	}
}

func TestStreamFrames(t *testing.T) {
	rec := httptest.NewRecorder()
	s := Open(rec)
	if err := s.Send(context.Background(), SlotAnswer, "", ModeSet, Answer("**hi**")); err != nil {
		t.Fatal(err)
	}
	body := rec.Body.String()
	if rec.Header().Get("Content-Type") != "text/event-stream" || !strings.HasPrefix(body, "data: ") || !strings.HasSuffix(body, "\n\n") {
		t.Fatalf("frame:\n%q", body)
	}
	var e struct {
		Type string            `json:"type"`
		Args map[string]string `json:"args"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(body, "data: "))), &e); err != nil {
		t.Fatal(err)
	}
	if e.Type != "html" || e.Args["slot"] != "answer" || e.Args["mode"] != "set" || !strings.Contains(e.Args["html"], "<strong>hi</strong>") {
		t.Fatalf("event = %+v", e)
	}
}

// With ChartOptions.SVG a chart block is drawn as SVG on the server: no ECharts option, the numbers in
// the request's format, and the variants without an SVG chart as a table of their data.
func TestChartBlockSVG(t *testing.T) {
	ctx := WithChartOptions(context.Background(), ChartOptions{SVG: true, Format: svg.German})
	out, err := Fragment(ctx, BlockView(Block{Type: "chart", ChartID: "c", Payload: payload(t,
		`{"variant":"line","title":"Umsatz","x":"m","series":["v"],"data":[{"m":"Jan","v":1234.5},{"m":"Feb","v":2000}]}`)}))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`class="chart-svg"`, `id="chart-c"`, `aria-label="Umsatz"`, "<td>1.234,5</td>", `class="chart-svg-line"`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in\n%s", want, out)
		}
	}
	if strings.Contains(out, "data-tabler-chart") {
		t.Error("an SVG chart block carries an ECharts option")
	}
	out, err = Fragment(ctx, BlockView(Block{Type: "chart", ChartID: "c", Payload: payload(t,
		`{"variant":"scatter","title":"Pts","x":"a","series":["b"],"data":[{"a":1,"b":2}]}`)}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "chart-svg") || !strings.Contains(out, "<th class=\"text-end\">b</th>") {
		t.Errorf("a scatter block is not a table:\n%s", out)
	}
}

// horizontal and unit reach chart.Props: bars from the left (bar only), the unit after every value.
func TestChartHorizontalAndUnit(t *testing.T) {
	const costs = `"x":"company","series":["cost"],"data":[{"company":"A GmbH","cost":95187.26},{"company":"B AG","cost":40000}]`
	p := ChartProps("c", payload(t, `{"variant":"bar","horizontal":true,"unit":" €\n",`+costs+`}`))
	if !p.Horizontal || p.Unit != "€" {
		t.Errorf("bar: Horizontal %v, Unit %q", p.Horizontal, p.Unit)
	}
	if p := ChartProps("c", payload(t, `{"variant":"line","horizontal":true,"unit":"kWh",`+costs+`}`)); p.Horizontal || p.Unit != "kWh" {
		t.Errorf("line: Horizontal %v, Unit %q", p.Horizontal, p.Unit)
	}
	if p := ChartProps("c", payload(t, `{"variant":"bar","unit":"abcdefghijklmnopq",`+costs+`}`)); p.Unit != "abcdefghijkl" {
		t.Errorf("a long unit is kept whole: %q", p.Unit)
	}

	// ECharts: the categories on the y axis, the unit on the value axis (x) and in the tooltip.
	out := render(t, Block{Type: "chart", ChartID: "c", Payload: payload(t, `{"variant":"bar","horizontal":true,"unit":"€",`+costs+`}`)})
	cfg := chartConfig(t, out)
	if y := cfg["yAxis"].([]any)[0].(map[string]any); y["type"] != "category" || y["data"].([]any)[0] != "A GmbH" {
		t.Errorf("yAxis = %v", y)
	}
	if !strings.Contains(out, `&#34;unit&#34;:{&#34;text&#34;:&#34;€&#34;,&#34;paths&#34;:[&#34;tooltip.valueFormatter&#34;,&#34;xAxis.0.axisLabel.formatter&#34;]}`) {
		t.Errorf("no unit in %s", out)
	}

	if strings.Contains(out, "&#34;number&#34;") {
		t.Errorf("a number format without ChartOptions.Format: %s", out)
	}

	// ECharts in German: the format goes to the chart script as data.
	ctx := WithChartOptions(context.Background(), ChartOptions{Format: chart.German})
	out, err := Fragment(ctx, BlockView(Block{Type: "chart", ChartID: "c", Payload: payload(t, `{"variant":"bar","horizontal":true,"unit":"€",`+costs+`}`)}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `&#34;number&#34;:{&#34;decimals&#34;:2,&#34;decimal&#34;:&#34;,&#34;,&#34;group&#34;:&#34;.&#34;}`) {
		t.Errorf("no German number format in %s", out)
	}

	// SVG: the same chart, the numbers in German with the unit.
	ctx = WithChartOptions(context.Background(), ChartOptions{SVG: true, Format: svg.German})
	out, err = Fragment(ctx, BlockView(Block{Type: "chart", ChartID: "c", Payload: payload(t, `{"variant":"bar","horizontal":true,"unit":"€",`+costs+`}`)}))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<span class="chart-svg-y" style="top:25%;">A GmbH</span>`, `>100.000 €</span>`, "cost: 95.187,26 €</title>", "<td>95.187,26 €</td>"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in\n%s", want, out)
		}
	}
}
