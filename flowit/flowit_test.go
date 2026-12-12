package flowit_test

import (
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/flowit"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/versions"
)

func render(t *testing.T, ctx context.Context, cs ...templ.Component) string {
	t.Helper()
	ctx = templ.InitializeContext(ctx)
	var b bytes.Buffer
	for _, c := range cs {
		require.NoError(t, c.Render(ctx, &b))
	}
	return b.String()
}

var (
	editorTag  = regexp.MustCompile(`<flowit-editor[^>]*>`)
	jsonScript = regexp.MustCompile(`(?s)<script type="application/json"([^>]*)>(.*?)</script>`)
)

// startDoc is the document in the editor's first JSON script, decoded.
func startDoc(t *testing.T, html string) flowit.Doc {
	t.Helper()
	m := jsonScript.FindStringSubmatch(html)
	require.NotNil(t, m, html)
	var d flowit.Doc
	require.NoError(t, json.Unmarshal([]byte(m[2]), &d))
	return d
}

func TestEditorAttributes(t *testing.T) {
	html := render(t, context.Background(), flowit.Editor(flowit.Props{
		ID: "f", Name: "flow", Height: "480px", Readonly: true, FitView: true, Blueprint: true, ReplaceOnMax: true,
		SnapGrid: 20, MinZoom: 0.25, MaxZoom: 2, Background: flowit.Lines, Class: "mb-3",
		Culling: flowit.CullingOff, LayoutDirection: flowit.TopToBottom, ReconnectToEmpty: flowit.ReconnectDelete, DefaultEdgeType: flowit.EdgeOrthogonal,
		Plugins:    []flowit.Plugin{flowit.Controls, flowit.History, flowit.Controls, flowit.MiniMap, flowit.Layout, flowit.Status, flowit.LOD},
		Attributes: templ.Attributes{"data-x": "1"},
	}))
	tag := editorTag.FindString(html)
	for _, want := range []string{`id="f"`, `name="flow"`, `height="480px"`, ` readonly`, ` fit-view`, ` blueprint`, ` replace-on-max`,
		`snap-grid="20"`, `min-zoom="0.25"`, `max-zoom="2"`, `background="lines"`, `class="mb-3"`, `data-x="1"`,
		`plugins="controls history minimap layout status lod"`, `culling="off"`, `layout-direction="TB"`, `reconnect-to-empty="delete"`, `default-edge-type="orthogonal"`} {
		assert.Contains(t, tag, want)
	}
	assert.NotContains(t, tag, "style=", "a style attribute fails under a strict CSP; the height is an attribute")
}

func TestEditorDefaultsAreBare(t *testing.T) {
	tag := editorTag.FindString(render(t, context.Background(), flowit.Editor(flowit.Props{})))
	for _, absent := range []string{"plugins=", "height=", "readonly", "fit-view", "blueprint", "replace-on-max", "snap-grid", "zoom=", "name=", "background=", "style=", "culling", "layout-direction", "reconnect-to-empty", "default-edge-type"} {
		assert.NotContains(t, tag, absent)
	}
	assert.Contains(t, tag, "aria-label=", "the editor has an accessible name")
}

func TestEditorLabel(t *testing.T) {
	label := func(ctx context.Context, p flowit.Props) string {
		m := regexp.MustCompile(`aria-label="([^"]*)"`).FindStringSubmatch(render(t, ctx, flowit.Editor(p)))
		require.NotNil(t, m)
		return m[1]
	}
	en := label(context.Background(), flowit.Props{})
	de := label(kit.WithMessages(context.Background(), kit.German), flowit.Props{})
	assert.NotEqual(t, en, de, "the default label follows the page's language")
	assert.Equal(t, "Orders", label(context.Background(), flowit.Props{Label: "Orders"}))
}

