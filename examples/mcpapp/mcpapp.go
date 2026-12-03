// Package mcpapp is the demo of package mcpapp: a small order list as an MCP App. Its tools are plain Go
// functions with the shapes of MCP (Tools, Resource), so an MCP server (e.g. the official Go SDK) can
// serve them as they are:
//
//   - list_orders (model and view): the orders as a listpage list in MCP mode; shows the resource
//     ui://orders/list. Its arguments are the list's state (query, status, sort, page, size): sorting,
//     paging, search and the filter in the view call it again, and its result carries the card as HTML
//     for the view and a summary of the page as text for the model.
//   - bulk_orders (view only): the bulk bar's tool; marks the ticked orders (id) as done or reopens them
//     (action) and answers with the list.
//   - complete_order (view only): a row's button; marks one order as done and answers with the list.
//   - order_insights (model and view): the second view, ui://orders/insights: assistant result blocks
//     (figures, an ECharts bar chart, a table), a donut drawn on the server with chart/svg, and buttons
//     (insights.go). ECharts is inlined into the resource with a bundle (mcpapp.Props.Charts); the host
//     simulation opens it with /mcpapp?tool=order_insights. complete_overdue (a button's tool call) and
//     refresh_insights (the host's language) are its view-only tools; its other buttons send a prompt
//     to the conversation and tell the model what the view shows.
//   - refresh_orders (view only): the same list; the view calls it once with the host's language
//     (Props.RefreshOnLocale), because the model's call carries none.
//
// cmd/demo mounts it at /mcpapp with a host simulation: the page plays the host (Claude, ChatGPT …), loads
// the resource into a sandboxed iframe, answers the bridge's requests and calls the tools through
// POST /mcpapp/call.
package mcpapp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/locale"
	"github.com/mind-vm/tabler-templ/mcpapp"
)

// Home is the host simulation.
const Home = "/mcpapp"

// ResourceURI is the order list's UI resource.
const ResourceURI = "ui://orders/list"

// Order is one order.
type Order struct {
	ID       string
	Customer string
	Item     string
	Amount   int // euros
	Due      string
	Overdue  bool
	Done     bool
}

// Store holds the orders in memory.
type Store struct {
	mu     sync.Mutex
	orders []Order
}

// pageSize is the number of orders per page.
const pageSize = 5

// NewStore is a store with sample orders.
func NewStore() *Store {
	return &Store{orders: []Order{
		{ID: "A-1001", Customer: "Becker GmbH", Item: "Shop sign", Amount: 2400, Due: "2026-11-10", Overdue: true},
		{ID: "A-1002", Customer: "Müller Bau", Item: "Site fence banners", Amount: 860, Due: "2026-11-14", Overdue: true},
		{ID: "A-1003", Customer: "Café Lindenhof", Item: "Menu boards", Amount: 540, Due: "2026-11-20"},
		{ID: "A-1004", Customer: "Nordwind Reisen", Item: "Window film", Amount: 1290, Due: "2026-11-24"},
		{ID: "A-1005", Customer: "Grünwerk", Item: "Vehicle lettering", Amount: 3150, Due: "2026-12-02"},
		{ID: "A-1006", Customer: "Autohaus Weber", Item: "Showroom banner", Amount: 1780, Due: "2026-12-05"},
		{ID: "A-1007", Customer: "Bäckerei Schmidt", Item: "Shop window lettering", Amount: 420, Due: "2026-12-08"},
		{ID: "A-1008", Customer: "Stadtwerke Süd", Item: "Wayfinding signs", Amount: 5200, Due: "2026-12-12"},
		{ID: "A-1009", Customer: "Fischer & Söhne", Item: "Van wrap", Amount: 2950, Due: "2026-12-15"},
		{ID: "A-1010", Customer: "Hotel Seeblick", Item: "Lobby signage", Amount: 1640, Due: "2026-12-19"},
		{ID: "A-1011", Customer: "Praxis Dr. Lang", Item: "Door plates", Amount: 310, Due: "2026-12-22"},
		{ID: "A-1012", Customer: "Sportverein Eintracht", Item: "Event banners", Amount: 980, Due: "2027-01-08"},
	}}
}

// status is what the list's filter compares: open, overdue or done.
func (o Order) status() string {
	switch {
	case o.Done:
		return "done"
	case o.Overdue:
		return "overdue"
	}
	return "open"
}

