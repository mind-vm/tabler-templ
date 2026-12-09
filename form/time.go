package form

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

// Clock says how a TimeInput shows the time of day. The value that is posted is the same in every case:
// 24-hour "HH:MM" (or "HH:MM:SS"), which is what <input type="time"> submits.
type Clock string

const (
	// ClockAuto follows the page's locale (package locale): a locale of another language than English whose
	// time layout is a 24-hour one (German "15:04") gets the 24-hour text field, English the browser's own
	// time field (12 or 24 hours as the user's system has it).
	ClockAuto Clock = ""
	// Clock24 forces the 24-hour text field on desktop browsers.
	Clock24 Clock = "24"
	// ClockNative keeps the browser's own time field, whatever the locale.
	ClockNative Clock = "native"
)

// clock24 reports whether the control becomes a 24-hour text field once the script runs.
func clock24(ctx context.Context, c Clock) bool {
	switch c {
	case Clock24:
		return true
	case ClockNative:
		return false
	}
	l := locale.From(ctx)
	return !strings.HasPrefix(l.Tag, "en") && strings.Contains(l.Dates.Time, "15")
}

// TimeInputProps are the settings of a TimeInput.
type TimeInputProps struct {
	ID         string
	Name       string
	Class      string
	Attributes templ.Attributes
	// Value is the time as "HH:MM" or "HH:MM:SS"; anything else renders an empty field.
	Value string
	// Min and Max bound the time, "HH:MM" or "HH:MM:SS" (empty: none).
	Min, Max string
	// Step is the distance between the times the field accepts, counted from Min (or midnight): 15 *
	// time.Minute for quarter hours. The arrow keys of the 24-hour field and the browser's spin buttons
	// move by it, and a time off the step is invalid. Zero: one minute, or one second with Seconds.
	Step time.Duration
	// Seconds shows and posts seconds ("HH:MM:SS"); a Step under a minute does the same.
	Seconds bool
	// Clock is the look of the field; see Clock.
	Clock     Clock
	AriaLabel string
	Size      Size
	State     State
	Required  bool
	Disabled  bool
	Readonly  bool
}

// stepSeconds is Step in whole seconds, 0 for the default.
func (p TimeInputProps) stepSeconds() int {
	if p.Step <= 0 {
		return 0
	}
	return max(1, int(p.Step/time.Second))
}

// showSeconds reports whether the field has a seconds part.
func (p TimeInputProps) showSeconds() bool {
	s := p.stepSeconds()
	return p.Seconds || (s > 0 && s < 60)
}

// ParseTime reads a time of day, "HH:MM" or "HH:MM:SS" (hours 0 to 23), as the time since midnight. The
// second result is false for anything else, so an empty or invalid field is told from midnight.
func ParseTime(s string) (time.Duration, bool) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, false
	}
	var n [3]int
	for i, p := range parts {
		if len(p) != 2 {
			return 0, false
		}
		v, err := strconv.Atoi(p)
		if err != nil || v < 0 {
			return 0, false
		}
		n[i] = v
	}
	if n[0] > 23 || n[1] > 59 || n[2] > 59 {
		return 0, false
	}
	return time.Duration(n[0])*time.Hour + time.Duration(n[1])*time.Minute + time.Duration(n[2])*time.Second, true
}

