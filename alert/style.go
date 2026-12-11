package alert

import "github.com/mind-vm/tabler-templ/internal/csp"

// styles is the kit's look for Tabler's alerts, in the manner of shadcn/ui and Radix: one clear tint of the
// variant colour instead of Tabler's twice-mixed pastel (16 % of the colour, then half again with the
// surface), a border that shows the colour, larger corners, a hairline shadow, a semibold heading and a
// description in the alert's colour rather than gray. Dark mode takes a stronger tint, so the alert stands
// out from the dark surface. Important alerts stay filled, with black or white text, whichever reaches AA on
// the fill (themes.On; Tabler switches to dark text too late); minor ones stay on the surface. The markup and
// classes stay Tabler's: the sheet only sets Tabler's alert custom properties and colours. It applies to
// every .alert on a page that renders Alert (or that loads kit.css).
var styles = csp.Sheet("alert", styleCSS)

const styleCSS = `.alert{` +
	`--tblr-alert-bg:light-dark(color-mix(in oklab,var(--tblr-alert-variant-color) 8%,var(--tblr-bg-surface)),color-mix(in oklab,var(--tblr-alert-variant-color) 12%,var(--tblr-bg-surface)));` +
	`--tblr-alert-border-color:light-dark(color-mix(in oklab,var(--tblr-alert-variant-color) 30%,var(--tblr-bg-surface)),color-mix(in oklab,var(--tblr-alert-variant-color) 38%,var(--tblr-bg-surface)));` +
	`--tblr-alert-border-radius:var(--tblr-border-radius-lg);` +
	`--tblr-alert-heading-font-weight:var(--tblr-font-weight-semibold);` +
	`background-color:var(--tblr-alert-bg);box-shadow:0 1px 2px 0 rgb(0 0 0/.05)}` +
	`.alert :is(.alert-description,.alert-list){color:color-mix(in oklab,var(--tblr-alert-color) 70%,var(--tblr-body-color))}` +
	`.alert .alert-icon{color:var(--tblr-alert-variant-color)}` +
	`.alert.alert-important{--tblr-alert-color:color(from var(--tblr-alert-variant-color) xyz-d65 calc(0.9505 * clamp(0,(0.1791 - y) * 1000,1)) clamp(0,(0.1791 - y) * 1000,1) calc(1.089 * clamp(0,(0.1791 - y) * 1000,1)));--tblr-alert-border-color:var(--tblr-alert-variant-color);background-color:var(--tblr-alert-variant-color);box-shadow:0 1px 3px 0 rgb(0 0 0/.1),0 1px 2px -1px rgb(0 0 0/.1)}` +
	`.alert.alert-important .alert-icon{color:inherit}` +
	`.alert.alert-important :is(.alert-description,.alert-list){color:inherit}` +
	`.alert.alert-minor{background:var(--tblr-bg-surface);border-color:var(--tblr-border-color);box-shadow:none}`
