package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	orders "github.com/mind-vm/tabler-templ/examples/mcpapp"
	"github.com/mind-vm/tabler-templ/mcpapp"
)

func connect(t *testing.T) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	ct, st := mcp.NewInMemoryTransports()
	ss, err := newServer(orders.New(orders.NewStore())).Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func ui(m mcp.Meta) map[string]any {
	u, _ := m["ui"].(map[string]any)
	return u
}

// The whole MCP App round trip over the SDK: the host reads the tool list, fetches the UI resource the
// tool names, and calls the tool.
func TestRoundTrip(t *testing.T) {
	ctx := context.Background()
	cs := connect(t)

	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	vis := map[string]any{}
	var uri any
	for _, tl := range tools.Tools {
		vis[tl.Name] = ui(tl.Meta)["visibility"]
		if tl.Name == "list_orders" {
			uri = ui(tl.Meta)["resourceUri"]
		}
	}
	if len(tools.Tools) != 7 || uri != orders.ResourceURI {
		t.Fatalf("tools = %v, list_orders resourceUri = %v", vis, uri)
	}
	if v, _ := vis["complete_order"].([]any); len(v) != 1 || v[0] != mcpapp.VisibilityApp {
		t.Errorf("complete_order visibility = %v, want [app]", vis["complete_order"])
	}

	list, err := cs.ListResources(ctx, nil)
	// the list is sorted by URI
	if err != nil || len(list.Resources) != 2 || list.Resources[0].URI != orders.ChartResourceURI ||
		list.Resources[1].URI != orders.ResourceURI || list.Resources[1].MIMEType != mcpapp.MIMEType {
		t.Fatalf("resources = %+v, %v", list, err)
	}

	res, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: uri.(string)})
	if err != nil {
		t.Fatal(err)
	}
	c := res.Contents[0]
	if c.MIMEType != mcpapp.MIMEType || !strings.Contains(strings.ToLower(c.Text), "<!doctype html>") {
		t.Errorf("resource = %s, %.80s", c.MIMEType, c.Text)
	}
	if ui(c.Meta)["csp"] == nil {
		t.Errorf("resource _meta has no ui.csp: %v", c.Meta)
	}
	if _, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "ui://nope"}); err == nil {
		t.Error("unknown resource did not fail")
	}

	call, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "list_orders", Arguments: map[string]any{"query": "becker"}})
	if err != nil || call.IsError {
		t.Fatalf("list_orders: %v %+v", err, call)
	}
	if txt := call.Content[0].(*mcp.TextContent).Text; !strings.Contains(txt, "A-1001") || strings.Contains(txt, "A-1002") {
		t.Errorf("text for the model = %q", txt)
	}
	if h, _ := call.Meta[mcpapp.MetaHTML].(string); !strings.Contains(h, "Becker GmbH") || !strings.Contains(h, "<table") {
		t.Errorf("_meta html = %q", h)
	}

	// the view's tools: the host's language arrives in the call's _meta
	de, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Meta:      mcp.Meta{mcpapp.MetaHost: map[string]any{"locale": "de-DE"}},
		Name:      "refresh_orders",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if h, _ := de.Meta[mcpapp.MetaHTML].(string); !strings.Contains(h, "Bestellungen") {
		t.Errorf("refresh_orders is not German: %.200s", h)
	}
	done, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "complete_order", Arguments: map[string]any{"id": "A-1003"}})
	if err != nil || done.IsError || !strings.Contains(done.Content[0].(*mcp.TextContent).Text, "done") {
		t.Errorf("complete_order = %+v, %v", done, err)
	}
	bad, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "complete_order", Arguments: map[string]any{"id": "X"}})
	if err != nil || !bad.IsError {
		t.Errorf("unknown order: %+v, %v", bad, err)
	}
}

