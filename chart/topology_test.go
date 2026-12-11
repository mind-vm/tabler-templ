package chart

import (
	"encoding/json"
	"strings"
	"testing"
)

func topologyOption(t *testing.T, o TopologyOptions) map[string]any {
	t.Helper()
	return option(t, RawProps(Props{ID: "t"}, Topology(o), nil))
}

func series(t *testing.T, o map[string]any) []map[string]any {
	t.Helper()
	var ss []map[string]any
	for _, s := range o["series"].([]any) {
		ss = append(ss, s.(map[string]any))
	}
	return ss
}

var net = TopologyOptions{
	Nodes: []TopologyNode{{ID: "a", Name: "A", X: 10, Y: 20}, {ID: "b", Name: "B", X: 50, Y: 20, Color: "green"}, {ID: "c", Name: "C", X: 90, Y: 80}},
	Links: []TopologyLink{{From: "a", To: "b", Label: "620 Mbit/s"}, {From: "b", To: "c"}, {From: "b", To: "gone"}},
	Flows: []TopologyFlow{{Path: []string{"a", "b", "c"}}, {Path: []string{"a", "b"}, Color: "red", Period: 1}, {Path: []string{"a", "gone"}}},
}

// Graph and flows share one cartesian2d plot, so a flow runs exactly along its links; positions are
// measured from the top left.
func TestTopologySharesOnePlot(t *testing.T) {
	o := topologyOption(t, net)
	ss := series(t, o)
	if ss[0]["type"] != "graph" || ss[0]["layout"] != "none" {
		t.Fatalf("first series is %v", ss[0])
	}
	for _, s := range ss {
		if s["coordinateSystem"] != "cartesian2d" {
			t.Errorf("series %v is not on the shared plot", s["id"])
		}
	}
	if y := o["yAxis"].(map[string]any); y["inverse"] != true {
		t.Error("Y does not count from the top")
	}
}

// Links name their nodes by index; a link to an unknown node is left out instead of breaking the graph.
func TestTopologyLinks(t *testing.T) {
	links := series(t, topologyOption(t, net))[0]["links"].([]any)
	if len(links) != 2 {
		t.Fatalf("want 2 links, got %d", len(links))
	}
	first := links[0].(map[string]any)
	if first["source"] != 0.0 || first["target"] != 1.0 || first["id"] != "a>b" {
		t.Errorf("first link %v", first)
	}
}

// A flow becomes the coordinates of its path; flows of another color or speed get a series of their own
// (ECharts sets the effect per series), and a path with fewer than two known nodes is dropped.
func TestTopologyFlows(t *testing.T) {
	ss := series(t, topologyOption(t, net))
	if len(ss) != 3 {
		t.Fatalf("want graph and 2 flow series, got %d", len(ss))
	}
	coords, _ := json.Marshal(ss[1]["data"])
	if string(coords) != `[{"coords":[[10,20],[50,20],[90,80]]}]` {
		t.Errorf("flow coords %s", coords)
	}
	if ss[1]["polyline"] != true {
		t.Error("a flow over three nodes needs a polyline")
	}
	e1, e2 := ss[1]["effect"].(map[string]any), ss[2]["effect"].(map[string]any)
	if e1["period"] == e2["period"] || e1["color"] == e2["color"] {
		t.Errorf("flows of other speed and color share a series: %v %v", e1, e2)
	}
}

// Tooltips are plain text: markup is escaped and ECharts' template marks are not filled in.
func TestTopologyTooltipIsText(t *testing.T) {
	o := topologyOption(t, TopologyOptions{Nodes: []TopologyNode{{ID: "x", Name: "{b}", Tooltip: "<img src=x onerror=alert(1)>\n{c}"}}})
	n := series(t, o)[0]["data"].([]any)[0].(map[string]any)
	f := n["tooltip"].(map[string]any)["formatter"].(string)
	if strings.Contains(f, "<img") || !strings.Contains(f, "&lt;img") || !strings.Contains(f, "<br>") {
		t.Errorf("tooltip %q", f)
	}
	if strings.Contains(f, "{c}") || strings.Contains(n["label"].(map[string]any)["formatter"].(string), "{b}") {
		t.Error("a template mark survived")
	}
}

// The selected node stands out and shows its label even when labels are hidden.
func TestTopologySelected(t *testing.T) {
	o := topologyOption(t, TopologyOptions{Selected: "b", Nodes: []TopologyNode{{ID: "a", Label: "none"}, {ID: "b", Label: "none"}}})
	data := series(t, o)[0]["data"].([]any)
	a, b := data[0].(map[string]any), data[1].(map[string]any)
	if b["symbolSize"].(float64) <= a["symbolSize"].(float64) {
		t.Error("the selected node is not larger")
	}
	if a["label"].(map[string]any)["show"] != false || b["label"].(map[string]any)["show"] != true {
		t.Error("labels: hidden ones show, or the selected one does not")
	}
}

// ClickInput reaches the script, which writes the clicked id there and dispatches ClickEvent.
func TestClickInput(t *testing.T) {
	c := whole(t, RawProps(Props{ID: "t", ClickInput: "node"}, Topology(net), nil))
	if c["click"] != "node" {
		t.Errorf("click is %v", c["click"])
	}
	if c := whole(t, Props{ID: "bars", ClickInput: "bar"}); c["click"] != "bar" {
		t.Errorf("built charts lose ClickInput: %v", c["click"])
	}
	if !strings.Contains(chartJS, "'"+ClickEvent+"'") {
		t.Error("the script does not dispatch ClickEvent")
	}
}
