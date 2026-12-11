package main

import (
	"fmt"
	"math"
	"net/http"
	"slices"

	"github.com/mind-vm/tabler-templ/chart"
)

// The topology demo: chart.Topology with example values (not measured). A network with traffic on its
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

func networkTopology() chart.TopologyOptions {
	o := chart.TopologyOptions{Width: 100, Height: 60, Curve: 0.12, Arrows: true, Nodes: []chart.TopologyNode{
		{ID: "internet", Name: "Internet", X: 5, Y: 30, Color: "secondary", Size: 22, Tooltip: "Uplink 1 Gbit/s"},
		{ID: "firewall", Name: "Firewall", X: 24, Y: 30, Color: "red", Size: 22, Tooltip: "Firewall\nRules: 148"},
		{ID: "router", Name: "Core router", X: 44, Y: 30, Size: 24},
		{ID: "switch-a", Name: "Switch A", X: 66, Y: 15, Color: "azure", Size: 20},
		{ID: "switch-b", Name: "Switch B", X: 66, Y: 45, Color: "azure", Size: 20},
		{ID: "web-1", Name: "Web 1", X: 92, Y: 6, Color: "green", Size: 18},
		{ID: "web-2", Name: "Web 2", X: 92, Y: 24, Color: "green", Size: 18},
		{ID: "db", Name: "Database", X: 92, Y: 39, Color: "yellow", Size: 18},
		{ID: "backup", Name: "Backup", X: 92, Y: 55, Color: "yellow", Size: 18},
	}}
	for _, l := range netLinks {
		label := fmt.Sprintf("%.0f Mbit/s", l.mbit)
		o.Links = append(o.Links, chart.TopologyLink{From: l.from, To: l.to, Label: label, Tooltip: label + " (example)"})
		// More traffic, faster dots.
		o.Flows = append(o.Flows, chart.TopologyFlow{Path: []string{l.from, l.to}, Period: math.Round((5-4*l.mbit/940)*2) / 2})
	}
	return o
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

// starTopology lays the map out: the hub in the middle, the groups on an oval around it, each group's
// services fanned out away from the hub. Approved services send traffic through their group to the hub;
// blocked ones show their attempts in red.
func starTopology(st starState) chart.TopologyOptions {
	const w, h = 160.0, 100.0
	o := chart.TopologyOptions{Width: w, Height: h, Glow: true, Selected: st.selected(), Padding: 16,
		Nodes: []chart.TopologyNode{{ID: starHub, Name: "Gateway", X: w / 2, Y: h / 2, Size: 22, Tooltip: "Gateway\nAll traffic passes here"}}}
	gs := st.groups()
	n := float64(len(gs))
	for i, g := range gs {
		angle := -math.Pi/2 + float64(i)/n*2*math.Pi
		if len(gs) == 4 {
			angle += math.Pi / 4
		}
		cx, cy := w/2+math.Cos(angle)*w*0.25, h/2+math.Sin(angle)*h*0.29
		label := "bottom"
		if cy > h*0.56 {
			label = "top"
		}
		o.Nodes = append(o.Nodes, chart.TopologyNode{ID: g.ID, Name: g.Name, X: cx, Y: cy, Color: "azure", Size: 15, Label: label,
			Tooltip: fmt.Sprintf("%s\n%d services", g.Name, len(g.Services))})
		o.Links = append(o.Links, chart.TopologyLink{From: starHub, To: g.ID})
		fan := math.Min(math.Pi*0.85, 2*math.Pi/math.Max(n, 1)*0.8)
		for j, s := range g.Services {
			t := 0.0
			if len(g.Services) > 1 {
				t = float64(j)/float64(len(g.Services)-1) - 0.5
			}
			a := angle + t*fan
			d := (0.12 + float64(j%3)*0.038) * h
			text, color := statusOf(s.Status)
			o.Nodes = append(o.Nodes, chart.TopologyNode{ID: s.ID, Name: s.Name, X: cx + math.Cos(a)*d*1.28, Y: cy + math.Sin(a)*d,
				Color: color, Symbol: "diamond", Size: 11, Label: "none",
				Tooltip: fmt.Sprintf("%s · %s\n%s · %s\n%s", s.Name, s.Kind, s.Team, s.Provider, text)})
			o.Links = append(o.Links, chart.TopologyLink{From: g.ID, To: s.ID})
			switch s.Status {
			case "ok":
				o.Flows = append(o.Flows, chart.TopologyFlow{Path: []string{s.ID, g.ID, starHub}, Color: "azure", Period: 2.5, Size: 3})
			case "blocked":
				o.Flows = append(o.Flows, chart.TopologyFlow{Path: []string{s.ID, g.ID, starHub}, Color: "red", Period: 1.6, Size: 5})
			}
		}
	}
	return o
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
