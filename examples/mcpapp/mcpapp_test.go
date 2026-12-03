package mcpapp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mind-vm/tabler-templ/mcpapp"
)

func html(t *testing.T, r Result) string {
	t.Helper()
	if r.IsError {
		t.Fatalf("error result: %+v", r)
	}
	h, _ := r.Meta[mcpapp.MetaHTML].(string)
	if h == "" {
		t.Fatalf("no HTML in %+v", r)
	}
	return h
}

func TestTools(t *testing.T) {
	a := New(NewStore())
	byName := map[string]Tool{}
	for _, tool := range a.Tools() {
		byName[tool.Name] = tool
	}
	ui := func(name string) map[string]any { return byName[name].Meta["ui"].(map[string]any) }
	if ui("list_orders")["resourceUri"] != ResourceURI || ui("list_orders")["visibility"] != nil {
		t.Errorf("list_orders: %v", ui("list_orders"))
	}
	for _, name := range []string{"refresh_orders", "bulk_orders", "complete_order"} {
		if v, _ := ui(name)["visibility"].([]string); len(v) != 1 || v[0] != mcpapp.VisibilityApp {
			t.Errorf("%s is not only for the view: %v", name, ui(name))
		}
	}

	res, err := a.Resource(context.Background(), ResourceURI)
	if err != nil {
		t.Fatal(err)
	}
	if res["mimeType"] != mcpapp.MIMEType || !strings.Contains(res["text"].(string), "data-mcp-result") {
		t.Errorf("resource: %v", res["mimeType"])
	}
	if _, err := a.Resource(context.Background(), "ui://other"); err == nil {
		t.Error("unknown resource served")
	}
}

