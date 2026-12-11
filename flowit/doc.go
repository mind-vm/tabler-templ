package flowit

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Errors of Parse, Validate and ParseForm; test them with errors.Is.
var (
	ErrEmpty   = errors.New("flowit: empty document")
	ErrVersion = errors.New("flowit: unsupported document version")
	ErrInvalid = errors.New("flowit: invalid document")
)

// Doc is a Flowit document (FlowJSON): the nodes and edges of a graph and the viewport the editor shows.
// Doc is the form the editor posts back in its form field; Parse reads it.
type Doc struct {
	Version  int      `json:"version"` // always 1
	Nodes    []Node   `json:"nodes"`
	Edges    []Edge   `json:"edges"`
	Viewport Viewport `json:"viewport"`
}

// Position is a point on the editor's canvas, in flow pixels.
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Viewport is the pan and zoom of the canvas.
type Viewport struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Zoom float64 `json:"zoom"`
}

// Node is a node of the graph. Type "default" is a titled box (Data["label"]) with an input on the left and an
// output on the right; "blueprint" needs Props.Blueprint (see BlueprintData). With the Subflows plugin, "subflow"
// (SubflowNode) points to another document, and in that document "subflow-input" and "subflow-output" nodes
// (Data label and dataType) become the pins of the subflow node. Data is free JSON; its content comes from the
// browser, so treat it as input of the user.
type Node struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"`
	Position    Position       `json:"position"`
	Data        map[string]any `json:"data"`
	Width       *float64       `json:"width,omitempty"`
	Height      *float64       `json:"height,omitempty"`
	Draggable   *bool          `json:"draggable,omitempty"`
	Deletable   *bool          `json:"deletable,omitempty"`
	Connectable *bool          `json:"connectable,omitempty"`
	ParentID    string         `json:"parentId,omitempty"`
	ZIndex      *int           `json:"zIndex,omitempty"`
	// Layout hints for the layout plugin (Flowit 0.2.0); nil is none.
	Layout *NodeLayout `json:"layout,omitempty"`
}

// Placement of a node relative to its parent (the source of its first incoming edge) in NodeLayout.Place.
const (
	PlaceBefore = "before" // one rank before the parent
	PlaceAfter  = "after"  // one rank after the parent
	PlaceBelow  = "below"  // the parent's rank, right below it (beside it when laying out top to bottom)
)

// Values of NodeLayout.Rank besides a number.
const (
	RankFirst = "first"
	RankLast  = "last"
)

// NodeLayout are the hints a node gives the layout plugin; they are saved in the document. Hints win over the
// ranks that follow from the edges. Contradicting hints are resolved by the editor.
type NodeLayout struct {
	// Rank is RankFirst, RankLast or a fixed rank: a number from 0 (use RankAt).
	Rank any `json:"rank,omitempty"`
	// Place is PlaceBefore, PlaceAfter or PlaceBelow.
	Place string `json:"place,omitempty"`
	// SameRank is the ID of a node whose rank this node takes.
	SameRank string `json:"sameRank,omitempty"`
	// Fixed keeps the node where it is; the others are laid out around it.
	Fixed bool `json:"fixed,omitempty"`
	// Order is the position within the rank, 0 first.
	Order *int `json:"order,omitempty"`
}

// RankAt is the value of NodeLayout.Rank for a fixed rank n (from 0).
func RankAt(n int) any { return n }

// Edge connects a source handle of one node to a target handle of another.
type Edge struct {
	ID           string         `json:"id"`
	Source       string         `json:"source"`
	SourceHandle string         `json:"sourceHandle"`
	Target       string         `json:"target"`
	TargetHandle string         `json:"targetHandle"`
	Type         string         `json:"type,omitempty"` // bezier (default), straight, step, smoothstep; orthogonal needs the routing plugin (see Plugin)
	Label        string         `json:"label,omitempty"`
	Animated     bool           `json:"animated,omitempty"`
	MarkerEnd    string         `json:"markerEnd,omitempty"` // arrow, arrow-closed or none
	Data         map[string]any `json:"data,omitempty"`
	// Reconnectable false keeps the user from moving the edge's ends to other handles by dragging its grips
	// (Flowit 0.3.0); nil is the default, true. Scripts that call el.flow.updateEdge are not affected.
	Reconnectable *bool `json:"reconnectable,omitempty"`
}

