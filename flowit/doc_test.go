package flowit_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/flowit"
)

func TestParseRoundTrip(t *testing.T) {
	z, bp := 3, flowit.BlueprintData{
		Title: "LLM call", Color: "purple",
		Pins:   []flowit.Pin{{ID: "exec", Kind: "target", Side: "left", DataType: "exec"}, {ID: "prompt", Kind: "target", Side: "left", DataType: "string", MaxConnections: 1}},
		Fields: []flowit.Field{{Pin: "prompt", Kind: "select", Options: []string{"a", "b"}}},
		Values: map[string]any{"prompt": "Summarise"},
	}
	child := flowit.DefaultNode("child", 5, 5, "in group")
	child.ParentID, child.ZIndex = "group", &z
	in := flowit.Doc{
		Nodes:    []flowit.Node{flowit.DefaultNode("group", 0, 0, "Group"), child, flowit.BlueprintNode("llm", 10, 20, bp)},
		Edges:    []flowit.Edge{{ID: "e1", Source: "group", SourceHandle: "out", Target: "llm", TargetHandle: "exec", Label: "go", MarkerEnd: "arrow"}},
		Viewport: flowit.Viewport{Zoom: 2},
	}.Normalize()
	raw, err := json.Marshal(in)
	require.NoError(t, err)
	out, err := flowit.Parse(string(raw))
	require.NoError(t, err)
	assert.Equal(t, in, out)
	assert.Equal(t, "group", out.Nodes[1].ParentID)
	assert.Equal(t, 3, *out.Nodes[1].ZIndex)
	back, err := flowit.ParseBlueprintData(out.Nodes[2])
	require.NoError(t, err)
	assert.Equal(t, bp, back)
}

func TestParseErrors(t *testing.T) {
	_, err := flowit.Parse("  \n")
	assert.ErrorIs(t, err, flowit.ErrEmpty)
	_, err = flowit.Parse(`{"version":2,"nodes":[],"edges":[]}`)
	assert.ErrorIs(t, err, flowit.ErrVersion)
	_, err = flowit.Parse(`{"nodes":[],"edges":[]}`)
	assert.ErrorIs(t, err, flowit.ErrVersion, "no version is not version 1")
	_, err = flowit.Parse(`{"version":1,"nodes":`)
	assert.Error(t, err)
	assert.False(t, errors.Is(err, flowit.ErrEmpty) || errors.Is(err, flowit.ErrVersion))
	d, err := flowit.Parse(`{"version":1,"nodes":[],"edges":[],"viewport":{"x":0,"y":0,"zoom":1},"future":{"a":1}}`)
	assert.NoError(t, err, "unknown fields are allowed")
	assert.NotNil(t, d.Nodes)
}

func TestValidate(t *testing.T) {
	a, b := flowit.DefaultNode("a", 0, 0, "A"), flowit.DefaultNode("b", 0, 0, "B")
	edge := flowit.Edge{ID: "e", Source: "a", Target: "b"}
	for name, tc := range map[string]struct {
		doc flowit.Doc
		ok  bool
	}{
		"valid":             {flowit.Doc{Nodes: []flowit.Node{a, b}, Edges: []flowit.Edge{edge}}, true},
		"empty":             {flowit.Doc{}, true},
		"duplicate node":    {flowit.Doc{Nodes: []flowit.Node{a, a}}, false},
		"node without id":   {flowit.Doc{Nodes: []flowit.Node{{}}}, false},
		"edge to nothing":   {flowit.Doc{Nodes: []flowit.Node{a}, Edges: []flowit.Edge{edge}}, false},
		"edge from nothing": {flowit.Doc{Nodes: []flowit.Node{b}, Edges: []flowit.Edge{edge}}, false},
		"duplicate edge":    {flowit.Doc{Nodes: []flowit.Node{a, b}, Edges: []flowit.Edge{edge, edge}}, false},
		"edge without id":   {flowit.Doc{Nodes: []flowit.Node{a, b}, Edges: []flowit.Edge{{Source: "a", Target: "b"}}}, false},
		"layout hints":      {flowit.Doc{Nodes: []flowit.Node{withLayout(a, flowit.NodeLayout{Rank: flowit.RankLast, Place: flowit.PlaceBelow, SameRank: "b", Fixed: true}), b}}, true},
		"rank number":       {flowit.Doc{Nodes: []flowit.Node{withLayout(a, flowit.NodeLayout{Rank: flowit.RankAt(2)})}}, true},
		"rank unknown word": {flowit.Doc{Nodes: []flowit.Node{withLayout(a, flowit.NodeLayout{Rank: "middle"})}}, false},
		"rank wrong type":   {flowit.Doc{Nodes: []flowit.Node{withLayout(a, flowit.NodeLayout{Rank: true})}}, false},
		"place unknown":     {flowit.Doc{Nodes: []flowit.Node{withLayout(a, flowit.NodeLayout{Place: "above"})}}, false},
		"sameRank missing":  {flowit.Doc{Nodes: []flowit.Node{withLayout(a, flowit.NodeLayout{SameRank: "nobody"})}}, false},
	} {
		err := tc.doc.Validate()
		if tc.ok {
			assert.NoError(t, err, name)
		} else {
			assert.ErrorIs(t, err, flowit.ErrInvalid, name)
		}
	}
}

