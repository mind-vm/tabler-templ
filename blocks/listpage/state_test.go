package listpage_test

import (
	"context"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
)

var cols = []listpage.Column{
	{Key: "name", Label: "Name", Sort: true},
	{Key: "due", Label: "Due", Sort: true, DescFirst: true},
	{Key: "note", Label: "Note"}, // not sortable
}

var statusFilter = listpage.Filter{Name: "status", Label: "All", Options: []listpage.Option{{Value: "open", Label: "Open"}, {Value: "done", Label: "Done"}}}

func newList(target string, c listpage.Config) *listpage.List {
	if c.Columns == nil {
		c.Columns = cols
	}
	return listpage.New(httptest.NewRequest("GET", target, nil), c, statusFilter)
}

// follow reads a link the way the browser would send it back.
func follow(c listpage.Config, href string) *listpage.List { return newList(href, c) }

func TestSortParsing(t *testing.T) {
	for _, tc := range []struct {
		target string
		cfg    listpage.Config
		key    string
		desc   bool
	}{
		{"/x", listpage.Config{}, "", false},
		{"/x?sort=name", listpage.Config{}, "name", false},
		{"/x?sort=-name", listpage.Config{}, "name", true},
		{"/x?sort=note", listpage.Config{}, "", false},      // not sortable
		{"/x?sort=-secret", listpage.Config{}, "", false},   // unknown
		{"/x?sort=name;drop", listpage.Config{}, "", false}, // never SQL
		{"/x", listpage.Config{DefaultSort: "-due"}, "due", true},
		{"/x?sort=name", listpage.Config{DefaultSort: "-due"}, "name", false},
		{"/x?sort=bogus", listpage.Config{DefaultSort: "-due"}, "due", true},
		{"/x", listpage.Config{DefaultSort: "bogus"}, "", false},
		{"/x?order=-name", listpage.Config{SortParam: "order"}, "name", true},
	} {
		l := newList(tc.target, tc.cfg)
		key, desc := l.Order()
		assert.Equal(t, tc.key, key, tc.target)
		assert.Equal(t, tc.desc, desc, tc.target)
	}
}

func TestSortLinkRoundTrip(t *testing.T) {
	cfg := listpage.Config{}
	l := newList("/x", cfg)
	assert.Equal(t, "/x?sort=name", l.SortLink("name"), "first click, ascending")
	assert.Equal(t, "/x?sort=-due", l.SortLink("due"), "DescFirst starts descending")
	assert.Equal(t, "/x", l.SortLink("note"), "not sortable: unchanged")
	assert.Equal(t, "/x", l.SortLink("nope"))

	l = follow(cfg, l.SortLink("name"))
	assert.Equal(t, "name", l.Sort)
	assert.False(t, l.Desc)
	assert.Equal(t, "/x?sort=-name", l.SortLink("name"), "same column flips")
	assert.Equal(t, "/x?sort=-due", l.SortLink("due"), "another column starts with its own first direction")

	l = follow(cfg, l.SortLink("name"))
	assert.True(t, l.Desc)
	assert.Equal(t, "/x?sort=name", l.SortLink("name"), "and back")

	l = follow(cfg, "/x?sort=-due")
	assert.Equal(t, "/x?sort=due", l.SortLink("due"))
	assert.Equal(t, "/x?sort=name", l.SortLink("name"))
}

func TestDefaultSortIsLeftOut(t *testing.T) {
	cfg := listpage.Config{DefaultSort: "-due"}
	l := newList("/x", cfg)
	assert.Equal(t, "/x?sort=due", l.SortLink("due"), "the default is descending, a click flips it")
	assert.Equal(t, "/x?sort=name", l.SortLink("name"))
	assert.Equal(t, "/x?page=2", l.Link(2), "default sort not in links")

	l = follow(cfg, "/x?sort=due")
	assert.Equal(t, "/x", l.SortLink("due"), "flipping back to the default drops the parameter")
	assert.Equal(t, "/x?page=2&sort=due", l.Link(2))
}

