package listpage

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Column describes one column of a list. Only Key, Sort and DescFirst decide anything in the URL state;
// the other fields are for the table that renders the headers (a later step) and are declared here so
// that a list is described once.
type Column struct {
	Key       string // sort key in the URL and the name of the column; never SQL
	Label     string // header text, also data-label in card mode
	Sort      bool   // sortable
	DescFirst bool   // the first click sorts descending (dates, amounts)
	Num       bool   // right-aligned, tabular digits (GS-52)
	Class     string // on th and td, e.g. "w-1"; widths as classes, there are no style attributes under CSP
	Hide      string // hidden below this breakpoint, e.g. "md"
	HideLabel bool   // header visually hidden (action column)
}

func (l *List) column(key string) (Column, bool) {
	for _, c := range l.Columns {
		if c.Key == key && c.Sort {
			return c, true
		}
	}
	return Column{}, false
}

// parseSort splits "-key" into key and direction. A key that is not a sortable column is dropped, the
// way an unknown filter value counts as "all": a stale or made-up link shows the default order, not an
// error.
func (l *List) parseSort(v string) (key string, desc bool) {
	key = v
	if strings.HasPrefix(v, "-") {
		key, desc = v[1:], true
	}
	if _, ok := l.column(key); !ok {
		return "", false
	}
	return key, desc
}

func formatSort(key string, desc bool) string {
	if key != "" && desc {
		return "-" + key
	}
	return key
}

// readState reads sort and size from the URL and remembers the parameters the list does not own, so
// that links and the search form can carry them along.
func (l *List) readState(q url.Values) {
	l.defSize = l.PageSize
	l.Sort, l.Desc = l.parseSort(q.Get(l.SortParam))
	if l.Sort == "" {
		l.Sort, l.Desc = l.parseSort(l.DefaultSort)
	}
	l.Size = l.defSize
	if n, err := strconv.Atoi(q.Get(l.SizeParam)); err == nil && n > 0 && slices.Contains(l.PageSizes, n) {
		l.Size = n
	}
	// Window and SetTotal page by PageSize.
	l.PageSize = l.Size
	owned := map[string]bool{l.QueryParam: true, l.PageParam: true, l.SortParam: true, l.SizeParam: true}
	for _, f := range l.Filters {
		owned[f.Name] = true
	}
	l.Keep = url.Values{}
	for k, vs := range q {
		if !owned[k] {
			l.Keep[k] = slices.Clone(vs)
		}
	}
}

func (l *List) defaultSortValue() string {
	k, d := l.parseSort(l.DefaultSort)
	return formatSort(k, d)
}

// href builds a URL of the list from its state. Parameters the list does not own (Keep) are carried
// along, the way layout.ThemeHref keeps them, so that e.g. an app's ?tab= or ?theme= survives sorting
// and paging. The default sort and the default size are left out of the URL.
func (l *List) href(page int, sort string, size int, withSearch bool) string {
	v := url.Values{}
	for k, vs := range l.Keep {
		v[k] = slices.Clone(vs)
	}
	if withSearch {
		if l.Query != "" {
			v.Set(l.QueryParam, l.Query)
		}
		for _, f := range l.Filters {
			if f.Value != "" {
				v.Set(f.Name, f.Value)
			}
		}
	}
	if sort != "" && sort != l.defaultSortValue() {
		v.Set(l.SortParam, sort)
	}
	if size != l.defSize {
		v.Set(l.SizeParam, strconv.Itoa(size))
	}
	if page > 1 {
		v.Set(l.PageParam, strconv.Itoa(page))
	}
	if len(v) == 0 {
		return l.Path
	}
	return l.Path + "?" + v.Encode()
}

// Link leads to a page and keeps search, filters, sort, page size and every other query parameter of
// the request. (Before sorting existed it rebuilt the query from search and filters only, which dropped
// parameters such as ?theme= or an app's ?tab=.)
func (l *List) Link(page int) string {
	return l.href(page, formatSort(l.Sort, l.Desc), l.Size, true)
}

// SortLink is the link of a sortable column's header: the sorted column flips its direction, another
// column starts with its first direction (descending for DescFirst), and the page goes back to 1. A key
// that is no sortable column gives the current first page.
func (l *List) SortLink(key string) string {
	c, ok := l.column(key)
	if !ok {
		return l.href(1, formatSort(l.Sort, l.Desc), l.Size, true)
	}
	desc := c.DescFirst
	if l.Sort == key {
		desc = !l.Desc
	}
	return l.href(1, formatSort(key, desc), l.Size, true)
}

// SizeLink leads to the first page with n rows per page. A size that is not in PageSizes gives the
// current first page, like an invalid ?size= does.
func (l *List) SizeLink(n int) string {
	if n != l.defSize && !slices.Contains(l.PageSizes, n) {
		n = l.Size
	}
	return l.href(1, formatSort(l.Sort, l.Desc), n, true)
}

