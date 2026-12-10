package flowit

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strconv"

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
	// ReplaceOnMax lets a connection dragged to an input that is taken replace the old edge.
	ReplaceOnMax bool
	Plugins      []Plugin // none by default; Standard is the usual set
	Class        string
	Attributes   templ.Attributes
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

func writeJSON(w io.Writer, attr string, body []byte) error {
	for _, s := range [][]byte{[]byte(`<script type="application/json"` + attr + `>`), body, []byte(`</script>`)} {
		if _, err := w.Write(s); err != nil {
			return err
		}
	}
	return nil
}
