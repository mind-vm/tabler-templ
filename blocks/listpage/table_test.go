package listpage_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/table"
)

var tcols = []listpage.Column{
	{Key: "name", Label: "Name", Sort: true},
	{Key: "city", Label: "City", Hide: "md"},
	{Key: "amount", Label: "Amount", Sort: true, DescFirst: true, Num: true, Class: "w-1"},
	{Label: "Actions", HideLabel: true},
}

type tableItem struct{ name, city, amount string }

func tableRows(items []tableItem) []listpage.Row {
	return listpage.Rows(items, func(i tableItem) listpage.Row {
		return listpage.Row{Class: "r", Cells: []templ.Component{templ.Raw(i.name), templ.Raw(i.city), templ.Raw(i.amount), templ.Raw("<a>edit</a>")}}
	})
}

func renderTable(t *testing.T, ctx context.Context, target string, items []tableItem) string {
	t.Helper()
	l := newList(target, listpage.Config{Columns: tcols, PageSizes: []int{10, 25}, PageSize: 25})
	var sb strings.Builder
	p := listpage.TableProps{Props: table.Props{Mobile: "md"}, Caption: "Customers", Rows: tableRows(items)}
	require.NoError(t, listpage.Table(l, p).Render(ctx, &sb))
	return sb.String()
}

var sample = []tableItem{{"Ada", "Berlin", "1.5"}, {"Bo", "Bonn", "20"}}

func TestTableHeaderSortLinksAndAriaSort(t *testing.T) {
	h := renderTable(t, t.Context(), "/x?sort=-amount&theme=dark&q=a&page=3", sample)

	// aria-sort only on the sorted column.
	assert.Equal(t, 1, strings.Count(h, "aria-sort="))
	assert.Contains(t, h, `aria-sort="descending"`)
	assert.Contains(t, h, `<th aria-sort="descending" class="text-end kit-num w-1">`)
	assert.Contains(t, h, `<span class="visually-hidden">, sorted descending</span>`)
	assert.NotContains(t, h, "sorted ascending")

	// Links: the sorted column flips (page back to 1), another starts with its first direction; search and
	// foreign parameters stay.
	assert.Contains(t, h, `href="/x?q=a&amp;sort=amount&amp;theme=dark"`)
	assert.Contains(t, h, `href="/x?q=a&amp;sort=name&amp;theme=dark"`)
	assert.Contains(t, h, `class="table-sort justify-content-end desc"`)

	// Not sortable: plain text, and a hidden label for the action column.
	assert.Contains(t, h, `<th class="d-none d-md-table-cell">City</th>`)
	assert.Contains(t, h, `<span class="visually-hidden">Actions</span>`)
}

func TestTableAscendingAndDefaultSort(t *testing.T) {
	h := renderTable(t, t.Context(), "/x?sort=name", sample)
	assert.Contains(t, h, `aria-sort="ascending"`)
	assert.Contains(t, h, `class="table-sort asc"`)
	assert.Contains(t, h, ", sorted ascending")

	h = renderTable(t, t.Context(), "/x", sample)
	assert.NotContains(t, h, "aria-sort")
}

func TestTableCellsCaptionAndLayout(t *testing.T) {
	h := renderTable(t, t.Context(), "/x", sample)
	assert.Contains(t, h, `<caption class="visually-hidden">Customers</caption>`)
	assert.Contains(t, h, "table-mobile-md")
	assert.Contains(t, h, `<td data-label="Name">Ada</td>`)
	assert.Contains(t, h, `<td class="d-none d-md-table-cell" data-label="City">Berlin</td>`)
	assert.Contains(t, h, `<td class="text-end kit-num w-1 kit-num-md" data-label="Amount">1.5</td>`)
	assert.Contains(t, h, `<td><a>edit</a></td>`, "an action column with a hidden label has no data-label")
	assert.Contains(t, h, ".kit-num{font-variant-numeric:tabular-nums}")

	l := newList("/x", listpage.Config{Columns: tcols})
	var sb strings.Builder
	require.NoError(t, listpage.Table(l, listpage.TableProps{Caption: "C", ShowCaption: true}).Render(t.Context(), &sb))
	assert.Contains(t, sb.String(), "<caption>C</caption>")
}

func TestTableEmpty(t *testing.T) {
	h := renderTable(t, t.Context(), "/x", nil)
	assert.Contains(t, h, `<td colspan="4" class="text-secondary">No entries.`)
	assert.NotContains(t, h, "Reset")

	h = renderTable(t, t.Context(), "/x?q=zzz&sort=name&theme=dark", nil)
	assert.Contains(t, h, "No results.")
	assert.Contains(t, h, `<a href="/x?sort=name&amp;theme=dark">Reset</a>`)

	var sb strings.Builder
	l := newList("/x", listpage.Config{Columns: tcols})
	require.NoError(t, listpage.Table(l, listpage.TableProps{Empty: templ.Raw("<tr><td>custom</td></tr>")}).Render(t.Context(), &sb))
	assert.Contains(t, sb.String(), "<tr><td>custom</td></tr>")
	assert.NotContains(t, sb.String(), "No entries")
}