// BlueprintTemplate is a node the search menu of blueprint mode offers (Props.Palette). The menu shows the
// templates with a pin that fits the one dragged, grouped by Category; typing filters by Title, Category and
// Keywords.
type BlueprintTemplate struct {
	ID       string   `json:"id"`                 // unique among the templates
	Title    string   `json:"title"`              // the entry in the menu, in the page's language
	Category string   `json:"category,omitempty"` // the group heading
	Keywords []string `json:"keywords,omitempty"` // more words the search finds it by
	// Type is the node type; empty is "blueprint".
	Type string `json:"type,omitempty"`
	// Data is the new node's Data; its pins decide whether the template fits the pin dragged.
	Data BlueprintData `json:"data"`
}

// PinType is a type of data pins in blueprint mode. "exec" (the flow of control) always exists.
type PinType struct {
	ID      string   `json:"id"`
	Label   string   `json:"label,omitempty"`
	Color   string   `json:"color,omitempty"`   // CSS colour; default from --flowit-pin-<id>
	Shape   string   `json:"shape,omitempty"`   // circle (default), square, diamond or exec
	Accepts []string `json:"accepts,omitempty"` // source types this type takes by conversion
}

// Pin is a connection point of a blueprint node.
type Pin struct {
	ID             string `json:"id"`
	Kind           string `json:"kind"` // "source" (output) or "target" (input)
	Side           string `json:"side"` // left, right, top or bottom
	DataType       string `json:"dataType,omitempty"`
	Label          string `json:"label,omitempty"`
	MaxConnections int    `json:"maxConnections,omitempty"`
}

// Field is an inline input of a blueprint node, shown while the pin it belongs to is not connected.
type Field struct {
	Pin     string   `json:"pin"`
	Kind    string   `json:"kind"` // text, number, checkbox or select
	Options []string `json:"options,omitempty"`
}

// BlueprintData is the Data of a node of type "blueprint".
type BlueprintData struct {
	Title    string         `json:"title,omitempty"`
	Subtitle string         `json:"subtitle,omitempty"`
	Color    string         `json:"color,omitempty"` // a Tabler colour name for the header
	Icon     string         `json:"icon,omitempty"`  // CSS classes of an icon, e.g. "ti ti-bolt"
	Pins     []Pin          `json:"pins"`
	Fields   []Field        `json:"fields,omitempty"`
	Values   map[string]any `json:"values,omitempty"` // inline values of unconnected data pins
	// Op names the engine node type that runs the node (data.op, plugin Runner); empty runs the type "blueprint".
	Op string `json:"op,omitempty"`
}

// Map is b as the free JSON object of Node.Data.
func (b BlueprintData) Map() map[string]any {
	raw, _ := json.Marshal(b)
	m := map[string]any{}
	_ = json.Unmarshal(raw, &m)
	return m
}

// ParseBlueprintData reads the Data of a blueprint node back into its typed form.
func ParseBlueprintData(n Node) (BlueprintData, error) {
	raw, err := json.Marshal(n.Data)
	if err != nil {
		return BlueprintData{}, err
	}
	var b BlueprintData
	if err := json.Unmarshal(raw, &b); err != nil {
		return BlueprintData{}, fmt.Errorf("flowit: node %q: %w", n.ID, err)
	}
	return b, nil
}

// DefaultNode is a node of type "default" with a title.
func DefaultNode(id string, x, y float64, label string) Node {
	return Node{ID: id, Type: "default", Position: Position{X: x, Y: y}, Data: map[string]any{"label": label}}
}

// BlueprintNode is a node of type "blueprint".
func BlueprintNode(id string, x, y float64, b BlueprintData) Node {
	return Node{ID: id, Type: "blueprint", Position: Position{X: x, Y: y}, Data: b.Map()}
}

// SubflowNode is a node of type "subflow" (plugin Subflows) that opens the document flowID; the editor gets it
// from the page's el.subflowResolver. Its pins come from that document and are kept in Data["pins"] by the editor.
func SubflowNode(id string, x, y float64, flowID, label string) Node {
	return Node{ID: id, Type: "subflow", Position: Position{X: x, Y: y}, Data: map[string]any{"flowId": flowID, "label": label}}
}

