package form

import (
	"context"
	"strings"

	"github.com/a-h/templ"
)

// fieldKey is the unexported context key under which Field hands the ids of its hint and error to the
// control among its children. Field renders the control as children, so it cannot set attributes on the
// control directly; the controls (Input, Select, Textarea, Check, Range, NumberInput, OTP, Combobox) read
// the value in controlAttrs / describeAttrs and add aria-describedby and aria-invalid.
type fieldKey struct{}

// fieldInfo is what Field tells its control: the control's id (FieldProps.For), the ids of the rendered
// feedback elements, error first, and whether an error is shown.
type fieldInfo struct {
	controlID string
	describes []string
	invalid   bool
}

func hintID(p FieldProps) string  { return p.For + "-hint" }
func errorID(p FieldProps) string { return p.For + "-error" }

// withField returns ctx carrying the description of p's control. Without a control id (For) it returns ctx
// unchanged: no id, no link, and no generated ids.
func withField(ctx context.Context, p FieldProps) context.Context {
	if p.For == "" || (p.Error == "" && p.Hint == "") {
		return ctx
	}
	info := fieldInfo{controlID: p.For, invalid: p.Error != ""}
	if p.Error != "" {
		info.describes = append(info.describes, errorID(p))
	}
	if p.Hint != "" {
		info.describes = append(info.describes, hintID(p))
	}
	return context.WithValue(ctx, fieldKey{}, info)
}

// fieldFor returns the Field description when it belongs to the control with this id.
func fieldFor(ctx context.Context, id string) (fieldInfo, bool) {
	info, ok := ctx.Value(fieldKey{}).(fieldInfo)
	return info, ok && id != "" && info.controlID == id
}

// fieldInvalid reports whether the surrounding Field shows an error for the control with this id, in which
// case describeAttrs renders aria-invalid.
func fieldInvalid(ctx context.Context, id string) bool {
	info, ok := fieldFor(ctx, id)
	return ok && info.invalid
}

// describeAttrs adds aria-describedby (appended to one the caller passed, without duplicates) and, for an
// error, aria-invalid (unless the caller set it) when the control with this id sits in a Field with a hint
// or error. a is not modified; it is returned as is when nothing applies.
func describeAttrs(ctx context.Context, id string, a templ.Attributes) templ.Attributes {
	info, ok := fieldFor(ctx, id)
	if !ok {
		return a
	}
	out := make(templ.Attributes, len(a)+2)
	for k, v := range a {
		out[k] = v
	}
	existing, _ := out["aria-describedby"].(string)
	ids := strings.Fields(existing)
	for _, d := range info.describes {
		dup := false
		for _, e := range ids {
			if e == d {
				dup = true
			}
		}
		if !dup {
			ids = append(ids, d)
		}
	}
	out["aria-describedby"] = strings.Join(ids, " ")
	if info.invalid {
		if _, set := out["aria-invalid"]; !set {
			out["aria-invalid"] = "true"
		}
	}
	return out
}