func TestLinksKeepForeignParameters(t *testing.T) {
	cfg := listpage.Config{DefaultSort: "name", PageSizes: []int{10, 25, 50}, PageSize: 25}
	l := newList("/x?theme=dark&tab=b&tab=c&q=abc&status=open&page=3&sort=-due&size=50", cfg)
	assert.Equal(t, url.Values{"theme": {"dark"}, "tab": {"b", "c"}}, l.Keep)

	assert.Equal(t, "/x?q=abc&size=50&sort=-due&status=open&tab=b&tab=c&theme=dark", decoded(l.Link(1)))
	assert.Equal(t, "/x?page=2&q=abc&size=50&sort=-due&status=open&tab=b&tab=c&theme=dark", decoded(l.Link(2)))

	// Sorting resets the page and keeps search, filter, size and the others.
	got := follow(cfg, l.SortLink("name"))
	assert.Equal(t, 0, got.Page)
	assert.Equal(t, "name", got.Sort)
	assert.Equal(t, "abc", got.Query)
	assert.Equal(t, "open", got.Value("status"))
	assert.Equal(t, 50, got.Size)
	assert.Equal(t, l.Keep, got.Keep)

	// Size resets the page and keeps the sort.
	got = follow(cfg, l.SizeLink(10))
	assert.Equal(t, 0, got.Page)
	assert.Equal(t, 10, got.Size)
	assert.Equal(t, "due", got.Sort)
	assert.True(t, got.Desc)
	assert.Equal(t, "abc", got.Query)
	assert.Equal(t, l.Keep, got.Keep)

	// Reset drops search, filters and page; sort, size and the others stay.
	got = follow(cfg, l.ResetLink())
	assert.Equal(t, "", got.Query)
	assert.Equal(t, "", got.Value("status"))
	assert.Equal(t, 0, got.Page)
	assert.Equal(t, "due", got.Sort)
	assert.Equal(t, 50, got.Size)
	assert.Equal(t, l.Keep, got.Keep)
}

func decoded(href string) string {
	u, err := url.Parse(href)
	if err != nil {
		return href
	}
	return u.Path + "?" + u.RawQuery
}

func TestLinkWithoutStateIsThePath(t *testing.T) {
	l := newList("/x", listpage.Config{})
	assert.Equal(t, "/x", l.Link(1))
	assert.Equal(t, "/x", l.ResetLink())
	assert.Equal(t, "/x?page=2", l.Link(2))
}

func TestSizes(t *testing.T) {
	cfg := listpage.Config{PageSize: 25, PageSizes: []int{10, 25, 100}}
	for target, want := range map[string]int{
		"/x":             25,
		"/x?size=100":    100,
		"/x?size=10":     10,
		"/x?size=7":      25, // not offered
		"/x?size=-5":     25,
		"/x?size=abc":    25,
		"/x?size=999999": 25,
	} {
		l := newList(target, cfg)
		assert.Equal(t, want, l.Size, target)
		_, limit := l.Window()
		assert.Equal(t, want, limit, "Window pages by the chosen size: "+target)
	}

	// Without PageSizes the size is fixed.
	l := newList("/x?size=10", listpage.Config{PageSize: 25})
	assert.Equal(t, 25, l.Size)

	l = newList("/x", cfg)
	assert.Equal(t, "/x?size=100", l.SizeLink(100))
	assert.Equal(t, "/x", l.SizeLink(25), "the default size is left out")
	assert.Equal(t, "/x", l.SizeLink(7), "an unknown size changes nothing")
	l = newList("/x?size=100&page=4", cfg)
	assert.Equal(t, "/x", l.SizeLink(25))
	assert.Equal(t, "/x?size=100", l.SizeLink(7))
	assert.Equal(t, "/x?page=4&size=100", l.Link(4))
}

func TestOrderSQLOnlyFromTheAllowList(t *testing.T) {
	allow := map[string]string{"name": "c.name", "due": "c.due_at"}

	l := newList("/x?sort=-due", listpage.Config{})
	assert.Equal(t, "c.due_at DESC, c.id", l.OrderSQL(allow, "c.id"))
	l = newList("/x?sort=name", listpage.Config{})
	assert.Equal(t, "c.name ASC, c.id", l.OrderSQL(allow, "c.id"))
	assert.Equal(t, "c.name ASC", l.OrderSQL(allow))

	// A key the app did not list sorts nothing, even if it is a column.
	assert.Equal(t, "c.id", l.OrderSQL(map[string]string{"due": "c.due_at"}, "c.id"))
	assert.Equal(t, "", l.OrderSQL(nil))

	// Whatever the URL says never shows up in the SQL.
	for _, bad := range []string{"name;drop table x", "-name--", "c.name", "1", "-(select 1)", "%27", "note"} {
		l = newList("/x?sort="+url.QueryEscape(bad), listpage.Config{})
		got := l.OrderSQL(allow, "c.id")
		assert.Equal(t, "c.id", got, bad)
		assert.NotContains(t, got, "drop")
	}

	// The default sort applies when the URL has none.
	l = newList("/x", listpage.Config{DefaultSort: "-due"})
	assert.Equal(t, "c.due_at DESC, c.id", l.OrderSQL(allow, "c.id"))
}

