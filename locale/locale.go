// Package locale bundles what a page needs to speak one language: the kit's texts (kit.Messages), the
// language tag, how numbers, percentages, money and dates are written, the first weekday and the plural
// rule. An app sets it once per request, and every component that has been moved to it follows:
//
//	ctx = locale.With(r.Context(), locale.German) // or locale.Middleware
//
// English is the default and keeps the kit's output exactly as it was, so an app that never calls With
// sees no change. The texts stay in kit.Messages (this package imports kit, not the other way round), so
// kit.T(ctx) and every existing call site keep working.
//
// Order of precedence, highest first: a component's own prop, an older package-level override such as
// kit.WithMessages, the locale, English for whatever is empty. A language the kit does not ship is a
// copy of German or English with another Tag and other texts; a field left empty shows English, so new
// kit texts never break it.
package locale

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mind-vm/tabler-templ/kit"
)

// PluralForm is kit.PluralForm, so a PluralRule can be written without importing kit.
type PluralForm = kit.PluralForm

// Locale is one language with its conventions. Every field except Tag and Messages reads as English
// when it is empty, see With.
type Locale struct {
	// Tag is the BCP 47 language tag, "en" or "de-DE". It is the default <html lang> and what a client
	// script passes to Intl.
	Tag string
	// Name is the language's own name, "English", "Deutsch", as a language menu lists it. Empty: Tag.
	Name string
	// Messages are the kit's texts. Empty fields show English.
	Messages kit.Messages

	// Number writes numbers (grouping, decimal separator, how many decimals a chart shows).
	Number NumberFormat
	// Percent is the layout around a number, one %s: "%s%%" (en), "%s %%" (de, DIN 5008).
	Percent string
	// Currency says where the symbol goes.
	Currency CurrencyFormat

	// Dates are Go layouts. Month and weekday names in them ("January", "Jan", "Monday", "Mon") come
	// from the name lists below, so a layout written for English reads in any language.
	Dates         DateFormats
	Months        [12]string // "January" in a layout
	MonthsShort   [12]string // "Jan"
	Weekdays      [7]string  // "Monday"; index 0 is Sunday, like time.Weekday
	WeekdaysShort [7]string  // "Mon"
	// FirstWeekday is the first day of a week in a calendar: Sunday (the zero value) or Monday.
	FirstWeekday time.Weekday

	// PluralRule picks the form of a count. Nil: One for 1, Other for the rest (English, German).
	PluralRule func(n int) PluralForm
}

// DateFormats are the Go layouts for dates, in the kit's English form by default.
type DateFormats struct {
	Date      string // "2006-01-02"
	DateTime  string // "2006-01-02 15:04"
	Time      string // "15:04"
	MonthYear string // "Jan 2006"
}

// CurrencyFormat says how a money amount is laid out around its symbol.
type CurrencyFormat struct {
	After bool   // the symbol follows the number: "1.234,56 €"; false: "€1,234.56"
	Space string // between number and symbol, usually "" before and " " after
}

