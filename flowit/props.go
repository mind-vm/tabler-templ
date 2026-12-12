package flowit

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
)

// Props configure Editor. The zero value is an empty editor of 400px height without plugins.
type Props struct {
	ID   string
	Name string // the form field that holds the current document as JSON (hidden input); read it with ParseForm
	Doc  Doc    // the start document; the zero value is an empty one
	// Raw is a stored document as it is: it wins over Doc, is compacted and escaped for HTML, and keeps
	// fields Doc does not know. It must be valid JSON.
	Raw        json.RawMessage
	Height     string // a CSS length ("480px", "60vh"); default 400px. Set by a script, not by style=
	Readonly   bool
	FitView    bool // fit the document into the view when the editor is built (not in a hidden container)
	Background Background
	SnapGrid   int     // grid size in pixels; 0 is off
	MinZoom    float64 // 0 is Flowit's default
	MaxZoom    float64 // 0 is Flowit's default
	// Label is the aria-label; default kit.Messages.FlowEditor.
	Label string
	// Blueprint turns on the blueprint mode: nodes of type "blueprint" with typed pins (see BlueprintData).
	Blueprint bool
	PinTypes  []PinType // the pin types of blueprint mode; ignored without Blueprint
	// Palette are the node templates of the search menu of blueprint mode: a pin dragged into empty space (and
	// the space key) opens it, and with ReconnectPalette an edge end dropped there too. Ignored without
	// Blueprint. They go to the editor as {"blueprint": {"palette": …}} in the plugin options; other options of
	// blueprint mode (quickAddKey, allowCycles, reroute) can go in PluginOptions["blueprint"].
	Palette []BlueprintTemplate
	// ReplaceOnMax lets a connection dragged to an input that is taken replace the old edge.
	ReplaceOnMax bool
	// ReconnectToEmpty is what happens when the user drags an end of the selected edge (Flowit 0.3.0: grips at
	// both ends, or R and Shift+R) and drops it on empty canvas; the default keeps the edge. An edge with
	// Reconnectable false has no grips.
	ReconnectToEmpty ReconnectToEmpty
	// Culling leaves nodes outside the view out of the DOM; the default is automatic from 1000 nodes on. CullingOff
	// keeps every node findable in the DOM (tests, scripts) in large graphs.
	Culling Culling
	// DefaultEdgeType is the type of edges without Edge.Type (EdgeOrthogonal needs Routing in Plugins); empty is
	// Flowit's default, bezier.
	DefaultEdgeType string
	// LayoutDirection is the direction of the layout plugin; the default is left to right. It does nothing
	// without Layout in Plugins.
	LayoutDirection LayoutDirection
	// PluginOptions are options of plugins by name, for example {"controls": {"showLayout": true}} adds the
	// layout button to the controls. They are JSON in a script of the editor (never executed).
	PluginOptions map[Plugin]map[string]any
	Plugins       []Plugin // none by default; Standard is the usual set. The editor loads their files itself
	Class         string
	Attributes    templ.Attributes
}

func editorAttrs(ctx context.Context, p Props) templ.Attributes {
	a := templ.Attributes{}
	set := func(k, v string) {
		if v != "" {
			a[k] = v
		}
	}
	set("id", p.ID)
	set("class", p.Class)
	set("name", p.Name)
	set("height", p.Height)
	set("background", string(p.Background))
	set("plugins", pluginTokens(p.Plugins))
	set("culling", string(p.Culling))
	set("layout-direction", string(p.LayoutDirection))
	set("reconnect-to-empty", string(p.ReconnectToEmpty))
	set("default-edge-type", p.DefaultEdgeType)
	label := p.Label
	if label == "" {
		label = kit.T(ctx).FlowEditor
	}
	set("aria-label", label)
	if p.SnapGrid > 0 {
		a["snap-grid"] = strconv.Itoa(p.SnapGrid)
	}
	if p.MinZoom > 0 {
		a["min-zoom"] = strconv.FormatFloat(p.MinZoom, 'g', -1, 64)
	}
	if p.MaxZoom > 0 {
		a["max-zoom"] = strconv.FormatFloat(p.MaxZoom, 'g', -1, 64)
	}
	for k, on := range map[string]bool{"readonly": p.Readonly, "fit-view": p.FitView, "blueprint": p.Blueprint, "replace-on-max": p.ReplaceOnMax} {
		if on {
			a[k] = true
		}
	}
	for k, v := range p.Attributes {
		a[k] = v
	}
	return a
}

// docScript is the start document in a script element (type application/json, never executed). json escapes
// <, > and &, so no content can close the element.
func docScript(p Props) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		var body []byte
		if len(p.Raw) > 0 {
			var buf bytes.Buffer
			if err := json.Compact(&buf, p.Raw); err != nil {
				return err
			}
			var esc bytes.Buffer
			json.HTMLEscape(&esc, buf.Bytes())
			body = esc.Bytes()
		} else {
			var err error
			if body, err = json.Marshal(p.Doc.Normalize()); err != nil {
				return err
			}
		}
		return writeJSON(w, "", body)
	})
}