func TestEditorDocumentRoundTrip(t *testing.T) {
	w, h := 120.0, 60.0
	in := flowit.Doc{
		Nodes: []flowit.Node{
			{ID: "a", Type: "default", Position: flowit.Position{X: 10.5, Y: -20}, Data: map[string]any{"label": "A"}, Width: &w, Height: &h},
			flowit.DefaultNode("b", 200, 0, "B"),
		},
		Edges:    []flowit.Edge{{ID: "e", Source: "a", SourceHandle: "out", Target: "b", TargetHandle: "in", Animated: true}},
		Viewport: flowit.Viewport{X: 5, Y: 6, Zoom: 1.5},
	}
	out := startDoc(t, render(t, context.Background(), flowit.Editor(flowit.Props{Doc: in})))
	assert.Equal(t, 1, out.Version)
	assert.Equal(t, in.Nodes[0].Position, out.Nodes[0].Position)
	assert.Equal(t, w, *out.Nodes[0].Width)
	assert.Equal(t, in.Edges, out.Edges)
	assert.Equal(t, in.Viewport, out.Viewport)
}

// An empty Doc must be a document the editor accepts: version 1, lists that are [] (not null), zoom 1.
func TestEditorZeroDoc(t *testing.T) {
	html := render(t, context.Background(), flowit.Editor(flowit.Props{}))
	m := jsonScript.FindStringSubmatch(html)
	require.NotNil(t, m)
	var raw map[string]any
	require.NoError(t, json.Unmarshal([]byte(m[2]), &raw))
	assert.EqualValues(t, 1, raw["version"])
	assert.Equal(t, []any{}, raw["nodes"])
	assert.Equal(t, []any{}, raw["edges"])
	assert.EqualValues(t, 1, raw["viewport"].(map[string]any)["zoom"])
}

// Content of the user must not close the script element or start another one.
func TestEditorEscapesDocument(t *testing.T) {
	evil := `</script><script>alert(1)</script><!-- &`
	doc := flowit.Doc{Nodes: []flowit.Node{flowit.DefaultNode("a", 0, 0, evil)}}
	for name, p := range map[string]flowit.Props{
		"doc": {Doc: doc},
		"raw": {Raw: json.RawMessage(`{ "version": 1, "nodes": [ {"id":"a","type":"default","position":{"x":0,"y":0},"data":{"label":"` +
			strings.NewReplacer("<", `<`, ">", `>`).Replace(evil) + `"}} ], "edges": [], "viewport": {"x":0,"y":0,"zoom":1} }`)},
		"raw literal": {Raw: json.RawMessage(`{"version":1,"nodes":[{"id":"a","type":"default","position":{"x":0,"y":0},"data":{"label":"</script><script>alert(1)</script>"}}],"edges":[],"viewport":{"x":0,"y":0,"zoom":1}}`)},
	} {
		html := render(t, context.Background(), flowit.Editor(p))
		assert.Equal(t, 1, strings.Count(html, "<script"), "%s: one script element: %s", name, html)
		assert.Equal(t, 1, strings.Count(html, "</script>"), name)
		assert.Contains(t, startDoc(t, html).Nodes[0].Data["label"], "alert(1)", name)
	}
}

func TestEditorRawWinsAndKeepsUnknownFields(t *testing.T) {
	html := render(t, context.Background(), flowit.Editor(flowit.Props{
		Doc: flowit.Doc{Nodes: []flowit.Node{flowit.DefaultNode("from-doc", 0, 0, "x")}},
		Raw: json.RawMessage("{\n \"version\": 1, \"nodes\": [], \"edges\": [], \"viewport\": {\"x\":0,\"y\":0,\"zoom\":1}, \"extra\": true }"),
	}))
	m := jsonScript.FindStringSubmatch(html)
	require.NotNil(t, m)
	assert.NotContains(t, m[2], "from-doc")
	assert.Contains(t, m[2], `"extra":true`)
	assert.NotContains(t, m[2], "\n", "compacted")
}

func TestEditorRawInvalid(t *testing.T) {
	var b bytes.Buffer
	err := flowit.Editor(flowit.Props{Raw: json.RawMessage(`{"nodes":`)}).Render(context.Background(), &b)
	assert.Error(t, err)
}

