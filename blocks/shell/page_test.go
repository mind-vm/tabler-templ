package shell_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"

	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/kit"
)

func render(t *testing.T, p shell.Props) string {
	t.Helper()
	var b strings.Builder
	ctx := kit.WithMessages(context.Background(), kit.German)
	require.NoError(t, shell.Page(p).Render(templ.WithChildren(ctx, templ.Raw("<p>Inhalt</p>")), &b))
	return b.String()
}

func parse(t *testing.T, doc string) *html.Node {
	t.Helper()
	root, err := html.Parse(strings.NewReader(doc))
	require.NoError(t, err)
	return root
}

// find returns the elements with the tag name, in document order.
func find(root *html.Node, tag string) []*html.Node {
	var out []*html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == tag {
			out = append(out, n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	return out
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func within(n, ancestor *html.Node) bool {
	for p := n; p != nil; p = p.Parent {
		if p == ancestor {
			return true
		}
	}
	return false
}

func appProps() shell.Props {
	p := props()
	p.NoPageHeader = true
	p.FullHeight = true
	p.HeaderTitle = templ.Raw(`<span>Mein Chat</span>`)
	p.HeaderActions = templ.Raw(`<a class="btn">Teilen</a>`)
	p.Actions = templ.Raw(`<a class="btn">nicht gezeigt</a>`)
	return p
}

// Both modes: the golden file of the app page, UPDATE_GOLDEN=1 rewrites it (the default page has its own, see
// TestPageGolden).
func TestAppPageGolden(t *testing.T) {
	got := render(t, appProps())
	const file = "testdata/app.golden.html"
	if os.Getenv("UPDATE_GOLDEN") != "" {
		require.NoError(t, os.WriteFile(file, []byte(got), 0o644))
	}
	want, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, string(want), got)
}

// One main landmark that is #kit-content, and exactly one h1 inside it, in every mode.
func TestMainAndOneH1(t *testing.T) {
	cases := map[string]shell.Props{
		"page header":              props(),
		"no page header":           func() shell.Props { p := props(); p.NoPageHeader = true; return p }(),
		"no page header, in title": appProps(),
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			h := render(t, p)
			root := parse(t, h)
			mains := find(root, "main")
			require.Len(t, mains, 1)
			assert.Equal(t, "kit-content", attr(mains[0], "id"))
			assert.Equal(t, "-1", attr(mains[0], "tabindex"))
			assert.Contains(t, h, `href="#kit-content"`, "the skip link")
			h1s := find(root, "h1")
			require.Len(t, h1s, 1)
			assert.Empty(t, find(root, "h2"), "no h2 heading before the app's own")
			if name != "no page header, in title" {
				assert.True(t, within(h1s[0], mains[0]), "the h1 is inside the main landmark")
			}
		})
	}
}

// body is the markup after <body>, without the shell's CSS, which names every class.
func body(h string) string { return h[strings.Index(h, "<body"):] }

func TestPageHeaderMode(t *testing.T) {
	h := body(render(t, props()))
	assert.Contains(t, h, `<h1 class="page-title">Kunden</h1>`)
	assert.Contains(t, h, `class="page-header d-print-none"`)
	assert.NotContains(t, h, "kit-shell-full")
	assert.NotContains(t, h, "kit-shell-header-title")
}

func TestNoPageHeader(t *testing.T) {
	h := body(render(t, appProps()))
	assert.NotContains(t, h, `class="page-header`, "no page header")
	assert.NotContains(t, h, "nicht gezeigt", "the page header's actions are not rendered")
	assert.NotContains(t, h, "visually-hidden", "HeaderTitle is the h1")
	assert.Contains(t, h, `<h1 class="kit-shell-header-title"><span>Mein Chat</span></h1>`)
	assert.Contains(t, h, `class="page-wrapper kit-shell-full"`)
	assert.Less(t, strings.Index(h, "Mein Chat"), strings.Index(h, "Teilen"), "the title before the header actions")
	assert.Less(t, strings.Index(h, `class="breadcrumb`), strings.Index(h, "Mein Chat"), "after the breadcrumbs")
	hdr := h[strings.Index(h, "<header"):strings.Index(h, "</header>")]
	assert.Contains(t, hdr, "Mein Chat", "the title is in the sticky header")
	assert.Contains(t, h, `<main class="kit-shell-main" id="kit-content" tabindex="-1"><div class="page-body">`)

	// Without HeaderTitle the page keeps its h1, visually hidden, inside the content.
	p := props()
	p.NoPageHeader = true
	h = body(render(t, p))
	assert.Contains(t, h, `<h1 class="visually-hidden">Kunden</h1>`)
	assert.NotContains(t, h, "kit-shell-header-title")
	p.Heading = "Eigene Überschrift"
	assert.Contains(t, body(render(t, p)), `<h1 class="visually-hidden">Eigene Überschrift</h1>`)
}

func TestFullHeightOnly(t *testing.T) {
	p := props()
	p.FullHeight = true
	h := body(render(t, p))
	assert.Contains(t, h, `class="page-wrapper kit-shell-full"`)
	assert.Contains(t, h, `<h1 class="page-title">Kunden</h1>`, "FullHeight alone keeps the page header")
}

func TestFullHeightCSSKeepsPageInViewport(t *testing.T) {
	h := render(t, props())
	assert.Contains(t, h, ".kit-shell-full{flex:1 1 0%;min-height:0;max-height:100dvh;overflow:hidden;", "the page-wrapper must not grow past the viewport (#200)")
	assert.Contains(t, h, ".kit-shell-scroll{flex:1 1 auto;min-height:0;overflow:auto}")
}