func TestTableMissingCellsRenderEmpty(t *testing.T) {
	l := newList("/x", listpage.Config{Columns: tcols})
	var sb strings.Builder
	rows := []listpage.Row{{Cells: []templ.Component{templ.Raw("only")}}}
	require.NoError(t, listpage.Table(l, listpage.TableProps{Rows: rows}).Render(t.Context(), &sb))
	assert.Equal(t, 4, strings.Count(sb.String(), "<td"))
}

func TestPhoneSortSelectAndFooter(t *testing.T) {
	l := newList("/x?sort=-amount&size=10", listpage.Config{Columns: tcols, PageSizes: []int{10, 25}, PageSize: 25})
	listpage.Paginate(l, make([]int, 40), nil)
	var sb strings.Builder
	require.NoError(t, listpage.Card(l).Render(t.Context(), &sb))
	h := sb.String()
	assert.Contains(t, h, `<select name="sort" class="form-select d-md-none" aria-label="Sort by" data-kit-list-submit>`)
	assert.Contains(t, h, `<option value="name">Name, sorted ascending</option>`)
	assert.Contains(t, h, `<option value="-amount" selected>Amount, sorted descending</option>`, "DescFirst lists descending first")
	assert.Less(t, strings.Index(h, `value="-amount"`), strings.Index(h, `value="amount"`))
	assert.Contains(t, h, "data-kit-list-submit]", "the submit script is there for the select")
	assert.Contains(t, h, `aria-live="polite"`)
	assert.Contains(t, h, `<label for="list-size">Rows per page</label>`)
	assert.Contains(t, h, `<select id="list-size" name="size" class="form-select form-select-sm" data-kit-list-submit><option value="10" selected>10</option><option value="25">25</option></select>`)
	assert.Contains(t, h, `<noscript><button type="submit"`, "a button for visitors without JavaScript")
}

func TestPageSizeFormKeepsState(t *testing.T) {
	l := newList("/x?q=ada&status=open&sort=-amount&size=10&page=2&theme=dark", listpage.Config{Columns: tcols, PageSizes: []int{10, 25}, PageSize: 25})
	listpage.Paginate(l, make([]int, 40), nil)
	var sb strings.Builder
	require.NoError(t, listpage.Footer(l).Render(t.Context(), &sb))
	h := sb.String()
	for _, want := range []string{`name="q" value="ada"`, `name="status" value="open"`, `name="sort" value="-amount"`, `name="theme" value="dark"`} {
		assert.Contains(t, h, `<input type="hidden" `+want+`>`)
	}
	assert.NotContains(t, h, `<input type="hidden" name="size"`, "the select sends the size")
	assert.NotContains(t, h, `<input type="hidden" name="page"`, "a new size starts on page 1")
}

func TestPageSizeFormBoostedWithHTMX(t *testing.T) {
	l := newList("/x", listpage.Config{Columns: tcols, PageSizes: []int{10, 25}, PageSize: 25, HTMX: true})
	listpage.Paginate(l, make([]int, 40), nil)
	var sb strings.Builder
	require.NoError(t, listpage.Footer(l).Render(t.Context(), &sb))
	h := sb.String()
	i := strings.Index(h, `class="kit-list-sizes`)
	require.GreaterOrEqual(t, i, 0)
	form := h[i : i+strings.Index(h[i:], ">")]
	assert.Contains(t, form, `hx-boost="true"`)
	assert.Contains(t, form, `hx-target="#list"`)
	assert.NotContains(t, h, "<script", "with htmx the script is hoisted before the card")
}

func TestStickyTable(t *testing.T) {
	render := func(p listpage.TableProps) string {
		l := newList("/x", listpage.Config{Columns: tcols})
		var sb strings.Builder
		require.NoError(t, listpage.Table(l, p).Render(t.Context(), &sb))
		return sb.String()
	}
	assert.NotContains(t, render(listpage.TableProps{}), `class="table-responsive`, "opt-in")
	h := render(listpage.TableProps{Sticky: true})
	assert.Contains(t, h, `<div class="table-responsive kit-list-sticky" tabindex="0">`)
	h = render(listpage.TableProps{Sticky: true, StickyHeight: "lg", Props: table.Props{Mobile: "md", Wrapper: "mt-2"}})
	assert.Contains(t, h, `class="table-responsive mt-2 kit-list-sticky-from-md kit-list-h-lg"`, "the box starts where the cards end")
	assert.Contains(t, h, "<thead")
}

func TestGermanTable(t *testing.T) {
	ctx := kit.WithMessages(t.Context(), kit.German)
	h := renderTable(t, ctx, "/x?sort=name&q=zzz", nil)
	assert.Contains(t, h, "aufsteigend sortiert")
	assert.Contains(t, h, "Keine Treffer.")
	assert.Contains(t, h, "Zurücksetzen")

	l := newList("/x?sort=-amount", listpage.Config{Columns: tcols, PageSizes: []int{10, 25}, PageSize: 25})
	listpage.Paginate(l, make([]int, 40), nil)
	var sb strings.Builder
	require.NoError(t, listpage.Card(l).Render(ctx, &sb))
	assert.Contains(t, sb.String(), `aria-label="Sortieren nach"`)
	assert.Contains(t, sb.String(), "Amount, absteigend sortiert")
	assert.Contains(t, sb.String(), "Zeilen pro Seite")
	assert.NotContains(t, sb.String(), "Rows per page")

	h = renderTable(t, ctx, "/x", nil)
	assert.Contains(t, h, "Keine Einträge.")
}
