package chart

import (
	"fmt"
	"html"
	"strings"
)

// TopologyNode is a node of a Topology at a fixed position.
type TopologyNode struct {
	ID   string // unique; the id a click reports (ClickEvent, Props.ClickInput)
	Name string // the label
	// X and Y place the node on the plot: X from the left, Y from the top, both from 0 to
	// TopologyOptions.Width and Height.
	X, Y float64
	// Color is a Tabler color name ("green") or a CSS color; default primary.
	Color  string
	Size   float64 // the symbol's size in px, default 14
	Symbol string  // an ECharts symbol: "circle" (default), "diamond", "rect", "roundRect", "triangle"
	// Label places the name: "bottom" (default), "top", "left", "right", "inside", or "none" to show it
	// only while the node is hovered or selected.
	Label string
	// Tooltip is the text shown on hover, plain text (escaped; a line break starts a new line); empty
	// shows none.
	Tooltip string
}

// TopologyLink connects two nodes by their IDs.
type TopologyLink struct {
	From, To string
	Label    string // written on the line, e.g. "620 Mbit/s"
	Tooltip  string // plain text, like TopologyNode.Tooltip
}

// TopologyFlow is traffic on a path of nodes: dots that run along the path, again and again.
type TopologyFlow struct {
	Path   []string // node IDs, at least two; the dots run from the first to the last
	Color  string   // a Tabler color name or a CSS color; default primary
	Period float64  // seconds for one run, default 3; shorter is faster
	Size   float64  // the dot's size in px, default 4
}

// TopologyOptions are the options of Topology.
type TopologyOptions struct {
	Nodes []TopologyNode
	Links []TopologyLink
	Flows []TopologyFlow
	// Width and Height are the extent of the node positions, default 100 × 100. The plot fills the chart,
	// so the aspect of the chart's element sets how the positions are stretched.
	Width, Height float64
	// Curve bends the links and the flows on them, 0 (straight, default) to 1.
	Curve float64
	// Selected is the ID of a node drawn as chosen: larger, with a ring and its label.
	Selected string
	// Glow gives the nodes a soft halo in their color.
	Glow bool
	// Arrows draws an arrow at the end of each link.
	Arrows bool
	// Padding is the space in px between the plot and the chart's edge, for labels; default 32.
	Padding float64
}

// Topology is the ECharts option of a graph whose nodes sit at fixed positions (a network, a map of
// services), for RawProps: a graph series with layout "none" and lines series with an effect for the
// flows, both on one cartesian2d plot, so flows follow the links exactly. Hovering a node highlights it
// and its neighbours. Colors follow the theme and the color mode.
//
//	chart.Chart(chart.RawProps(chart.Props{ID: "net", Label: "Network", Height: 22}, chart.Topology(o), nil))
//
// A click on a node or link dispatches ClickEvent on the chart's element; Props.ClickInput names an input
// it writes the node's ID to first, so an htmx form around the chart can send it.
func Topology(o TopologyOptions) map[string]any {
	w, h := o.Width, o.Height
	if w <= 0 {
		w = 100
	}
	if h <= 0 {
		h = 100
	}
	pad := o.Padding
	if pad <= 0 {
		pad = 32
	}
	index := map[string]int{}
	pos := map[string][2]float64{}
	nodes := make([]obj, 0, len(o.Nodes))
	for i, n := range o.Nodes {
		index[n.ID], pos[n.ID] = i, [2]float64{n.X, n.Y}
		nodes = append(nodes, topologyNode(n, o))
	}
	var links []obj
	for _, l := range o.Links {
		a, ok1 := index[l.From]
		b, ok2 := index[l.To]
		if !ok1 || !ok2 {
			continue
		}
		link := obj{"source": a, "target": b, "id": l.From + ">" + l.To}
		if l.Label != "" {
			link["label"] = obj{"show": true, "formatter": templateText(l.Label)}
		}
		if l.Tooltip != "" {
			link["tooltip"] = obj{"formatter": tooltipHTML(l.Tooltip)}
		} else {
			link["tooltip"] = obj{"show": false}
		}
		links = append(links, link)
	}
	edgeSymbol := []string{"none", "none"}
	if o.Arrows {
		edgeSymbol[1] = "arrow"
	}
	series := []obj{{
		"id": "topology", "type": "graph", "coordinateSystem": "cartesian2d", "layout": "none", "z": 3,
		"data": nodes, "links": links, "edgeSymbol": edgeSymbol, "edgeSymbolSize": 7,
		"lineStyle": obj{"color": "color-mix(in srgb, transparent, var(--tblr-secondary) 45%)", "width": 1.5, "curveness": o.Curve, "opacity": 1},
		"edgeLabel": obj{"fontSize": 11, "color": textColor},
		"label":     obj{"color": bodyColor, "fontSize": 12},
		"emphasis":  obj{"focus": "adjacency", "label": obj{"show": true}, "lineStyle": obj{"width": 2.5}},
		"blur":      obj{"itemStyle": obj{"opacity": 0.2}, "lineStyle": obj{"opacity": 0.1}, "label": obj{"opacity": 0.3}},
	}}
	series = append(series, topologyFlows(o.Flows, pos, o.Curve)...)
	axis := func(max float64, inverse bool) obj {
		return obj{"type": "value", "min": 0, "max": max, "show": false, "inverse": inverse}
	}
	return map[string]any{
		"animationDurationUpdate": 400,
		"grid":                    obj{"left": pad, "right": pad, "top": pad, "bottom": pad},
		"xAxis":                   axis(w, false),
		"yAxis":                   axis(h, true),
		"tooltip": obj{"trigger": "item", "backgroundColor": surface, "borderColor": gridColor,
			"textStyle": obj{"color": bodyColor, "fontSize": 12}, "formatter": ""},
		"series": series,
	}
}

