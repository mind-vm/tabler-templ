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
	} {
		err := tc.doc.Validate()
		if tc.ok {
			assert.NoError(t, err, name)
		} else {
			assert.ErrorIs(t, err, flowit.ErrInvalid, name)
		}
	}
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
