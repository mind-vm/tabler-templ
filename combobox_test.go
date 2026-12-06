package tablertempl_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/form"
	"github.com/mind-vm/tabler-templ/locale"
)

// wrap renders c with the given components as its children.
func wrap(c templ.Component, kids ...templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(templ.WithChildren(ctx, templ.Join(kids...)), w)
	})
}

func modelPicker(p form.ComboboxProps) templ.Component {
	return wrap(form.Combobox(p),
		form.ComboboxOption(form.ComboboxOptionProps{Value: "auto", Title: "Auto", Description: "Picks a model"}),
		wrap(form.ComboboxGroup(form.ComboboxGroupProps{Label: "Anthropic"}),
			form.ComboboxOption(form.ComboboxOptionProps{Value: "fast", Title: "Fast", Description: "Quick answers", Icon: "ti-bolt", Badges: []string{"Cheap", "Vision"}}),
			form.ComboboxOption(form.ComboboxOptionProps{Value: "deep", Title: "Deep", Disabled: true, DisabledReason: "Needs the Pro plan"}),
		),
	)
}

func TestComboboxRendersListAndFallback(t *testing.T) {
	h := render(t, context.Background(), modelPicker(form.ComboboxProps{ID: "model", Name: "model", Value: "fast", Label: "Model"}))
	for _, want := range []string{
		`class="kit-combobox"`, `data-kit-combobox`,
		`data-combobox-search`,
		// the fallback: a select with the same options, groups as optgroups, the value selected
		`<select class="form-select kit-combobox-fallback" data-combobox-fallback aria-label="Model" id="model" name="model">`,
		`<option value="auto">Auto</option>`,
		`<optgroup label="Anthropic"><option value="fast" selected>Fast</option>`,
		`<option value="deep" disabled title="Needs the Pro plan">Deep</option>`,
		// the field that is posted with the script: a hidden input, off until the script enables it
		`<input type="hidden" value="fast" disabled name="model" data-combobox-input>`,
		// the trigger and the list
		`aria-haspopup="listbox" aria-expanded="false"`,
		`role="listbox"`, `aria-label="Anthropic" class="kit-combobox-group" data-combobox-group role="group"`,
		`data-combobox-chosen data-combobox-option data-combobox-search-text="Fast Quick answers" data-value="fast" role="option"`,
		`<span class="dropdown-item-indicator kit-combobox-icon" data-combobox-icon>`, `ti-bolt`,
		`<span class="badge bg-secondary-lt">Cheap</span>`,
		`aria-disabled="true" aria-selected="false" class="dropdown-item kit-combobox-option" data-combobox-option data-combobox-search-text="Deep " data-value="deep" role="option" title="Needs the Pro plan"`,
		`data-combobox-reason>Not available: Needs the Pro plan</span>`,
		`placeholder="Search …"`,
		`data-combobox-empty hidden>No results</div>`,
		`window.kitInit`,
	} {
		assert.Contains(t, h, want, want)
	}
	assert.Equal(t, 1, strings.Count(h, `data-combobox-chosen data-combobox-option`), "one option is chosen")
	assert.Equal(t, 2, strings.Count(h, ` name="model"`), "the select and the hidden input; the input is disabled until the script removes the select")
}

func TestComboboxOptions(t *testing.T) {
	ctx := context.Background()
	h := render(t, ctx, modelPicker(form.ComboboxProps{Name: "m", NoSearch: true, Compact: true, Disabled: true, Required: true, Placeholder: "Choose", Class: "mine"}))
	assert.NotContains(t, h, "data-combobox-query>", "NoSearch leaves the search field out")
	assert.NotContains(t, h, "data-combobox-search ", "and the root says so")
	assert.Contains(t, h, `class="kit-combobox kit-combobox-compact mine"`)
	assert.Contains(t, h, `data-combobox-disabled`)
	assert.Contains(t, h, `data-combobox-required`)
	assert.Contains(t, h, `data-combobox-placeholder="Choose"`)
	assert.Contains(t, h, `<option value="">Choose</option>`, "a placeholder is an empty option")
	assert.Contains(t, h, `form-select-sm`)
	assert.Contains(t, h, `required disabled`)

	// Selected applies without a Value; a Value wins.
	pick := func(value string) string {
		return render(t, ctx, wrap(form.Combobox(form.ComboboxProps{Name: "m", Value: value}),
			form.ComboboxOption(form.ComboboxOptionProps{Value: "a", Title: "A"}),
			form.ComboboxOption(form.ComboboxOptionProps{Value: "b", Title: "B", Selected: true})))
	}
	assert.Contains(t, pick(""), `<option value="b" selected>B</option>`)
	h = pick("a")
	assert.Contains(t, h, `<option value="a" selected>A</option>`)
	assert.NotContains(t, h, `<option value="b" selected>`)
}

func TestComboboxPassedAttributesWin(t *testing.T) {
	h := render(t, context.Background(), wrap(form.Combobox(form.ComboboxProps{Attributes: templ.Attributes{"id": "x", "hx-get": "/f", "data-combobox-search": "nope"}}),
		wrap(form.ComboboxGroup(form.ComboboxGroupProps{Label: "G", Attributes: templ.Attributes{"data-g": "1"}}),
			form.ComboboxOption(form.ComboboxOptionProps{Value: "a", Title: "A", Attributes: templ.Attributes{"hx-post": "/a"}}))))
	assert.Contains(t, h, `id="x"`)
	assert.Contains(t, h, `hx-get="/f"`)
	assert.Contains(t, h, `data-g="1"`)
	assert.Contains(t, h, `hx-post="/a"`)
	assert.Equal(t, 1, strings.Count(h, `hx-post="/a"`), "options attributes only on the option of the list, not of the fallback")
	assert.Equal(t, 1, strings.Count(h, `id="x"`))
}

func TestComboboxTexts(t *testing.T) {
	de := locale.With(context.Background(), locale.German)
	h := render(t, de, modelPicker(form.ComboboxProps{Name: "m"}))
	assert.Contains(t, h, `placeholder="Suchen …"`)
	assert.Contains(t, h, `data-combobox-empty hidden>Keine Treffer</div>`)
	assert.Contains(t, h, `Nicht verfügbar: Needs the Pro plan`)
	assert.Contains(t, h, `&#34;placeholder&#34;:&#34;Auswählen …&#34;`)
	en := render(t, context.Background(), modelPicker(form.ComboboxProps{Name: "m"}))
	assert.Contains(t, en, `&#34;one&#34;:&#34;%d result&#34;`)
	assert.Contains(t, h, `&#34;one&#34;:&#34;%d Treffer&#34;`)
}
