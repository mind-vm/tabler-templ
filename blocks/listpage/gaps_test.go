package listpage_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
)

func renderTo(t *testing.T, c templ.Component) string {
	t.Helper()
	var sb strings.Builder
	require.NoError(t, c.Render(context.Background(), &sb))
	return sb.String()
}

// The package-level OrderSQL is the List method without the List: same allow-list rule, same result.
func TestOrderSQLWithoutList(t *testing.T) {
	allow := map[string]string{"name": "c.name", "due": "c.due_at"}
	assert.Equal(t, "c.due_at DESC, c.id", listpage.OrderSQL("due", true, allow, "c.id"))
	assert.Equal(t, "c.name ASC", listpage.OrderSQL("name", false, allow))
	// Not in the allow-list (or empty): nothing sorts, whatever the text looks like.
	assert.Equal(t, "c.id", listpage.OrderSQL("name;drop table x", false, allow, "c.id"))
	assert.Equal(t, "c.id", listpage.OrderSQL("", true, allow, "c.id"))
	assert.Equal(t, "", listpage.OrderSQL("note", false, allow))

	l := newList("/x?sort=-due", listpage.Config{})
	key, desc := l.Order()
	assert.Equal(t, l.OrderSQL(allow, "c.id"), listpage.OrderSQL(key, desc, allow, "c.id"))
}

func TestSwapAttrs(t *testing.T) {
	l := newList("/x?q=a", listpage.Config{HTMX: true, ID: "orders"})
	a := l.SwapAttrs()
	assert.Equal(t, "#orders", a["hx-target"])
	assert.Equal(t, "#orders", a["hx-select"])
	assert.Equal(t, "outerHTML", a["hx-swap"])
	assert.Equal(t, "true", a["hx-push-url"])
	// The same attributes the built-in controls carry: the search form has them too.
	h := renderTo(t, listpage.Search(l))
	assert.Regexp(t, `<form[^>]*role="search"[^>]*hx-target="#orders"`, h)

	// Without htmx the control stays a plain link.
	assert.Empty(t, newList("/x?q=a", listpage.Config{}).SwapAttrs())
}

func TestCardWithoutSearch(t *testing.T) {
	card := func(l *listpage.List) string {
		ctx := templ.WithChildren(context.Background(), templ.Raw(`<table data-body></table>`))
		var sb strings.Builder
		require.NoError(t, listpage.Card(l).Render(ctx, &sb))
		return sb.String()
	}
	l := newList("/x?q=zz", listpage.Config{HTMX: true})
	assert.Contains(t, card(l), `role="search"`)

	l = newList("/x?q=zz", listpage.Config{HTMX: true, NoSearch: true, PageSize: 10})
	l.SetTotal(30)
	without := card(l)
	assert.NotContains(t, without, `role="search"`)
	assert.NotContains(t, without, `type="search"`)
	assert.NotContains(t, without, `<select name="sort"`)
	assert.Contains(t, without, "data-body", "the children still render")
	assert.Contains(t, without, "kit-list-footer", "the footer still renders")
	assert.Contains(t, without, `id="list"`, "the card is still the htmx region")
}

// With no sort in force the phones' select must not make a search pick its first option.
func TestSearchFormKeepsNoSort(t *testing.T) {
	l := newList("/x?q=a", listpage.Config{})
	h := renderTo(t, listpage.Search(l))
	assert.Regexp(t, `<option value="" selected[^>]*disabled`, h, "a disabled placeholder is the selected option")

	// With a sort, the sort's option is the selected one and there is no placeholder.
	l = newList("/x?q=a&sort=-due", listpage.Config{})
	h = renderTo(t, listpage.Search(l))
	assert.Contains(t, h, `<option value="-due" selected>`)
	assert.NotContains(t, h, `<option value="" selected`)
}