// ResetLink drops search, filters and page, and keeps the sort, the page size and the other parameters:
// resetting the narrowing should not undo how the visitor ordered the list.
func (l *List) ResetLink() string {
	return l.href(1, formatSort(l.Sort, l.Desc), l.Size, false)
}

// hidden are the state parameters the search form must repeat, because a GET form replaces the whole
// query string with its own fields: sort and size unless they are the defaults, and the kept
// parameters. The page is left out on purpose: a new search starts on page 1.
func (l *List) hidden() [][2]string {
	var out [][2]string
	if s := formatSort(l.Sort, l.Desc); s != "" && s != l.defaultSortValue() {
		out = append(out, [2]string{l.SortParam, s})
	}
	if l.Size != l.defSize {
		out = append(out, [2]string{l.SizeParam, strconv.Itoa(l.Size)})
	}
	keys := make([]string, 0, len(l.Keep))
	for k := range l.Keep {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		for _, v := range l.Keep[k] {
			out = append(out, [2]string{k, v})
		}
	}
	return out
}

// Order is the sort the list shows: the key of a sortable column and the direction, "" for no order.
func (l *List) Order() (key string, desc bool) { return l.Sort, l.Desc }

// SortValue is the sort as the ?sort= value says it: "name" or "-name", "" for none. It is only ever a
// sortable column's key (or the DefaultSort's), so it is safe to pass as a query argument that a static
// query compares with its own list of keys (sqlc: ORDER BY CASE WHEN @sort::text = 'name' THEN name END).
func (l *List) SortValue() string { return formatSort(l.Sort, l.Desc) }

// OrderSQL is the ORDER BY expression (without the words ORDER BY) for the current sort, e.g.
// "c.name DESC, c.id". The SQL comes only from allow, the app's own map from sort key to column
// expression; the URL contributes nothing but a key to look up in it, and a key that is not in the map
// sorts nothing (GS-51). tiebreak is more expressions written by the app (e.g. the id), added last so
// that pages are stable. Without a sort the result is the tie-break alone, "" if there is none; the app
// then writes its own default ORDER BY.
func (l *List) OrderSQL(allow map[string]string, tiebreak ...string) string {
	return OrderSQL(l.Sort, l.Desc, allow, tiebreak...)
}

// OrderSQL is List.OrderSQL without a List, for a store that is handed the sort key and the direction
// (see List.Order) and keeps the allow-list itself: "expr ASC|DESC, tiebreak...", where expr comes only
// from allow; a key that is not in it, or "", sorts nothing.
func OrderSQL(sort string, desc bool, allow map[string]string, tiebreak ...string) string {
	var parts []string
	if expr, ok := allow[sort]; ok && sort != "" {
		dir := " ASC"
		if desc {
			dir = " DESC"
		}
		parts = append(parts, expr+dir)
	}
	parts = append(parts, tiebreak...)
	return strings.Join(parts, ", ")
}

// sortListed reports whether the current sort is one of the sort select's options.
func (l *List) sortListed(opts []sortOption) bool {
	v := formatSort(l.Sort, l.Desc)
	return slices.ContainsFunc(opts, func(o sortOption) bool { return o.Value == v })
}

// SortRows returns the rows in the order of the list's sort, for lists the app holds in memory (call it
// before Paginate). cmp maps a sort key to a comparison of two rows; a key without one leaves the rows
// as they are. The sort is stable, so rows that compare equal keep their order, and the input slice is
// not changed.
func SortRows[T any](l *List, rows []T, cmp map[string]func(a, b T) int) []T {
	f, ok := cmp[l.Sort]
	if !ok || l.Sort == "" {
		return rows
	}
	out := slices.Clone(rows)
	if l.Desc {
		slices.SortStableFunc(out, func(a, b T) int { return f(b, a) })
	} else {
		slices.SortStableFunc(out, f)
	}
	return out
}

// sizes are the page sizes a visitor can pick: PageSizes plus the default size, in order.
func (l *List) sizes() []int {
	out := slices.Clone(l.PageSizes)
	if !slices.Contains(out, l.defSize) {
		out = append(out, l.defSize)
	}
	slices.Sort(out)
	return out
}

// sizeID is the id of the page-size select, so that its label can point at it.
func (l *List) sizeID() string { return l.ID + "-size" }

// sizeHidden are the parameters the page-size form repeats: search, filters, sort and the other
// parameters. Size comes from the select and the page is left out, so a new size starts on page 1.
func (l *List) sizeHidden() [][2]string {
	var out [][2]string
	if l.Query != "" {
		out = append(out, [2]string{l.QueryParam, l.Query})
	}
	for _, f := range l.Filters {
		if f.Value != "" {
			out = append(out, [2]string{f.Name, f.Value})
		}
	}
	for _, h := range l.hidden() {
		if h[0] != l.SizeParam {
			out = append(out, h)
		}
	}
	return out
}
