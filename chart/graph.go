package chart

import (
	"html"
	"math"
	"strings"
)

// NodeKind is the role of a GraphNode; it sets the default size, symbol, glow and label.
type NodeKind string

const (
	// NodeItem is a leaf: a small diamond whose label shows only on hover. The default.
	NodeItem NodeKind = "item"
	// NodeGroup is a group around the hub: a circle with a label.
	NodeGroup NodeKind = "group"
	// NodeHub is the center: the largest circle with a label.
	NodeHub NodeKind = "hub"
)

// GraphLayout says where the nodes of a Graph are placed.
type GraphLayout string

const (
	// LayoutFixed places each node at its X and Y (0..1). The default; the only layout with pulses.
	LayoutFixed GraphLayout = "none"
	// LayoutForce lets ECharts place the nodes with a force simulation; X, Y and pulses are ignored.
	LayoutForce GraphLayout = "force"
	// LayoutCircular puts the nodes on a circle; X, Y and pulses are ignored.
	LayoutCircular GraphLayout = "circular"
)

// GraphNode is a node of a Graph. X and Y are 0..1 (left and top are 0) when Layout is LayoutFixed.
type GraphNode struct {
	ID, Label string
	X, Y      float64
	// Kind sets the default size, symbol (circle, circle, diamond), glow and label: hub and group
	// show their label always, an item only on hover.
	Kind NodeKind
	// Color is a Tabler color name ("green", "yellow", "red", "secondary", "primary", ...), or empty for
	// the kind's default.
	Color string
	// Size is the symbol size in px, 0 for the kind's default.
	Size float64
	// Tooltip are the lines of the tooltip (plain text, escaped); the first is bold. Empty shows Label.
	Tooltip []string
	// Href is where a click on the node goes (optional).
	Href string
}

// GraphEdge connects two nodes by ID. It stays comparable (==).
type GraphEdge struct {
	From, To string
	// Label is written on the edge, e.g. "620 Mbit/s" (plain text); empty writes none.
	Label string
	// Tooltip is the edge's tooltip, plain text (escaped; a line break starts a new line, the first line
	// is bold); empty shows none.
	Tooltip string
}

// GraphPulse sends a moving dot along Path (node IDs) again and again; Color is like GraphNode.Color,
// empty for "azure". Pulses start one after another, not in step.
type GraphPulse struct {
	Path  []string
	Color string
	// Period is the seconds of one run, 0 for 2.4; shorter is faster, e.g. for more traffic.
	Period float64
}

// GraphProps are the props of Graph.
type GraphProps struct {
	Props  // ID, Label, Height (default 28 = 448px), Class and Attributes
	Layout GraphLayout
	Nodes  []GraphNode
	Edges  []GraphEdge
	Pulses []GraphPulse
	// Curve bends the edges, 0 (straight, the default) to 1. A pulse along a single edge follows the
	// bend; a pulse over more nodes runs straight from node to node, so keep Curve 0 for those.
	Curve float64
	// Arrows draws an arrow at the To end of every edge.
	Arrows bool
	// Selected is the ID of a node drawn as chosen: ECharts' selected state, a ring in the text color, a
	// stronger glow and its label shown. A click on a node selects it too (a second click keeps it), and
	// SelectEvent selects one from outside, so the server can steer the choice.
	Selected string
}

// pulseStagger is the delay between the starts of two pulses, in ms.
const pulseStagger = 650

func (k NodeKind) defaults() (symbol string, size float64, glow float64, color string) {
	switch k {
	case NodeHub:
		return "circle", 22, 28, "primary"
	case NodeGroup:
		return "circle", 15, 18, "azure"
	}
	return "diamond", 10, 10, "secondary"
}

func (n GraphNode) label() string { return firstOf(n.Label, n.ID) }

func (n GraphNode) tip() string {
	lines := n.Tooltip
	if len(lines) == 0 {
		lines = []string{n.label()}
	}
	var b strings.Builder
	for i, l := range lines {
		if i > 0 {
			b.WriteString("<br>")
		}
		if i == 0 {
			b.WriteString("<b>" + html.EscapeString(l) + "</b>")
		} else {
			b.WriteString(html.EscapeString(l))
		}
	}
	return b.String()
}

