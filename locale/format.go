package locale

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/mind-vm/tabler-templ/kit"
)

// NumberFormat is how numbers are written: up to Decimals decimals (trailing zeros dropped), Decimal as
// the decimal separator and Group between groups of three digits ("" for none). The zero value means
// English (12,400.5). chart.Format is this type.
type NumberFormat struct {
	Decimals int    `json:"decimals"`
	Decimal  string `json:"decimal"`
	Group    string `json:"group"`
}

// NumberOf is a NumberFormat with up to maxDecimals decimals, decimal as the decimal separator (default
// ".") and group between groups of three digits ("" for none).
func NumberOf(maxDecimals int, decimal, group string) NumberFormat {
	if decimal == "" {
		decimal = "."
	}
	return NumberFormat{Decimals: max(maxDecimals, 0), Decimal: decimal, Group: group}
}

// IsZero reports whether f is unset, which writes English numbers.
func (f NumberFormat) IsZero() bool { return f == NumberFormat{} }

// Format writes v with up to f.Decimals decimals, trailing zeros dropped; the zero NumberFormat writes
// it in English.
func (f NumberFormat) Format(v float64) string {
	if f.IsZero() {
		f = English.Number
	}
	return f.write(v, max(f.Decimals, 0), true)
}

// write writes v with decimals decimals, dropping trailing zeros when trim is set.
func (f NumberFormat) write(v float64, decimals int, trim bool) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return ""
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if trim && strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	whole, frac, _ := strings.Cut(s, ".")
	if f.Group != "" {
		for i := len(whole) - 3; i > 0; i -= 3 {
			whole = whole[:i] + f.Group + whole[i:]
		}
	}
	if frac != "" {
		whole += f.Decimal + frac
	}
	// "-0" and "-0,00" are written without the sign.
	if neg && strings.Trim(whole, "0"+f.Decimal+f.Group) != "" {
		whole = "-" + whole
	}
	return whole
}

func (l Locale) numberFormat() NumberFormat {
	if l.Number.IsZero() {
		return English.Number
	}
	return l.Number
}

// Num writes v with exactly decimals decimals: "1.234,50".
func (l Locale) Num(v float64, decimals int) string {
	return l.numberFormat().write(v, max(decimals, 0), false)
}

// NumberUpTo writes v with up to Number.Decimals decimals, trailing zeros dropped: "1.234,5". (It is
// not called Number because that is the field holding the format.)
func (l Locale) NumberUpTo(v float64) string { return l.numberFormat().Format(v) }

// Int writes a whole number with the locale's grouping.
func (l Locale) Int(n int64) string {
	return l.numberFormat().write(float64(n), 0, false)
}

// Pct writes v as a percentage with exactly decimals decimals: "12,5 %" (v is 12.5, not 0.125).
func (l Locale) Pct(v float64, decimals int) string {
	return fmt.Sprintf(kit.Or(l.Percent, English.Percent), l.Num(v, decimals))
}

// PercentSuffix is what follows a number in Pct: "%" in English, " %" in German. A component that
// writes the number and its unit separately uses it.
func (l Locale) PercentSuffix() string {
	return fmt.Sprintf(kit.Or(l.Percent, English.Percent), "")
}

var symbols = map[string]string{"EUR": "€", "USD": "$", "GBP": "£", "JPY": "¥", "CHF": "CHF", "INR": "₹"}

// withSymbol puts the currency (an ISO code, written as its symbol, or a symbol) around the number n.
func (l Locale) withSymbol(n, currency string) string {
	if s, ok := symbols[strings.ToUpper(currency)]; ok {
		currency = s
	}
	switch {
	case currency == "":
		return n
	case l.Currency.After:
		return n + l.Currency.Space + currency
	case strings.HasPrefix(n, "-"):
		return "-" + currency + l.Currency.Space + n[1:]
	}
	return currency + l.Currency.Space + n
}

// Money writes v with two decimals and a currency, given as an ISO code ("EUR", written "€") or as the
// symbol itself: "1.234,56 €" in German, "€1,234.56" in English, "-€1,234.56" when negative.
func (l Locale) Money(v float64, currency string) string {
	return l.withSymbol(l.Num(v, 2), currency)
}