var (
	// English is the default locale; its output is the kit's original one.
	English = Locale{
		Tag: "en", Name: "English", Messages: kit.English,
		Number: NumberOf(2, ".", ","), Percent: "%s%%",
		Dates: DateFormats{Date: "2006-01-02", DateTime: "2006-01-02 15:04", Time: "15:04", MonthYear: "Jan 2006"},
		Months: [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September",
			"October", "November", "December"},
		MonthsShort:   [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		Weekdays:      [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
		WeekdaysShort: [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		FirstWeekday:  time.Sunday,
	}

	// German writes 1.234,5, "12,5 %", "1.234,56 €", 02.01.2006 and CLDR's short months ("Jan.", "März",
	// "Sept."); its texts say "Sie".
	German = Locale{
		Tag: "de-DE", Name: "Deutsch", Messages: kit.German,
		Number: NumberOf(2, ",", "."), Percent: "%s\u00a0%%",
		Currency: CurrencyFormat{After: true, Space: "\u00a0"},
		Dates:    DateFormats{Date: "02.01.2006", DateTime: "02.01.2006, 15:04 Uhr", Time: "15:04", MonthYear: "Jan 2006"},
		Months: [12]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September",
			"Oktober", "November", "Dezember"},
		MonthsShort:   [12]string{"Jan.", "Feb.", "März", "Apr.", "Mai", "Juni", "Juli", "Aug.", "Sept.", "Okt.", "Nov.", "Dez."},
		Weekdays:      [7]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"},
		WeekdaysShort: [7]string{"So.", "Mo.", "Di.", "Mi.", "Do.", "Fr.", "Sa."},
		FirstWeekday:  time.Monday,
	}
)

type key struct{}

// With returns a context whose components render in l: the texts through kit.WithMessages (so
// kit.T(ctx) follows), the rest through From. Empty fields are filled from English here, once, so the
// formatting methods do no work per call.
func With(ctx context.Context, l Locale) context.Context {
	if l.Tag == "" {
		l.Tag = English.Tag
	}
	if l.Number.IsZero() {
		l.Number = English.Number
	}
	l.Percent = kit.Or(l.Percent, English.Percent)
	l.Dates.Date = kit.Or(l.Dates.Date, English.Dates.Date)
	l.Dates.DateTime = kit.Or(l.Dates.DateTime, English.Dates.DateTime)
	l.Dates.Time = kit.Or(l.Dates.Time, English.Dates.Time)
	l.Dates.MonthYear = kit.Or(l.Dates.MonthYear, English.Dates.MonthYear)
	fill(l.Months[:], English.Months[:])
	fill(l.MonthsShort[:], English.MonthsShort[:])
	fill(l.Weekdays[:], English.Weekdays[:])
	fill(l.WeekdaysShort[:], English.WeekdaysShort[:])
	ctx = kit.WithMessages(ctx, l.Messages)
	l.Messages = kit.T(ctx)
	return context.WithValue(ctx, key{}, l)
}

func fill(dst, src []string) {
	for i := range dst {
		if dst[i] == "" {
			dst[i] = src[i]
		}
	}
}

// From returns the context's locale, English when With was never called. An app that only called
// kit.WithMessages keeps English numbers and dates, as before.
func From(ctx context.Context) Locale {
	if l, ok := ctx.Value(key{}).(Locale); ok {
		return l
	}
	l := English
	l.Messages = kit.T(ctx)
	return l
}

// Middleware puts the locale pick(r) chose into every request's context, e.g. from a cookie, a query
// parameter or Match.
func Middleware(pick func(*http.Request) Locale) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(With(r.Context(), pick(r))))
		})
	}
}

// Match picks from ls the locale an Accept-Language header asks for, best first: an exact tag, else
// the same primary language ("de" for "de-AT"). The first of ls is the fallback; English when none is
// given.
func Match(acceptLanguage string, ls ...Locale) Locale {
	if len(ls) == 0 {
		return English
	}
	type want struct {
		tag string
		q   float64
	}
	var ws []want
	for _, part := range strings.Split(acceptLanguage, ",") {
		tag, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" || tag == "*" {
			continue
		}
		q := 1.0
		if _, v, ok := strings.Cut(strings.TrimSpace(params), "q="); ok {
			if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
				q = f
			}
		}
		if q > 0 {
			ws = append(ws, want{tag, q})
		}
	}
	sort.SliceStable(ws, func(i, j int) bool { return ws[i].q > ws[j].q })
	primary := func(tag string) string { p, _, _ := strings.Cut(strings.ToLower(tag), "-"); return p }
	for _, w := range ws {
		for _, l := range ls {
			if strings.EqualFold(l.Tag, w.tag) {
				return l
			}
		}
		for _, l := range ls {
			if primary(l.Tag) == primary(w.tag) {
				return l
			}
		}
	}
	return ls[0]
}
