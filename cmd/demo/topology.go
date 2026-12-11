package main

import (
	"fmt"
	"math"
	"net/http"
	"slices"

	"github.com/mind-vm/tabler-templ/chart"
)

// The topology demo: chart.Graph with example values (not measured). A network with traffic on its
// links, and a star map of services by team, provider or region: a hub, groups around it and the services
// fanned out, where a click on a node (chart.ClickEvent) asks the server for the side panel.

func topologyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /topology", func(w http.ResponseWriter, r *http.Request) {
		topologyPage(starStateOf(r)).Render(r.Context(), w)
	})
	mux.HandleFunc("GET /topology/star", func(w http.ResponseWriter, r *http.Request) {
		starMap(starStateOf(r)).Render(r.Context(), w)
	})
}

// ---------- The network ----------

type netLink struct {
	from, to string
	mbit     float64 // example value
}

var netLinks = []netLink{
	{"internet", "firewall", 940}, {"firewall", "router", 910}, {"router", "switch-a", 620}, {"router", "switch-b", 280},
	{"switch-a", "web-1", 340}, {"switch-a", "web-2", 270}, {"switch-b", "db", 210}, {"switch-b", "backup", 60},
}

func networkGraph() chart.GraphProps {
	// Positions on a 100 × 60 sketch, scaled to the plot's 0..1.
	at := func(x, y float64) (float64, float64) { return x / 100, y / 60 }
	node := func(id, label string, x, y float64, kind chart.NodeKind, color string, tip ...string) chart.GraphNode {
		n := chart.GraphNode{ID: id, Label: label, Kind: kind, Color: color, Tooltip: tip}
		n.X, n.Y = at(x, y)
		return n
	}
	g := chart.GraphProps{Props: chart.Props{ID: "network", Label: "Network topology with example rates", Height: 22},
		Curve: 0.12, Arrows: true, Nodes: []chart.GraphNode{
			node("internet", "Internet", 5, 30, chart.NodeGroup, "secondary", "Internet", "Uplink 1 Gbit/s"),
			node("firewall", "Firewall", 24, 30, chart.NodeGroup, "red", "Firewall", "Rules: 148"),
			node("router", "Core router", 44, 30, chart.NodeHub, "primary"),
			node("switch-a", "Switch A", 66, 15, chart.NodeGroup, "azure"),
			node("switch-b", "Switch B", 66, 45, chart.NodeGroup, "azure"),
			node("web-1", "Web 1", 92, 6, chart.NodeGroup, "green"),
			node("web-2", "Web 2", 92, 24, chart.NodeGroup, "green"),
			node("db", "Database", 92, 39, chart.NodeGroup, "yellow"),
			node("backup", "Backup", 92, 55, chart.NodeGroup, "yellow"),
		}}
	for _, l := range netLinks {
		label := fmt.Sprintf("%.0f Mbit/s", l.mbit)
		g.Edges = append(g.Edges, chart.GraphEdge{From: l.from, To: l.to, Label: label, Tooltip: label + "\nexample value"})
		// More traffic, faster dots.
		g.Pulses = append(g.Pulses, chart.GraphPulse{Path: []string{l.from, l.to}, Period: math.Round((5-4*l.mbit/940)*2) / 2})
	}
	return g
}

// ---------- The star map ----------

type service struct {
	ID, Name, Kind, Team, Provider, Region, Status string
}

// Statuses of a service, with the Tabler color they are drawn in.
var serviceStatus = []struct{ Key, Text, Color string }{
	{"ok", "approved", "green"},
	{"review", "in review", "secondary"},
	{"unknown", "unknown", "yellow"},
	{"blocked", "blocked", "red"},
}

func statusOf(key string) (text, color string) {
	for _, s := range serviceStatus {
		if s.Key == key {
			return s.Text, s.Color
		}
	}
	return key, "secondary"
}

// Example values, not measured.
var services = []service{
	{"s1", "Search API", "Service", "Sales", "Cloud A", "EU", "ok"},
	{"s2", "Offer builder", "Job", "Sales", "Cloud B", "EU", "ok"},
	{"s3", "Quote agent", "Agent", "Sales", "Cloud B", "EU", "review"},
	{"s4", "CRM key north", "Key", "Sales", "Cloud A", "EU", "ok"},
	{"s5", "Build runners", "Service", "Engineering", "Cloud B", "EU", "ok"},
	{"s6", "Lab key", "Key", "Engineering", "Cloud C", "US", "unknown"},
	{"s7", "Review agent", "Agent", "Engineering", "Cloud B", "EU", "ok"},
	{"s8", "Docs index", "Service", "Engineering", "Cloud D", "EU", "ok"},
	{"s9", "Local model", "Service", "Engineering", "On premises", "EU", "review"},
	{"s10", "Campaign API", "Service", "Marketing", "Cloud E", "EU", "ok"},
	{"s11", "Image service", "Service", "Marketing", "Cloud C", "US", "blocked"},
	{"s12", "Copy key", "Key", "Marketing", "Cloud C", "US", "unknown"},
	{"s13", "Campaign agent", "Agent", "Marketing", "Cloud E", "EU", "review"},
	{"s14", "Help desk", "Service", "People", "Cloud B", "EU", "ok"},
	{"s15", "Screening job", "Job", "People", "Cloud C", "US", "blocked"},
	{"s16", "HR chat key", "Key", "People", "Cloud B", "EU", "ok"},
	{"s17", "Ledger API", "Service", "Finance", "Cloud A", "EU", "ok"},
	{"s18", "Receipt check", "Agent", "Finance", "Cloud A", "EU", "ok"},
	{"s19", "Controlling key", "Key", "Finance", "Cloud D", "EU", "review"},
	{"s20", "Sheet plugin", "Key", "Finance", "Cloud C", "US", "unknown"},
}