func TestCall(t *testing.T) {
	ctx := context.Background()
	a := New(NewStore())

	r := a.Call(ctx, "list_orders", map[string]any{}, nil)
	h := html(t, r)
	if strings.Count(h, `<tr id="order-`) != pageSize || !strings.Contains(h, `data-mcp-tool="list_orders"`) || !strings.Contains(h, `id="orders"`) {
		t.Errorf("list_orders HTML:\n%s", h)
	}
	if strings.Contains(h, "hx-") || strings.Contains(h, "<script") {
		t.Errorf("htmx attributes or scripts in the fragment:\n%s", h)
	}
	if txt := r.Content[0].Text; !strings.Contains(txt, "Orders 1-5 of 12 (page 1 of 3)") || !strings.Contains(txt, "A-1001 Becker GmbH") || strings.Contains(txt, "<") {
		t.Errorf("the model's text: %q", txt)
	}

	// The list's state comes in as arguments, as the controls in the view send them.
	rowsOf := func(args map[string]any) (ids []string, text string) {
		t.Helper()
		r := a.Call(ctx, "list_orders", args, nil)
		h := html(t, r)
		for _, part := range strings.Split(h, `<tr id="order-`)[1:] {
			ids = append(ids, part[:strings.Index(part, `"`)])
		}
		return ids, r.Content[0].Text
	}
	if ids, _ := rowsOf(map[string]any{"query": "Lindenhof"}); strings.Join(ids, " ") != "A-1003" {
		t.Errorf("search: %v", ids)
	}
	if ids, _ := rowsOf(map[string]any{"sort": "-amount"}); strings.Join(ids, " ") != "A-1008 A-1005 A-1009 A-1001 A-1006" {
		t.Errorf("sort -amount: %v", ids)
	}
	if ids, txt := rowsOf(map[string]any{"page": float64(3)}); strings.Join(ids, " ") != "A-1011 A-1012" || !strings.Contains(txt, "Orders 11-12 of 12 (page 3 of 3)") {
		t.Errorf("page 3: %v %q", ids, txt)
	}
	if ids, _ := rowsOf(map[string]any{"page": "2", "size": "10", "sort": "customer"}); len(ids) != 2 {
		t.Errorf("size 10 page 2: %v", ids)
	}
	if ids, _ := rowsOf(map[string]any{"status": "overdue"}); strings.Join(ids, " ") != "A-1001 A-1002" {
		t.Errorf("status filter: %v", ids)
	}
	// A state round trip: the links of the page carry the state they were rendered from.
	h = html(t, a.Call(ctx, "list_orders", map[string]any{"query": "e", "sort": "-customer", "page": float64(2), "status": "open"}, nil))
	for _, want := range []string{`data-mcp-args="{&#34;page&#34;:3,&#34;query&#34;:&#34;e&#34;,&#34;sort&#34;:&#34;-customer&#34;,&#34;status&#34;:&#34;open&#34;}"`,
		`{&#34;query&#34;:&#34;e&#34;,&#34;sort&#34;:&#34;customer&#34;,&#34;status&#34;:&#34;open&#34;}`} {
		if !strings.Contains(h, want) {
			t.Errorf("state not carried; missing %s", want)
		}
	}

	// A row's button and the bulk bar answer with the list, in the state they were pressed in.
	h = html(t, a.Call(ctx, "complete_order", map[string]any{"id": "A-1001"}, nil))
	if !strings.Contains(h, `<tr id="order-A-1001"`) || !strings.Contains(h, ">done<") {
		t.Errorf("complete_order HTML:\n%s", h)
	}
	if !strings.Contains(a.Call(ctx, "list_orders", nil, nil).Content[0].Text, "2400 EUR, due 2026-11-10, done") {
		t.Error("completed order not kept")
	}
	bulk := a.Call(ctx, "bulk_orders", map[string]any{"action": "done", "id": []any{"A-1002", "A-1003"}, "sort": "-due"}, nil)
	if txt := bulk.Content[0].Text; !strings.Contains(txt, "Marked as done: 2") || !strings.Contains(txt, "A-1012") {
		t.Errorf("bulk_orders: %q", txt)
	}
	if txt := a.Call(ctx, "bulk_orders", map[string]any{"action": "reopen", "id": "A-1002"}, nil).Content[0].Text; !strings.Contains(txt, "Reopened: 1") {
		t.Errorf("a single id is a string: %q", txt)
	}
	del := a.Call(ctx, "bulk_orders", map[string]any{"action": "delete", "id": []any{"A-1012"}}, nil)
	if txt := del.Content[0].Text; !strings.Contains(txt, "Deleted: 1") || !strings.Contains(txt, "of 11") {
		t.Errorf("delete: %q", txt)
	}
	if h := html(t, a.Call(ctx, "list_orders", nil, nil)); !strings.Contains(h, `data-kit-confirm="Delete the selected orders?"`) {
		t.Error("the delete action has no question")
	}
	for _, args := range []map[string]any{{"action": "done"}, {"id": "A-1001"}, {"action": "drop", "id": "A-1001"}} {
		if r := a.Call(ctx, "bulk_orders", args, nil); !r.IsError {
			t.Errorf("bulk_orders %v: want an error", args)
		}
	}

	for _, c := range []struct {
		name string
		args map[string]any
	}{{"complete_order", map[string]any{"id": "A-9"}}, {"drop_tables", nil}} {
		if r := a.Call(ctx, c.name, c.args, nil); !r.IsError {
			t.Errorf("%s: want an error, got %+v", c.name, r)
		}
	}
}

func TestHost(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	res, err := http.Get(srv.URL + Home)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("host page: %v %v", err, res.Status)
	}
	res.Body.Close()

	res, err = http.Post(srv.URL+Home+"/call", "application/json", strings.NewReader(`{"name":"complete_order","arguments":{"id":"A-1002"}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var r Result
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html(t, r), "order-A-1002") || !strings.Contains(html(t, r), `id="orders"`) {
		t.Errorf("call: %+v", r)
	}

	res, err = http.Get(srv.URL + Home + "/resource?uri=ui://nope")
	if err != nil || res.StatusCode != http.StatusNotFound {
		t.Errorf("unknown resource: %v %v", err, res.Status)
	}
}

func TestDemoTableOffersContextAndFullscreen(t *testing.T) {
	res, err := New(NewStore()).Resource(context.Background(), ResourceURI)
	if err != nil {
		t.Fatal(err)
	}
	// The demo needs no browser feature, so it asks for none.
	if _, ok := res["_meta"].(map[string]any)["ui"].(map[string]any)["permissions"]; ok {
		t.Error("the demo declares permissions it does not use")
	}
	h := html(t, New(NewStore()).Call(context.Background(), "list_orders", nil, nil))
	if !strings.Contains(h, `data-mcp-context="The user is looking at the order list: A-1001, A-1002`) || !strings.Contains(h, `data-mcp-display="fullscreen"`) {
		t.Errorf("table lacks the model context or the fullscreen button:\n%s", h)
	}
}
