package form

import (
	"context"
	"encoding/json"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/sortable"
)

// The names of the buttons that add and remove a row without JavaScript. They are submit buttons: the
// server reads which one was pressed with ParseRepeater, changes the rows and renders the form again.
const (
	RepeaterAddField    = "_repeater_add"    // value: the Repeater's Name
	RepeaterRemoveField = "_repeater_remove" // value: Name + ":" + the row's index
)

const (
	repeaterIndexToken = "__INDEX__" // stands for the row's index in the <template>
	repeaterKeyToken   = "__KEY__"   // stands for the row's id key in the <template>
)

// RepeaterRow is one row, handed to RepeaterProps.Row. Name the fields with Name and ID, so that the rows
// the browser clones from the template get their own indices:
//
//	items[0].name, items[0].qty, items[1].name, ...
type RepeaterRow struct {
	// Index is the row's position in the posted names (items[Index].field); in the template it is a
	// placeholder the script replaces. The browser renumbers the names to 0, 1, 2 … in the order of the rows
	// whenever a row is added, removed or moved, so the server reads the rows in the order shown.
	Index string
	// Key makes the ids of the row's fields unique. It does not change when rows move or are removed, so
	// ids stay valid for <label for>, aria-describedby and the focus.
	Key string
	// Number is the row's place in the list, from 1 (0 in the template, where the script fills it in). An
	// element with data-repeater-number inside the row shows it, kept current by the script.
	Number int
	// Template is true for the row in the <template>: it has no values.
	Template bool

	name, id string
	values   url.Values
}

// Name is the name of the row's field: "items[0].name" for Name "items" and field "name". The field may
// itself end in [] for several values ("tags[]").
func (r RepeaterRow) Name(field string) string {
	return r.name + "[" + r.Index + "]." + field
}

// ID is the id of the row's field: Repeater ID, the row's Key and the field ("items-0-name"), unique per
// row and stable.
func (r RepeaterRow) ID(field string) string {
	return r.id + "-" + r.Key + "-" + strings.NewReplacer("[", "-", "]", "", ".", "-").Replace(field)
}

// Value is the first value of the row's field, "" for the template and for a field the row does not have.
func (r RepeaterRow) Value(field string) string { return r.values.Get(field) }

// Values are all values of the row's field.
func (r RepeaterRow) Values(field string) []string { return r.values[field] }

// RepeaterProps are the settings of a Repeater.
type RepeaterProps struct {
	// Name is the prefix of the field names: the rows post as Name[0].field, Name[1].field …
	Name string
	// ID is the id of the Repeater and the prefix of its fields' ids; default Name.
	ID string
	// Label names the list for screen readers.
	Label string
	// Row renders one row's fields. It is called for each row and once more for the <template> the browser
	// clones for a new row, so it must not depend on anything but its argument.
	Row func(RepeaterRow) templ.Component
	// Rows are the rows to show, the values of each by field name ("name", "qty"): what ParseRepeater
	// returns, or what is loaded from the database. At least Min rows are shown, empty ones if need be.
	Rows []url.Values
	// Min and Max bound the number of rows (Max 0: no limit). The remove buttons are disabled at Min and
	// the add button at Max, in the browser and in the HTML the server renders; ParseRepeater enforces both
	// on the server.
	Min, Max int
	// Sortable lets the user reorder the rows: buttons to move a row up and down (they need JavaScript), and,
	// when the page loads SortableJS (package sortable), a handle to drag it.
	Sortable bool
	// AddLabel replaces the add button's text, default kit.T(ctx).Repeater.Add.
	AddLabel   string
	Class      string
	Attributes templ.Attributes
}

func (p RepeaterProps) id() string { return kit.Or(p.ID, p.Name) }

// count is the number of rows to render.
func (p RepeaterProps) count() int {
	n := max(len(p.Rows), p.Min)
	if p.Max > 0 {
		n = min(n, max(p.Max, p.Min))
	}
	return n
}

// row returns the i-th row to render.
func (p RepeaterProps) row(i int) RepeaterRow {
	r := RepeaterRow{Index: strconv.Itoa(i), Key: strconv.Itoa(i), Number: i + 1, name: p.Name, id: p.id()}
	if i < len(p.Rows) {
		r.values = p.Rows[i]
	}
	return r
}

// templateRow is the row in the <template>.
func (p RepeaterProps) templateRow() RepeaterRow {
	return RepeaterRow{Index: repeaterIndexToken, Key: repeaterKeyToken, Template: true, name: p.Name, id: p.id()}
}

