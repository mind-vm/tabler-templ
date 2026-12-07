// Package meta sets the page metadata in <head> in layers: the app's middleware sets defaults, a layout
// or a handler adds its own, a page overrides single fields, and Tags renders the merged result once.
//
//	handler = meta.Middleware(meta.Page{Description: "Invoices for freelancers", OpenGraph: meta.OpenGraph{SiteName: "Acme"}})(handler)
//
//	// in a handler, before rendering:
//	r = r.WithContext(meta.With(r.Context(), meta.Page{Title: "Pricing", Description: "Plans and prices"}))
//
// Merging, per field: an unset (zero) field inherits, a later layer wins over an earlier one. Two things
// cannot be expressed by a zero value and have explicit switches: Page.NoDescription and OpenGraph.NoImages
// drop the inherited value. Robots flags only ever add (NoIndex in any layer stays).
package meta

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// Page is the metadata of one page. The zero value sets nothing.
type Page struct {
	// Title is the document title. Without a Title, Tags renders no <title> (the layout may have its own).
	Title string
	// TitleTemplate formats the merged Title, e.g. "%s · Acme". Set it in a layout or the middleware and
	// pages only set Title. A page that must not be decorated (the home page) sets TitleTemplate "%s".
	TitleTemplate string
	Description   string
	// NoDescription drops an inherited Description (and the Open Graph description that follows it). A
	// Description in a later layer sets one again.
	NoDescription bool
	// Canonical is the absolute URL of the page's preferred address.
	Canonical  string
	Robots     Robots
	OpenGraph  OpenGraph
	Twitter    Twitter
	ThemeColor string // e.g. "#206bc4"
	// Extra holds any other tags. Extra of all layers is rendered, in layer order.
	Extra []Tag
}

// Robots restricts search engines. Once a layer sets a flag, later layers cannot clear it.
type Robots struct {
	NoIndex  bool
	NoFollow bool
}

// OpenGraph is the Open Graph protocol (og:*). Title, Description and URL default to the page's.
type OpenGraph struct {
	Type        string // "website", "article", ...
	SiteName    string
	URL         string // default Page.Canonical
	Title       string
	Description string
	Locale      string // e.g. "en_US"
	// Images replaces the inherited list as a whole when it is not empty.
	Images []Image
	// NoImages drops inherited Images. Images in the same or a later layer set them again.
	NoImages bool
}

// Image is an og:image.
type Image struct {
	URL           string
	Width, Height int // 0 = not given
	Alt           string
}

// Twitter is the X/Twitter card (twitter:*). Without its own values, X falls back to the Open Graph tags.
type Twitter struct {
	Card    string // "summary", "summary_large_image"
	Site    string // "@handle"
	Creator string
}

// Tag is one extra <meta>: Name or Property (Property wins), and Content.
type Tag struct {
	Name     string
	Property string
	Content  string
}

// Merge returns p with the set fields of over applied on top.
func (p Page) Merge(over Page) Page {
	set := func(dst *string, v string) {
		if v != "" {
			*dst = v
		}
	}
	set(&p.Title, over.Title)
	set(&p.TitleTemplate, over.TitleTemplate)
	set(&p.Canonical, over.Canonical)
	set(&p.ThemeColor, over.ThemeColor)
	if over.NoDescription {
		p.Description, p.OpenGraph.Description = "", ""
	}
	set(&p.Description, over.Description)
	p.Robots.NoIndex = p.Robots.NoIndex || over.Robots.NoIndex
	p.Robots.NoFollow = p.Robots.NoFollow || over.Robots.NoFollow

	o, n := &p.OpenGraph, over.OpenGraph
	set(&o.Type, n.Type)
	set(&o.SiteName, n.SiteName)
	set(&o.URL, n.URL)
	set(&o.Title, n.Title)
	set(&o.Description, n.Description)
	set(&o.Locale, n.Locale)
	if n.NoImages {
		o.Images = nil
	}
	if len(n.Images) > 0 {
		o.Images = n.Images
	}
	o.NoImages = false

	set(&p.Twitter.Card, over.Twitter.Card)
	set(&p.Twitter.Site, over.Twitter.Site)
	set(&p.Twitter.Creator, over.Twitter.Creator)

	if len(over.Extra) > 0 {
		p.Extra = append(append([]Tag(nil), p.Extra...), over.Extra...)
	}
	p.NoDescription = false
	return p
}

// FullTitle is Title formatted with TitleTemplate; empty without a Title.
func (p Page) FullTitle() string {
	if p.Title == "" {
		return ""
	}
	if strings.Contains(p.TitleTemplate, "%s") {
		return fmt.Sprintf(p.TitleTemplate, p.Title)
	}
	return p.Title
}

type ctxKey struct{}

// With returns a context with page added as a layer above the ones already in ctx.
func With(ctx context.Context, page Page) context.Context {
	layers, _ := ctx.Value(ctxKey{}).([]Page)
	return context.WithValue(ctx, ctxKey{}, append(layers[:len(layers):len(layers)], page))
}

// From returns the layers of ctx merged, the first added being the lowest.
func From(ctx context.Context) Page {
	var p Page
	layers, _ := ctx.Value(ctxKey{}).([]Page)
	for _, l := range layers {
		p = p.Merge(l)
	}
	return p
}

// Middleware adds defaults as the lowest layer of every request.
func Middleware(defaults Page) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(With(r.Context(), defaults)))
		})
	}
}

// HasTitle reports whether the metadata in ctx has a title, i.e. whether Tags renders a <title>. The
// shell templates use it to render their own Title only when meta has none.
func HasTitle(ctx context.Context) bool { return From(ctx).Title != "" }

func robots(r Robots) string {
	var v []string
	if r.NoIndex {
		v = append(v, "noindex")
	}
	if r.NoFollow {
		v = append(v, "nofollow")
	}
	return strings.Join(v, ", ")
}

func itoa(n int) string { return fmt.Sprint(n) }
