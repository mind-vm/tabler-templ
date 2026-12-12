package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/mind-vm/tabler-templ/flowit"
)

// flowitState is what the page shows: the start documents of its editors and the answer to a post.
type flowitState struct {
	Flow, Blueprint flowit.Doc
	Posted          string // "flow" or "blueprint": the editor whose document came back
	Notice          string
	Err             bool
}

func flowitRoutes(mux *http.ServeMux) {
	mux.Handle("GET "+flowit.Prefix, flowit.Handler())
	mux.HandleFunc("GET /flowit", func(w http.ResponseWriter, r *http.Request) {
		flowitPage(flowitDefaults()).Render(r.Context(), w)
	})
	// The demo keeps nothing: it parses what the form posted and shows it as the editor's start document,
	// which proves the round trip.
	mux.HandleFunc("POST /flowit", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		st := flowitDefaults()
		for _, name := range []string{"flow", "blueprint"} {
			if r.FormValue(name) == "" {
				continue
			}
			doc, err := flowit.ParseForm(r, name)
			st.Posted = name
			if err != nil {
				st.Err, st.Notice = true, "Not saved: "+err.Error()
				w.WriteHeader(http.StatusUnprocessableEntity)
				break
			}
			st.Notice = "Saved: " + strconv.Itoa(len(doc.Nodes)) + " nodes, " + strconv.Itoa(len(doc.Edges)) + " edges"
			if name == "flow" {
				st.Flow = doc
			} else {
				st.Blueprint = doc
			}
		}
		flowitPage(st).Render(r.Context(), w)
	})
	mux.HandleFunc("GET /flowit/swap", func(w http.ResponseWriter, r *http.Request) {
		flowitSwapped().Render(r.Context(), w)
	})
	// The documents behind the subflow nodes: the page's el.subflowResolver fetches them from here.
	mux.HandleFunc("GET /flowit/flows/{id}", func(w http.ResponseWriter, r *http.Request) {
		doc, ok := flowitSubflows()[r.PathValue("id")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(doc.Normalize())
	})
}

func flowitDefaults() flowitState {
	return flowitState{Flow: flowitWorkflow(), Blueprint: flowitBlueprint()}
}

// flowitWorkflow is an order process. Its first edge cannot be moved to other handles (Reconnectable false);
// the others can, by the grips at their ends.
func flowitWorkflow() flowit.Doc {
	edge := func(id, from, to string) flowit.Edge {
		return flowit.Edge{ID: id, Source: from, SourceHandle: "out", Target: to, TargetHandle: "in"}
	}
	fixed := edge("e1", "received", "payment")
	fixed.Reconnectable = new(bool)
	return flowit.Doc{
		Nodes: []flowit.Node{
			flowit.DefaultNode("received", 0, 80, "Order received"),
			flowit.DefaultNode("payment", 260, 80, "Check payment"),
			flowit.DefaultNode("ship", 520, 0, "Ship"),
			flowit.DefaultNode("cancel", 520, 160, "Cancel"),
		},
		Edges: []flowit.Edge{fixed, edge("e2", "payment", "ship"), edge("e3", "payment", "cancel")},
	}
}

// flowitScattered is a graph whose nodes lie anywhere; the layout plugin orders them by their edges.
func flowitScattered() flowit.Doc {
	edge := func(id, from, to string) flowit.Edge {
		return flowit.Edge{ID: id, Source: from, SourceHandle: "out", Target: to, TargetHandle: "in"}
	}
	notify := flowit.DefaultNode("notify", 20, 10, "Notify")
	notify.Layout = &flowit.NodeLayout{Place: flowit.PlaceBelow}
	return flowit.Doc{
		Nodes: []flowit.Node{
			flowit.DefaultNode("start", 330, 190, "Start"),
			flowit.DefaultNode("check", 40, 150, "Check"),
			flowit.DefaultNode("approve", 200, 10, "Approve"),
			flowit.DefaultNode("reject", 420, 20, "Reject"),
			notify,
			flowit.DefaultNode("done", 90, 250, "Done"),
		},
		Edges: []flowit.Edge{edge("l1", "start", "check"), edge("l2", "check", "approve"), edge("l3", "check", "reject"),
			edge("l4", "check", "notify"), edge("l5", "approve", "done"), edge("l6", "reject", "done")},
	}
}

