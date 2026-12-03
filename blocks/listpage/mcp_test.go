package listpage_test

import (
	"encoding/json"
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/table"
)

func mcpConfig() listpage.Config {
	return listpage.Config{Columns: cols, MCPTool: "list_things", ID: "things", PageSizes: []int{10, 25}, PageSize: 10, DefaultSort: "name"}
}

func mcpList(args map[string]any) *listpage.List {
	return listpage.NewFromArgs(args, mcpConfig(), statusFilter)
}

func renderMCP(t *testing.T, l *listpage.List) string {
	t.Helper()
	listpage.Paginate(l, make([]int, 45), nil)
	var sb strings.Builder
	require.NoError(t, listpage.Card(l).Render(templ.WithChildren(t.Context(), listpage.Table(l, listpage.TableProps{})), &sb))
	return sb.String()
}

func TestNewFromArgs(t *testing.T) {
	l := mcpList(map[string]any{"q": " ada ", "status": "done", "sort": "-due", "page": float64(2), "size": "25", "customer": "7"})
	assert.Equal(t, "ada", l.Query)
	assert.Equal(t, "done", l.Value("status"))
	key, desc := l.Order()
	assert.Equal(t, "due", key)
	assert.True(t, desc)
	assert.Equal(t, 25, l.Size)
	assert.Equal(t, 2, l.Page)
	assert.Equal(t, []string{"7"}, l.Keep["customer"], "other arguments are kept")

	// Made-up values count as the defaults, like a stale link.
	l = mcpList(map[string]any{"status": "bogus", "sort": "drop;", "size": float64(999), "page": "x"})
	assert.Equal(t, "", l.Value("status"))
	key, _ = l.Order()
	assert.Equal(t, "name", key, "the default sort")
	assert.Equal(t, 10, l.Size)
	assert.Equal(t, 0, l.Page)
}

// What a link or form of the card sends is what NewFromArgs reads back: the state survives the round trip.
func TestStateRoundTrip(t *testing.T) {
	l := mcpList(map[string]any{"q": "ada", "status": "open", "sort": "-due", "size": float64(25), "customer": "7"})
	listpage.Paginate(l, make([]int, 100), nil)
	assert.Equal(t, map[string]any{"q": "ada", "status": "open", "sort": "-due", "size": 25, "customer": "7"}, l.Args())

	h := renderMCP(t, l)
	args := tools(t, h)
	// Every call is the list's tool, and its arguments rebuild the state it was rendered from.
	for _, a := range args {
		back := mcpList(a)
		if _, ok := a["q"]; ok { // the search form and Reset leave search and filters to the fields
			assert.Equal(t, "ada", back.Query, "%v", a)
			assert.Equal(t, "open", back.Value("status"), "%v", a)
		}
		assert.Equal(t, []string{"7"}, back.Keep["customer"], "%v", a)
	}
	// A sort link starts on page 1 and flips the direction of the sorted column; a page link keeps the sort.
	assert.Contains(t, args, map[string]any{"q": "ada", "status": "open", "sort": "due", "size": float64(25), "customer": "7"})
	assert.Contains(t, args, map[string]any{"q": "ada", "status": "open", "sort": "-due", "size": float64(25), "customer": "7", "page": float64(2)})
	// Reset drops search, filters and page, and keeps sort, size and the rest.
	assert.Contains(t, args, map[string]any{"sort": "-due", "size": float64(25), "customer": "7"})
	// Default sort and default size are left out.
	l = mcpList(map[string]any{})
	assert.Empty(t, l.Args())
}

var argsAttr = regexp.MustCompile(`data-mcp-args="([^"]*)"`)

// tools returns the arguments of every element of h that calls a tool (an element without data-mcp-args
// calls it with none).
func tools(t *testing.T, h string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, tag := range regexp.MustCompile(`<[a-z]+ [^>]*data-mcp-tool="list_things"[^>]*>`).FindAllString(h, -1) {
		args := map[string]any{}
		if m := argsAttr.FindStringSubmatch(tag); m != nil {
			require.NoError(t, json.Unmarshal([]byte(html.UnescapeString(m[1])), &args))
		}
		out = append(out, args)
	}
	return out
}

func TestMCPAttributes(t *testing.T) {
	l := mcpList(map[string]any{"q": "ada", "sort": "-due"})
	h := renderMCP(t, l)
	// The card has the id the swap targets, and every control calls the tool and replaces the card.
	assert.Contains(t, h, `id="things"`)
	assert.Contains(t, h, `data-mcp-tool="list_things"`)
	assert.Contains(t, h, `data-mcp-target="#things"`)
	assert.Contains(t, h, `data-mcp-swap="outer"`)
	for _, form := range regexp.MustCompile(`<form [^>]*>`).FindAllString(h, -1) {
		assert.Contains(t, form, `data-mcp-tool="list_things"`, form)
	}
	assert.Equal(t, 0, strings.Count(h, "hx-"), "no htmx in MCP mode")
	assert.NotContains(t, h, "<script", "the scripts are Scripts, once, in the resource")
	assert.NotContains(t, h, `type="hidden"`, "the state is in the arguments, not in hidden fields")
	assert.NotContains(t, h, `href="/`, "no links to the app's own server")
	assert.NotContains(t, h, `href="?`)
	assert.Contains(t, h, `aria-sort="descending"`)

	// HTMX is ignored in MCP mode.
	c := mcpConfig()
	c.HTMX, c.Live, c.Lazy = true, true, true
	l = listpage.NewFromArgs(nil, c)
	listpage.Paginate(l, make([]int, 45), nil)
	var sb strings.Builder
	require.NoError(t, listpage.Card(l).Render(t.Context(), &sb))
	assert.NotContains(t, sb.String(), "hx-")
	assert.NotContains(t, sb.String(), "data-kit-list ")
}

