package listpage

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strconv"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/mcpapp"
)

// MCP mode (Config.MCPTool): the list inside an MCP App view. There is no URL and no request to the app's
// own server, so the state of the list travels as the arguments of a tool call instead of the query
// string, with the names the query string would have: the search under QueryParam ("q"), every filter
// under its Name, "sort" ("name", "-due"), "size" and "page"; values of the defaults are left out.
// The tool reads them back with NewFromArgs, answers with the card, and the bridge swaps it in:
//
//	l := listpage.NewFromArgs(args, cfg, statusFilter)
//	rows := listpage.Paginate(l, listpage.SortRows(l, orders, cmp), keep)
//	html, _ := mcpapp.Render(ctx, listpage.Card(l) { … })
//	// → CallToolResult{_meta: mcpapp.ResultMeta(html)}
//
// The scripts of a swapped card do not run in the view: put Scripts in the resource's page, once. A
// question before a bulk action (BulkActionProps.Confirm) cannot be asked with window.confirm, the
// host's sandbox has no dialogs; in MCP mode Scripts asks inline instead: the first click turns the
// bulk bar into the question with Yes and Cancel, and only Yes calls the tool.

func (l *List) mcp() bool { return l.MCPTool != "" }

// NewFromArgs reads the state of the list from the arguments of a tool call, the way New reads it from the
// request's query: unknown filter values count as "all", an unknown sort as the default order. Strings
// and JSON numbers are both read, so a model's {"page": 2} and a form's {"page": "2"} work. Arguments
// the list does not own are kept (Keep, as strings) and carried along by every call the list makes.
func NewFromArgs(args map[string]any, c Config, filters ...Filter) *List {
	q := url.Values{}
	for k, v := range args {
		switch v := v.(type) {
		case string:
			q.Set(k, v)
		case float64:
			q.Set(k, strconv.FormatFloat(v, 'f', -1, 64))
		case int:
			q.Set(k, strconv.Itoa(v))
		case json.Number:
			q.Set(k, v.String())
		case []any:
			for _, x := range v {
				if s, ok := x.(string); ok {
					q.Add(k, s)
				}
			}
		case []string:
			q[k] = slices.Clone(v)
		}
	}
	return newList("", q, c, filters)
}

// SelectedArgs returns the ids of the rows ticked in the bulk form, from the arguments of the tool the
// form calls (Selected for MCP mode): in order, without duplicates and blanks. One ticked row arrives
// as a string, several as a list.
func SelectedArgs(args map[string]any) []string {
	var raw []string
	switch v := args[SelectParam].(type) {
	case string:
		raw = []string{v}
	case []any:
		for _, x := range v {
			if s, ok := x.(string); ok {
				raw = append(raw, s)
			}
		}
	case []string:
		raw = v
	}
	var ids []string
	for _, id := range raw {
		if id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// Schema is the input schema of the tool that serves the list: search, filters, sort, page and page size
// under the names NewFromArgs reads (page and size are integers or digit strings, as a form sends them).
// Add the tool's own properties to its "properties".
func Schema(c Config, filters ...Filter) map[string]any {
	l := newList("", url.Values{}, c, filters)
	str, num := map[string]any{"type": "string"}, map[string]any{"type": []string{"integer", "string"}}
	props := map[string]any{l.QueryParam: str, l.SortParam: str, l.SizeParam: num, l.PageParam: num}
	for _, f := range filters {
		props[f.Name] = str
	}
	return map[string]any{"type": "object", "properties": props}
}

// mcpArgs is the state of a link or form of the list as tool arguments; the same rules as href.
func (l *List) mcpArgs(page int, sort string, size int, withSearch bool) map[string]any {
	a := map[string]any{}
	for k, vs := range l.Keep {
		if len(vs) == 1 {
			a[k] = vs[0]
		} else {
			a[k] = slices.Clone(vs)
		}
	}
	if withSearch {
		if l.Query != "" {
			a[l.QueryParam] = l.Query
		}
		for _, f := range l.Filters {
			if f.Value != "" {
				a[f.Name] = f.Value
			}
		}
	}
	if sort != "" && sort != l.defaultSortValue() {
		a[l.SortParam] = sort
	}
	if size != l.defSize {
		a[l.SizeParam] = size
	}
	if page > 1 {
		a[l.PageParam] = page
	}
	return a
}

// act makes an element call the list's tool with args and swap the card.
func (l *List) act(args map[string]any) templ.Attributes {
	return mcpapp.Tool(l.MCPTool, args, mcpapp.Target("#"+l.ID, true))
}

// pageAct is the page link's attributes: nil without MCP mode, like the others below.
func (l *List) pageAct(page int) templ.Attributes {
	if !l.mcp() {
		return nil
	}
	return l.act(l.mcpArgs(page, formatSort(l.Sort, l.Desc), l.Size, true))
}

func (l *List) sortAct(key string) templ.Attributes {
	if !l.mcp() {
		return nil
	}
	desc := false
	if c, ok := l.column(key); ok {
		desc = c.DescFirst
		if l.Sort == key {
			desc = !l.Desc
		}
	}
	return l.act(l.mcpArgs(1, formatSort(key, desc), l.Size, true))
}

// resetAct is the Reset link, and the search form's: its fields (search, filters, the phones' sort
// select) add themselves.
func (l *List) resetAct() templ.Attributes {
	if !l.mcp() {
		return nil
	}
	return l.act(l.mcpArgs(1, formatSort(l.Sort, l.Desc), l.Size, false))
}

// sizeAct is the page-size form: the select adds the size.
func (l *List) sizeAct() templ.Attributes {
	if !l.mcp() {
		return nil
	}
	return l.act(l.mcpArgs(1, formatSort(l.Sort, l.Desc), l.defSize, true))
}

// bulkAct is the bulk form: the ticked rows and the pressed button add themselves.
func (l *List) bulkAct(tool string) templ.Attributes {
	if tool == "" {
		return nil
	}
	return l.Act(tool, nil)
}

// Args is the current state of the list as tool arguments (search, filters, sort, page, page size and
// the other arguments), for a call that wants the same list back. Defaults are left out.
func (l *List) Args() map[string]any {
	return l.mcpArgs(l.Page, formatSort(l.Sort, l.Desc), l.Size, true)
}

// Act makes a button in a row (or anywhere in the card) call tool in MCP mode, with the list's state
// (Args) and extra as arguments; the tool answers with the card again, which replaces the card. Without
// MCP mode it returns nil.
//
//	<button { l.Act("complete_order", map[string]any{"id": o.ID})... }>Done</button>
func (l *List) Act(tool string, extra map[string]any) templ.Attributes {
	if !l.mcp() {
		return nil
	}
	args := l.Args()
	for k, v := range extra {
		args[k] = v
	}
	return mcpapp.Tool(tool, args, mcpapp.Target("#"+l.ID, true))
}

// bulkTexts are the words of the inline confirmation of a bulk action (Scripts), on the bar in MCP mode.
func (l *List) bulkTexts(ctx context.Context) templ.Attributes {
	if !l.mcp() {
		return nil
	}
	m := kit.T(ctx)
	return templ.Attributes{"data-confirm-yes": m.Yes, "data-confirm-cancel": m.Cancel}
}

// link is the href of a link: where it leads on the web, nowhere in MCP mode (the attributes act).
func (l *List) link(s string) string {
	if l.mcp() {
		return "#"
	}
	return s
}

func (l *List) pageHref(page int) string { return l.link(l.Link(page)) }

func (l *List) sortHref(key string) string { return l.link(l.SortLink(key)) }

func (l *List) resetHref() string { return l.link(l.ResetLink()) }