func (n GraphNode) data(fixed, selected bool) obj {
	symbol, size, glow, def := n.Kind.defaults()
	color := colorVar(firstOf(n.Color, def))
	if n.Size > 0 {
		size = n.Size
	}
	label := obj{
		"formatter":       templateText(n.label()),
		"backgroundColor": surface, "borderColor": gridColor, "borderWidth": 1,
		"color": bodyColor, "fontSize": 12,
	}
	switch n.Kind {
	case NodeHub:
		label["show"], label["position"], label["distance"], label["fontWeight"], label["padding"] = true, "bottom", 10, 600, []int{3, 8}
	case NodeGroup:
		pos := "bottom"
		if n.Y > 0.56 {
			pos = "top"
		}
		label["show"], label["position"], label["distance"], label["fontWeight"], label["padding"] = true, pos, 8, 500, []int{2, 7}
	default:
		pos := "right"
		if n.X < 0.5 {
			pos = "left"
		}
		label["show"], label["position"], label["fontSize"], label["padding"] = false, pos, 11, []int{2, 6}
	}
	d := obj{
		// The name is the ID: ECharts selects by name, so two nodes with the same label (one model of several
		// departments) would be selected together. The label is drawn from its own formatter.
		"id": n.ID, "name": n.ID, "text": n.label(), "symbol": symbol, "symbolSize": size, "tip": n.tip(),
		"itemStyle": obj{"color": color, "shadowColor": color, "shadowBlur": glow, "borderColor": "transparent", "borderWidth": 1.5},
		"label":     label,
		"emphasis":  obj{"label": obj{"show": true}, "itemStyle": obj{"borderColor": bodyColor}},
	}
	if selected {
		d["selected"] = true
	}
	if fixed {
		d["value"] = []float64{n.X, n.Y}
	}
	if n.Href != "" {
		d["href"], d["cursor"] = n.Href, "pointer"
	}
	return d
}

// option is the ECharts option of the graph: a graph series, and for fixed positions one lines series
// per pulse on the same hidden axes.
func (p GraphProps) option() obj {
	fixed := p.Layout == "" || p.Layout == LayoutFixed
	layout := string(p.Layout)
	if fixed {
		layout = string(LayoutFixed)
	}
	edge := "azure"
	nodes := make([]obj, 0, len(p.Nodes))
	pos := map[string][]float64{}
	for _, n := range p.Nodes {
		nodes = append(nodes, n.data(fixed, p.Selected != "" && n.ID == p.Selected))
		pos[n.ID] = []float64{n.X, n.Y}
	}
	links := make([]obj, 0, len(p.Edges))
	for _, e := range p.Edges {
		// The id is what ClickEvent reports for the edge.
		l := obj{"source": e.From, "target": e.To, "id": e.From + ">" + e.To}
		if e.Label != "" {
			l["label"] = obj{"show": true, "formatter": templateText(e.Label)}
		}
		if e.Tooltip != "" {
			l["tip"] = edgeTip(e.Tooltip)
		}
		links = append(links, l)
	}
	g := obj{
		"id": "graph", "type": "graph", "layout": layout, "roam": false, "z": 3,
		"data": nodes, "links": links,
		"lineStyle": obj{"color": colorVar(edge), "opacity": 0.22, "width": 1, "curveness": p.Curve},
		"emphasis": obj{"focus": "adjacency", "label": obj{"show": true},
			"lineStyle": obj{"opacity": 0.7, "width": 1.5}},
		// Only nodes are selectable: ECharts' select state is the same for a click, an action and the
		// server's choice, and shows the label of a node whose label is otherwise hover-only.
		"selectedMode": "single",
		"select":       obj{"itemStyle": obj{"borderColor": bodyColor, "borderWidth": 2.5, "shadowBlur": 36}, "label": obj{"show": true}},
		"blur":         obj{"itemStyle": obj{"opacity": 0.15}, "lineStyle": obj{"opacity": 0.05}, "label": obj{"opacity": 0.2}},
	}
	if p.Arrows {
		g["edgeSymbol"], g["edgeSymbolSize"] = []string{"none", "arrow"}, 7
	}
	if hasEdgeLabels(p.Edges) {
		// An edge label would take the edge's faint opacity; it is text and stays readable.
		g["edgeLabel"] = obj{"fontSize": 11, "color": textColor, "opacity": 1}
	}
	o := obj{
		"animationDurationUpdate": 600,
		"tooltip":                 tooltip("item"),
	}
	series := []obj{g}
	if fixed {
		g["coordinateSystem"] = "cartesian2d"
		o["grid"] = obj{"left": 0, "right": 0, "top": 0, "bottom": 0}
		o["xAxis"] = obj{"type": "value", "min": 0, "max": 1, "show": false}
		o["yAxis"] = obj{"type": "value", "min": 0, "max": 1, "show": false, "inverse": true}
		for i, pu := range p.Pulses {
			var coords [][]float64
			for _, id := range pu.Path {
				if c, ok := pos[id]; ok {
					coords = append(coords, c)
				}
			}
			if len(coords) < 2 {
				continue
			}
			line := obj{"width": 0, "opacity": 0}
			polyline := true
			if len(coords) == 2 && p.Curve != 0 {
				polyline, line["curveness"] = false, p.Curve
			}
			period := pu.Period
			if period <= 0 {
				period = 2.4
			}
			series = append(series, obj{
				"type": "lines", "coordinateSystem": "cartesian2d", "polyline": polyline, "silent": true, "z": 2,
				"lineStyle": line,
				"effect": obj{"show": true, "period": period, "delay": i * pulseStagger, "trailLength": 0.25,
					"symbol": "circle", "symbolSize": 4, "loop": true, "color": colorVar(firstOf(pu.Color, "azure"))},
				"data": []obj{{"coords": coords}},
			})
		}
	} else {
		g["force"] = obj{"repulsion": 120, "edgeLength": 60}
	}
	o["series"] = series
	return o
}

