// Package flowit draws a node and graph editor with Flowit (github.com/mind-vm/flowit), a small
// dependency-free web component: nodes with handles, edges, zoom and pan, undo, a minimap, and a blueprint mode
// with typed pins for visual programming. Tabler's look and its light and dark theme apply without extra
// work, and the editor speaks English or German after the page's lang attribute.
//
// Flowit is not on a CDN: its two files (flowit.iife.js and flowit.css of the release in Version, MIT) are
// embedded in the program, about 120 KB, and only in apps that import this package. Serve them from the app's
// own origin, so a strict Content-Security-Policy needs nothing but 'self' and the page's nonce:
//
//	mux.Handle("GET "+flowit.Prefix, flowit.Handler())       // versioned address, cached for a year
//	<head> … @flowit.Library() </head>                       // stylesheet and script, once per page
//	@flowit.Editor(flowit.Props{Name: "flow", Doc: doc, Plugins: flowit.Standard, Height: "480px"})
//	doc, err := flowit.ParseForm(r, "flow")                  // the form field, parsed and checked
//
// The script and the stylesheet carry an integrity attribute (SRI), computed from the embedded bytes. The
// editor sets its height with a script (attribute height), never with style=, so a policy without
// 'unsafe-inline' for styles works too.
//
// Notes. The start document is JSON in a script element of the editor (never executed, escaped against
// </script>). Props.FitView does not fit an editor that is hidden while it is built (tab, offcanvas, modal):
// call el.flow.fitView() after it opens. Handlers of custom node types need JavaScript on the page; the
// editor's JSON only knows their names. ParseForm checks IDs and edges, not the handles of custom node types,
// the size of the body (limit it with http.MaxBytesReader) or what Node.Data holds: that is input of the user.
//
// scripts/flowit-update.sh moves the embedded files to another Flowit release.
package flowit

import (
	"context"
	"crypto/sha512"
	"embed"
	"encoding/base64"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"sync"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/internal/csp"
	"github.com/mind-vm/tabler-templ/static"
	"github.com/mind-vm/tabler-templ/versions"
)

// Version is the Flowit release embedded in dist/ (the file dist/VERSION says the same).
const Version = versions.Flowit

// Prefix is where Handler is mounted and the address of the files starts. Set it before the first request,
// and mount Handler at the same prefix.
var Prefix = "/static/flowit/"

const (
	scriptFile = "flowit.iife.js"
	styleFile  = "flowit.css"
)

//go:embed dist/flowit.iife.js dist/flowit.css dist/integrity.txt dist/LICENSE dist/VERSION
var dist embed.FS

// FS is the embedded release: flowit.iife.js, flowit.css, integrity.txt, LICENSE and VERSION.
func FS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}

var (
	mu       sync.Mutex
	files    *static.Files
	filesFor string // the Prefix files was built for
)

// bundle is the file server for the current Prefix; it is built again when Prefix changed.
func bundle() *static.Files {
	mu.Lock()
	defer mu.Unlock()
	if files == nil || filesFor != Prefix {
		files, filesFor = static.New(Prefix, FS()), Prefix
	}
	return files
}

// Handler serves the embedded files under Prefix: a versioned address (ScriptURL, StylesheetURL) cached for a
// year, ETag, gzip. Mount it with mux.Handle("GET "+flowit.Prefix, flowit.Handler()).
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { bundle().ServeHTTP(w, r) })
}

// ScriptURL is the address of flowit.iife.js.
func ScriptURL() string { return bundle().URL(scriptFile) }

// StylesheetURL is the address of flowit.css.
func StylesheetURL() string { return bundle().URL(styleFile) }

// Integrity is the SRI value (sha384-…) of the embedded script or stylesheet; name is "flowit.iife.js" or
// "flowit.css". It is computed from the embedded bytes.
func Integrity(name string) string {
	b, err := fs.ReadFile(FS(), name)
	if err != nil {
		return ""
	}
	sum := sha512.Sum384(b)
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}

var libraryOnce = templ.NewOnceHandle()

// Library links Flowit's stylesheet and loads its script (with the page's nonce); put it in the head after
// Tabler's CSS, once per page (a second render does nothing). The editors build themselves when the page is
// parsed, so the script may load before or after them. It is a plain script, not defer or async: Flowit 0.1.0
// builds an editor that exists when the script runs right away, before its global Flowit (where the plugins
// are) is set, so with defer the plugins and the blueprint mode are missing.
func Library() templ.Component {
	lib := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<link rel="stylesheet" href="`+templ.EscapeString(StylesheetURL())+
			`" integrity="`+Integrity(styleFile)+`"/>`+
			`<script`+csp.Attr(ctx)+` src="`+templ.EscapeString(ScriptURL())+`" integrity="`+Integrity(scriptFile)+`"></script>`)
		return err
	})
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return libraryOnce.Once().Render(templ.WithChildren(ctx, lib), w)
	})
}

// Plugin is a feature of the editor, switched on with Props.Plugins.
type Plugin string

const (
	Controls    Plugin = "controls"     // zoom and fit buttons
	MiniMap     Plugin = "minimap"      // overview in a corner
	BoxSelect   Plugin = "box-select"   // select by dragging a rectangle
	HelperLines Plugin = "helper-lines" // guides that snap nodes to each other
	History     Plugin = "history"      // undo and redo
	Clipboard   Plugin = "clipboard"    // copy, cut, paste, duplicate
	ContextMenu Plugin = "context-menu" // right-click menu with the usual actions
	NodeResizer Plugin = "node-resizer" // resize handles on selected nodes
)

// Standard is the usual set of plugins.
var Standard = []Plugin{Controls, MiniMap, History, BoxSelect, HelperLines, Clipboard, ContextMenu}

// Background is the pattern behind the nodes.
type Background string

const (
	Dots         Background = "" // the default
	Lines        Background = "lines"
	Cross        Background = "cross"
	NoBackground Background = "none"
)

// pluginTokens joins plugins for the attribute plugins, in order and without duplicates.
func pluginTokens(ps []Plugin) string {
	seen := map[Plugin]bool{}
	var out []string
	for _, p := range ps {
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, string(p))
		}
	}
	return strings.Join(out, " ")
}