func TestEditorPinTypesOnlyInBlueprint(t *testing.T) {
	pt := []flowit.PinType{{ID: "exec"}, {ID: "number", Accepts: []string{"boolean"}}}
	count := func(p flowit.Props) int {
		return strings.Count(render(t, context.Background(), flowit.Editor(p)), "data-pin-types")
	}
	assert.Equal(t, 0, count(flowit.Props{PinTypes: pt}))
	assert.Equal(t, 1, count(flowit.Props{Blueprint: true, PinTypes: pt}))
	assert.Equal(t, 0, count(flowit.Props{Blueprint: true}))

	html := render(t, context.Background(), flowit.Editor(flowit.Props{Blueprint: true, PinTypes: pt}))
	var got []flowit.PinType
	for _, m := range jsonScript.FindAllStringSubmatch(html, -1) {
		if strings.Contains(m[1], "data-pin-types") {
			require.NoError(t, json.Unmarshal([]byte(m[2]), &got))
		}
	}
	assert.Equal(t, pt, got)
}

var scriptTag = regexp.MustCompile(`<script[^>]*>`)

func TestEditorPluginOptions(t *testing.T) {
	html := render(t, context.Background(), flowit.Editor(flowit.Props{
		Plugins:       []flowit.Plugin{flowit.Controls},
		PluginOptions: map[flowit.Plugin]map[string]any{flowit.Controls: {"showLayout": true, "note": "</script>"}},
	}))
	var got map[string]map[string]any
	n := 0
	for _, m := range jsonScript.FindAllStringSubmatch(html, -1) {
		if strings.Contains(m[1], "data-plugin-options") {
			n++
			require.NoError(t, json.Unmarshal([]byte(m[2]), &got))
		}
	}
	assert.Equal(t, 1, n)
	assert.Equal(t, true, got["controls"]["showLayout"])
	assert.Equal(t, 2, strings.Count(html, "</script>"), "the options cannot close their element (the document's script and this one)")
	assert.Equal(t, 0, strings.Count(render(t, context.Background(), flowit.Editor(flowit.Props{})), "data-plugin-options"))
}

// The palette goes to blueprint mode under "blueprint" in the plugin options, next to options given there by
// hand, and only in blueprint mode.
func TestEditorPalette(t *testing.T) {
	branch := flowit.BlueprintTemplate{ID: "branch", Title: "Branch", Category: "Flow", Keywords: []string{"if"},
		Data: flowit.BlueprintData{Title: "Branch", Pins: []flowit.Pin{{ID: "exec", Kind: "target", Side: "left", DataType: "exec"}}}}
	options := func(p flowit.Props) map[string]map[string]any {
		var got map[string]map[string]any
		for _, m := range jsonScript.FindAllStringSubmatch(render(t, context.Background(), flowit.Editor(p)), -1) {
			if strings.Contains(m[1], "data-plugin-options") {
				require.NoError(t, json.Unmarshal([]byte(m[2]), &got))
			}
		}
		return got
	}
	got := options(flowit.Props{Blueprint: true, Palette: []flowit.BlueprintTemplate{branch}, ReconnectToEmpty: flowit.ReconnectPalette,
		PluginOptions: map[flowit.Plugin]map[string]any{"blueprint": {"quickAddKey": false}, flowit.Controls: {"showLayout": true}}})
	require.NotNil(t, got["blueprint"])
	assert.Equal(t, false, got["blueprint"]["quickAddKey"], "options given by hand stay")
	assert.Equal(t, true, got["controls"]["showLayout"])
	palette, ok := got["blueprint"]["palette"].([]any)
	require.True(t, ok)
	require.Len(t, palette, 1)
	tpl := palette[0].(map[string]any)
	assert.Equal(t, "branch", tpl["id"])
	assert.Equal(t, "Branch", tpl["data"].(map[string]any)["title"])
	assert.NotEmpty(t, tpl["data"].(map[string]any)["pins"], "the pins decide which drag the template fits")

	assert.Nil(t, options(flowit.Props{Palette: []flowit.BlueprintTemplate{branch}}), "no palette without blueprint mode")
}