// all is a copy of the orders.
func (s *Store) all() []Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.orders)
}

// remove deletes the orders with these ids and returns how many were found.
func (s *Store) remove(ids []string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.orders)
	s.orders = slices.DeleteFunc(s.orders, func(o Order) bool { return slices.Contains(ids, o.ID) })
	return n - len(s.orders)
}

// set marks the orders with these ids as done (or open again) and returns how many were found.
func (s *Store) set(ids []string, done bool) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for i := range s.orders {
		if slices.Contains(ids, s.orders[i].ID) {
			s.orders[i].Done = done
			if done {
				s.orders[i].Overdue = false
			}
			n++
		}
	}
	return n
}

// Tool is a tool's declaration as in tools/list.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Meta        map[string]any `json:"_meta,omitempty"`
}

// Content is a text content block.
type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// Result is a CallToolResult.
type Result struct {
	Content []Content      `json:"content"`
	Meta    map[string]any `json:"_meta,omitempty"`
	IsError bool           `json:"isError,omitempty"`
}

// App is the demo's MCP side: its tools and its resource.
type App struct{ store *Store }

// New is the app on store.
func New(store *Store) *App { return &App{store: store} }

func object(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

// Tools are the declarations for tools/list.
func (a *App) Tools() []Tool {
	str := map[string]any{"type": "string"}
	t := textsEN
	schema := func(more map[string]any, required ...string) map[string]any {
		s := listpage.Schema(config(t), statusFilter(t))
		props := s["properties"].(map[string]any)
		for k, v := range more {
			props[k] = v
		}
		if len(required) > 0 {
			s["required"] = required
		}
		return s
	}
	return []Tool{
		{Name: "list_orders", Description: "Lists the orders and shows them as a table. query searches, status is open, overdue or done, " +
			"sort is a column (id, customer, amount, due; a leading - sorts descending), page and size choose the rows.",
			InputSchema: schema(nil), Meta: mcpapp.ToolMeta(ResourceURI)},
		{Name: "refresh_orders", Description: "The order list again, in the host's language.",
			InputSchema: schema(nil), Meta: mcpapp.AppToolMeta()},
		{Name: "bulk_orders", Description: "Marks the ticked orders (id) as done (action done), open again (action reopen) or deletes them (action delete).",
			InputSchema: schema(map[string]any{"action": str, "id": map[string]any{"type": []string{"string", "array"}}}, "action", "id"), Meta: mcpapp.AppToolMeta()},
		{Name: "complete_order", Description: "Marks an order as done.",
			InputSchema: schema(map[string]any{"id": str}, "id"), Meta: mcpapp.AppToolMeta()},
		{Name: "order_insights", Description: "Shows the open orders as figures, a bar chart of the biggest ones, a donut by status and a table.",
			InputSchema: object(map[string]any{}), Meta: mcpapp.ToolMeta(ChartResourceURI)},
		{Name: "refresh_insights", Description: "The insights again, in the host's language.",
			InputSchema: object(map[string]any{}), Meta: mcpapp.AppToolMeta()},
		{Name: "complete_overdue", Description: "Marks every overdue order as done and answers with the insights.",
			InputSchema: object(map[string]any{}), Meta: mcpapp.AppToolMeta()},
	}
}

// Resource is the content of resources/read for uri.
func (a *App) Resource(ctx context.Context, uri string) (map[string]any, error) {
	var html string
	var err error
	switch uri {
	case ResourceURI:
		html, err = mcpapp.Page(ctx, mcpapp.Props{Title: "Orders", App: "orders", Version: "1.0.0", HostStyles: true,
			Lang: "en", RefreshOnLocale: "refresh_orders"}, shell())
	case ChartResourceURI:
		// Charts: ECharts inline (with a bundle) and the script that starts the charts in swapped results.
		html, err = mcpapp.Page(ctx, mcpapp.Props{Title: "Order insights", App: "order-insights", Version: "1.0.0", HostStyles: true,
			Lang: "en", Charts: true, RefreshOnLocale: "refresh_insights"}, insightsShell())
	default:
		return nil, fmt.Errorf("unknown resource %q", uri)
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"uri": uri, "mimeType": mcpapp.MIMEType, "text": html, "_meta": mcpapp.ResourceMeta{}.Meta()}, nil
}

// Call runs the tool name with args.
//
// meta is the _meta of the tools/call: mcpapp.Context turns the host's language in it into the context's
// locale (German or English, English by default), so the fragments are in the host's language.
func (a *App) Call(ctx context.Context, name string, args map[string]any, meta map[string]any) Result {
	ctx = mcpapp.Context(ctx, meta, locale.English, locale.German)
	html := func(c templ.Component, text string) Result {
		h, err := mcpapp.Render(ctx, c)
		if err != nil {
			return failed(err.Error())
		}
		return Result{Content: []Content{{Type: "text", Text: text}}, Meta: mcpapp.ResultMeta(h)}
	}
	// list is the list for the state in args, as the card and as the summary for the model; note
	// leads the summary (what the tool did).
	list := func(note string) Result {
		t := textsOf(ctx)
		l := listpage.NewFromArgs(args, config(t), statusFilter(t))
		page := listpage.Paginate(l, listpage.SortRows(l, a.store.all(), sorts), func(o Order) bool {
			return (l.Value("status") == "" || o.status() == l.Value("status")) &&
				listpage.Contains(l.Query, o.ID, o.Customer, o.Item)
		})
		return html(ordersCard(l, page), note+summary(l, page))
	}
	switch name {
	case "order_insights", "refresh_insights", "complete_overdue":
		t := insightTextsOf(ctx)
		note := ""
		if name == "complete_overdue" {
			ids := insightsOf(a.store.all()).overdueIDs()
			if len(ids) == 0 {
				note = t.NoOverdue + "\n"
			} else {
				note = fmt.Sprintf("Marked as done: %d.\n", a.store.set(ids, true))
			}
		}
		in := insightsOf(a.store.all())
		return html(insightsView(in), note+in.summary())
	case "list_orders", "refresh_orders":
		return list("")
	case "complete_order":
		id, _ := args["id"].(string)
		if a.store.set([]string{id}, true) == 0 {
			return failed("no order " + id)
		}
		return list(id + " is done.\n")
	case "bulk_orders":
		ids := listpage.SelectedArgs(args)
		action, _ := args["action"].(string)
		if len(ids) == 0 || (action != "done" && action != "reopen" && action != "delete") {
			return failed("bulk_orders needs the ids of orders and the action done, reopen or delete")
		}
		if action == "delete" {
			return list(fmt.Sprintf("Deleted: %d.\n", a.store.remove(ids)))
		}
		n := a.store.set(ids, action == "done")
		if action == "done" {
			return list(fmt.Sprintf("Marked as done: %d.\n", n))
		}
		return list(fmt.Sprintf("Reopened: %d.\n", n))
	}
	return failed("unknown tool " + name)
}

// sorts orders the list by the key of its sort.
var sorts = map[string]func(a, b Order) int{
	"id":       func(a, b Order) int { return strings.Compare(a.ID, b.ID) },
	"customer": func(a, b Order) int { return strings.Compare(strings.ToLower(a.Customer), strings.ToLower(b.Customer)) },
	"amount":   func(a, b Order) int { return a.Amount - b.Amount },
	"due":      func(a, b Order) int { return strings.Compare(a.Due, b.Due) },
}

func failed(msg string) Result {
	return Result{Content: []Content{{Type: "text", Text: msg}}, IsError: true}
}

// summary is what the model reads instead of the table: the page of the list.
func summary(l *listpage.List, os []Order) string {
	if len(os) == 0 {
		return "No orders."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Orders %d-%d of %d (page %d of %d):\n", l.From, l.To, l.Total, l.Page, l.Pages)
	for _, o := range os {
		fmt.Fprintf(&b, "- %s %s, %s, %d EUR, due %s, %s\n", o.ID, o.Customer, o.Item, o.Amount, o.Due, o.status())
	}
	return b.String()
}

// Register mounts the host simulation and the endpoints it calls on mux.
func Register(mux *http.ServeMux) *App {
	a := New(NewStore())
	mux.Handle("GET "+Home, templ.Handler(hostPage()))
	mux.HandleFunc("GET "+Home+"/tools", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, a.Tools()) })
	mux.HandleFunc("GET "+Home+"/resource", func(w http.ResponseWriter, r *http.Request) {
		res, err := a.Resource(r.Context(), r.URL.Query().Get("uri"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(w, res)
	})
	mux.HandleFunc("POST "+Home+"/call", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
			Meta      map[string]any `json:"_meta"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, a.Call(r.Context(), req.Name, req.Arguments, req.Meta))
	})
	return a
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