func TestSortValue(t *testing.T) {
	cols := []listpage.Column{{Key: "name", Sort: true}, {Key: "note"}}
	assert.Equal(t, "name", newList("/x?sort=name", listpage.Config{Columns: cols}).SortValue())
	assert.Equal(t, "-name", newList("/x?sort=-name", listpage.Config{Columns: cols}).SortValue())
	assert.Equal(t, "-name", newList("/x", listpage.Config{Columns: cols, DefaultSort: "-name"}).SortValue())
	// Not a sortable column: dropped, like for OrderSQL.
	assert.Equal(t, "", newList("/x?sort=note", listpage.Config{Columns: cols}).SortValue())
	assert.Equal(t, "", newList("/x?sort=1;drop", listpage.Config{Columns: cols}).SortValue())
}

type item struct {
	name string
	due  int
	seq  int
}

func TestSortRows(t *testing.T) {
	rows := []item{{"b", 2, 1}, {"a", 2, 2}, {"c", 1, 3}, {"a", 3, 4}}
	cmp := map[string]func(a, b item) int{
		"name": func(a, b item) int { return strings.Compare(a.name, b.name) },
		"due":  func(a, b item) int { return a.due - b.due },
	}
	seqs := func(rs []item) []int {
		var out []int
		for _, r := range rs {
			out = append(out, r.seq)
		}
		return out
	}

	l := newList("/x?sort=name", listpage.Config{})
	assert.Equal(t, []int{2, 4, 1, 3}, seqs(listpage.SortRows(l, rows, cmp)), "stable: the two a's keep their order")
	l = newList("/x?sort=-name", listpage.Config{})
	assert.Equal(t, []int{3, 1, 2, 4}, seqs(listpage.SortRows(l, rows, cmp)), "descending is stable too")
	l = newList("/x?sort=-due", listpage.Config{})
	assert.Equal(t, []int{4, 1, 2, 3}, seqs(listpage.SortRows(l, rows, cmp)))

	assert.Equal(t, []int{1, 2, 3, 4}, seqs(rows), "the input is not changed")

	l = newList("/x", listpage.Config{})
	assert.Equal(t, []int{1, 2, 3, 4}, seqs(listpage.SortRows(l, rows, cmp)), "no sort")
	l = newList("/x?sort=note", listpage.Config{})
	assert.Equal(t, []int{1, 2, 3, 4}, seqs(listpage.SortRows(l, rows, cmp)), "no comparison for the key")

	// Together with Paginate.
	l = newList("/x?sort=due&size=2&page=1", listpage.Config{PageSize: 2, PageSizes: []int{2}})
	got := listpage.Paginate(l, listpage.SortRows(l, rows, cmp), nil)
	assert.Equal(t, []int{3, 1}, seqs(got))
}

func TestSearchFormKeepsTheState(t *testing.T) {
	cfg := listpage.Config{DefaultSort: "name", PageSizes: []int{10, 25}, PageSize: 25}
	l := newList("/x?sort=-due&size=10&theme=dark&q=a&page=2", cfg)
	var sb strings.Builder
	require.NoError(t, listpage.Search(l).Render(context.Background(), &sb))
	h := sb.String()
	assert.NotContains(t, h, `<input type="hidden" name="sort"`, "the phones' sort select carries the sort")
	assert.Contains(t, h, `<option value="-due" selected>`)
	assert.Contains(t, h, `<input type="hidden" name="size" value="10">`)
	assert.Contains(t, h, `<input type="hidden" name="theme" value="dark">`)
	assert.NotContains(t, h, `name="page"`, "a new search starts on page 1")
	assert.Contains(t, h, `href="/x?size=10&amp;sort=-due&amp;theme=dark"`, "Reset keeps sort, size and the rest")

	// Defaults are not repeated.
	l = newList("/x?q=a", cfg)
	sb.Reset()
	require.NoError(t, listpage.Search(l).Render(context.Background(), &sb))
	assert.NotContains(t, sb.String(), `type="hidden"`)

	// Without sortable columns there is no select, and the sort stays a hidden field.
	l = newList("/x?q=a", listpage.Config{Columns: []listpage.Column{{Key: "name", Label: "Name"}}})
	sb.Reset()
	require.NoError(t, listpage.Search(l).Render(context.Background(), &sb))
	assert.NotContains(t, sb.String(), "<select name=\"sort\"")

	var _ templ.Component = listpage.Search(l)
}