// Normalize returns d in the form the editor expects: version 1, empty lists instead of null, an empty Data
// object on every node, zoom 1 when it is 0.
func (d Doc) Normalize() Doc {
	d.Version = 1
	d.Nodes = append([]Node{}, d.Nodes...)
	for i := range d.Nodes {
		if d.Nodes[i].Data == nil {
			d.Nodes[i].Data = map[string]any{}
		}
		if d.Nodes[i].Type == "" {
			d.Nodes[i].Type = "default"
		}
	}
	d.Edges = append([]Edge{}, d.Edges...)
	if d.Viewport.Zoom == 0 {
		d.Viewport.Zoom = 1
	}
	return d
}

// Parse reads a document as the editor posts it. Unknown fields are ignored. It returns ErrEmpty for a blank
// string, ErrVersion for a version other than 1 and the JSON error for anything else that is not a document.
// It does not check the graph; see Validate.
func Parse(s string) (Doc, error) {
	if strings.TrimSpace(s) == "" {
		return Doc{}, ErrEmpty
	}
	var d Doc
	if err := json.Unmarshal([]byte(s), &d); err != nil {
		return Doc{}, fmt.Errorf("flowit: %w", err)
	}
	if d.Version != 1 {
		return Doc{}, fmt.Errorf("%w: %d", ErrVersion, d.Version)
	}
	return d.Normalize(), nil
}

// ParseForm reads and validates the document in the form field name (Props.Name) of the request.
func ParseForm(r *http.Request, name string) (Doc, error) {
	d, err := Parse(r.FormValue(name))
	if err != nil {
		return Doc{}, err
	}
	return d, d.Validate()
}

// Validate checks the graph: node and edge IDs are not empty and unique, every edge joins two nodes of the
// document, and the layout hints of the nodes have values the editor knows (a SameRank names a node of the
// document). The error wraps ErrInvalid. It cannot check handles of custom node types (the server does not know
// them), the size of the document (limit the request body with http.MaxBytesReader) or Data.
func (d Doc) Validate() error {
	nodes := make(map[string]bool, len(d.Nodes))
	for i, n := range d.Nodes {
		switch {
		case n.ID == "":
			return fmt.Errorf("%w: node %d has no id", ErrInvalid, i)
		case nodes[n.ID]:
			return fmt.Errorf("%w: duplicate node id %q", ErrInvalid, n.ID)
		}
		nodes[n.ID] = true
	}
	for _, n := range d.Nodes {
		if err := n.Layout.validate(n.ID, nodes); err != nil {
			return err
		}
	}
	edges := make(map[string]bool, len(d.Edges))
	for i, e := range d.Edges {
		switch {
		case e.ID == "":
			return fmt.Errorf("%w: edge %d has no id", ErrInvalid, i)
		case edges[e.ID]:
			return fmt.Errorf("%w: duplicate edge id %q", ErrInvalid, e.ID)
		case !nodes[e.Source]:
			return fmt.Errorf("%w: edge %q starts at the missing node %q", ErrInvalid, e.ID, e.Source)
		case !nodes[e.Target]:
			return fmt.Errorf("%w: edge %q ends at the missing node %q", ErrInvalid, e.ID, e.Target)
		}
		edges[e.ID] = true
	}
	return nil
}

// validate checks the hints of node id; nodes holds the IDs of the document.
func (l *NodeLayout) validate(id string, nodes map[string]bool) error {
	if l == nil {
		return nil
	}
	switch r := l.Rank.(type) {
	case nil, float64, int:
	case string:
		if r != RankFirst && r != RankLast {
			return fmt.Errorf("%w: node %q: layout rank is %q, not %q, %q or a number", ErrInvalid, id, r, RankFirst, RankLast)
		}
	default:
		return fmt.Errorf("%w: node %q: layout rank is not %q, %q or a number", ErrInvalid, id, RankFirst, RankLast)
	}
	switch l.Place {
	case "", PlaceBefore, PlaceAfter, PlaceBelow:
	default:
		return fmt.Errorf("%w: node %q: unknown layout place %q", ErrInvalid, id, l.Place)
	}
	if l.SameRank != "" && !nodes[l.SameRank] {
		return fmt.Errorf("%w: node %q: layout sameRank names the missing node %q", ErrInvalid, id, l.SameRank)
	}
	return nil
}
