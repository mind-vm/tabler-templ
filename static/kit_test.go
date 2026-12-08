package static

import (
	"compress/gzip"
	"context"
	"io"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/internal/csp"
)

func TestWithKitCSS(t *testing.T) {
	t.Cleanup(func() { csp.SetExternal(false) })
	d := New("/x/", fstest.MapFS{"app.css": {Data: []byte(".app{}")}}, WithKitCSS())
	if !d.Has(KitCSS) {
		t.Fatal("bundle lacks the kit's CSS")
	}
	w := get(t, d, d.URL(KitCSS), "Accept-Encoding", "gzip")
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/css") || w.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("kit.css: %d %v", w.Code, w.Header())
	}
	if zr, err := gzip.NewReader(w.Body); err != nil {
		t.Error(err)
	} else if b, _ := io.ReadAll(zr); string(b) != csp.All() {
		t.Error("kit.css gzip content wrong")
	}
	if w := get(t, d, d.URL(KitCSS), "Accept-Encoding", "br, gzip"); w.Header().Get("Content-Encoding") != "gzip" ||
		!strings.HasSuffix(w.Header().Get("ETag"), `-gz"`) || w.Header().Get("Vary") != "Accept-Encoding" {
		t.Errorf("kit.css with br accepted: %v", w.Header())
	}
	css := csp.All()
	for _, name := range []string{"/* sidebar */", "/* blocks/shell */", "/* icon */"} {
		if !strings.Contains(css, name) {
			t.Errorf("kit.css lacks %s", name)
		}
	}

	var b strings.Builder
	page := shell.Page(shell.Props{Title: "x", Head: Head(d)})
	if err := page.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	h := b.String()
	if strings.Contains(h, "<style") {
		t.Errorf("page still has inline CSS")
	}
	// After Tabler, where the blocks' inline CSS stands: the signal colours, the focus ring and the themes
	// in kit.css must win over Tabler's rules of the same weight (found by Buchhalter).
	kit, tabler := strings.Index(h, d.URL(KitCSS)), strings.Index(h, "tabler.min.css")
	if kit < 0 || tabler < 0 || kit < tabler {
		t.Errorf("kit.css must be linked after Tabler's CSS:\n%s", h)
	}
}

func TestKitWithoutOption(t *testing.T) {
	d := bundle()
	var b strings.Builder
	if err := Kit(d).Render(context.Background(), &b); err != nil || b.Len() != 0 || d.Has(KitCSS) {
		t.Fatalf("Kit without WithKitCSS: %q %v", b.String(), err)
	}
}

// TestKitCSSLate: Dir and Version in an early init() must not freeze kit.css (issue #166).
func TestKitCSSLate(t *testing.T) {
	t.Cleanup(func() { csp.SetExternal(false); csp.Freeze(false) })
	csp.Freeze(false)
	d := New("/x/", fstest.MapFS{"app.css": {Data: []byte(".app{}")}}, WithKitCSS())
	v, dir := d.Version(), d.Dir("npm/")
	_ = d.URL("app.css")
	csp.Sheet("late/sheet", ".late{color:red}") // a package initialised after the first Dir
	if d.Version() != v || d.Dir("npm/") != dir {
		t.Fatal("version changed")
	}
	kitURL := d.URL(KitCSS)
	if !strings.Contains(kitURL, "?v=") {
		t.Errorf("kit.css address lacks its content hash: %s", kitURL)
	}
	w := get(t, d, kitURL)
	if w.Code != 200 || !strings.Contains(w.Body.String(), ".late{color:red}") {
		t.Fatalf("kit.css lacks the late sheet: %d", w.Code)
	}
	if !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("kit.css address not immutable: %v", w.Header())
	}
	// the same address with another hash is not immutable
	if w := get(t, d, d.prefix+"v"+v+"/"+KitCSS+"?v=000000000000"); strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("stale kit.css hash is immutable: %v", w.Header())
	}
}
