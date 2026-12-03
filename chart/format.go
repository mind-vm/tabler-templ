package chart

import (
	"context"
	"time"

	"github.com/mind-vm/tabler-templ/locale"
)

// Format is how numbers are written: up to Decimals decimals (trailing zeros dropped), Decimal as the
// decimal separator and Group between groups of three digits ("" for none). It is locale.NumberFormat.
// The zero value takes the page's locale (locale.With), which is English, ECharts' own numbers
// (12,400.5), without one. Props.Format sets it for an ECharts chart; the SVG charts (package
// chart/svg) use the same type.
type Format = locale.NumberFormat

// Number is a Format with up to maxDecimals decimals, decimal as the decimal separator and group
// between groups of three digits ("" for none).
func Number(maxDecimals int, decimal, group string) Format {
	return locale.NumberOf(maxDecimals, decimal, group)
}

var (
	English = locale.English.Number // 12,400.5
	German  = locale.German.Number  // 12.400,5
)

// localized returns p with the page's number format where Format is unset. English is the kit's own
// default and stays unset, so a page without a locale renders exactly as before.
func (p Props) localized(ctx context.Context) Props {
	l := locale.From(ctx)
	if s := l.PercentSuffix(); s != "%" {
		p.percent = s
	}
	if p.Format.IsZero() && (l.Number != locale.English.Number || p.percent != "") {
		p.Format = l.Number
	}
	if l.Tag != locale.English.Tag || l.MonthsShort != locale.English.MonthsShort || l.Months != locale.English.Months {
		p.loc = &l
	}
	return p
}

// calendarNames are the month and weekday names a chart script gives ECharts for its time axes.
type calendarNames struct {
	Tag           string     `json:"tag"`
	Months        [12]string `json:"months"`
	MonthsShort   [12]string `json:"monthsShort"`
	Weekdays      [7]string  `json:"weekdays"`
	WeekdaysShort [7]string  `json:"weekdaysShort"`
}

// names is the locale's calendar names for the script, nil for English (ECharts' own).
func (p Props) names() *calendarNames {
	if p.loc == nil {
		return nil
	}
	return &calendarNames{Tag: p.loc.Tag, Months: p.loc.Months, MonthsShort: p.loc.MonthsShort,
		Weekdays: p.loc.Weekdays, WeekdaysShort: p.loc.WeekdaysShort}
}

// monthYear writes t as month and year in the page's locale ("Jan 2006" in English).
func (p Props) monthYear(t time.Time) string {
	if p.loc == nil {
		return t.Format("Jan 2006")
	}
	return p.loc.MonthYear(t)
}
