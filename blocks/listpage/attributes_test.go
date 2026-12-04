package listpage_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
)

func TestCardAttributes(t *testing.T) {
	// Without htmx the attributes land on the card; a passed id is used, as the card has none.
	h := renderCard(t, t.Context(), "/x", listpage.Config{Attributes: templ.Attributes{"hx-trigger": "sse:notes", "id": "mine", "class": "extra"}})
	assert.Contains(t, h, `hx-trigger="sse:notes"`)
	assert.Contains(t, h, `id="mine"`)
	assert.Contains(t, h, `class="card kit-list extra"`)

	// With htmx the card keeps its own attributes, a passed attribute wins, and the id stays Config.ID.
	h = renderCard(t, t.Context(), "/x", listpage.Config{HTMX: true, ID: "notes",
		Attributes: templ.Attributes{"hx-trigger": "sse:notes", "hx-get": "/notes", "id": "other", "data-kit-list": "x"}})
	assert.Contains(t, h, `id="notes"`)
	assert.NotContains(t, h, `id="other"`)
	assert.Contains(t, h, `hx-trigger="sse:notes"`)
	assert.Contains(t, h, `hx-get="/notes"`)
	assert.Contains(t, h, `data-kit-list="x"`)
	assert.Equal(t, 1, countOf(h, `id="notes"`))

	// Lazy: the passed trigger replaces "load".
	h = renderCard(t, t.Context(), "/x", listpage.Config{HTMX: true, Lazy: true, Attributes: templ.Attributes{"hx-trigger": "load, sse:notes"}})
	assert.Contains(t, h, `hx-trigger="load, sse:notes"`)
	assert.NotContains(t, h, `hx-trigger="load"`)
	assert.Contains(t, h, `id="list"`)

	// Nothing passed: as before.
	h = renderCard(t, t.Context(), "/x", listpage.Config{HTMX: true})
	assert.Contains(t, h, `data-kit-list`)
	assert.Contains(t, h, `class="card kit-list"`)
}

func countOf(s, sub string) int {
	n := 0
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			n++
		}
	}
	return n
}

// TestLiveReloadAttributes is the pattern of the README ("Reload a list on a server event"): the handler
// sets Attributes after Paginate, with the list's own URL, so a refresh keeps search, sort and page.
func TestLiveReloadAttributes(t *testing.T) {
	r := httptest.NewRequest("GET", "/notes?q=ada&sort=-name&page=9", nil)
	l := listpage.New(r, listpage.Config{ID: "notes", HTMX: true, PageSize: 2, Columns: tcols})
	listpage.Paginate(l, make([]int, 5), nil) // page 9 becomes the last, 3
	l.Attributes = templ.Attributes{
		"hx-trigger": "sse:notes", "hx-get": l.Link(l.Page), "hx-push-url": "false",
		"hx-target": "#notes", "hx-select": "#notes", "hx-swap": "outerHTML",
	}
	var sb strings.Builder
	require.NoError(t, listpage.Card(l).Render(t.Context(), &sb))
	h := sb.String()
	assert.Contains(t, h, `hx-get="/notes?page=3&amp;q=ada&amp;sort=-name"`)
	assert.Contains(t, h, `hx-trigger="sse:notes"`)
	assert.Equal(t, 1, countOf(h, `id="notes"`))

	// The refresh request is the card asking for itself: Partial is true, so the handler answers the card.
	refresh := httptest.NewRequest("GET", "/notes?page=3&q=ada&sort=-name", nil)
	refresh.Header.Set("HX-Request", "true")
	refresh.Header.Set("HX-Target", "notes")
	assert.True(t, listpage.New(refresh, listpage.Config{ID: "notes", HTMX: true}).Partial(refresh))
}