var starGroupings = []struct{ Key, Label string }{{"team", "Team"}, {"provider", "Provider"}, {"region", "Region"}}

const starHub = "hub"

type starState struct {
	Group    string // team, provider or region
	OpenOnly bool   // only services that are not approved
	Node     string // the selected node: starHub, "g:<name>" or a service ID
}

func starStateOf(r *http.Request) starState {
	st := starState{Group: r.FormValue("group"), OpenOnly: r.FormValue("open") != "", Node: r.FormValue("node")}
	if !slices.ContainsFunc(starGroupings, func(g struct{ Key, Label string }) bool { return g.Key == st.Group }) {
		st.Group = "team"
	}
	return st
}

func (s service) groupOf(by string) string {
	switch by {
	case "provider":
		return s.Provider
	case "region":
		return s.Region
	}
	return s.Team
}

type starGroup struct {
	ID, Name string
	Services []service
}

// groups are the visible services by group, in the order they first appear.
func (st starState) groups() []starGroup {
	var gs []starGroup
	for _, s := range services {
		if st.OpenOnly && s.Status == "ok" {
			continue
		}
		name := s.groupOf(st.Group)
		i := slices.IndexFunc(gs, func(g starGroup) bool { return g.Name == name })
		if i < 0 {
			gs = append(gs, starGroup{ID: "g:" + name, Name: name})
			i = len(gs) - 1
		}
		gs[i].Services = append(gs[i].Services, s)
	}
	return gs
}

// selected is the node to show in the panel: the hub when the selected one is not on the map.
func (st starState) selected() string {
	for _, g := range st.groups() {
		if g.ID == st.Node {
			return g.ID
		}
		for _, s := range g.Services {
			if s.ID == st.Node {
				return s.ID
			}
		}
	}
	return starHub
}

// starGraph is the star map: chart.StarLayout places the gateway in the middle, the groups around it and
// each group's services fanned out. Approved services send traffic through their group to the gateway;
// blocked ones show their attempts in red.
func starGraph(st starState) chart.GraphProps {
	var groups []chart.GraphGroup
	var pulses []chart.GraphPulse
	for _, g := range st.groups() {
		gg := chart.GraphGroup{Node: chart.GraphNode{ID: g.ID, Label: g.Name, Tooltip: []string{g.Name, fmt.Sprintf("%d services", len(g.Services))}}}
		for _, s := range g.Services {
			text, color := statusOf(s.Status)
			gg.Items = append(gg.Items, chart.GraphNode{ID: s.ID, Label: s.Name, Color: color,
				Tooltip: []string{s.Name, s.Kind + " · " + s.Team + " · " + s.Provider, text}})
			switch s.Status {
			case "ok":
				pulses = append(pulses, chart.GraphPulse{Path: []string{s.ID, g.ID, starHub}})
			case "blocked":
				pulses = append(pulses, chart.GraphPulse{Path: []string{s.ID, g.ID, starHub}, Color: "red", Period: 1.6})
			}
		}
		groups = append(groups, gg)
	}
	nodes, edges := chart.StarLayout(chart.GraphNode{ID: starHub, Label: "Gateway", Tooltip: []string{"Gateway", "All traffic passes here"}}, groups)
	return chart.GraphProps{Props: chart.Props{ID: "star", Label: "Star map of the services, example values", Height: 26, ClickInput: "star-node"},
		Nodes: nodes, Edges: edges, Pulses: pulses, Selected: st.selected()}
}

// starTodo are the services that are not approved, the most urgent first.
func starTodo() []service {
	order := []string{"unknown", "blocked", "review"}
	var todo []service
	for _, s := range services {
		if s.Status != "ok" {
			todo = append(todo, s)
		}
	}
	slices.SortStableFunc(todo, func(a, b service) int { return slices.Index(order, a.Status) - slices.Index(order, b.Status) })
	return todo
}

func countStatus(status string) int {
	n := 0
	for _, s := range services {
		if s.Status == status {
			n++
		}
	}
	return n
}

// starHref is the page's URL for state st with node selected, for links in the panel.
func starHref(st starState, node string) string {
	u := "/topology?group=" + st.Group + "&node=" + node
	if st.OpenOnly {
		u += "&open=1"
	}
	return u
}

func starFragmentHref(st starState, node string) string {
	return "/topology/star" + starHref(st, node)[len("/topology"):]
}
