package listpage_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/kit"
)

func bulkRows() []listpage.Row {
	return []listpage.Row{
		{ID: "7", Label: "Ada", Cells: []templ.Component{templ.Raw("Ada"), templ.Raw("Berlin"), templ.Raw("1"), templ.Raw("<form></form>")}},
		{ID: "9", Label: "Bo", Cells: []templ.Component{templ.Raw("Bo"), templ.Raw("Bonn"), templ.Raw("2"), templ.Raw("")}},
		{Cells: []templ.Component{templ.Raw("No ID")}},
	}
}

func TestSelectionColumn(t *testing.T) {
	l := newList("/x", listpage.Config{Columns: tcols})
	var sb strings.Builder
	require.NoError(t, listpage.Table(l, listpage.TableProps{BulkForm: "bulk", Rows: bulkRows()}).Render(t.Context(), &sb))
	h := sb.String()
	// Header: a select-all box, hidden until the script runs, bound to the bulk form.
	assert.Contains(t, h, `<th class="kit-list-select w-1"><input type="checkbox" class="form-check-input m-0 align-middle" form="bulk" data-kit-select-all hidden aria-label="Select all rows on this page">`)
	// Rows: name/value/form and a label for screen readers; a row without an ID has no box.
	assert.Contains(t, h, `name="id" value="7" form="bulk" data-kit-select-row aria-label="Select row: Ada"`)
	assert.Contains(t, h, `value="9"`)
	assert.Equal(t, 2, strings.Count(h, "data-kit-select-row"))
	// A form inside a row stays a plain form: the checkbox is tied to the bulk form by its attribute.
	assert.Contains(t, h, "<form></form>")
	assert.NotContains(t, h, "<form id=")
	// No selection without BulkForm.
	assert.NotContains(t, renderTable(t, t.Context(), "/x", sample), "data-kit-select")
}

func TestSelectionEmptyRowSpansCheckboxColumn(t *testing.T) {
	l := newList("/x", listpage.Config{Columns: tcols})
	var sb strings.Builder
	require.NoError(t, listpage.Table(l, listpage.TableProps{BulkForm: "bulk"}).Render(t.Context(), &sb))
	assert.Contains(t, sb.String(), `colspan="5"`)
}

func TestBulkBar(t *testing.T) {
	l := newList("/x?sort=-amount&page=2&q=a", listpage.Config{Columns: tcols, PageSize: 25})
	listpage.Paginate(l, make([]int, 40), nil) // page 2: 15 rows
	ctx := templ.WithNonce(t.Context(), "n0nce")
	actions := templ.Join(
		listpage.BulkAction(listpage.BulkActionProps{Value: "archive", Label: "Archive"}),
		listpage.BulkAction(listpage.BulkActionProps{Value: "delete", Label: "Delete", Danger: true, Confirm: "Delete \"them\"?"}),
	)
	var sb strings.Builder
	require.NoError(t, listpage.BulkBar(l, listpage.BulkProps{ID: "bulk", Action: "/customers/bulk"}).Render(templ.WithChildren(ctx, actions), &sb))
	h := sb.String()

	assert.Contains(t, h, `<form id="bulk" method="post" action="/customers/bulk" class="kit-list-bulk" data-kit-bulk>`)
	assert.Contains(t, h, `<input type="hidden" name="return" value="/x?page=2&amp;q=a&amp;sort=-amount">`)
	// Count: hidden without JavaScript, one text per number of ticked rows, 0 to the 15 rows of the page.
	assert.Contains(t, h, `data-kit-bulk-count`)
	assert.Contains(t, h, `[&#34;None of 15 selected&#34;,&#34;1 of 15 selected&#34;,&#34;2 of 15 selected&#34;`)
	assert.Contains(t, h, `&#34;15 of 15 selected&#34;]`)
	// Actions are submit buttons with a name and a value; the destructive one asks first.
	assert.Contains(t, h, `name="action" value="archive"`)
	assert.Contains(t, h, `btn btn-outline-danger`)
	assert.Contains(t, h, `data-kit-confirm="Delete &#34;them&#34;?"`)
	assert.Equal(t, 1, strings.Count(h, "data-kit-confirm="), "only the destructive action asks")
	assert.Contains(t, h, `type="reset"`)
	assert.Contains(t, h, "Clear selection")
	assert.Contains(t, h, `<script nonce="n0nce">`)
	assert.NotContains(t, h, "onclick")

	// Rows overrides the count.
	sb.Reset()
	require.NoError(t, listpage.BulkBar(l, listpage.BulkProps{ID: "b", Rows: 3}).Render(ctx, &sb))
	assert.Contains(t, sb.String(), `&#34;3 of 3 selected&#34;]`)
}

