package layout_test

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/blocks/layout"
)

func TestPageBodyAttributes(t *testing.T) {
	h := render(t, layout.Page(layout.PageProps{Title: "T", BodyClass: "theme-x",
		BodyAttributes: templ.Attributes{"hx-ext": "sse", "sse-connect": "/events", "hx-headers": `{"X-CSRF":"t"}`}}))
	assert.Contains(t, h, `<body class="theme-x" hx-ext="sse" hx-headers="{&#34;X-CSRF&#34;:&#34;t&#34;}" sse-connect="/events">`)

	// A passed class wins over BodyClass: one class attribute only.
	h = render(t, layout.Page(layout.PageProps{Title: "T", BodyClass: "theme-x", BodyAttributes: templ.Attributes{"class": "mine"}}))
	assert.Contains(t, h, `<body class="mine">`)

	// Without either, a bare body.
	assert.Contains(t, render(t, layout.Page(layout.PageProps{Title: "T"})), `<body>`)
}
