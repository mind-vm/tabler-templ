// Package flowit draws a node and graph editor with Flowit (github.com/mind-vm/flowit), a small
// dependency-free web component: nodes with handles, edges, zoom and pan, undo, a minimap, and a blueprint mode
// with typed pins for visual programming. Tabler's look and its light and dark theme apply without extra
// work, and the editor speaks English or German after the page's lang attribute.
//
// Flowit is not on a CDN: the files of the release in Version (MIT) are embedded in the program, and only in
// apps that import this package: the core (flowit.core.iife.js), the stylesheet, one file per plugin
// (plugins/<name>.iife.js) and the bundle of all (flowit.iife.js). Serve them from the app's own origin, so a
// strict Content-Security-Policy needs nothing but 'self' and the page's nonce:
//
//	mux.Handle("GET "+flowit.Prefix, flowit.Handler())       // versioned address, cached for a year
//	<head> … @flowit.Library() </head>                       // stylesheet and core script, once per page
//	@flowit.Editor(flowit.Props{Name: "flow", Doc: doc, Plugins: flowit.Standard, Height: "480px"})
//	doc, err := flowit.ParseForm(r, "flow")                  // the form field, parsed and checked
//
// Library loads only the core. An editor fetches the plugins of Props.Plugins (and of Props.Blueprint) itself
// when it is built, from the plugins/ folder next to the core script (the same versioned address, so the same
// Handler serves them); the nonce of the core script goes to each loaded script, and each carries the SRI hash
// that is built into the core. LibraryAll loads the bundle of all plugins in one request instead, more than twice
// the size of the core.
//
// The core script and the stylesheet carry an integrity attribute (SRI), computed from the embedded bytes. The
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
	coreFile   = "flowit.core.iife.js"
	bundleFile = "flowit.iife.js"
	styleFile  = "flowit.css"
)

//go:embed dist
var dist embed.FS

// FS is the embedded release: flowit.core.iife.js, flowit.iife.js, flowit.css, plugins/<name>.iife.js,
// integrity.json, integrity.txt, LICENSE and VERSION.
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

// ScriptURL is the address of flowit.core.iife.js, the script Library loads. The plugin files are in the
// folder plugins/ next to it.
func ScriptURL() string { return bundle().URL(coreFile) }

// BundleURL is the address of flowit.iife.js, the script LibraryAll loads: the core with all plugins.
func BundleURL() string { return bundle().URL(bundleFile) }

// StylesheetURL is the address of flowit.css.
func StylesheetURL() string { return bundle().URL(styleFile) }

// PluginURL is the address of the file of a plugin (plugins/<name>.iife.js).
func PluginURL(p Plugin) string { return bundle().URL("plugins/" + string(p) + ".iife.js") }

// Integrity is the SRI value (sha384-…) of an embedded file; name is its path in FS, for example
// "flowit.core.iife.js", "flowit.css" or "plugins/layout.iife.js". It is computed from the embedded bytes.
func Integrity(name string) string {
	b, err := fs.ReadFile(FS(), name)
	if err != nil {
		return ""
	}
	sum := sha512.Sum384(b)
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}

var libraryOnce = templ.NewOnceHandle()

// library links the stylesheet and loads one script with the page's nonce, once per page.
func library(script, file string) templ.Component {
	lib := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<link rel="stylesheet" href="`+templ.EscapeString(StylesheetURL())+
			`" integrity="`+Integrity(styleFile)+`"/>`+
			`<script`+csp.Attr(ctx)+` src="`+templ.EscapeString(script)+`" integrity="`+Integrity(file)+`" defer></script>`)
		return err
	})
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return libraryOnce.Once().Render(templ.WithChildren(ctx, lib), w)
	})
}

// Library links Flowit's stylesheet and loads its core script (with the page's nonce); put it in the head
// after Tabler's CSS, once per page (a second render of Library or LibraryAll does nothing). The editors build
// themselves when the page is parsed, so the script may load before or after them. The plugins an editor asks
// for (Props.Plugins, Props.Blueprint) are fetched by the editor from plugins/ next to the core script; it
// sets aria-busy while it waits. The script is loaded with defer.
func Library() templ.Component { return library(ScriptURL(), coreFile) }