func TestLibrary(t *testing.T) {
	ctx := templ.WithNonce(context.Background(), "n0nce")
	// Twice in one page: one link and one script.
	html := render(t, ctx, flowit.Library(), flowit.Library())
	assert.Equal(t, 1, strings.Count(html, "<link"))
	assert.Equal(t, 1, strings.Count(html, "<script"))
	script := scriptTag.FindString(html)
	assert.Contains(t, script, `nonce="n0nce"`, "the editor copies this nonce to the plugin scripts it loads")
	// Flowit builds its editors after the plugins are registered, so the script loads with defer.
	assert.Contains(t, script, "defer")
	assert.NotContains(t, script, "async")
	// Library loads the core, not the bundle of all plugins: the editors fetch what they use.
	assert.Contains(t, script, `src="`+flowit.ScriptURL()+`"`)
	assert.Contains(t, flowit.ScriptURL(), "flowit.core.iife.js")
	assert.NotEqual(t, flowit.ScriptURL(), flowit.BundleURL())
	assert.NotContains(t, script, `src="`+flowit.BundleURL()+`"`)
	assert.Contains(t, html, `href="`+flowit.StylesheetURL()+`"`)

	// The integrity values are those the Flowit release published, not recomputed from the code under test.
	want := releaseIntegrity(t)
	assert.Contains(t, script, `integrity="`+want["flowit.core.iife.js"]+`"`)
	assert.Contains(t, regexp.MustCompile(`<link[^>]*>`).FindString(html), `integrity="`+want["flowit.css"]+`"`)
}

func TestLibraryAll(t *testing.T) {
	ctx := templ.WithNonce(context.Background(), "n0nce")
	html := render(t, ctx, flowit.LibraryAll())
	script := scriptTag.FindString(html)
	assert.Contains(t, script, `src="`+flowit.BundleURL()+`"`)
	assert.Contains(t, script, `nonce="n0nce"`)
	assert.Contains(t, script, `integrity="`+releaseIntegrity(t)["flowit.iife.js"]+`"`)
	assert.Contains(t, html, "<link")

	// One set of files per page: whichever comes first wins, the other does nothing.
	both := render(t, templ.WithNonce(context.Background(), "x"), flowit.Library(), flowit.LibraryAll())
	assert.Equal(t, 1, strings.Count(both, "<script"))
}

// releaseIntegrity reads dist/integrity.txt, the file of the Flowit release ("name sha384-…" per line).
func releaseIntegrity(t *testing.T) map[string]string {
	t.Helper()
	b, err := fs.ReadFile(flowit.FS(), "integrity.txt")
	require.NoError(t, err)
	m := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Fields(l)
		require.Len(t, f, 2, l)
		m[f[0]] = f[1]
	}
	return m
}

func sri(b []byte) string {
	sum := sha512.Sum384(b)
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}

