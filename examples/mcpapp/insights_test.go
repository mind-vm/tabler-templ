package mcpapp

import (
	"context"
	"strings"
	"testing"

	"github.com/mind-vm/tabler-templ/mcpapp"
)

// The insights view: the assistant's result blocks, an ECharts chart, a donut drawn on the server and the
// buttons that call a tool or speak to the host.
func TestInsights(t *testing.T) {
	ctx := context.Background()
	a := New(NewStore())

	var meta map[string]any
	for _, tool := range a.Tools() {
		if tool.Name == "order_insights" {
			meta = tool.Meta
		}
	}
	if meta == nil || meta["ui"].(map[string]any)["resourceUri"] != ChartResourceURI {
		t.Fatalf("order_insights does not show %s: %v", ChartResourceURI, meta)
	}

	r := a.Call(ctx, "order_insights", nil, nil)
	h := html(t, r)
	for _, want := range []string{
		`data-block="stats"`, `data-block="chart"`, `data-block="table"`, `data-tabler-chart=`, `id="chart-insight-orders"`,
		"Open orders", "21520 €", `chart-svg`, // the donut is inline SVG, no script
		`data-mcp-tool="complete_overdue"`, `data-mcp-target="[data-mcp-result]"`,
		`data-mcp-prompt="Explain why these orders are overdue`, `data-mcp-context="The user is looking at the order insights:`,
	} {
		if !strings.Contains(h, want) {
			t.Errorf("fragment lacks %q", want)
		}
	}
	if txt := r.Content[0].Text; !strings.Contains(txt, "12 open orders worth 21520 EUR, 2 of them overdue") || strings.Contains(txt, "<") {
		t.Errorf("text for the model: %q", txt)
	}

	// The host's language: German texts and numbers.
	de := map[string]any{mcpapp.MetaHost: map[string]any{"locale": "de-DE"}}
	hd := html(t, a.Call(ctx, "refresh_insights", nil, de))
	for _, want := range []string{"Offene Bestellungen", "Überfällige abschließen", "21.520 €"} {
		if !strings.Contains(hd, want) {
			t.Errorf("German fragment lacks %q", want)
		}
	}
	if strings.Contains(hd, ">Open orders<") {
		t.Error("English text in the German fragment")
	}

	// The button: complete_overdue marks the overdue orders as done and answers with the new view.
	if txt := a.Call(ctx, "complete_overdue", nil, nil).Content[0].Text; !strings.Contains(txt, "Marked as done: 2") || !strings.Contains(txt, "0 of them overdue") {
		t.Errorf("complete_overdue: %q", txt)
	}
	if txt := a.Call(ctx, "complete_overdue", nil, nil).Content[0].Text; !strings.Contains(txt, "No overdue orders.") {
		t.Errorf("complete_overdue again: %q", txt)
	}

	// The resource has what starts the charts of a swapped result (its own scripts do not run).
	res, err := a.Resource(ctx, ChartResourceURI)
	if err != nil {
		t.Fatal(err)
	}
	doc := res["text"].(string)
	if !strings.Contains(doc, "window.tablerCharts = ") || !strings.Contains(doc, `data-refresh="refresh_insights"`) {
		t.Error("the insights resource has no chart script or refresh")
	}
}
