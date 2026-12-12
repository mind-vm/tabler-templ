package main

import "github.com/mind-vm/tabler-templ/flowit"

// The engine node types (BlueprintData.Op).
const (
	opNumber   = "number"
	opAdd      = "add"
	opMultiply = "multiply"
	opDivide   = "divide"
	opWait     = "wait"
	opResult   = "result"
)

// pinTypes: every data pin carries a number.
var pinTypes = []flowit.PinType{{ID: "number", Label: "Number"}}

func in(id, label string) flowit.Pin {
	return flowit.Pin{ID: id, Kind: "target", Side: "left", DataType: "number", Label: label, MaxConnections: 1}
}

func out(id, label string) flowit.Pin {
	return flowit.Pin{ID: id, Kind: "source", Side: "right", DataType: "number", Label: label}
}

// The nodes the palette offers and the start flow uses. Inputs with a field take a number when they are not
// connected.
func numberNode(v float64) flowit.BlueprintData {
	return flowit.BlueprintData{Title: "Number", Color: "green", Op: opNumber,
		Pins:   []flowit.Pin{in("value", "Value"), out("out", "")},
		Fields: []flowit.Field{{Pin: "value", Kind: "number"}}, Values: map[string]any{"value": v}}
}

func binaryNode(title, color, op string, b float64) flowit.BlueprintData {
	return flowit.BlueprintData{Title: title, Color: color, Op: op,
		Pins:   []flowit.Pin{in("a", "A"), in("b", "B"), out("out", "")},
		Fields: []flowit.Field{{Pin: "a", Kind: "number"}, {Pin: "b", Kind: "number"}}, Values: map[string]any{"a": 0.0, "b": b}}
}

func waitNode() flowit.BlueprintData {
	return flowit.BlueprintData{Title: "Wait", Subtitle: "Slow on purpose", Color: "orange", Op: opWait,
		Pins: []flowit.Pin{in("value", "Value"), out("out", "")}}
}

func resultNode() flowit.BlueprintData {
	return flowit.BlueprintData{Title: "Result", Color: "blue", Op: opResult, Pins: []flowit.Pin{in("value", "Value")}}
}

// palette is the node search of the editor (space key, or a pin dragged into empty space).
var palette = []flowit.BlueprintTemplate{
	{ID: "number", Title: "Number", Category: "Input", Data: numberNode(1)},
	{ID: "add", Title: "Add", Category: "Math", Keywords: []string{"plus", "sum"}, Data: binaryNode("Add", "purple", opAdd, 0)},
	{ID: "multiply", Title: "Multiply", Category: "Math", Keywords: []string{"times"}, Data: binaryNode("Multiply", "purple", opMultiply, 1)},
	{ID: "divide", Title: "Divide", Category: "Math", Data: binaryNode("Divide", "purple", opDivide, 1)},
	{ID: "wait", Title: "Wait", Category: "Flow", Keywords: []string{"slow", "delay"}, Data: waitNode()},
	{ID: "result", Title: "Result", Category: "Output", Data: resultNode()},
}

// The subflow "Times seven" (flow ID subflowTimes): its port nodes subflow-input "value" and subflow-output
// "product" become the pins of the subflow node (pin ID = node ID, dataType number so the typed pins connect).
const (
	subflowTimes   = "times-seven"
	portValue      = "value"
	portProduct    = "product"
	typeSubflowIn  = "subflow-input"
	typeSubflowOut = "subflow-output"
)

func link(id, from, fromPin, to, toPin string) flowit.Edge {
	return flowit.Edge{ID: id, Source: from, SourceHandle: fromPin, Target: to, TargetHandle: toPin}
}

// startFlow is (6 + 4) waited, times 7 in the subflow "Times seven", divided by 2: the result is 35. The subflow
// node's pins are given in Data["pins"] so its edges show before the Subflows plugin has loaded its document
// (the plugin keeps them up to date).
func startFlow() flowit.Doc {
	times := flowit.SubflowNode("times", 780, 80, subflowTimes, "Times seven")
	times.Data["color"] = "purple"
	times.Data["pins"] = []flowit.Pin{
		{ID: portValue, Kind: "target", Side: "left", DataType: "number", Label: "Value"},
		{ID: portProduct, Kind: "source", Side: "right", DataType: "number", Label: "Product"},
	}
	return flowit.Doc{
		Nodes: []flowit.Node{
			flowit.BlueprintNode("six", 0, 0, numberNode(6)),
			flowit.BlueprintNode("four", 0, 140, numberNode(4)),
			flowit.BlueprintNode("add", 260, 40, binaryNode("Add", "purple", opAdd, 0)),
			flowit.BlueprintNode("wait", 520, 60, waitNode()),
			times,
			flowit.BlueprintNode("divide", 1040, 80, binaryNode("Divide", "purple", opDivide, 2)),
			flowit.BlueprintNode("result", 1300, 100, resultNode()),
		},
		Edges: []flowit.Edge{
			link("e1", "six", "out", "add", "a"),
			link("e2", "four", "out", "add", "b"),
			link("e3", "add", "out", "wait", "value"),
			link("e4", "wait", "out", "times", portValue),
			link("e5", "times", portProduct, "divide", "a"),
			link("e6", "divide", "out", "result", "value"),
		},
	}
}

// subflows are the documents behind subflow nodes, by flow ID; GET /flows/{id} serves them to the editor's
// el.subflowResolver. The server does not run them from here: the runner sends the documents it has along with
// each run (flow.flows), so a subflow edited in the page runs as edited.
func subflows() map[string]flowit.Doc {
	return map[string]flowit.Doc{
		subflowTimes: {
			Nodes: []flowit.Node{
				{ID: portValue, Type: typeSubflowIn, Position: flowit.Position{X: 0, Y: 40},
					Data: map[string]any{"label": "Value", "dataType": "number"}},
				flowit.BlueprintNode("multiply", 260, 20, binaryNode("Multiply", "purple", opMultiply, 7)),
				{ID: portProduct, Type: typeSubflowOut, Position: flowit.Position{X: 540, Y: 40},
					Data: map[string]any{"label": "Product", "dataType": "number"}},
			},
			Edges: []flowit.Edge{
				link("s1", portValue, "out", "multiply", "a"),
				link("s2", "multiply", "out", portProduct, "in"),
			},
		},
	}
}