// The embedded files are the release's: every embedded script and stylesheet (the core, the bundle, the CSS
// and each plugin file) has the hash the release published, nothing embedded is unlisted, and the version
// file matches versions.Flowit. Run scripts/flowit-update.sh after changing the version.
func TestEmbeddedMatchesRelease(t *testing.T) {
	published := releaseIntegrity(t)
	var jsonSums map[string]string
	raw, err := fs.ReadFile(flowit.FS(), "integrity.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &jsonSums))
	assert.Equal(t, published, jsonSums, "integrity.json and integrity.txt say the same")

	embedded := 0
	require.NoError(t, fs.WalkDir(flowit.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !regexp.MustCompile(`\.(js|css)$`).MatchString(name) {
			return err
		}
		embedded++
		b, err := fs.ReadFile(flowit.FS(), name)
		require.NoError(t, err)
		want, ok := published[name]
		assert.True(t, ok, "%s is embedded but not in the release's integrity.txt", name)
		assert.Equal(t, want, sri(b), name)
		assert.Equal(t, want, flowit.Integrity(name), name)
		return nil
	}))
	// Core, bundle, CSS and at least the plugins the standard set and the demo need.
	assert.GreaterOrEqual(t, embedded, 3+len(flowit.Standard))
	for _, p := range append(append([]flowit.Plugin{}, flowit.Standard...), flowit.LOD, flowit.Status, flowit.Layout, flowit.Routing, flowit.Export, flowit.Subflows, flowit.Runner, flowit.Engine) {
		_, ok := published["plugins/"+string(p)+".iife.js"]
		assert.True(t, ok, "plugin file for %q is in the release", p)
		assert.NotEmpty(t, flowit.Integrity("plugins/"+string(p)+".iife.js"), "%q is embedded", p)
	}
	assert.NotEmpty(t, flowit.Integrity("plugins/blueprint.iife.js"), "blueprint mode loads its plugin from here")

	v, err := fs.ReadFile(flowit.FS(), "VERSION")
	require.NoError(t, err)
	assert.Equal(t, versions.Flowit, strings.TrimSpace(string(v)))
	assert.Equal(t, versions.Flowit, flowit.Version)
	for _, f := range []string{"flowit.core.iife.js", "flowit.iife.js"} {
		js, err := fs.ReadFile(flowit.FS(), f)
		require.NoError(t, err)
		assert.Contains(t, string(js), "flowit-editor", f)
		assert.Contains(t, string(js), "flowit v"+versions.Flowit, "the license banner of %s names the version", f)
	}
	lic, err := fs.ReadFile(flowit.FS(), "LICENSE")
	require.NoError(t, err)
	assert.Contains(t, string(lic), "MIT")
}

// The element of the embedded core knows every attribute the newer props set and every plugin token of the
// package: an attribute or token it does not know would be ignored (or reported as an unknown plugin) in the
// browser while the Go tests still pass.
func TestCoreKnowsAttributesAndPlugins(t *testing.T) {
	js, err := fs.ReadFile(flowit.FS(), "flowit.core.iife.js")
	require.NoError(t, err)
	core := string(js)
	for _, attr := range []string{"culling", "layout-direction", "reconnect-to-empty", "default-edge-type", "replace-on-max", "plugins"} {
		assert.Contains(t, core, `"`+attr+`"`, "attribute %s", attr)
	}
	for _, p := range append(append([]flowit.Plugin{}, flowit.Standard...), flowit.NodeResizer, flowit.LOD, flowit.Status, flowit.Layout,
		flowit.Routing, flowit.Export, flowit.Subflows, flowit.Runner, flowit.Engine) {
		assert.Contains(t, core, `"`+string(p)+`"`, "plugin token %s", p)
	}
	for _, v := range []flowit.ReconnectToEmpty{flowit.ReconnectDelete, flowit.ReconnectPalette} {
		assert.Contains(t, core, `"`+string(v)+`"`, "reconnect-to-empty value %s", v)
	}
	// The edge type orthogonal is registered by the routing plugin.
	routing, err := fs.ReadFile(flowit.FS(), "plugins/routing.iife.js")
	require.NoError(t, err)
	assert.Contains(t, string(routing), `"`+flowit.EdgeOrthogonal+`"`)
}