// flowitRouted is a pipeline whose long edges have to go around the nodes in between: the routing plugin draws
// them at right angles (default edge type orthogonal).
func flowitRouted() flowit.Doc {
	edge := func(id, from, to string) flowit.Edge {
		return flowit.Edge{ID: id, Source: from, SourceHandle: "out", Target: to, TargetHandle: "in"}
	}
	return flowit.Doc{
		Nodes: []flowit.Node{
			flowit.DefaultNode("load", 0, 60, "Load"),
			flowit.DefaultNode("clean", 220, 60, "Clean"),
			flowit.DefaultNode("check", 440, 60, "Check"),
			flowit.DefaultNode("report", 660, 60, "Report"),
			flowit.DefaultNode("audit", 330, 180, "Audit"),
		},
		Edges: []flowit.Edge{edge("r1", "load", "clean"), edge("r2", "clean", "check"), edge("r3", "check", "report"),
			edge("r4", "load", "report"), edge("r5", "load", "audit"), edge("r6", "audit", "report")},
	}
}

// The workflow is a small graph that fills its editor: without the minimap, which would sit on a node. The
// blueprint editor has the whole standard set.
var flowitFlowPlugins = []flowit.Plugin{flowit.Controls, flowit.History, flowit.BoxSelect, flowit.HelperLines, flowit.Clipboard, flowit.ContextMenu}

var flowitPinTypes = []flowit.PinType{
	{ID: "exec", Label: "Flow"},
	{ID: "boolean", Label: "Boolean", Shape: "diamond"},
	{ID: "number", Label: "Number", Accepts: []string{"boolean"}},
	{ID: "string", Label: "Text", Accepts: []string{"number", "boolean"}},
}

func flowitIn(id, dt, label string) flowit.Pin {
	return flowit.Pin{ID: id, Kind: "target", Side: "left", DataType: dt, Label: label}
}

func flowitOut(id, dt, label string) flowit.Pin {
	return flowit.Pin{ID: id, Kind: "source", Side: "right", DataType: dt, Label: label}
}

// The nodes of the blueprint editor, also offered by its search menu.
func flowitLLM() flowit.BlueprintData {
	return flowit.BlueprintData{Title: "LLM call", Subtitle: "Language model", Color: "purple", Icon: "ti ti-sparkles",
		Pins:   []flowit.Pin{flowitIn("exec", "exec", ""), flowitIn("prompt", "string", "Prompt"), flowitOut("then", "exec", ""), flowitOut("answer", "string", "Answer")},
		Fields: []flowit.Field{{Pin: "prompt", Kind: "text"}}, Values: map[string]any{"prompt": "Summarise the message"}}
}

func flowitBranch() flowit.BlueprintData {
	return flowit.BlueprintData{Title: "Branch", Color: "orange", Icon: "ti ti-git-fork",
		Pins:   []flowit.Pin{flowitIn("exec", "exec", ""), flowitIn("condition", "boolean", "Condition"), flowitOut("true", "exec", "True"), flowitOut("false", "exec", "False")},
		Fields: []flowit.Field{{Pin: "condition", Kind: "checkbox"}}, Values: map[string]any{"condition": true}}
}

func flowitSend() flowit.BlueprintData {
	return flowit.BlueprintData{Title: "Send answer", Color: "blue", Icon: "ti ti-send",
		Pins: []flowit.Pin{flowitIn("exec", "exec", ""), flowitIn("text", "string", "Text")}}
}

// flowitPalette is the search menu of the blueprint editor: a pin dragged into empty space, the space key or an
// edge end dropped there (ReconnectPalette) opens it.
var flowitPalette = []flowit.BlueprintTemplate{
	{ID: "llm", Title: "LLM call", Category: "AI", Keywords: []string{"model", "prompt"}, Data: flowitLLM()},
	{ID: "branch", Title: "Branch", Category: "Flow", Keywords: []string{"if"}, Data: flowitBranch()},
	{ID: "send", Title: "Send answer", Category: "Output", Keywords: []string{"reply"}, Data: flowitSend()},
}

