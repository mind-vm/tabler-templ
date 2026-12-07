package meta_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"

	"github.com/mind-vm/tabler-templ/meta"
)

func TestMergeInheritsAndOverrides(t *testing.T) {
	ctx := meta.With(context.Background(), meta.Page{
		Description: "site", Canonical: "https://a.example/",
		OpenGraph: meta.OpenGraph{SiteName: "Acme", Type: "website"},
		Twitter:   meta.Twitter{Card: "summary"},
	})
	ctx = meta.With(ctx, meta.Page{Description: "page", OpenGraph: meta.OpenGraph{Type: "article"}})
	p := meta.From(ctx)
	assert.Equal(t, "page", p.Description, "later layer wins")
	assert.Equal(t, "article", p.OpenGraph.Type)
	assert.Equal(t, "Acme", p.OpenGraph.SiteName, "unset field inherits")
	assert.Equal(t, "https://a.example/", p.Canonical)
	assert.Equal(t, "summary", p.Twitter.Card)
}

func TestLayersDoNotLeakIntoSiblings(t *testing.T) {
	base := meta.With(context.Background(), meta.Page{Title: "base"})
	a := meta.With(base, meta.Page{Title: "a"})
	b := meta.With(base, meta.Page{Description: "b"})
	assert.Equal(t, "a", meta.From(a).Title)
	assert.Equal(t, "base", meta.From(b).Title)
	assert.Empty(t, meta.From(a).Description)
}

func TestRemoveDescriptionAndImages(t *testing.T) {
	base := meta.With(context.Background(), meta.Page{
		Description: "site",
		OpenGraph:   meta.OpenGraph{Images: []meta.Image{{URL: "https://a.example/og.png"}}},
	})
	p := meta.From(meta.With(base, meta.Page{NoDescription: true, OpenGraph: meta.OpenGraph{NoImages: true}}))
	assert.Empty(t, p.Description)
	assert.Empty(t, p.OpenGraph.Images)

	// a later layer can set them again
	p = meta.From(meta.With(meta.With(base, meta.Page{NoDescription: true}), meta.Page{Description: "again"}))
	assert.Equal(t, "again", p.Description)
}

func TestImagesReplacedAsWhole(t *testing.T) {
	base := meta.With(context.Background(), meta.Page{OpenGraph: meta.OpenGraph{Images: []meta.Image{{URL: "1"}, {URL: "2"}}}})
	p := meta.From(meta.With(base, meta.Page{OpenGraph: meta.OpenGraph{Images: []meta.Image{{URL: "3"}}}}))
	require.Len(t, p.OpenGraph.Images, 1)
	assert.Equal(t, "3", p.OpenGraph.Images[0].URL)
}

func TestTitleTemplate(t *testing.T) {
	ctx := meta.With(context.Background(), meta.Page{TitleTemplate: "%s · Acme"})
	assert.Empty(t, meta.From(ctx).FullTitle(), "no title, no template output")
	assert.Equal(t, "Pricing · Acme", meta.From(meta.With(ctx, meta.Page{Title: "Pricing"})).FullTitle())
	home := meta.From(meta.With(ctx, meta.Page{Title: "Acme", TitleTemplate: "%s"}))
	assert.Equal(t, "Acme", home.FullTitle(), "a page can opt out of the template")
	assert.Equal(t, "Plain", meta.Page{Title: "Plain"}.FullTitle())
}

func TestExtraAccumulatesWithoutAliasing(t *testing.T) {
	base := meta.With(context.Background(), meta.Page{Extra: make([]meta.Tag, 1, 8)})
	a := meta.With(base, meta.Page{Extra: []meta.Tag{{Name: "a", Content: "1"}}})
	b := meta.With(base, meta.Page{Extra: []meta.Tag{{Name: "b", Content: "2"}}})
	assert.Equal(t, "a", meta.From(a).Extra[1].Name)
	assert.Equal(t, "b", meta.From(b).Extra[1].Name)
}

