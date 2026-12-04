package listpage_test

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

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