// LibraryAll is Library with the bundle of the core and all plugins (flowit.iife.js) instead of the core:
// one request, nothing is fetched later, but also the plugins no editor on the page uses.
func LibraryAll() templ.Component { return library(BundleURL(), bundleFile) }

// Plugin is a feature of the editor, switched on with Props.Plugins. Options of a plugin go in Props.PluginOptions
// (JSON); options that are functions need a script on the page, see Subflows and Runner.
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
	LOD         Plugin = "lod"          // levels of detail: simpler nodes zoomed out, an overview far out
	Status      Plugin = "status"       // run state of nodes and edges, set by script (see the plugin's methods)
	Layout      Plugin = "layout"       // auto layout (Ctrl+Shift+L, context menu, el.flow.layout()); see Node.Layout
	// Routing adds the edge type "orthogonal": right-angled edges that go around nodes. Use it per edge
	// (Edge.Type) or for every edge without a type (Props.DefaultEdgeType = EdgeOrthogonal).
	Routing Plugin = "routing"
	// Export draws the graph as SVG or PNG; the element then has the methods toSVG(), toSVGString(), toPNG() and
	// download(name), where a name ending in .svg saves SVG and any other PNG. A button needs a page script.
	Export Plugin = "export"
	// Subflows opens nodes of type "subflow" (SubflowNode) in the same editor, with a breadcrumb back. The flows
	// behind them come from the host: a page script sets el.subflowResolver = {resolve(flowId), save(flowId, json)},
	// functions that load and store a document (for example by fetch to the app). The form field always holds
	// the start document. JSON options under "subflows": breadcrumb, rootId, rootTitle, fitView.
	Subflows Plugin = "subflows"
	// Runner runs the flow and shows the run with the status plugin (it brings status along). With the default
	// local transport it runs Flowit's reference engine in the browser: a page script sets el.engineNodeTypes
	// (functions) and calls el.run(), el.step() and el.stop(); events flowit:runmessage and flowit:runstatechange.
	// With RunnerOptions in PluginOptions (TransportSSE) the run comes from a server instead, for example one
	// with Flowit's Go engine (github.com/mind-vm/flowit/go/engine, see examples/flowrun); this package does not
	// depend on it. Which engine node type runs a node is BlueprintData.Op (data.op), else the node's type.
	// With Subflows and RunnerOptions.Resolve the engine also runs subflow nodes, level by level.
	Runner Plugin = "runner"
	// Engine only loads the file of the reference engine (Flowit.plugins.engine.createEngine) for a page script
	// of its own; Runner loads it by itself for the local transport.
	Engine Plugin = "engine"
)

// Edge types of Edge.Type and Props.DefaultEdgeType.
const (
	EdgeBezier     = "bezier" // Flowit's default
	EdgeStraight   = "straight"
	EdgeStep       = "step"
	EdgeSmoothStep = "smoothstep"
	EdgeOrthogonal = "orthogonal" // needs Routing in Props.Plugins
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

// Culling is whether nodes outside the view are left out of the DOM, which large graphs need.
type Culling string

const (
	CullingAuto Culling = ""    // the default: from 1000 nodes on
	CullingOn   Culling = "on"  // always
	CullingOff  Culling = "off" // never: every node stays in the DOM
)

// ReconnectToEmpty is what a dragged edge end does when it is dropped on empty canvas (Props.ReconnectToEmpty).
type ReconnectToEmpty string

const (
	ReconnectCancel ReconnectToEmpty = ""       // the default: the edge stays as it was
	ReconnectDelete ReconnectToEmpty = "delete" // the edge is deleted (one undo step; a beforedelete listener can veto it)
	// ReconnectPalette opens the node search of blueprint mode (Props.Palette); the picked node takes the dragged
	// end. Without Blueprint and a palette it acts like ReconnectCancel.
	ReconnectPalette ReconnectToEmpty = "palette"
)

// LayoutDirection is the direction in which the layout plugin lays out the ranks.
type LayoutDirection string

const (
	LeftToRight LayoutDirection = "LR" // Flowit's default
	RightToLeft LayoutDirection = "RL"
	TopToBottom LayoutDirection = "TB"
	BottomToTop LayoutDirection = "BT"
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
