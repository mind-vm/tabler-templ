package mcpapp

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/assets"
	"github.com/mind-vm/tabler-templ/chart"
	"github.com/mind-vm/tabler-templ/static"
)

// Budgets for a resource with Tabler's full stylesheet and a small icon subset, measured with Tabler 1.7.5
// (see TestInlineRealBundle's log): the stylesheet is 668 KiB, Tabler's script 148 KiB, the bridge, the kit's
// CSS and the icons the rest (682 KiB, with the script 831 KiB). The budgets leave room for a larger icon subset. The host takes the resource
// once as text of a JSON message and caches it; the budget keeps it from growing unnoticed.
const (
	budgetCSS    = 800 << 10
	budgetScript = 950 << 10
	// Props.Charts adds ECharts 6 (echarts.min.js, 1.07 MiB) and the chart script: 1,106 KiB, 1,969 KiB in all.
	budgetCharts = budgetScript + 1200<<10
)

// fixture is a small bundle in the layout cmd/static writes, with font fallbacks, repeated @font-face
// rules and a filled font.
func fixture() fstest.MapFS {
	face := `@font-face{font-family:"tabler-icons";font-style:normal;font-weight:400;src:url("./fonts/tabler-icons.woff2?v3.51.0") format("woff2"),url("./fonts/tabler-icons.woff?") format("woff"),url("./fonts/tabler-icons.ttf?v3.51.0") format("truetype")}`
	return fstest.MapFS{
		"core/css/tabler.min.css":               {Data: []byte(`/*! Tabler https://tabler.io */.btn{color:red}.x{background:url("data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg'/>")}`)},
		"core/js/tabler.min.js":                 {Data: []byte(`window.tabler=1;"</script>"`)},
		"icons/tabler-icons.min.css":            {Data: []byte(face + face + face + `.ti-check:before{content:"\ea5e"}`)},
		"icons/fonts/tabler-icons.woff2":        {Data: []byte("wOF2-icons")},
		"icons/fonts/tabler-icons-filled.woff2": {Data: []byte("wOF2-filled")},
	}
}

// externalRef finds what a browser would fetch: src, href, @import and url() with an address on the
// network. (A namespace inside a data: URL is no request.)
var externalRef = regexp.MustCompile(`(?i)(?:\b(?:src|href|action|poster)\s*=\s*["']?|@import\s*["']?|url\(\s*["']?)(?:https?:)?//[^\s"')>]+`)

func externalRefs(html string) []string { return externalRef.FindAllString(html, -1) }

func TestInlineDocument(t *testing.T) {
	html := page(t, context.Background(), Props{Title: "x", Bundle: fixture(), Scripts: true})
	if refs := externalRefs(html); len(refs) > 0 {
		t.Errorf("external references: %v", refs)
	}
	for _, not := range []string{"jsdelivr", "<link", `src="http`, ".woff?", ".ttf", `format("woff")`} {
		if strings.Contains(html, not) {
			t.Errorf("document has %q", not)
		}
	}
	for _, want := range []string{".btn{color:red}", ".ti-check:before", "data:font/woff2;base64,", ".ti.ti-filled", "window.tabler=1", `<\/script>`, "ui/initialize"} {
		if !strings.Contains(html, want) {
			t.Errorf("document lacks %q", want)
		}
	}
	if n := strings.Count(html, `font-family:"tabler-icons";`); n != 1 {
		t.Errorf("icon @font-face repeated %d times", n)
	}
	if n := strings.Count(html, "<script"); n != 2 {
		t.Errorf("want the bridge and Tabler's script, got %d", n)
	}
}

// echartsFixture is fixture plus the file cmd/vendor writes for ECharts, at the bundle's root or under npm/.
func echartsFixture(dir string) fstest.MapFS {
	b := fixture()
	b[dir+"echarts@"+chart.Version+"/dist/echarts.min.js"] = &fstest.MapFile{Data: []byte(`window.echarts={init:1};"</script>"`)}
	return b
}

// With Props.Charts the document carries ECharts and the script that starts the charts, once each and
// before the bridge: the script of a swapped result does not run, so the resource must have it.
func TestInlineCharts(t *testing.T) {
	for _, dir := range []string{"", "npm/"} {
		html := page(t, context.Background(), Props{Title: "x", Bundle: echartsFixture(dir), Charts: true})
		if refs := externalRefs(html); len(refs) > 0 {
			t.Errorf("%q: external references: %v", dir, refs)
		}
		if strings.Contains(html, "jsdelivr") || strings.Contains(html, "src=") {
			t.Errorf("%q: the document loads something", dir)
		}
		if n := strings.Count(html, "window.echarts={init:1}"); n != 1 {
			t.Errorf("%q: ECharts inline %d times", dir, n)
		}
		if !strings.Contains(html, `<\/script>`) {
			t.Errorf("%q: a </script> inside ECharts is not escaped", dir)
		}
		if n := strings.Count(html, "window.tablerCharts = "); n != 1 {
			t.Errorf("%q: the chart script %d times", dir, n)
		}
		if !strings.Contains(html, "mcp:swapped") {
			t.Errorf("%q: charts are not started in swapped content", dir)
		}
		lib, start, bridge := strings.Index(html, "window.echarts="), strings.Index(html, "window.tablerCharts = "), strings.Index(html, "ui/initialize")
		if !(lib < start && start < bridge) {
			t.Errorf("%q: order library %d, chart script %d, bridge %d", dir, lib, start, bridge)
		}
	}
	if html := page(t, context.Background(), Props{Title: "x", Bundle: fixture()}); strings.Contains(html, "window.tablerCharts = ") {
		t.Error("the chart script without Props.Charts")
	}
}