func TestBulkScriptOncePerPage(t *testing.T) {
	l := newList("/x", listpage.Config{Columns: tcols})
	ctx := templ.WithNonce(t.Context(), "n")
	var sb strings.Builder
	require.NoError(t, templ.Join(listpage.BulkBar(l, listpage.BulkProps{ID: "a"}), listpage.BulkBar(l, listpage.BulkProps{ID: "b"})).Render(ctx, &sb))
	assert.Equal(t, 1, strings.Count(sb.String(), `addEventListener("reset"`), "one script of ours (plus rowedit.Script for the confirmation)")
}

func TestGermanBulk(t *testing.T) {
	ctx := kit.WithMessages(t.Context(), kit.German)
	l := newList("/x", listpage.Config{Columns: tcols, PageSize: 25})
	listpage.Paginate(l, make([]int, 5), nil)
	var sb strings.Builder
	require.NoError(t, listpage.BulkBar(l, listpage.BulkProps{ID: "bulk"}).Render(ctx, &sb))
	require.NoError(t, listpage.Table(l, listpage.TableProps{BulkForm: "bulk", Rows: bulkRows()}).Render(ctx, &sb))
	h := sb.String()
	assert.Contains(t, h, "Keine von 5 ausgewählt")
	assert.Contains(t, h, "2 von 5 ausgewählt")
	assert.Contains(t, h, "Auswahl aufheben")
	assert.Contains(t, h, `aria-label="Alle Zeilen dieser Seite auswählen"`)
	assert.Contains(t, h, `aria-label="Zeile auswählen: Ada"`)
	for _, en := range []string{" selected", "Clear selection", "Select row", "Select all"} {
		assert.NotContains(t, h, en)
	}
}

func post(vals url.Values) *http.Request {
	r := httptest.NewRequest("POST", "/customers/bulk?id=99", strings.NewReader(vals.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

func TestSelected(t *testing.T) {
	assert.Equal(t, []string{"7", "9", "3"}, listpage.Selected(post(url.Values{"id": {"7", "9", " 7 ", "", "3"}})))
	assert.Empty(t, listpage.Selected(post(url.Values{"x": {"1"}})))
	// The query string selects nothing.
	assert.Empty(t, listpage.Selected(httptest.NewRequest("GET", "/x?id=1", nil)))
}

func TestReturnFollowsLocalPathsOnly(t *testing.T) {
	to := func(ret string) string {
		w := httptest.NewRecorder()
		listpage.Return(w, post(url.Values{"return": {ret}}), "/customers")
		assert.Equal(t, http.StatusSeeOther, w.Code)
		return w.Header().Get("Location")
	}
	assert.Equal(t, "/customers?page=2&sort=-amount", to("/customers?page=2&sort=-amount"))
	assert.Equal(t, "/", to("/"))
	for _, bad := range []string{
		"", "customers", "https://evil.example/x", "http://evil.example", "//evil.example", "//evil.example/x",
		"/\\evil.example", "/\\/evil.example", "/\t/evil.example", "/\n/evil.example", "\\\\evil.example",
		"javascript:alert(1)", "/ok\r\nSet-Cookie: a=b", "https:evil.example", " //evil.example",
	} {
		assert.Equal(t, "/customers", to(bad), "return=%q", bad)
	}
	// The query string cannot set it.
	w := httptest.NewRecorder()
	listpage.Return(w, httptest.NewRequest("POST", "/b?return=/evil", nil), "/customers")
	assert.Equal(t, "/customers", w.Header().Get("Location"))
}

// On phones the table is cards without a header, so the header's select-all is out of reach: the bar holds
// the same box, shown only below the table's breakpoint and, like the header's, hidden until the script runs.
func TestBulkBarSelectAllOnPhones(t *testing.T) {
	l := newList("/x", listpage.Config{Columns: tcols})
	bar := func(ctx context.Context, p listpage.BulkProps) string {
		var sb strings.Builder
		require.NoError(t, listpage.BulkBar(l, p).Render(templ.WithNonce(ctx, "n"), &sb))
		return sb.String()
	}
	h := bar(t.Context(), listpage.BulkProps{ID: "bulk"})
	assert.Contains(t, h, `<label class="form-check m-0 kit-list-bulk-all d-md-none" data-kit-select-all-label hidden>`)
	assert.Contains(t, h, `<input type="checkbox" class="form-check-input" form="bulk" data-kit-select-all>`, "bound to the bulk form like the header's")
	assert.Contains(t, h, `Select all rows on this page</span>`)
	assert.Contains(t, h, `a.parentNode.hidden = false`, "the script reveals the label with the box")
	assert.Contains(t, bar(t.Context(), listpage.BulkProps{ID: "bulk", Mobile: "lg"}), `kit-list-bulk-all d-lg-none`)
	assert.Contains(t, bar(t.Context(), listpage.BulkProps{ID: "bulk", Mobile: "evil"}), `kit-list-bulk-all d-md-none`, "only a known breakpoint")
	assert.Contains(t, bar(kit.WithMessages(t.Context(), kit.German), listpage.BulkProps{ID: "bulk"}), `Alle Zeilen dieser Seite auswählen</span>`)
}