// The runner options reach the plugin under the keys it reads: each key RunnerOptions writes is one the embedded
// runner file knows (a misspelt key would be ignored in the browser), and the transports are its names.
func TestRunnerOptions(t *testing.T) {
	js, err := fs.ReadFile(flowit.FS(), "plugins/runner.iife.js")
	require.NoError(t, err)
	runner := string(js)
	all := flowit.RunnerOptions{Transport: flowit.TransportSSE, URL: "/u", StartURL: "/s", ControlURL: "/c/{runId}/{cmd}", LockWhileRunning: true, KeepStatus: true, OutputBadge: true, Resolve: true}.Map()
	assert.Len(t, all, 8, "every field is an option")
	for k := range all {
		if k != "transport" && k != "url" { // short words the minifier keeps anyway; the others must match exactly
			assert.Contains(t, runner, k, "option %s", k)
		}
	}
	assert.Equal(t, false, all["clearOnRun"], "KeepStatus turns clearing off")
	assert.Equal(t, true, all["resolve"], "Resolve is resolve: true, the resolver of the subflows plugin")
	assert.Contains(t, runner, ",flows:", "with resolve a server transport sends the subflows along as flow.flows")
	assert.Contains(t, runner, `{(runId|cmd)\}`, "the runner replaces {runId} and {cmd} in controlUrl (a regexp in the minified file)")
	for _, tr := range []string{flowit.TransportLocal, flowit.TransportSSE, flowit.TransportWebSocket} {
		assert.Contains(t, runner, `"`+tr+`"`, "transport %s", tr)
	}
	assert.Empty(t, flowit.RunnerOptions{}.Map(), "the zero value leaves Flowit's defaults")

	// RunnerSSE: POST to the base creates the run, the stream and the back channel are below it (the routes of
	// Flowit's Go engine: GET /stream, POST /{runId}/{cmd}).
	for _, base := range []string{"/runs/", "/runs"} {
		o := flowit.RunnerSSE(base)
		assert.Equal(t, flowit.TransportSSE, o.Transport)
		assert.Equal(t, "/runs/", o.StartURL)
		assert.Equal(t, "/runs/stream", o.URL)
		assert.Equal(t, "/runs/{runId}/{cmd}", o.ControlURL)
	}

	// In an editor the options are JSON under "runner".
	html := render(t, context.Background(), flowit.Editor(flowit.Props{Plugins: []flowit.Plugin{flowit.Runner},
		PluginOptions: map[flowit.Plugin]map[string]any{flowit.Runner: flowit.RunnerSSE("/runs/").Map()}}))
	var got map[string]map[string]any
	for _, m := range jsonScript.FindAllStringSubmatch(html, -1) {
		if strings.Contains(m[1], "data-plugin-options") {
			require.NoError(t, json.Unmarshal([]byte(m[2]), &got))
		}
	}
	assert.Equal(t, map[string]any{"transport": "sse", "startUrl": "/runs/", "url": "/runs/stream", "controlUrl": "/runs/{runId}/{cmd}"}, got["runner"])
}

func TestHandler(t *testing.T) {
	h := flowit.Handler()
	for url, typ := range map[string]string{flowit.ScriptURL(): "javascript", flowit.BundleURL(): "javascript", flowit.StylesheetURL(): "css", flowit.PluginURL(flowit.Layout): "javascript"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		assert.Equal(t, http.StatusOK, w.Code, url)
		assert.Contains(t, w.Header().Get("Content-Type"), typ, url)
		assert.Contains(t, w.Header().Get("Cache-Control"), "max-age=31536000", url)
		assert.NotEmpty(t, w.Body.Bytes())
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, flowit.Prefix+"nothing.js", nil))
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// Flowit looks for the plugin files in plugins/ next to the core script (new URL("plugins/", script.src)): that
// folder must be served under the core's own versioned address, or the editor fails to load its plugins.
func TestPluginsResolveRelativeToCore(t *testing.T) {
	core, err := url.Parse("http://app.test" + flowit.ScriptURL())
	require.NoError(t, err)
	rel, err := url.Parse("plugins/" + string(flowit.History) + ".iife.js")
	require.NoError(t, err)
	assert.Equal(t, "http://app.test"+flowit.PluginURL(flowit.History), core.ResolveReference(rel).String())

	w := httptest.NewRecorder()
	flowit.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, core.ResolveReference(rel).Path, nil))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Cache-Control"), "immutable")
}

func TestPrefix(t *testing.T) {
	old := flowit.Prefix
	defer func() { flowit.Prefix = old }()
	flowit.Prefix = "/assets/editor/"
	assert.True(t, strings.HasPrefix(flowit.ScriptURL(), "/assets/editor/"), flowit.ScriptURL())
	w := httptest.NewRecorder()
	flowit.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, flowit.StylesheetURL(), nil))
	assert.Equal(t, http.StatusOK, w.Code)
}
