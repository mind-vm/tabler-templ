package tablertempl_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"

	"github.com/mind-vm/tabler-templ/form"
)

// parseIDs parses h and returns every element that has an id, by id.
func parseIDs(t *testing.T, h string) map[string]*html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(h))
	require.NoError(t, err)
	out := map[string]*html.Node{}
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if id := nodeAttr(n, "id"); id != "" {
				out[id] = n
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return out
}

func nodeAttr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func nodeText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	s := ""
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		s += nodeText(c)
	}
	return s
}

// inField renders a Field whose children are the control component (not pre-rendered HTML), the way
// templ renders them, so the Field's context reaches the control.
func inField(t *testing.T, p form.FieldProps, control templ.Component) (string, map[string]*html.Node) {
	t.Helper()
	h := render(t, context.Background(), templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return form.Field(p).Render(templ.WithChildren(ctx, control), w)
	}))
	return h, parseIDs(t, h)
}

func TestFieldLinksHintAndError(t *testing.T) {
	controls := map[string]func(id string, attrs templ.Attributes) templ.Component{
		"input": func(id string, a templ.Attributes) templ.Component {
			return form.Input(form.InputProps{ID: id, Attributes: a})
		},
		"select": func(id string, a templ.Attributes) templ.Component {
			return form.Select(form.SelectProps{ID: id, Attributes: a})
		},
		"textarea": func(id string, a templ.Attributes) templ.Component {
			return form.Textarea(form.TextareaProps{ID: id, Attributes: a})
		},
		"check": func(id string, a templ.Attributes) templ.Component {
			return form.Check(form.CheckProps{ID: id, Label: "x", Attributes: a})
		},
		"number": func(id string, a templ.Attributes) templ.Component {
			return form.NumberInput(form.NumberInputProps{ID: id, Attributes: a})
		},
		"range": func(id string, a templ.Attributes) templ.Component {
			return form.Range(form.RangeProps{ID: id, Attributes: a})
		},
		"otp":      func(id string, _ templ.Attributes) templ.Component { return form.OTP(form.OTPProps{ID: id}) },
		"combobox": func(id string, _ templ.Attributes) templ.Component { return form.Combobox(form.ComboboxProps{ID: id}) },
	}
	describedBy := func(n *html.Node) []string { return strings.Fields(nodeAttr(n, "aria-describedby")) }
	for name, control := range controls {
		t.Run(name, func(t *testing.T) {
			// Error and hint: both referenced, error first, pointing at the elements that carry the text.
			_, ids := inField(t, form.FieldProps{For: "f", Label: "L", Hint: "HINT-TEXT", Error: "ERR-TEXT"}, control("f", nil))
			ctl := ids["f"]
			require.NotNil(t, ctl)
			refs := describedBy(ctl)
			require.Len(t, refs, 2)
			require.NotNil(t, ids[refs[0]])
			require.NotNil(t, ids[refs[1]])
			assert.Contains(t, nodeText(ids[refs[0]]), "ERR-TEXT")
			assert.Contains(t, nodeText(ids[refs[1]]), "HINT-TEXT")
			assert.Equal(t, "true", nodeAttr(ctl, "aria-invalid"))

			// Hint only: one reference, no aria-invalid.
			_, ids = inField(t, form.FieldProps{For: "f", Label: "L", Hint: "HINT-TEXT"}, control("f", nil))
			refs = describedBy(ids["f"])
			require.Len(t, refs, 1)
			assert.Contains(t, nodeText(ids[refs[0]]), "HINT-TEXT")
			assert.Empty(t, nodeAttr(ids["f"], "aria-invalid"))

			// Neither: nothing is added.
			_, ids = inField(t, form.FieldProps{For: "f", Label: "L"}, control("f", nil))
			assert.Empty(t, nodeAttr(ids["f"], "aria-describedby"))
			assert.Empty(t, nodeAttr(ids["f"], "aria-invalid"))
		})
	}
}

func TestFieldKeepsCallerDescribedBy(t *testing.T) {
	in := form.Input(form.InputProps{ID: "f", Attributes: templ.Attributes{"aria-describedby": "mine f-hint"}})
	h, ids := inField(t, form.FieldProps{For: "f", Hint: "H", Error: "E"}, in)
	refs := strings.Fields(nodeAttr(ids["f"], "aria-describedby"))
	require.NotEmpty(t, refs)
	assert.Equal(t, "mine", refs[0], "the caller's reference stays")
	assert.Contains(t, refs, "f-error")
	counts := map[string]int{}
	for _, r := range refs {
		counts[r]++
	}
	assert.Equal(t, 1, counts["f-hint"], "no duplicate reference")
	assert.Equal(t, 1, strings.Count(h, "aria-describedby="), "one attribute")
}

func TestFieldWithoutControlID(t *testing.T) {
	h, ids := inField(t, form.FieldProps{Label: "L", Hint: "H", Error: "E"}, form.Input(form.InputProps{}))
	assert.NotContains(t, h, "aria-describedby")
	assert.NotContains(t, h, "aria-invalid")
	assert.Empty(t, ids, "no ids are generated")
}

func TestFieldDescribesOnlyItsControl(t *testing.T) {
	two := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := form.Input(form.InputProps{ID: "other"}).Render(ctx, w); err != nil {
			return err
		}
		return form.Input(form.InputProps{ID: "f"}).Render(ctx, w)
	})
	_, ids := inField(t, form.FieldProps{For: "f", Error: "E"}, two)
	assert.Empty(t, nodeAttr(ids["other"], "aria-describedby"))
	assert.NotEmpty(t, nodeAttr(ids["f"], "aria-describedby"))
}

func TestInputInvalidRendersAriaInvalidOnce(t *testing.T) {
	h, _ := inField(t, form.FieldProps{For: "f", Error: "E"}, form.Input(form.InputProps{ID: "f", Invalid: true}))
	assert.Equal(t, 1, strings.Count(h, "aria-invalid="))
}
