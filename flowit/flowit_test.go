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
		Plugins:    []flowit.Plugin{flowit.Controls, flowit.History, flowit.Controls, flowit.MiniMap},
		Attributes: templ.Attributes{"data-x": "1"},
	}))
	tag := editorTag.FindString(html)
	for _, want := range []string{`id="f"`, `name="flow"`, `height="480px"`, ` readonly`, ` fit-view`, ` blueprint`, ` replace-on-max`,
		`snap-grid="20"`, `min-zoom="0.25"`, `max-zoom="2"`, `background="lines"`, `class="mb-3"`, `data-x="1"`,
		`plugins="controls history minimap"`} {
		assert.Contains(t, tag, want)
	}
	assert.NotContains(t, tag, "style=", "a style attribute fails under a strict CSP; the height is an attribute")
}

func TestEditorDefaultsAreBare(t *testing.T) {
	tag := editorTag.FindString(render(t, context.Background(), flowit.Editor(flowit.Props{})))
	for _, absent := range []string{"plugins=", "height=", "readonly", "fit-view", "blueprint", "replace-on-max", "snap-grid", "zoom=", "name=", "background=", "style="} {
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

func TestLibrary(t *testing.T) {
	ctx := templ.WithNonce(context.Background(), "n0nce")
	// Twice in one page: one link and one script.
	html := render(t, ctx, flowit.Library(), flowit.Library())
	assert.Equal(t, 1, strings.Count(html, "<link"))
	assert.Equal(t, 1, strings.Count(html, "<script"))
	script := regexp.MustCompile(`<script[^>]*>`).FindString(html)
	assert.Contains(t, script, `nonce="n0nce"`)
	// With defer the script runs after parsing, builds the editors before window.Flowit (the plugins) exists
	// and they come up without controls and blueprint (found in the browser check, Flowit 0.1.0).
	assert.NotContains(t, script, "defer")
	assert.NotContains(t, script, "async")
	assert.Contains(t, script, `src="`+flowit.ScriptURL()+`"`)
	assert.Contains(t, html, `href="`+flowit.StylesheetURL()+`"`)

	// The integrity values are those the Flowit release published, not recomputed from the code under test.
	want := releaseIntegrity(t)
	assert.Contains(t, script, `integrity="`+want["flowit.iife.js"]+`"`)
	assert.Contains(t, regexp.MustCompile(`<link[^>]*>`).FindString(html), `integrity="`+want["flowit.css"]+`"`)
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

// The embedded files are the release's: their hashes are the published ones, the version file matches
// versions.Flowit, and the script is the editor's. Run scripts/flowit-update.sh after changing the version.
func TestEmbeddedMatchesRelease(t *testing.T) {
	for name, want := range releaseIntegrity(t) {
		b, err := fs.ReadFile(flowit.FS(), name)
		require.NoError(t, err, name)
		sum := sha512.Sum384(b)
		assert.Equal(t, want, "sha384-"+base64.StdEncoding.EncodeToString(sum[:]), name)
	}
	v, err := fs.ReadFile(flowit.FS(), "VERSION")
	require.NoError(t, err)
	assert.Equal(t, versions.Flowit, strings.TrimSpace(string(v)))
	assert.Equal(t, versions.Flowit, flowit.Version)
	js, err := fs.ReadFile(flowit.FS(), "flowit.iife.js")
	require.NoError(t, err)
	assert.Contains(t, string(js), "flowit-editor")
	assert.Contains(t, string(js), "flowit v"+versions.Flowit, "the license banner names the version")
	lic, err := fs.ReadFile(flowit.FS(), "LICENSE")
	require.NoError(t, err)
	assert.Contains(t, string(lic), "MIT")
}

func TestHandler(t *testing.T) {
	h := flowit.Handler()
	for url, typ := range map[string]string{flowit.ScriptURL(): "javascript", flowit.StylesheetURL(): "css"} {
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

func TestPrefix(t *testing.T) {
	old := flowit.Prefix
	defer func() { flowit.Prefix = old }()
	flowit.Prefix = "/assets/editor/"
	assert.True(t, strings.HasPrefix(flowit.ScriptURL(), "/assets/editor/"), flowit.ScriptURL())
	w := httptest.NewRecorder()
	flowit.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, flowit.StylesheetURL(), nil))
	assert.Equal(t, http.StatusOK, w.Code)
}