// props is the chart Props that draws p.
func (p GraphProps) props() Props {
	b := p.Props
	if b.Height == 0 && b.Size == SizeDefault {
		b.Height = 28
	}
	return RawProps(b, p.option(), map[string]string{"tooltip.formatter": "graph"})
}

// GraphGroup is a group of a star map with its items.
type GraphGroup struct {
	Node  GraphNode
	Items []GraphNode
}

// StarLayout places hub in the middle, the groups on an oval around it and each group's items in a fan
// pointing outwards. It returns the nodes (with X, Y and Kind set) and the edges hub to group to item,
// for GraphProps.
func StarLayout(hub GraphNode, groups []GraphGroup) ([]GraphNode, []GraphEdge) {
	clamp := func(v float64) float64 { return math.Min(0.99, math.Max(0.01, v)) }
	hub.Kind, hub.X, hub.Y = NodeHub, 0.5, 0.5
	nodes := []GraphNode{hub}
	var edges []GraphEdge
	n := len(groups)
	for i, g := range groups {
		angle := -math.Pi/2 + float64(i)/float64(n)*2*math.Pi
		if n == 4 {
			angle += math.Pi / 4
		}
		cx, cy := 0.5+math.Cos(angle)*0.25, 0.5+math.Sin(angle)*0.29
		gn := g.Node
		gn.Kind, gn.X, gn.Y = NodeGroup, clamp(cx), clamp(cy)
		nodes = append(nodes, gn)
		edges = append(edges, GraphEdge{From: hub.ID, To: gn.ID})
		fan := math.Min(math.Pi*0.85, math.Pi*2/float64(n)*0.8)
		rows := 3
		if len(g.Items) > 8 {
			rows = 4
		}
		for j, it := range g.Items {
			t := 0.0
			if len(g.Items) > 1 {
				t = float64(j)/float64(len(g.Items)-1) - 0.5
			}
			w := angle + t*fan
			d := 0.12 + float64(j%rows)*0.038
			it.Kind, it.X, it.Y = NodeItem, clamp(cx+math.Cos(w)*d*0.8), clamp(cy+math.Sin(w)*d)
			nodes = append(nodes, it)
			edges = append(edges, GraphEdge{From: gn.ID, To: it.ID})
		}
	}
	return nodes, edges
}

func hasEdgeLabels(es []GraphEdge) bool {
	for _, e := range es {
		if e.Label != "" {
			return true
		}
	}
	return false
}

// edgeTip is an edge's tooltip as HTML: escaped lines, the first one bold, like a node's.
func edgeTip(s string) string {
	return GraphNode{Tooltip: strings.Split(s, "\n")}.tip()
}

// templateText keeps braces from being read as ECharts template marks: a zero-width space after an opening
// and before a closing brace breaks a mark such as {b} without changing what is shown.
func templateText(s string) string {
	return strings.NewReplacer("{", "{\u200b", "}", "\u200b}").Replace(s)
}