func flowitBlueprint() flowit.Doc {
	out := flowitOut
	link := func(id, from, fromPin, to, toPin string) flowit.Edge {
		return flowit.Edge{ID: id, Source: from, SourceHandle: fromPin, Target: to, TargetHandle: toPin}
	}
	return flowit.Doc{
		Nodes: []flowit.Node{
			flowit.BlueprintNode("start", 0, 40, flowit.BlueprintData{Title: "On request", Subtitle: "Event", Color: "green", Icon: "ti ti-bolt",
				Pins: []flowit.Pin{out("then", "exec", ""), out("message", "string", "Message")}}),
			flowit.BlueprintNode("llm", 300, 20, flowitLLM()),
			flowit.BlueprintNode("branch", 620, 20, flowitBranch()),
			flowit.BlueprintNode("send", 920, 20, flowitSend()),
		},
		Edges: []flowit.Edge{
			link("b1", "start", "then", "llm", "exec"),
			link("b2", "start", "message", "llm", "prompt"),
			link("b3", "llm", "then", "branch", "exec"),
			link("b4", "branch", "true", "send", "exec"),
			link("b5", "llm", "answer", "send", "text"),
		},
	}
}

// flowitOpNode is a default node that the browser engine runs as the node type op (data.op), with inline input
// values (data.values).
func flowitOpNode(id string, x, y float64, label, op string, values map[string]any) flowit.Node {
	n := flowit.DefaultNode(id, x, y, label)
	n.Data["op"] = op
	if values != nil {
		n.Data["values"] = values
	}
	return n
}

// flowitPriced is a flow with a subflow node: the net price goes into "Gross price", whose document (flow ID
// "gross", see flowitSubflows) adds the tax and rounds; the total shows what comes out. The node's pins are the
// ports of that document; the subflows plugin keeps them up to date, here they are given so the edges show from
// the start.
func flowitPriced() flowit.Doc {
	edge := func(id, from, fromPin, to, toPin string) flowit.Edge {
		return flowit.Edge{ID: id, Source: from, SourceHandle: fromPin, Target: to, TargetHandle: toPin}
	}
	gross := flowit.SubflowNode("vat", 260, 40, "gross", "Gross price")
	gross.Data["pins"] = []flowit.Pin{
		{ID: "net", Kind: "target", Side: "left", Label: "Net"},
		{ID: "gross", Kind: "source", Side: "right", Label: "Gross"},
	}
	return flowit.Doc{
		Nodes: []flowit.Node{
			flowitOpNode("price", 0, 60, "Net price", "const", map[string]any{"value": 40}),
			gross,
			flowitOpNode("total", 540, 60, "Total", "show", nil),
		},
		Edges: []flowit.Edge{edge("p1", "price", "out", "vat", "net"), edge("p2", "vat", "gross", "total", "in")},
	}
}

// flowitSubflows are the documents behind subflow nodes by flow ID. In "gross" the port nodes subflow-input and
// subflow-output become the pins of the subflow node (pin ID = node ID).
func flowitSubflows() map[string]flowit.Doc {
	edge := func(id, from, to string) flowit.Edge {
		return flowit.Edge{ID: id, Source: from, SourceHandle: "out", Target: to, TargetHandle: "in"}
	}
	return map[string]flowit.Doc{
		"gross": {
			Nodes: []flowit.Node{
				{ID: "net", Type: "subflow-input", Position: flowit.Position{X: 0, Y: 40}, Data: map[string]any{"label": "Net"}},
				flowitOpNode("tax", 220, 40, "Add 19% tax", "tax", map[string]any{"rate": 19}),
				flowitOpNode("round", 440, 40, "Round", "round", nil),
				{ID: "gross", Type: "subflow-output", Position: flowit.Position{X: 660, Y: 40}, Data: map[string]any{"label": "Gross"}},
			},
			Edges: []flowit.Edge{edge("g1", "net", "tax"), edge("g2", "tax", "round"), edge("g3", "round", "gross")},
		},
	}
}