// Cents writes an amount in the smallest unit (1234 is 12.34) like Money, without a float's rounding.
func (l Locale) Cents(c int64, currency string) string {
	whole, frac := c/100, c%100
	if frac < 0 {
		frac = -frac
	}
	n := l.Int(whole)
	if c < 0 && whole == 0 {
		n = "-" + n
	}
	return l.withSymbol(n+l.numberFormat().Decimal+fmt.Sprintf("%02d", frac), currency)
}

// Format writes t in a Go layout, with the locale's month and weekday names in place of English ones.
func (l Locale) Format(t time.Time, layout string) string {
	var out, chunk strings.Builder
	flush := func() {
		if chunk.Len() > 0 {
			out.WriteString(t.Format(chunk.String()))
			chunk.Reset()
		}
	}
	name := func(list []string, i int, english string) string {
		if i >= 0 && i < len(list) && list[i] != "" {
			return list[i]
		}
		return english
	}
	for i := 0; i < len(layout); {
		rest := layout[i:]
		switch {
		case strings.HasPrefix(rest, "January"):
			flush()
			out.WriteString(name(l.Months[:], int(t.Month())-1, t.Month().String()))
			i += len("January")
		case strings.HasPrefix(rest, "Jan"):
			flush()
			out.WriteString(name(l.MonthsShort[:], int(t.Month())-1, t.Month().String()[:3]))
			i += len("Jan")
		case strings.HasPrefix(rest, "Monday"):
			flush()
			out.WriteString(name(l.Weekdays[:], int(t.Weekday()), t.Weekday().String()))
			i += len("Monday")
		case strings.HasPrefix(rest, "Mon"):
			flush()
			out.WriteString(name(l.WeekdaysShort[:], int(t.Weekday()), t.Weekday().String()[:3]))
			i += len("Mon")
		default:
			chunk.WriteByte(layout[i])
			i++
		}
	}
	flush()
	return out.String()
}

// Date writes t as a date: "2026-01-02" in English, "02.01.2026" in German.
func (l Locale) Date(t time.Time) string {
	return l.Format(t, kit.Or(l.Dates.Date, English.Dates.Date))
}

// DateTime writes t as a date with the time.
func (l Locale) DateTime(t time.Time) string {
	return l.Format(t, kit.Or(l.Dates.DateTime, English.Dates.DateTime))
}

// Time writes the time of day of t.
func (l Locale) Time(t time.Time) string {
	return l.Format(t, kit.Or(l.Dates.Time, English.Dates.Time))
}

// MonthYear writes the month and the year of t, e.g. a chart axis label: "Jan 2026", "März 2026".
func (l Locale) MonthYear(t time.Time) string {
	return l.Format(t, kit.Or(l.Dates.MonthYear, English.Dates.MonthYear))
}

// Form is the plural form of n: PluralRule, or One for 1 and Other for the rest.
func (l Locale) Form(n int) PluralForm {
	if l.PluralRule != nil {
		return l.PluralRule(n)
	}
	if n == 1 {
		return kit.PluralOne
	}
	return kit.PluralOther
}

// N writes the text of p that fits n, with n filled into a %d: "1 source", "2 sources". A Zero text
// wins for 0 in any language ("No results"). A text without a verb is used as it is.
func (l Locale) N(p kit.Plural, n int) string {
	s := p.Form(l.Form(n))
	if n == 0 && p.Zero != "" {
		s = p.Zero
	}
	if strings.Contains(s, "%") {
		return fmt.Sprintf(s, n)
	}
	return s
}

// Plain writes v with all its decimals and the locale's decimal separator, without grouping: "82.54"
// in English, "82,54" in German. It is for a value shown as the app gave it (a progress value, an ID
// or year in a table cell), where rounding or a thousands separator would change what it says.
func (l Locale) Plain(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if d := l.numberFormat().Decimal; d != "." {
		s = strings.Replace(s, ".", d, 1)
	}
	return s
}

// PlainPct is Plain with the locale's percent sign: "82.54%", "82,54 %".
func (l Locale) PlainPct(v float64) string {
	return fmt.Sprintf(kit.Or(l.Percent, English.Percent), l.Plain(v))
}