// The list's state travels as tool arguments over the SDK: sorting, paging, search, the filter and the
// bulk bar each come back as the card with the right rows.
func TestListState(t *testing.T) {
	ctx := context.Background()
	cs := connect(t)
	call := func(name string, args map[string]any) (ids []string, text string) {
		t.Helper()
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil || res.IsError {
			t.Fatalf("%s %v: %v %+v", name, args, err, res)
		}
		h, _ := res.Meta[mcpapp.MetaHTML].(string)
		for _, part := range strings.Split(h, `<tr id="order-`)[1:] {
			ids = append(ids, part[:strings.Index(part, `"`)])
		}
		return ids, res.Content[0].(*mcp.TextContent).Text
	}
	if ids, _ := call("list_orders", map[string]any{"sort": "-amount"}); strings.Join(ids, " ") != "A-1008 A-1005 A-1009 A-1001 A-1006" {
		t.Errorf("sort -amount: %v", ids)
	}
	if ids, txt := call("list_orders", map[string]any{"page": 3}); strings.Join(ids, " ") != "A-1011 A-1012" || !strings.Contains(txt, "page 3 of 3") {
		t.Errorf("page 3: %v %q", ids, txt)
	}
	if ids, _ := call("list_orders", map[string]any{"query": "banner", "status": "open"}); strings.Join(ids, " ") != "A-1006 A-1012" {
		t.Errorf("search and filter: %v", ids)
	}
	if _, txt := call("bulk_orders", map[string]any{"action": "done", "id": []string{"A-1001", "A-1002"}, "status": "overdue"}); !strings.Contains(txt, "Marked as done: 2") || !strings.Contains(txt, "No orders.") {
		t.Errorf("bulk_orders: %q", txt)
	}
}

// The same server over streamable HTTP, as a remote host connects to it.
func TestStreamableHTTP(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(httpHandler(newServer(orders.New(orders.NewStore()))))
	defer srv.Close()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).
		Connect(ctx, &mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	call, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "list_orders"})
	if err != nil || call.IsError {
		t.Fatalf("list_orders: %v %+v", err, call)
	}
	if h, _ := call.Meta[mcpapp.MetaHTML].(string); !strings.Contains(h, "<table") {
		t.Errorf("_meta html = %.100q", h)
	}
}

// The chart view: order_insights names its own resource, which carries what starts the charts, and its
// result is the assistant's blocks with the chart, the donut and the buttons; the view's tools answer
// in the host's language and complete_overdue changes the data.
func TestInsightsView(t *testing.T) {
	ctx := context.Background()
	cs := connect(t)

	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tl := range tools.Tools {
		if tl.Name == "order_insights" && ui(tl.Meta)["resourceUri"] != orders.ChartResourceURI {
			t.Errorf("order_insights resourceUri = %v", ui(tl.Meta)["resourceUri"])
		}
	}
	res, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: orders.ChartResourceURI})
	if err != nil {
		t.Fatal(err)
	}
	if doc := res.Contents[0].Text; !strings.Contains(doc, "window.tablerCharts = ") || !strings.Contains(doc, "echarts") {
		t.Errorf("the chart resource has no ECharts or chart script: %.80s", doc)
	}

	call, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "order_insights"})
	if err != nil || call.IsError {
		t.Fatalf("order_insights: %v %+v", err, call)
	}
	h, _ := call.Meta[mcpapp.MetaHTML].(string)
	for _, want := range []string{`data-tabler-chart=`, `data-block="stats"`, `data-mcp-tool="complete_overdue"`, `data-mcp-prompt=`} {
		if !strings.Contains(h, want) {
			t.Errorf("order_insights HTML lacks %q", want)
		}
	}
	if txt := call.Content[0].(*mcp.TextContent).Text; !strings.Contains(txt, "12 open orders") {
		t.Errorf("text for the model = %q", txt)
	}

	de, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Meta: mcp.Meta{mcpapp.MetaHost: map[string]any{"locale": "de-DE"}}, Name: "refresh_insights"})
	if err != nil {
		t.Fatal(err)
	}
	if h, _ := de.Meta[mcpapp.MetaHTML].(string); !strings.Contains(h, "Offene Bestellungen") || !strings.Contains(h, "21.520") {
		t.Errorf("refresh_insights is not German: %.200s", h)
	}
	done, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "complete_overdue"})
	if err != nil || done.IsError || !strings.Contains(done.Content[0].(*mcp.TextContent).Text, "Marked as done: 2") {
		t.Errorf("complete_overdue = %+v, %v", done, err)
	}
}
