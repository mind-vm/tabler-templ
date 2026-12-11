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

// startFlow is (6 + 4) waited, times 7, divided by 2: the result is 35.
func startFlow() flowit.Doc {
	link := func(id, from, fromPin, to, toPin string) flowit.Edge {
		return flowit.Edge{ID: id, Source: from, SourceHandle: fromPin, Target: to, TargetHandle: toPin}
	}
	return flowit.Doc{
		Nodes: []flowit.Node{
			flowit.BlueprintNode("six", 0, 0, numberNode(6)),
			flowit.BlueprintNode("four", 0, 140, numberNode(4)),
			flowit.BlueprintNode("add", 260, 40, binaryNode("Add", "purple", opAdd, 0)),
			flowit.BlueprintNode("wait", 520, 60, waitNode()),
			flowit.BlueprintNode("seven", 520, 200, numberNode(7)),
			flowit.BlueprintNode("multiply", 780, 80, binaryNode("Multiply", "purple", opMultiply, 1)),
			flowit.BlueprintNode("divide", 1040, 80, binaryNode("Divide", "purple", opDivide, 2)),
			flowit.BlueprintNode("result", 1300, 100, resultNode()),
		},
		Edges: []flowit.Edge{
			link("e1", "six", "out", "add", "a"),
			link("e2", "four", "out", "add", "b"),
			link("e3", "add", "out", "wait", "value"),
			link("e4", "wait", "out", "multiply", "a"),
			link("e5", "seven", "out", "multiply", "b"),
			link("e6", "multiply", "out", "divide", "a"),
			link("e7", "divide", "out", "result", "value"),
		},
	}
}
