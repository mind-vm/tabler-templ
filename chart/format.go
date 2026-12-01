package chart

import (
	"context"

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
	if p.Format.IsZero() {
		if f := locale.From(ctx).Number; f != locale.English.Number {
			p.Format = f
		}
	}
	return p
}