func topologyNode(n TopologyNode, o TopologyOptions) obj {
	color := colorVar(firstOf(n.Color, "primary"))
	size := n.Size
	if size <= 0 {
		size = 14
	}
	selected := n.ID == o.Selected && n.ID != ""
	if selected {
		size *= 1.35
	}
	style := obj{"color": color, "borderColor": surface, "borderWidth": 0}
	if o.Glow {
		style["shadowColor"], style["shadowBlur"] = color, size*0.9
	}
	if selected {
		style["borderColor"], style["borderWidth"] = bodyColor, 2
	}
	pos := firstOf(n.Label, "bottom")
	label := obj{"show": pos != "none" || selected, "position": pos, "distance": 6, "formatter": templateText(n.Name)}
	if pos == "none" {
		label["position"] = "right"
	}
	d := obj{"id": n.ID, "name": n.Name, "value": []float64{n.X, n.Y}, "symbol": firstOf(n.Symbol, "circle"),
		"symbolSize": size, "itemStyle": style, "label": label}
	if n.Tooltip != "" {
		d["tooltip"] = obj{"formatter": tooltipHTML(n.Tooltip)}
	} else {
		d["tooltip"] = obj{"show": false}
	}
	return d
}

// topologyFlows are the lines series of the flows: one per color, speed and size (ECharts sets the
// effect per series), each starting a little later than the one before, so the dots do not run in step.
func topologyFlows(flows []TopologyFlow, pos map[string][2]float64, curve float64) []obj {
	type key struct {
		color        string
		period, size float64
	}
	var order []key
	groups := map[key][]obj{}
	for _, f := range flows {
		var coords [][2]float64
		for _, id := range f.Path {
			if p, ok := pos[id]; ok {
				coords = append(coords, p)
			}
		}
		if len(coords) < 2 {
			continue
		}
		k := key{colorVar(firstOf(f.Color, "primary")), f.Period, f.Size}
		if k.period <= 0 {
			k.period = 3
		}
		if k.size <= 0 {
			k.size = 4
		}
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], obj{"coords": coords})
	}
	var series []obj
	for i, k := range order {
		series = append(series, obj{
			"id": fmt.Sprintf("flow-%d", i), "type": "lines", "coordinateSystem": "cartesian2d", "polyline": true,
			"silent": true, "z": 2, "data": groups[k],
			"lineStyle": obj{"width": 0, "opacity": 0, "curveness": curve},
			"effect": obj{"show": true, "symbol": "circle", "symbolSize": k.size, "color": k.color, "period": k.period,
				"trailLength": 0.3, "delay": (i * 450) % 3000, "loop": true},
		})
	}
	return series
}

// tooltipHTML is plain text as the HTML of an ECharts tooltip: escaped, a line break as <br>, and
// ECharts' template marks ({a}, {b}, …) kept as text.
func tooltipHTML(s string) string {
	return strings.ReplaceAll(templateText(html.EscapeString(s)), "\n", "<br>")
}

// templateText keeps braces from being read as ECharts template marks: a zero-width space after an opening
// and before a closing brace breaks a mark such as {b} without changing what is shown.
func templateText(s string) string {
	return strings.NewReplacer("{", "{​", "}", "​}").Replace(s)
}