func TestInlineChartsNonce(t *testing.T) {
	ctx := templ.WithNonce(context.Background(), "n0nce")
	html := page(t, ctx, Props{Title: "x", Bundle: echartsFixture(""), Charts: true})
	// the sheets, the icon sheet, the root rule, ECharts, the chart script and the bridge
	if n := strings.Count(html, `nonce="n0nce"`); n != 6 {
		t.Errorf("nonces: %d", n)
	}
}

func TestInlineChartsMissing(t *testing.T) {
	_, err := Page(context.Background(), Props{Title: "x", Bundle: fixture(), Charts: true}, templ.NopComponent)
	if err == nil || !strings.Contains(err.Error(), "cmd/vendor") {
		t.Errorf("a bundle without ECharts: %v", err)
	}
}

// Without a bundle ECharts is linked on cdn.Base, which the default CSP declares.
func TestChartsLinked(t *testing.T) {
	html := page(t, context.Background(), Props{Title: "x", Charts: true})
	if !strings.Contains(html, `src="`+chart.LibraryURL()+`"`) || strings.Count(html, "window.tablerCharts = ") != 1 {
		t.Error("ECharts is not linked")
	}
	if got := jsonOf(t, ResourceMeta{}.Meta()); !strings.Contains(got, "cdn.jsdelivr.net") {
		t.Errorf("meta = %s", got)
	}
}

func TestInlineWithoutScripts(t *testing.T) {
	html := page(t, context.Background(), Props{Title: "x", Bundle: fixture()})
	if strings.Contains(html, "window.tabler=1") || strings.Count(html, "<script") != 1 {
		t.Error("Tabler's script inline without Props.Scripts")
	}
}

// The host's sandbox has no nonce; a page that has one (templ.WithNonce) gets it on every inline element.
func TestInlineNonce(t *testing.T) {
	ctx := templ.WithNonce(context.Background(), "n0nce")
	html := page(t, ctx, Props{Title: "x", Bundle: fixture(), Scripts: true})
	// the sheets, the icon sheet, the root rule, Tabler's script and the bridge
	if n := strings.Count(html, `nonce="n0nce"`); n != 5 {
		t.Errorf("nonces: %d", n)
	}
}

func TestUseBundleIsTheDefault(t *testing.T) {
	defer UseBundle(nil)
	linked := page(t, context.Background(), Props{Title: "x"})
	if !strings.Contains(linked, `<link rel="stylesheet" href="https://cdn.jsdelivr.net`) {
		t.Fatal("without a bundle the document links Tabler")
	}
	if got := jsonOf(t, ResourceMeta{}.Meta()); !strings.Contains(got, "cdn.jsdelivr.net") {
		t.Errorf("meta without bundle = %s", got)
	}

	UseBundle(fixture())
	inline := page(t, context.Background(), Props{Title: "x"})
	if strings.Contains(inline, "<link") || !strings.Contains(inline, ".btn{color:red}") {
		t.Error("with a bundle the document is not inline")
	}
	if got := jsonOf(t, ResourceMeta{}.Meta()); got != `{"ui":{}}` {
		t.Errorf("meta with bundle = %s, want no CSP", got)
	}
	// Opting back into the CDN.
	if doc := page(t, context.Background(), Props{Title: "x", CDN: true}); !strings.Contains(doc, "<link") {
		t.Error("Props.CDN does not link Tabler")
	}
	if got := jsonOf(t, ResourceMeta{CDN: true}.Meta()); !strings.Contains(got, "cdn.jsdelivr.net") {
		t.Errorf("meta with CDN = %s", got)
	}
}

func TestInlineMissingFile(t *testing.T) {
	b := fixture()
	delete(b, "icons/fonts/tabler-icons.woff2")
	if _, err := Page(context.Background(), Props{Title: "x", Bundle: b}, templ.NopComponent); err == nil {
		t.Error("a missing font renders silently")
	}
}

// Around the bundle's files the document adds the bridge and the kit's CSS: a regression that repeats
// something (a font inlined for every rule) shows here without the real bundle.
func TestInlineOverhead(t *testing.T) {
	html := page(t, context.Background(), Props{Title: "x", Bundle: fixture()})
	if len(html) > 40<<10 {
		t.Errorf("%d bytes around a bundle of a few hundred", len(html))
	}
}

// TABLER_BUNDLE is a bundle made by cmd/static (go run ./cmd/static -out <dir> ./...). The test is
// skipped without it, as the module holds no copy of Tabler.
func TestInlineRealBundle(t *testing.T) {
	dir := os.Getenv("TABLER_BUNDLE")
	if dir == "" {
		t.Skip("TABLER_BUNDLE not set")
	}
	b := os.DirFS(dir)
	for _, c := range []struct {
		name   string
		p      Props
		budget int
	}{
		{"css", Props{Title: "x", Bundle: b}, budgetCSS},
		{"css and script", Props{Title: "x", Bundle: b, Scripts: true}, budgetScript},
		{"charts", Props{Title: "x", Bundle: b, Scripts: true, Charts: true}, budgetCharts},
		{"vendors", Props{Title: "x", Bundle: b, Assets: assets.Props{Vendors: true}}, budgetCSS + 200<<10},
	} {
		if c.p.Assets.Vendors {
			if _, err := os.Stat(dir + "/" + static.CoreDir + "css/tabler-vendors.min.css"); err != nil {
				continue // the bundle was made without -css tabler,tabler-vendors
			}
		}
		html := page(t, context.Background(), c.p)
		t.Logf("%s: %d KB", c.name, len(html)>>10)
		if len(html) > c.budget {
			t.Errorf("%s: %d bytes, budget %d", c.name, len(html), c.budget)
		}
		if refs := externalRefs(html); len(refs) > 0 {
			t.Errorf("%s: external references: %v", c.name, refs)
		}
	}
}
