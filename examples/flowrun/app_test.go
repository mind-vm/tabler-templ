package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mind-vm/flowit/go/engine"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/flowit"
)

func newApp() *App {
	return New(Options{Slow: 10 * time.Millisecond, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
}

// runFlow runs doc on the app's run server the way the editor sends it with the runner option resolve: the
// FlowJSON of the form field with the subflows in flow.flows, POST /runs/, then the stream. flows nil sends none.
func runFlow(t *testing.T, doc flowit.Doc, flows map[string]flowit.Doc) []engine.RunMessage {
	t.Helper()
	h := newApp().Handler()
	raw, err := json.Marshal(doc.Normalize())
	require.NoError(t, err)
	var flow map[string]any
	require.NoError(t, json.Unmarshal(raw, &flow))
	if flows != nil {
		bundle := map[string]any{}
		for id, d := range flows {
			bundle[id] = d.Normalize()
		}
		flow["flows"] = bundle
	}
	body, err := json.Marshal(map[string]any{"runId": "r1", "flow": flow})
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodPost, pathRuns, bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, pathRuns+"stream?runId=r1", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var msgs []engine.RunMessage
	for line := range strings.Lines(w.Body.String()) {
		data, ok := strings.CutPrefix(strings.TrimSpace(line), "data: ")
		if !ok {
			continue
		}
		var m engine.RunMessage
		require.NoError(t, json.Unmarshal([]byte(data), &m))
		msgs = append(msgs, m)
	}
	require.NotEmpty(t, msgs)
	return msgs
}

// at selects the messages of one level: path nil is the start level, []string{"times"} the subflow behind the
// node "times".
func at(msgs []engine.RunMessage, path []string) []engine.RunMessage {
	var out []engine.RunMessage
	for _, m := range msgs {
		if slices.Equal(m.Path, path) {
			out = append(out, m)
		}
	}
	return out
}

// output is the value node id gave at handle.
func output(msgs []engine.RunMessage, id, handle string) any {
	for _, m := range msgs {
		if m.Type == engine.TypeNodeOutput && m.ID == id && m.Handle == handle {
			return m.Value
		}
	}
	return nil
}

func statusOf(msgs []engine.RunMessage, id string) string {
	s := ""
	for _, m := range msgs {
		if m.Type == engine.TypeNodeStatus && m.ID == id {
			s = string(m.Status)
		}
	}
	return s
}

func lastType(msgs []engine.RunMessage) string { return msgs[len(msgs)-1].Type }

// The start flow runs on the server through the op of each node, the subflow "Times seven" as a level of its own
// from the documents the runner sends along: (6 + 4) * 7 / 2.
func TestStartFlowRuns(t *testing.T) {
	msgs := runFlow(t, startFlow(), subflows())
	assert.Equal(t, engine.TypeRunEnd, lastType(msgs))
	root := at(msgs, nil)
	assert.Equal(t, 35.0, output(root, "result", "result"))
	for _, n := range startFlow().Nodes {
		assert.Equal(t, "done", statusOf(root, n.ID), n.ID)
	}
	inner := at(msgs, []string{"times"})
	assert.Equal(t, "done", statusOf(inner, "multiply"), "the subflow's nodes report with the path of the subflow node")
	assert.Equal(t, 70.0, output(inner, "multiply", "out"))
}

// The server runs the subflow the runner sent, not a copy of its own: an edited subflow (here times 8) gives
// another result.
func TestSubflowFromTheRun(t *testing.T) {
	flows := subflows()
	edited := flows[subflowTimes]
	for i, n := range edited.Nodes {
		if n.ID == "multiply" {
			edited.Nodes[i].Data["values"].(map[string]any)["b"] = 8.0
		}
	}
	msgs := runFlow(t, startFlow(), flows)
	assert.Equal(t, 40.0, output(at(msgs, nil), "result", "result"))
}

// Without the subflows (a runner without resolve) the subflow node fails with the resolver's error and the run
// fails; a bundle that is not a set of flows refuses the run.
func TestSubflowMissing(t *testing.T) {
	msgs := runFlow(t, startFlow(), nil)
	assert.Equal(t, engine.TypeRunError, lastType(msgs))
	root := at(msgs, nil)
	assert.Equal(t, "error", statusOf(root, "times"))
	assert.Equal(t, "skipped", statusOf(root, "result"))

	raw, err := json.Marshal(startFlow().Normalize())
	require.NoError(t, err)
	body := `{"runId":"bad","flow":` + strings.Replace(string(raw), "{", `{"flows":{"x":{"nodes":7}},`, 1) + `}`
	r := httptest.NewRequest(http.MethodPost, pathRuns, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	newApp().Handler().ServeHTTP(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
}

// A divisor of 0 fails Divide, skips Result and fails the run; the rest is done.
func TestDivideByZero(t *testing.T) {
	doc := startFlow()
	for i, n := range doc.Nodes {
		if n.ID == "divide" {
			doc.Nodes[i].Data["values"].(map[string]any)["b"] = 0.0
		}
	}
	msgs := runFlow(t, doc, subflows())
	require.Equal(t, engine.TypeRunError, lastType(msgs))
	assert.Contains(t, msgs[len(msgs)-1].Message, "divide")
	root := at(msgs, nil)
	assert.Equal(t, "error", statusOf(root, "divide"))
	assert.Equal(t, "skipped", statusOf(root, "result"))
	assert.Equal(t, "done", statusOf(root, "times"))
	assert.Nil(t, output(root, "result", "result"))
}

// GET /flows/{id} serves a subflow's document for the editor's resolver, with its port nodes; an unknown ID is 404.
func TestSubflowRoute(t *testing.T) {
	h := newApp().Handler()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, pathFlows+subflowTimes, nil))
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
	doc, err := flowit.Parse(w.Body.String())
	require.NoError(t, err)
	types := map[string]string{}
	for _, n := range doc.Nodes {
		types[n.ID] = n.Type
	}
	assert.Equal(t, typeSubflowIn, types[portValue])
	assert.Equal(t, typeSubflowOut, types[portProduct])

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, pathFlows+"nothing", nil))
	assert.Equal(t, http.StatusNotFound, w.Code)
}

