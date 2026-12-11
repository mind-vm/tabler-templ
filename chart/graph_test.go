package chart

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func graphOption(t *testing.T, p GraphProps) map[string]any {
	t.Helper()
	return option(t, p.props())
}

func graphSeries(t *testing.T, o map[string]any) []map[string]any {
	t.Helper()
	var ss []map[string]any
	for _, s := range o["series"].([]any) {
		ss = append(ss, s.(map[string]any))
	}
	return ss
}

func star() ([]GraphNode, []GraphEdge) {
	return StarLayout(GraphNode{ID: "hub", Label: "Hub"}, []GraphGroup{
		{Node: GraphNode{ID: "g1", Label: "G1", Href: "/g1"}, Items: []GraphNode{{ID: "a"}, {ID: "b"}, {ID: "c"}}},
		{Node: GraphNode{ID: "g2", Label: "G2"}, Items: []GraphNode{{ID: "d"}}},
		{Node: GraphNode{ID: "g3", Label: "G3"}},
	})
}

// StarLayout puts the hub in the middle, the groups around it and each group's items further out than
// the group, all inside the plot, and connects hub to group to item.
func TestStarLayout(t *testing.T) {
	nodes, edges := star()
	at := map[string]GraphNode{}
	for _, n := range nodes {
		at[n.ID] = n
		if n.X <= 0 || n.X >= 1 || n.Y <= 0 || n.Y >= 1 {
			t.Errorf("%s at (%.2f, %.2f) is outside the plot", n.ID, n.X, n.Y)
		}
	}
	if h := at["hub"]; h.Kind != NodeHub || h.X != 0.5 || h.Y != 0.5 {
		t.Errorf("hub %+v", h)
	}
	dist := func(n GraphNode) float64 { return math.Hypot(n.X-0.5, n.Y-0.5) }
	for _, it := range []string{"a", "b", "c"} {
		if at[it].Kind != NodeItem || dist(at[it]) <= dist(at["g1"]) {
			t.Errorf("item %s is not further out than its group", it)
		}
	}
	want := []GraphEdge{{From: "hub", To: "g1"}, {From: "g1", To: "a"}, {From: "g1", To: "b"}, {From: "g1", To: "c"},
		{From: "hub", To: "g2"}, {From: "g2", To: "d"}, {From: "hub", To: "g3"}}
	if len(edges) != len(want) {
		t.Fatalf("edges %v", edges)
	}
	for i := range want {
		if edges[i] != want[i] {
			t.Errorf("edge %d is %v, want %v", i, edges[i], want[i])
		}
	}
}

// Fixed positions: the graph and its pulses share one cartesian2d plot, so a pulse runs along its edges;
// a pulse over unknown nodes is dropped, and pulses start one after another.
func TestGraphPulsesSharePlot(t *testing.T) {
	nodes, edges := star()
	o := graphOption(t, GraphProps{Props: Props{ID: "g"}, Nodes: nodes, Edges: edges,
		Pulses: []GraphPulse{{Path: []string{"a", "g1", "hub"}}, {Path: []string{"x", "y"}}, {Path: []string{"d", "g2", "hub"}, Color: "red"}}})
	ss := graphSeries(t, o)
	if len(ss) != 3 || ss[0]["type"] != "graph" || ss[0]["layout"] != "none" {
		t.Fatalf("want graph and 2 pulses, got %d series", len(ss))
	}
	for _, s := range ss {
		if s["coordinateSystem"] != "cartesian2d" {
			t.Errorf("series %v is not on the shared plot", s["type"])
		}
	}
	d1, d2 := ss[1]["effect"].(map[string]any)["delay"], ss[2]["effect"].(map[string]any)["delay"]
	if d1 == d2 {
		t.Error("pulses start in step")
	}
}

// Tooltips are escaped HTML; a node with Href carries it for the script, which navigates on a click.
func TestGraphNodeData(t *testing.T) {
	o := graphOption(t, GraphProps{Props: Props{ID: "g"}, Nodes: []GraphNode{{ID: "n", Label: "N", Href: "/n", Tooltip: []string{"<b>x</b>", "y"}}}})
	n := graphSeries(t, o)[0]["data"].([]any)[0].(map[string]any)
	if tip := n["tip"].(string); strings.Contains(tip, "<b>x</b>") || !strings.Contains(tip, "&lt;b&gt;x") {
		t.Errorf("tip %q is not escaped", tip)
	}
	if n["href"] != "/n" {
		t.Errorf("href %v", n["href"])
	}
}