func TestMiddlewareSetsDefaults(t *testing.T) {
	var got meta.Page
	h := meta.Middleware(meta.Page{Description: "site"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = meta.From(meta.With(r.Context(), meta.Page{Title: "T"}))
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	assert.Equal(t, "site", got.Description)
	assert.Equal(t, "T", got.Title)
}

// render parses the output of Tags and returns <meta>/<link>/<title> by key.
func render(t *testing.T, ctx context.Context) (metas map[string][]string, title []string, raw string) {
	t.Helper()
	var b bytes.Buffer
	require.NoError(t, meta.Tags().Render(ctx, &b))
	raw = b.String()
	doc, err := html.Parse(strings.NewReader("<html><head>" + raw + "</head></html>"))
	require.NoError(t, err)
	metas = map[string][]string{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			attr := map[string]string{}
			for _, a := range n.Attr {
				attr[a.Key] = a.Val
			}
			switch n.Data {
			case "title":
				title = append(title, n.FirstChild.Data)
			case "meta":
				k := attr["name"]
				if k == "" {
					k = attr["property"]
				}
				metas[k] = append(metas[k], attr["content"])
			case "link":
				metas["link:"+attr["rel"]] = append(metas["link:"+attr["rel"]], attr["href"])
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return
}

func TestTagsRender(t *testing.T) {
	ctx := meta.With(context.Background(), meta.Page{
		TitleTemplate: "%s · Acme", Description: "About us", Canonical: "https://a.example/about",
		Robots: meta.Robots{NoIndex: true, NoFollow: true}, ThemeColor: "#206bc4",
		OpenGraph: meta.OpenGraph{SiteName: "Acme", Images: []meta.Image{{URL: "https://a.example/i.png", Width: 1200, Height: 630, Alt: "logo"}}},
		Twitter:   meta.Twitter{Card: "summary_large_image", Site: "@acme"},
		Extra:     []meta.Tag{{Name: "author", Content: "Ada"}, {Property: "article:section", Content: "News"}},
	})
	ctx = meta.With(ctx, meta.Page{Title: "About"})
	m, title, _ := render(t, ctx)
	assert.Equal(t, []string{"About · Acme"}, title)
	assert.Equal(t, []string{"About us"}, m["description"])
	assert.Equal(t, []string{"https://a.example/about"}, m["link:canonical"])
	assert.Equal(t, []string{"noindex, nofollow"}, m["robots"])
	assert.Equal(t, []string{"About · Acme"}, m["og:title"], "og:title defaults to the title")
	assert.Equal(t, []string{"About us"}, m["og:description"], "og:description defaults to the description")
	assert.Equal(t, []string{"https://a.example/about"}, m["og:url"], "og:url defaults to canonical")
	assert.Equal(t, []string{"Acme"}, m["og:site_name"])
	assert.Equal(t, []string{"https://a.example/i.png"}, m["og:image"])
	assert.Equal(t, []string{"1200"}, m["og:image:width"])
	assert.Equal(t, []string{"summary_large_image"}, m["twitter:card"])
	assert.Equal(t, []string{"#206bc4"}, m["theme-color"])
	assert.Equal(t, []string{"Ada"}, m["author"])
	assert.Equal(t, []string{"News"}, m["article:section"])
}

func TestTagsOmitUnsetAndTitle(t *testing.T) {
	m, title, raw := render(t, context.Background())
	assert.Empty(t, title)
	assert.Empty(t, m)
	assert.Empty(t, strings.TrimSpace(raw))
	assert.False(t, meta.HasTitle(context.Background()))

	_, title, _ = render(t, meta.With(context.Background(), meta.Page{Description: "x"}))
	assert.Empty(t, title, "no title without a Title, so the layout's own stays")
}

func TestOpenGraphOverridesDefaults(t *testing.T) {
	m, _, _ := render(t, meta.With(context.Background(), meta.Page{
		Title: "T", Description: "D", OpenGraph: meta.OpenGraph{Title: "Share title", Description: "Share text"},
	}))
	assert.Equal(t, []string{"Share title"}, m["og:title"])
	assert.Equal(t, []string{"Share text"}, m["og:description"])
}

func TestEscaping(t *testing.T) {
	desc := `Say "hi" <script>alert(1)</script> & more`
	ctx := meta.With(context.Background(), meta.Page{Title: `A <b>"x"</b>`, Description: desc})
	m, title, raw := render(t, ctx)
	assert.NotContains(t, raw, "<script>")
	assert.NotContains(t, raw, "<b>")
	assert.Equal(t, []string{desc}, m["description"], "round-trips through the attribute unchanged")
	assert.Equal(t, []string{`A <b>"x"</b>`}, title)
}