// Every node the palette offers can run: its op is a node type of the engine (a template with a typo would
// fail only when a user adds it).
func TestPaletteOpsRun(t *testing.T) {
	types := NodeTypes(time.Millisecond)
	for _, tpl := range palette {
		assert.Contains(t, types, tpl.Data.Op, tpl.ID)
	}
}

func TestNumberInput(t *testing.T) {
	v, err := number(engine.Values{"a": "2.5"}, "a")
	require.NoError(t, err)
	assert.Equal(t, 2.5, v)
	for _, in := range []engine.Values{{}, {"a": "x"}, {"a": true}} {
		_, err := number(in, "a")
		assert.Error(t, err, "%v", in)
	}
}

var nonceAttr = regexp.MustCompile(`<script\b[^>]*>`)

// The page: the editor with the runner over SSE against the app's own /runs/, and every script with the nonce of
// the policy (no script runs without it).
func TestPage(t *testing.T) {
	h := newApp().Handler()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	require.Equal(t, http.StatusOK, w.Code)
	csp := w.Header().Get("Content-Security-Policy")
	m := regexp.MustCompile(`script-src 'nonce-([^']+)'`).FindStringSubmatch(csp)
	require.NotNil(t, m, csp)
	assert.Contains(t, csp, "connect-src 'self'", "the run stream and its posts go to the app itself")
	body := w.Body.String()
	for _, tag := range nonceAttr.FindAllString(body, -1) {
		if strings.Contains(tag, `type="application/json"`) {
			continue // data, never executed
		}
		assert.Contains(t, tag, `nonce="`+m[1]+`"`, tag)
	}
	assert.Regexp(t, `<flowit-editor[^>]*plugins="[^"]*\brunner\b`, body)
	assert.Regexp(t, `<flowit-editor[^>]*plugins="[^"]*\bsubflows\b`, body)
	assert.Regexp(t, `<flowit-editor[^>]*reconnect-to-empty="palette"`, body)
	opts := regexp.MustCompile(`<script type="application/json" data-plugin-options>(.*?)</script>`).FindStringSubmatch(body)
	require.NotNil(t, opts)
	var got map[string]map[string]any
	require.NoError(t, json.Unmarshal([]byte(opts[1]), &got))
	assert.Equal(t, "sse", got["runner"]["transport"])
	assert.Equal(t, pathRuns, got["runner"]["startUrl"])
	assert.Equal(t, pathRuns+"stream", got["runner"]["url"])
	assert.Equal(t, pathRuns+"{runId}/{cmd}", got["runner"]["controlUrl"], "stop, step and resume go to the engine's back channel")
	assert.Equal(t, true, got["runner"]["resolve"], "the runner sends the subflows along")
	assert.NotEmpty(t, got["blueprint"]["palette"])
}

// Save keeps the posted flow, the page shows it as the editor's start document; a broken one is refused with
// 422 and the saved flow stays.
func TestSaveAndLoad(t *testing.T) {
	app := newApp()
	h := app.Handler()
	post := func(path, flow string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(url.Values{fieldFlow: {flow}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	doc := startFlow()
	doc.Nodes = doc.Nodes[:2]
	doc.Edges = nil
	raw, err := json.Marshal(doc.Normalize())
	require.NoError(t, err)
	w := post("/", string(raw))
	require.Equal(t, http.StatusSeeOther, w.Code)
	assert.Len(t, app.Flow().Nodes, 2)

	g := httptest.NewRecorder()
	h.ServeHTTP(g, httptest.NewRequest(http.MethodGet, "/", nil))
	assert.Contains(t, g.Body.String(), `"id":"four","type":"blueprint"`)
	assert.NotContains(t, g.Body.String(), `"id":"result","type":"blueprint"`, "the page starts from the saved flow")

	bad := post("/", `{"version":1,"nodes":[],"edges":[{"id":"e","source":"x","target":"y"}]}`)
	assert.Equal(t, http.StatusUnprocessableEntity, bad.Code)
	assert.Len(t, app.Flow().Nodes, 2, "a broken flow is not saved")

	assert.Equal(t, http.StatusSeeOther, post(pathReset, "").Code)
	assert.Len(t, app.Flow().Nodes, len(startFlow().Nodes))
}

// The run server is mounted under /runs/: POST creates a run (201 with its ID) for the stream, an unknown run
// has no back channel (404), and a cross-site post is refused before it reaches the engine.
func TestRunRoutes(t *testing.T) {
	h := newApp().Handler()
	raw, err := json.Marshal(map[string]any{"runId": "r1", "flow": startFlow().Normalize()})
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodPost, pathRuns, strings.NewReader(string(raw)))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), `"r1"`)

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, pathRuns+"nobody/stop", nil))
	assert.Equal(t, http.StatusNotFound, w.Code)

	r = httptest.NewRequest(http.MethodPost, pathRuns, strings.NewReader(string(raw)))
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	assert.Equal(t, http.StatusForbidden, w.Code)
}