func repeaterConfig(ctx context.Context) string {
	t := kit.T(ctx).Repeater
	b, _ := json.Marshal(map[string]string{"remove": t.Remove, "moveUp": t.MoveUp, "moveDown": t.MoveDown, "drag": t.Drag,
		"added": t.Added, "removed": t.Removed, "moved": t.Moved})
	return string(b)
}

func repeaterAttrs(ctx context.Context, p RepeaterProps) templ.Attributes {
	a := kit.Attrs(p.Attributes)
	a = kit.Default(a, "id", p.id())
	a = kit.Default(a, "class", kit.Classes("kit-repeater", p.Class))
	a = kit.Default(a, "data-kit-repeater", true)
	a = kit.Default(a, "data-repeater-name", p.Name)
	a = kit.Default(a, "data-repeater-min", strconv.Itoa(p.Min))
	a = kit.Default(a, "data-repeater-max", strconv.Itoa(p.Max))
	a = kit.Default(a, "data-repeater-config", repeaterConfig(ctx))
	if p.Sortable {
		a = kit.Default(a, "data-repeater-sortable", true)
	}
	return a
}

func repeaterListAttrs(p RepeaterProps) templ.Attributes {
	a := templ.Attributes{"class": "kit-repeater-rows", "role": "list", "data-repeater-rows": true}
	if p.Label != "" {
		a["aria-label"] = p.Label
	}
	if p.Sortable {
		for k, v := range sortable.Attrs(sortable.Options{"handle": ".kit-repeater-handle", "animation": 150}) {
			a[k] = v
		}
	}
	return a
}

// RepeaterState is what ParseRepeater found in a posted form.
type RepeaterState struct {
	// Rows are the rows in the order posted, after the add or remove button the user pressed was applied and
	// the number of rows was held between Min and Max. Pass them to RepeaterProps.Rows.
	Rows []url.Values
	// Acted is true when the post was a press on a row button (the browser had no JavaScript): show the
	// form again with Rows instead of validating and saving it.
	Acted bool
}

// ParseRepeater reads the rows of the Repeater called name out of posted values (r.PostForm), in the
// order of their indices: items[2].name comes after items[0].name whatever the gaps. Each row holds its
// fields by the name after the index ("name"), as the Repeater's Row function used them. Without
// JavaScript, the pressed add or remove button is applied here (RepeaterAddField, RepeaterRemoveField).
// The result has at least min rows (empty ones are appended) and at most max (max 0: no limit; extra rows
// are cut), so a forged post cannot go past what the form allows.
//
// A field a browser leaves out (an unchecked checkbox) is simply missing from the row; a row whose only
// field is a checkbox is missing completely, so give each row a text field or a hidden one.
func ParseRepeater(v url.Values, name string, min, max int) RepeaterState {
	type indexed struct {
		n   int
		row url.Values
	}
	byIndex := map[int]url.Values{}
	prefix := name + "["
	for k, vals := range v {
		rest, ok := strings.CutPrefix(k, prefix)
		if !ok {
			continue
		}
		num, field, ok := strings.Cut(rest, "].")
		n, err := strconv.Atoi(num)
		if !ok || err != nil || n < 0 || field == "" {
			continue
		}
		if byIndex[n] == nil {
			byIndex[n] = url.Values{}
		}
		byIndex[n][field] = append([]string(nil), vals...)
	}
	rows := make([]indexed, 0, len(byIndex))
	for n, r := range byIndex {
		rows = append(rows, indexed{n, r})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].n < rows[j].n })

	st := RepeaterState{}
	remove := -1
	for _, rv := range v[RepeaterRemoveField] {
		if n, ok := strings.CutPrefix(rv, name+":"); ok {
			if i, err := strconv.Atoi(n); err == nil {
				remove = i
				st.Acted = true
			}
		}
	}
	for _, r := range rows {
		if r.n != remove {
			st.Rows = append(st.Rows, r.row)
		}
	}
	if min > 0 && remove >= 0 && len(st.Rows) < min {
		// A forged remove below Min: the row stays.
		st.Rows = nil
		for _, r := range rows {
			st.Rows = append(st.Rows, r.row)
		}
	}
	if v.Get(RepeaterAddField) == name {
		st.Acted = true
		st.Rows = append(st.Rows, url.Values{})
	}
	if max > 0 && len(st.Rows) > max {
		st.Rows = st.Rows[:max]
	}
	for len(st.Rows) < min {
		st.Rows = append(st.Rows, url.Values{})
	}
	return st
}

// RowBlank reports whether every value of a row is empty, to drop the empty rows a user left at the end of a
// list before saving.
func RowBlank(row url.Values) bool {
	for _, vals := range row {
		for _, s := range vals {
			if strings.TrimSpace(s) != "" {
				return false
			}
		}
	}
	return true
}