// FormatTime writes a time since midnight (0 up to 24 hours) as "HH:MM", or "HH:MM:SS" with seconds, the
// form TimeInput's Value and Min and Max take.
func FormatTime(d time.Duration, seconds bool) string {
	d = d.Round(time.Second)
	h, m, s := int(d/time.Hour)%24, int(d/time.Minute)%60, int(d/time.Second)%60
	if seconds {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", h, m)
}

// TimeRangeValue is a pair of times from a posted TimeRange.
type TimeRangeValue struct {
	From, To time.Duration
}

// ParseTimeRange reads the two fields of a TimeRange called name from posted values (name.from and
// name.to, unless the TimeRange has its own FromName and ToName) and checks them: both are times, and the
// end is not before the start. ok is false otherwise, and the server shows an error; the browser enforces
// the same only when its script runs.
func ParseTimeRange(v url.Values, name string) (r TimeRangeValue, ok bool) {
	from, ok1 := ParseTime(v.Get(name + ".from"))
	to, ok2 := ParseTime(v.Get(name + ".to"))
	return TimeRangeValue{From: from, To: to}, ok1 && ok2 && to >= from
}

// timeConfig is the validation messages for the script (data-time-config); %s stays in them for the script
// to fill in.
func timeConfig(ctx context.Context) string {
	t := kit.T(ctx).Time
	b, _ := json.Marshal(map[string]string{
		"outOfRange": t.OutOfRange, "offStep": t.OffStep, "endBeforeStart": t.EndBeforeStart, "invalid": t.Invalid})
	return string(b)
}

// timeAttrs are the attributes that tell the script what the field is: min, max and step as the browser
// knows them, and as data attributes for the 24-hour text field that replaces the browser's.
func timeAttrs(ctx context.Context, p TimeInputProps) templ.Attributes {
	a := kit.Attrs(p.Attributes)
	a = kit.Default(a, "data-kit-time", true)
	a = kit.Default(a, "data-time-config", timeConfig(ctx))
	if clock24(ctx, p.Clock) {
		a = kit.Default(a, "data-time-24", true)
	}
	if p.showSeconds() {
		a = kit.Default(a, "data-time-seconds", true)
	}
	if s := p.stepSeconds(); s > 0 {
		a = kit.Default(a, "step", strconv.Itoa(s))
		a = kit.Default(a, "data-time-step", strconv.Itoa(s))
	} else if p.Seconds {
		a = kit.Default(a, "step", "1")
		a = kit.Default(a, "data-time-step", "1")
	}
	if _, ok := ParseTime(p.Min); ok {
		a = kit.Default(a, "min", p.Min)
		a = kit.Default(a, "data-time-min", p.Min)
	}
	if _, ok := ParseTime(p.Max); ok {
		a = kit.Default(a, "max", p.Max)
		a = kit.Default(a, "data-time-max", p.Max)
	}
	return controlAttrs(ctx, p.ID, p.Name, "", a, p.AriaLabel)
}

func timeValue(p TimeInputProps) string {
	if _, ok := ParseTime(p.Value); !ok {
		return ""
	}
	return p.Value
}

// TimeRangeProps are the settings of a TimeRange: two TimeInputs, from and to.
type TimeRangeProps struct {
	// ID is the id of the first field; the second gets ID + "-to". A <label for> then names the start.
	ID string
	// Name is the prefix of the field names: Name + ".from" and Name + ".to". FromName and ToName replace
	// them.
	Name             string
	FromName, ToName string
	From, To         string // the values, "HH:MM"
	// Min, Max, Step, Seconds, Clock, Size, Required, Disabled and Readonly apply to both fields.
	Min, Max string
	Step     time.Duration
	Seconds  bool
	Clock    Clock
	Size     Size
	State    State
	Required bool
	Disabled bool
	Readonly bool
	// Label names the pair for screen readers (the wrapper is a group); use it when no visible label does.
	Label string
	Class string // on the wrapper (an input-group)
	// Attributes go on the wrapper.
	Attributes templ.Attributes
}

func (p TimeRangeProps) fromName() string { return rangeName(p.FromName, p.Name, ".from") }
func (p TimeRangeProps) toName() string   { return rangeName(p.ToName, p.Name, ".to") }

// rangeName is the explicit name, else the prefix with its suffix; "" with neither.
func rangeName(explicit, prefix, suffix string) string {
	if explicit != "" || prefix == "" {
		return explicit
	}
	return prefix + suffix
}

func (p TimeRangeProps) toID() string {
	if p.ID == "" {
		return ""
	}
	return p.ID + "-to"
}

func (p TimeRangeProps) input(to bool, ctx context.Context) TimeInputProps {
	t := kit.T(ctx).Time
	in := TimeInputProps{Min: p.Min, Max: p.Max, Step: p.Step, Seconds: p.Seconds, Clock: p.Clock, Size: p.Size,
		State: p.State, Required: p.Required, Disabled: p.Disabled, Readonly: p.Readonly}
	if to {
		in.ID, in.Name, in.Value, in.AriaLabel = p.toID(), p.toName(), p.To, t.To
		in.Attributes = templ.Attributes{"data-time-to": true}
	} else {
		in.ID, in.Name, in.Value, in.AriaLabel = p.ID, p.fromName(), p.From, t.From
		in.Attributes = templ.Attributes{"data-time-from": true}
	}
	return in
}

func timeRangeAttrs(p TimeRangeProps) templ.Attributes {
	a := kit.Attrs(p.Attributes)
	a = kit.Default(a, "class", kit.Classes("input-group", p.Class))
	a = kit.Default(a, "role", "group")
	if p.Label != "" {
		a = kit.Default(a, "aria-label", p.Label)
	}
	return kit.Default(a, "data-kit-time-range", true)
}