// The new options are additive: without them an edge has no label and the edges stay straight.
func TestGraphEdgeOptions(t *testing.T) {
	nodes := []GraphNode{{ID: "a", X: 0.1, Y: 0.5}, {ID: "b", X: 0.9, Y: 0.5}, {ID: "c", X: 0.5, Y: 0.9}}
	plain := graphSeries(t, graphOption(t, GraphProps{Props: Props{ID: "g"}, Nodes: nodes, Edges: []GraphEdge{{From: "a", To: "b"}}}))[0]
	if plain["edgeLabel"] != nil || plain["edgeSymbol"] != nil || plain["lineStyle"].(map[string]any)["curveness"] != 0.0 {
		t.Errorf("a plain graph changed: %v", plain)
	}

	o := graphOption(t, GraphProps{Props: Props{ID: "g"}, Nodes: nodes, Curve: 0.2, Arrows: true,
		Edges:  []GraphEdge{{From: "a", To: "b", Label: "620 Mbit/s {b}", Tooltip: "Uplink\nx<y"}},
		Pulses: []GraphPulse{{Path: []string{"a", "b"}, Period: 1}, {Path: []string{"a", "b", "c"}}}})
	ss := graphSeries(t, o)
	l := ss[0]["links"].([]any)[0].(map[string]any)
	if l["id"] != "a>b" {
		t.Errorf("edge id %v", l["id"])
	}
	if f := l["label"].(map[string]any)["formatter"].(string); !strings.HasPrefix(f, "620 Mbit/s") || strings.Contains(f, "{b}") {
		t.Errorf("edge label %q", f)
	}
	if tip := l["tip"].(string); !strings.Contains(tip, "<b>Uplink</b><br>") || !strings.Contains(tip, "x&lt;y") {
		t.Errorf("edge tip %q", tip)
	}
	if ss[0]["edgeSymbol"] == nil || ss[0]["lineStyle"].(map[string]any)["curveness"] != 0.2 {
		t.Error("arrows or curve missing")
	}
	// A pulse along one edge follows the bend at its own speed; one over more nodes runs as a polyline.
	one, more := ss[1], ss[2]
	if one["polyline"] != false || one["lineStyle"].(map[string]any)["curveness"] != 0.2 || one["effect"].(map[string]any)["period"] != 1.0 {
		t.Errorf("single-edge pulse %v", one)
	}
	if more["polyline"] != true || more["effect"].(map[string]any)["period"] != 2.4 {
		t.Errorf("multi-node pulse %v", more)
	}
}

// The graph has ECharts' select state for nodes (single mode, a ring, the label), and Selected marks the
// node as selected in the data instead of styling it itself.
func TestGraphSelected(t *testing.T) {
	nodes := []GraphNode{{ID: "a"}, {ID: "b"}}
	g := graphSeries(t, graphOption(t, GraphProps{Props: Props{ID: "g"}, Nodes: nodes, Selected: "b"}))[0]
	data := g["data"].([]any)
	a, b := data[0].(map[string]any), data[1].(map[string]any)
	if g["selectedMode"] != "single" {
		t.Errorf("selectedMode %v", g["selectedMode"])
	}
	sel := g["select"].(map[string]any)
	if sel["itemStyle"].(map[string]any)["borderWidth"] == nil || sel["label"].(map[string]any)["show"] != true {
		t.Errorf("select state %v", sel)
	}
	if a["selected"] != nil || b["selected"] != true {
		t.Errorf("selected flags: a %v, b %v", a["selected"], b["selected"])
	}
	if a["symbolSize"] != b["symbolSize"] {
		t.Error("the selected node changes its size")
	}
}

// ECharts selects by name: nodes with the same label need different names, and keep their label.
func TestGraphNameIsID(t *testing.T) {
	nodes := []GraphNode{{ID: "m:a:x", Label: "Fast"}, {ID: "m:b:x", Label: "Fast"}}
	data := graphSeries(t, graphOption(t, GraphProps{Props: Props{ID: "g"}, Nodes: nodes}))[0]["data"].([]any)
	a, b := data[0].(map[string]any), data[1].(map[string]any)
	if a["name"] == b["name"] || a["name"] != "m:a:x" {
		t.Errorf("names %v %v", a["name"], b["name"])
	}
	if a["text"] != "Fast" || a["label"].(map[string]any)["formatter"] != "Fast" {
		t.Errorf("label %v", a)
	}
}

// Nothing is selected without Selected.
func TestGraphNoSelected(t *testing.T) {
	data := graphSeries(t, graphOption(t, GraphProps{Props: Props{ID: "g"}, Nodes: []GraphNode{{ID: "a"}}}))[0]["data"].([]any)
	if data[0].(map[string]any)["selected"] != nil {
		t.Error("a node is selected")
	}
}

// SelectDetail names the chart's element for htmx and carries the node id.
func TestSelectDetail(t *testing.T) {
	d := SelectDetail("star", "n1")
	if d["target"] != "#chart-star" || d["id"] != "n1" {
		t.Errorf("detail %v", d)
	}
	if !strings.Contains(chartJS, "'"+SelectEvent+"'") {
		t.Error("the script does not listen for SelectEvent")
	}
}

// ClickInput reaches the script in built, raw and graph charts; the script dispatches ClickEvent.
func TestClickInput(t *testing.T) {
	for name, p := range map[string]Props{
		"built": {ID: "bars", ClickInput: "x"},
		"raw":   RawProps(Props{ID: "r", ClickInput: "x"}, Gauge(GaugeOptions{Value: 5}), nil),
		"graph": GraphProps{Props: Props{ID: "g", ClickInput: "x"}, Nodes: []GraphNode{{ID: "a"}}}.props(),
	} {
		if c := whole(t, p); c["click"] != "x" {
			t.Errorf("%s: click is %v", name, c["click"])
		}
	}
	if !strings.Contains(chartJS, "'"+ClickEvent+"'") {
		t.Error("the script does not dispatch ClickEvent")
	}
}

// Without ClickInput the config has no click key, so charts without it are unchanged.
func TestNoClickInput(t *testing.T) {
	b, _ := json.Marshal(whole(t, Props{ID: "bars"}))
	if strings.Contains(string(b), `"click"`) {
		t.Error("click set without ClickInput")
	}
}