// pinTypesScript is the pin types of blueprint mode, in a script the editor finds by data-pin-types.
func pinTypesScript(p Props) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if !p.Blueprint || len(p.PinTypes) == 0 {
			return nil
		}
		body, err := json.Marshal(p.PinTypes)
		if err != nil {
			return err
		}
		return writeJSON(w, " data-pin-types", body)
	})
}

// Transports of RunnerOptions.Transport.
const (
	TransportLocal     = "local"     // Flowit's reference engine in the browser (el.engineNodeTypes), the default
	TransportSSE       = "sse"       // a server streams the run as Server-Sent Events
	TransportWebSocket = "websocket" // a server runs it over a WebSocket at URL
)

// RunnerOptions are the JSON options of the Runner plugin; put Map() in Props.PluginOptions[Runner]. Options
// that are functions (control, a transport of one's own) need a page script.
//
// Over SSE the runner names the run itself (runId) and, with StartURL, creates it first by POST
// {runId, flow, inputs, step} as JSON and then opens URL?runId=…; without StartURL the flow goes into the query
// of URL. With ControlURL (Flowit 0.5.1) it posts stop, step and resume there, so all three work without a
// script; without it only stop does (the stream is closed, the server stops the run).
//
// With Resolve (Flowit 0.6.0) the engine runs nodes of type "subflow" (SubflowNode) itself, each as a level of
// its own: the runner takes the documents from the Subflows plugin (put Subflows in Props.Plugins; its page
// script sets el.subflowResolver). Locally it hands them to the engine per run; over SSE or WebSocket it loads
// every reachable subflow before the start and sends them along as flow.flows ({flowId: document}), which a
// server needs a resolver for (Flowit's Go engine v0.3.0: engine.TakeBundle(&req.Flow) in sse.Options.Prepare
// and Source gives each run the subflows it brought, see examples/flowrun). Status shows the level open in the
// editor. Since 0.6.0 the outputs of el.run()'s result hold only the start level; messages of inner levels
// (flowit:runmessage, node.output) carry path, the IDs of the subflow nodes down to that level. Since 0.6.1 the
// element keeps the outputs of the last run: el.runOutputs (start level) and el.outputsAt(path) (a level inside a
// subflow, e.g. el.outputsAt(["times"])). A resolve function of one's own is not JSON and needs a page script.
type RunnerOptions struct {
	Transport        string `json:"transport,omitempty"`        // TransportLocal (default), TransportSSE or TransportWebSocket
	URL              string `json:"url,omitempty"`              // the stream (SSE) or socket (WebSocket) address
	StartURL         string `json:"startUrl,omitempty"`         // SSE only: create the run by POST here first
	ControlURL       string `json:"controlUrl,omitempty"`       // SSE only: POST stop, step and resume here; {runId} and {cmd} are replaced
	LockWhileRunning bool   `json:"lockWhileRunning,omitempty"` // read-only while a run lasts
	KeepStatus       bool   `json:"-"`                          // keep the status of the last run when a new one starts (clearOnRun false)
	OutputBadge      bool   `json:"outputBadge,omitempty"`      // the output values as a badge on each finished node
	Resolve          bool   `json:"resolve,omitempty"`          // run subflow nodes in the engine with the documents of the Subflows plugin (resolve: true)
}

// RunnerSSE are the options for a server that serves SSE runs the way Flowit's Go engine does under base
// ("/runs/"): POST base to create a run, GET base+"stream" to stream it, POST base+"{runId}/{cmd}" to stop,
// step or resume it.
func RunnerSSE(base string) RunnerOptions {
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return RunnerOptions{Transport: TransportSSE, StartURL: base, URL: base + "stream", ControlURL: base + "{runId}/{cmd}"}
}

// Map is o as the plugin options of Runner.
func (o RunnerOptions) Map() map[string]any {
	raw, _ := json.Marshal(o)
	m := map[string]any{}
	_ = json.Unmarshal(raw, &m)
	if o.KeepStatus {
		m["clearOnRun"] = false
	}
	return m
}

// blueprintKey is the key of blueprint mode's options in data-plugin-options (blueprint is an attribute, not a
// plugin token).
const blueprintKey Plugin = "blueprint"

// pluginOptionsScript is Props.PluginOptions (with Props.Palette under blueprint) in a script the editor finds by
// data-plugin-options.
func pluginOptionsScript(p Props) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		opts := make(map[Plugin]map[string]any, len(p.PluginOptions)+1)
		for k, v := range p.PluginOptions {
			opts[k] = v
		}
		if p.Blueprint && len(p.Palette) > 0 {
			bp := map[string]any{}
			for k, v := range opts[blueprintKey] {
				bp[k] = v
			}
			bp["palette"] = p.Palette
			opts[blueprintKey] = bp
		}
		if len(opts) == 0 {
			return nil
		}
		body, err := json.Marshal(opts)
		if err != nil {
			return err
		}
		return writeJSON(w, " data-plugin-options", body)
	})
}

func writeJSON(w io.Writer, attr string, body []byte) error {
	for _, s := range [][]byte{[]byte(`<script type="application/json"` + attr + `>`), body, []byte(`</script>`)} {
		if _, err := w.Write(s); err != nil {
			return err
		}
	}
	return nil
}
