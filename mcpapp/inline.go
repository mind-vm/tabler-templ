package mcpapp

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"sync/atomic"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/chart"
	"github.com/mind-vm/tabler-templ/icon"
	"github.com/mind-vm/tabler-templ/internal/csp"
	"github.com/mind-vm/tabler-templ/static"
)

// The host's sandbox cannot reach the app and may not reach a CDN, so a view is best self-contained:
// Tabler's CSS, the kit's CSS, the icon subset with its fonts as data: URLs and, with Props.Scripts,
// Tabler's script all sit in the document. The files are the ones cmd/static writes (the layout package
// static expects); embed them in the program and name them once:
//
//	//go:embed all:web
//	var web embed.FS
//	mcpapp.UseBundle(must(fs.Sub(web, "web")))
//
// From then on every Document is inline and ResourceMeta declares no origin. Without a bundle (the quick
// start) the document links Tabler on cdn.Base and ResourceMeta declares its origin. Props.CDN goes back
// to that for one document.
//
// The hosts' default policy has to allow data: URLs for fonts (it does for images and media); a host that
// does not shows the icons as empty boxes, and the app then declares its fonts' origin in the CSP.
var defaultBundle atomic.Pointer[fs.FS]

// UseBundle sets the bundle every Document inlines when its Props name none: the root of what cmd/static
// wrote (Tabler's CSS and script, the icon subset). nil goes back to loading Tabler from cdn.Base.
func UseBundle(bundle fs.FS) {
	if bundle == nil {
		defaultBundle.Store(nil)
		return
	}
	defaultBundle.Store(&bundle)
}

// bundleOf is the bundle p inlines, or nil when it links Tabler from the CDN.
func bundleOf(p Props) fs.FS {
	if p.CDN {
		return nil
	}
	if p.Bundle != nil {
		return p.Bundle
	}
	if b := defaultBundle.Load(); b != nil {
		return *b
	}
	return nil
}

var (
	fontFaceRE = regexp.MustCompile(`@font-face\{[^}]*\}`)
	// the woff and ttf fallbacks of the icon font: every browser that runs MCP Apps reads woff2
	fallbackRE = regexp.MustCompile(`,\s*url\(["']?[^)"']*\.(?:woff|ttf)[^)"']*["']?\)\s*format\(["'](?:woff|truetype)["']\)`)
	woff2RE    = regexp.MustCompile(`url\(["']?([^)"':]+\.woff2)(?:\?[^)"']*)?["']?\)`)
)

// inlineSheet is the stylesheet name in bundle as CSS that loads nothing: the woff2 fonts it names by a
// relative path become data: URLs (one @font-face per distinct rule: the icon subset repeats its rule for
// every glyph range).
func inlineSheet(bundle fs.FS, name string) (string, error) {
	b, err := fs.ReadFile(bundle, name)
	if err != nil {
		return "", err
	}
	css := fallbackRE.ReplaceAllString(string(b), "")
	seen := map[string]bool{}
	var ferr error
	css = fontFaceRE.ReplaceAllStringFunc(css, func(face string) string {
		if seen[face] {
			return ""
		}
		seen[face] = true
		return woff2RE.ReplaceAllStringFunc(face, func(u string) string {
			rel := woff2RE.FindStringSubmatch(u)[1]
			f, err := fs.ReadFile(bundle, path.Join(path.Dir(name), rel))
			if err != nil {
				ferr = err
				return u
			}
			return `url("` + dataURL(f) + `")`
		})
	})
	return css, ferr
}

func dataURL(woff2 []byte) string {
	return "data:font/woff2;base64," + base64.StdEncoding.EncodeToString(woff2)
}

// inlineHead renders the head's styles: Tabler's stylesheets, the icon subset, and the kit's CSS.
func inlineHead(bundle fs.FS, p Props) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		var b strings.Builder
		for _, name := range static.Stylesheets(p.Assets) {
			css, err := inlineSheet(bundle, name)
			if err != nil {
				return err
			}
			b.WriteString(css)
			b.WriteString("\n")
		}
		if err := csp.Style(b.String()).Render(ctx, w); err != nil {
			return err
		}
		if csp.External() {
			if err := csp.Style(csp.All()).Render(ctx, w); err != nil {
				return err
			}
		}
		// icon.Styles points the filled font at cdn.Base; here it is the bundle's.
		iconCSS := icon.CSS
		if f, err := fs.ReadFile(bundle, static.FilledIcons); err == nil {
			iconCSS += icon.FilledCSSAt(dataURL(f))
		}
		return csp.Style(iconCSS).Render(ctx, w)
	})
}

// inlineScripts renders Tabler's script as a script element.
func inlineScripts(bundle fs.FS) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		js, err := fs.ReadFile(bundle, static.CoreDir+"js/tabler.min.js")
		if err != nil {
			return err
		}
		s := strings.ReplaceAll(string(js), "</script", `<\/script`)
		_, err = io.WriteString(w, csp.Open(ctx, "script")+s+"</script>")
		return err
	})
}

// echartsFile is where cmd/vendor leaves ECharts, relative to the bundle's root or its npm/ folder.
func echartsFile() string { return "echarts@" + chart.Version + "/dist/echarts.min.js" }

// charts renders ECharts and the script that starts the charts: inline from bundle, or, without one,
// ECharts linked on cdn.Base.
func charts(bundle fs.FS) templ.Component {
	script := chart.Script()
	if bundle == nil {
		return templ.Join(chart.Library(), script)
	}
	lib := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		var js []byte
		var err error
		for _, dir := range []string{"", "npm/"} {
			if js, err = fs.ReadFile(bundle, dir+echartsFile()); err == nil {
				break
			}
		}
		if err != nil {
			return fmt.Errorf("mcpapp: Props.Charts needs ECharts in the bundle (go run ./cmd/vendor -out <bundle> chart): %w", err)
		}
		_, err = io.WriteString(w, csp.Open(ctx, "script")+strings.ReplaceAll(string(js), "</script", `<\/script`)+"</script>")
		return err
	})
	return templ.Join(lib, script)
}