func withLayout(n flowit.Node, l flowit.NodeLayout) flowit.Node {
	n.Layout = &l
	return n
}

// Layout hints survive the round trip through the form field, and a node without a type is a default node
// (Flowit 0.2.0 writes and reads it so).
func TestParseLayoutAndMissingType(t *testing.T) {
	d, err := flowit.Parse(`{"version":1,"nodes":[
		{"id":"a","position":{"x":0,"y":0},"data":{}},
		{"id":"b","type":"default","position":{"x":0,"y":0},"data":{},"layout":{"rank":"last","place":"below","sameRank":"a","fixed":true,"order":2}},
		{"id":"c","type":"default","position":{"x":0,"y":0},"data":{},"layout":{"rank":3}}],"edges":[],"viewport":{"x":0,"y":0,"zoom":1}}`)
	require.NoError(t, err)
	assert.Equal(t, "default", d.Nodes[0].Type)
	assert.Nil(t, d.Nodes[0].Layout)
	l := d.Nodes[1].Layout
	require.NotNil(t, l)
	assert.Equal(t, flowit.RankLast, l.Rank)
	assert.Equal(t, flowit.PlaceBelow, l.Place)
	assert.Equal(t, "a", l.SameRank)
	assert.True(t, l.Fixed)
	assert.Equal(t, 2, *l.Order)
	assert.NoError(t, d.Validate())

	// A number rank is written back as a JSON number, not as a string.
	out, err := json.Marshal(d.Nodes[2])
	require.NoError(t, err)
	assert.Contains(t, string(out), `"rank":3`)
	// No hints, no "layout" key: the document stays as small as before.
	out, err = json.Marshal(d.Nodes[0])
	require.NoError(t, err)
	assert.NotContains(t, string(out), "layout")
}

// reconnectable (Flowit 0.3.0) survives the round trip: false stays false (true would let the user drag the
// edge's ends again), a missing key stays missing and is not written back as false.
func TestParseReconnectable(t *testing.T) {
	d, err := flowit.Parse(`{"version":1,"nodes":[
		{"id":"a","type":"default","position":{"x":0,"y":0},"data":{}},
		{"id":"b","type":"default","position":{"x":0,"y":0},"data":{}}],"edges":[
		{"id":"fixed","source":"a","sourceHandle":"out","target":"b","targetHandle":"in","reconnectable":false},
		{"id":"free","source":"a","sourceHandle":"out","target":"b","targetHandle":"in"}],"viewport":{"x":0,"y":0,"zoom":1}}`)
	require.NoError(t, err)
	require.NoError(t, d.Validate())
	require.NotNil(t, d.Edges[0].Reconnectable)
	assert.False(t, *d.Edges[0].Reconnectable)
	assert.Nil(t, d.Edges[1].Reconnectable)

	out, err := json.Marshal(d.Edges[0])
	require.NoError(t, err)
	assert.Contains(t, string(out), `"reconnectable":false`)
	out, err = json.Marshal(d.Edges[1])
	require.NoError(t, err)
	assert.NotContains(t, string(out), "reconnectable")
}

// The engine node type of a blueprint node (data.op) survives the round trip through Data.
func TestBlueprintOp(t *testing.T) {
	n := flowit.BlueprintNode("a", 0, 0, flowit.BlueprintData{Title: "Add", Op: "add"})
	assert.Equal(t, "add", n.Data["op"])
	b, err := flowit.ParseBlueprintData(n)
	require.NoError(t, err)
	assert.Equal(t, "add", b.Op)
	assert.NotContains(t, flowit.BlueprintData{Title: "x"}.Map(), "op", "no op, no key")
}

func TestParseForm(t *testing.T) {
	post := func(v string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(url.Values{"flow": {v}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return r
	}
	d, err := flowit.ParseForm(post(`{"version":1,"nodes":[{"id":"a","type":"default","position":{"x":1,"y":2},"data":{}}],"edges":[],"viewport":{"x":0,"y":0,"zoom":1}}`), "flow")
	require.NoError(t, err)
	assert.Equal(t, flowit.Position{X: 1, Y: 2}, d.Nodes[0].Position)

	_, err = flowit.ParseForm(post(`{"version":1,"nodes":[],"edges":[{"id":"e","source":"x","target":"y"}]}`), "flow")
	assert.ErrorIs(t, err, flowit.ErrInvalid, "the graph is checked, not only the JSON")
	_, err = flowit.ParseForm(post(""), "flow")
	assert.ErrorIs(t, err, flowit.ErrEmpty)
	_, err = flowit.ParseForm(post(`{"version":1}`), "other")
	assert.ErrorIs(t, err, flowit.ErrEmpty, "another field name finds nothing")
}