// Without MCPTool nothing of it shows: the web page has no data-mcp-* and nothing changes for it.
func TestNoMCPAttributesOnTheWeb(t *testing.T) {
	for _, target := range []string{"/x", "/x?q=a&sort=-name&size=10&page=2&status=open"} {
		l := newList(target, listpage.Config{Columns: tcols, PageSizes: []int{10, 25}, PageSize: 25})
		listpage.Paginate(l, make([]int, 60), nil)
		var sb strings.Builder
		require.NoError(t, listpage.Card(l).Render(t.Context(), &sb))
		assert.NotContains(t, sb.String(), "data-mcp")
		assert.Contains(t, sb.String(), `href="/x?`)
	}
	assert.Nil(t, newList("/x", listpage.Config{}).Act("t", nil), "Act is for MCP mode")
}

func TestBulkBarMCP(t *testing.T) {
	l := mcpList(map[string]any{"sort": "-due", "status": "open"})
	listpage.Paginate(l, make([]int, 45), nil)
	var sb strings.Builder
	bar := listpage.BulkBar(l, listpage.BulkProps{ID: "bulk", Tool: "bulk_things"})
	require.NoError(t, bar.Render(templ.WithChildren(t.Context(), templ.Raw(`<button type="submit" name="action" value="done">Done</button>`)), &sb))
	h := sb.String()
	assert.Contains(t, h, `data-mcp-tool="bulk_things"`)
	assert.Contains(t, h, `data-mcp-target="#things"`)
	assert.Contains(t, h, `{&#34;sort&#34;:&#34;-due&#34;,&#34;status&#34;:&#34;open&#34;}`, "the bulk call carries the state")
	assert.NotContains(t, h, `name="return"`, "no return address in MCP mode")
	assert.NotContains(t, h, "<script")
	assert.Contains(t, h, `data-confirm-yes="Yes"`, "the words of the inline confirmation")
	assert.Contains(t, h, `data-confirm-cancel="Cancel"`)

	// The confirmation is a script and attributes of MCP mode only: the web bar has neither.
	web := newList("/x", listpage.Config{Columns: tcols})
	var wb strings.Builder
	require.NoError(t, listpage.BulkBar(web, listpage.BulkProps{ID: "bulk", Action: "/b"}).Render(t.Context(), &wb))
	assert.NotContains(t, wb.String(), "data-confirm-yes")
	var sc strings.Builder
	require.NoError(t, listpage.Scripts().Render(t.Context(), &sc))
	for _, want := range []string{"data-kit-mcp-yes", "data-kit-confirm", "Escape", "data-kit-mcp-ok"} {
		assert.Contains(t, sc.String(), want)
	}

	// A danger action keeps its question as data-kit-confirm, which the script asks before the call.
	var ab strings.Builder
	require.NoError(t, listpage.BulkAction(listpage.BulkActionProps{Value: "delete", Label: "Delete", Danger: true, Confirm: "Sure?"}).Render(t.Context(), &ab))
	assert.Contains(t, ab.String(), `data-kit-confirm="Sure?"`)

	// Rows tick into the form the call collects its ids from.
	var tb strings.Builder
	rows := []listpage.Row{{ID: "7", Label: "Ada", Cells: nil}}
	require.NoError(t, listpage.Table(l, listpage.TableProps{Props: table.Props{Card: true}, BulkForm: "bulk", Rows: rows}).Render(t.Context(), &tb))
	assert.Contains(t, tb.String(), `name="id" value="7" form="bulk"`)

	assert.Equal(t, []string{"7", "9"}, listpage.SelectedArgs(map[string]any{"id": []any{"7", "", "9", "7"}}))
	assert.Equal(t, []string{"7"}, listpage.SelectedArgs(map[string]any{"id": "7"}))
	assert.Nil(t, listpage.SelectedArgs(map[string]any{}))
}

func TestRowAct(t *testing.T) {
	l := mcpList(map[string]any{"q": "ada", "page": float64(2)})
	listpage.Paginate(l, make([]int, 45), nil)
	a := l.Act("done_thing", map[string]any{"id": "7"})
	assert.Equal(t, "done_thing", a["data-mcp-tool"])
	assert.Equal(t, "#things", a["data-mcp-target"])
	assert.JSONEq(t, `{"id":"7","q":"ada","page":2}`, a["data-mcp-args"].(string))
}

func TestSchema(t *testing.T) {
	s := listpage.Schema(listpage.Config{QueryParam: "query"}, statusFilter)
	props := s["properties"].(map[string]any)
	for _, k := range []string{"query", "status", "sort", "size", "page"} {
		assert.Contains(t, props, k)
	}
	assert.Equal(t, "object", s["type"])
}
