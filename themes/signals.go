package themes

import (
	"fmt"
	"math"
	"strings"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/internal/csp"
)

// Signal is a colour that means something (green good, yellow attention, red problem, blue info). It is the
// same in every theme. Dot is for dots, lines and areas (at least 3:1 against the page); Text is its dark
// tone for text, in pills, statuses, alerts and on buttons (at least 4.5:1, WCAG 2.1 AA). The signal colour
// itself is never a text colour. DarkText and DarkDot are the tones in dark mode (DarkDot empty: Dot).
type Signal struct {
	Name     string   // "green"
	Classes  []string // Tabler's colour names that mean it: "green", "success"
	Dot      string
	Text     string
	DarkText string
	DarkDot  string
}

// Signals are the signal colours of the design concept „Gestaltung“ (GS-07, v0.5).
var Signals = []Signal{
	{Name: "green", Classes: []string{"green", "success"}, Dot: "#22A04B", Text: "#1E7537", DarkText: "#4ADE80"},
	{Name: "yellow", Classes: []string{"yellow", "warning"}, Dot: "#B57F00", Text: "#8A5A00", DarkText: "#FACC15"},
	{Name: "red", Classes: []string{"red", "danger"}, Dot: "#E5484D", Text: "#B42318", DarkText: "#F87171"},
	{Name: "blue", Classes: []string{"blue", "azure", "info"}, Dot: "#2563EB", Text: "#1D4ED8", DarkText: "#60A5FA", DarkDot: "#3B82F6"},
}

// Marking is a named marking with its own colours, e.g. text from outside or an internal note (GS-07,
// GS-76). Package mark draws it; a theme may set the custom properties --kit-mark-<name>(-text|-bg).
type Marking struct {
	Name     string // "internal", "external"
	Dot      string
	Text     string
	DarkText string
	DarkDot  string
}

// Markings are the named markings: „intern, nie gesendet“ and „von außen“.
var Markings = []Marking{
	{Name: "internal", Dot: "#7C3AED", Text: "#6D28D9", DarkText: "#C4B5FD", DarkDot: "#8B5CF6"},
	{Name: "external", Dot: "#B45309", Text: "#92400E", DarkText: "#FCD34D", DarkDot: "#D97706"},
}

// Tier is a medal or rarity colour of the game blocks (package blocks/game): gold, silver and bronze for the
// top ranks, epic for rare things (the violet of the internal marking; legendary is gold, rare is the blue
// signal, common the grays). Like a signal it means the same in every theme. Dot is for rings and fills (at
// least 3:1 against the page); Text is its tone for text (at least 4.5:1); On is the colour of a number or
// glyph on a filled Dot (at least 4.5:1). DarkText, DarkDot and DarkOn are the tones in dark mode.
type Tier struct {
	Name     string // "gold"
	Dot      string
	Text     string
	On       string
	DarkText string
	DarkDot  string
	DarkOn   string
}

// Tiers are the medal and rarity colours, written as --kit-tier-<name>, -text and -on by SignalCSS. A theme
// or an app may set the custom properties itself.
var Tiers = []Tier{
	{Name: "gold", Dot: "#B07A00", Text: "#7A5200", On: "#1F1500", DarkText: "#FDE047", DarkDot: "#FACC15", DarkOn: "#1F1500"},
	{Name: "silver", Dot: "#7A828E", Text: "#4B5563", On: "#0F172A", DarkText: "#E2E8F0", DarkDot: "#CBD5E1", DarkOn: "#0F172A"},
	{Name: "bronze", Dot: "#A8612A", Text: "#8A4B1C", On: "#FFFFFF", DarkText: "#EBB88A", DarkDot: "#D08B54", DarkOn: "#1C0F05"},
	{Name: "epic", Dot: "#7C3AED", Text: "#6D28D9", On: "#FFFFFF", DarkText: "#C4B5FD", DarkDot: "#8B5CF6", DarkOn: "#0F0A1F"},
}

// Backgrounds the tones are checked on: the islands and the grey ground, and in dark mode Tabler's dark
// surfaces. Pills (10 % of the dot) are checked on both, alerts (16 %) on the island, where Tabler mixes them.
var (
	LightBackgrounds = []string{"#FFFFFF", "#F5F5F5"}
	DarkBackgrounds  = []string{"#151F2C", "#1D273B"}
)

// Contrast is the contrast ratio of two colours (#rrggbb) after WCAG 2.1, from 1 to 21. AA asks 4.5 for
// text and 3 for dots, lines and areas (GS-07).
func Contrast(fg, bg string) float64 { return contrastOf(channels(fg), channels(bg)) }

func channels(hex string) [3]float64 {
	var r, g, b int
	fmt.Sscanf(strings.TrimPrefix(hex, "#"), "%02x%02x%02x", &r, &g, &b)
	return [3]float64{float64(r), float64(g), float64(b)}
}

func luminance(c [3]float64) float64 {
	var l [3]float64
	for i, v := range c {
		v /= 255
		if v <= 0.03928 {
			l[i] = v / 12.92
		} else {
			l[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*l[0] + 0.7152*l[1] + 0.0722*l[2]
}

func contrastOf(a, b [3]float64) float64 {
	la, lb := luminance(a), luminance(b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

func rgbTriplet(hex string) string {
	var r, g, b int
	fmt.Sscanf(strings.TrimPrefix(hex, "#"), "%02x%02x%02x", &r, &g, &b)
	return fmt.Sprintf("%d, %d, %d", r, g, b)
}

// SignalCSS sets the signal colours and makes Tabler's coloured text use their dark tones: pills
// (bg-*-lt), statuses, text-*, alerts, filled badges and buttons. The focus ring of fields takes the
// primary colour in full, so it reaches 3:1 in every theme. On touch screens and below 1200 px fields
// take 16 px. It applies in every theme; load it after Tabler and the theme.
func SignalCSS() string {
	var b strings.Builder
	// The focus ring is a line (3:1): the primary colour in full, not at Tabler's 50 % over the ground.
	b.WriteString(":root{--tblr-focus-ring-opacity:1;--tblr-focus-ring-opacity-dark:1;")
	for _, s := range Signals {
		fmt.Fprintf(&b, "--kit-signal-%s:%s;--kit-signal-%s-text:%s;--kit-signal-%[1]s-fill:%[4]s;", s.Name, s.Dot, s.Name, s.Text)
		for _, c := range s.Classes {
			fmt.Fprintf(&b, "--tblr-%s:%s;--tblr-%s-rgb:%s;", c, s.Dot, c, rgbTriplet(s.Dot))
		}
	}
	for _, m := range Markings {
		fmt.Fprintf(&b, "--kit-mark-%s:%s;--kit-mark-%s-text:%s;--kit-mark-%s-bg:color-mix(in oklab,%s 10%%,transparent);", m.Name, m.Dot, m.Name, m.Text, m.Name, m.Dot)
	}
	for _, t := range Tiers {
		fmt.Fprintf(&b, "--kit-tier-%s:%s;--kit-tier-%s-text:%s;--kit-tier-%s-on:%s;", t.Name, t.Dot, t.Name, t.Text, t.Name, t.On)
	}
	b.WriteString("}[data-bs-theme=dark]{")
	for _, s := range Signals {
		fmt.Fprintf(&b, "--kit-signal-%s-text:%s;", s.Name, s.DarkText)
		if s.DarkDot != "" {
			fmt.Fprintf(&b, "--kit-signal-%s:%s;", s.Name, s.DarkDot)
			for _, c := range s.Classes {
				fmt.Fprintf(&b, "--tblr-%s:%s;--tblr-%s-rgb:%s;", c, s.DarkDot, c, rgbTriplet(s.DarkDot))
			}
		}
	}
	for _, m := range Markings {
		fmt.Fprintf(&b, "--kit-mark-%s-text:%s;", m.Name, m.DarkText)
		if m.DarkDot != "" {
			fmt.Fprintf(&b, "--kit-mark-%s:%s;", m.Name, m.DarkDot)
		}
	}
	for _, t := range Tiers {
		fmt.Fprintf(&b, "--kit-tier-%s:%s;--kit-tier-%s-text:%s;--kit-tier-%s-on:%s;", t.Name, t.DarkDot, t.Name, t.DarkText, t.Name, t.DarkOn)
	}
	b.WriteString("}")
	for _, s := range Signals {
		t := "var(--kit-signal-" + s.Name + "-text)"
		var text, fill, alert, important, btn, outline []string
		for _, c := range s.Classes {
			text = append(text, ".bg-"+c+"-lt", ".text-"+c, ".status-"+c, ".badge-outline.text-"+c)
			fill = append(fill, ".badge.bg-"+c)
			alert = append(alert, ".alert-"+c+":not(.alert-important)")
			important = append(important, ".alert-important.alert-"+c)
			btn = append(btn, ".btn-"+c)
			outline = append(outline, ".btn-outline-"+c, ".btn-ghost-"+c)
		}
		fmt.Fprintf(&b, "%s{color:%s!important}", strings.Join(text, ","), t)
		// A fill (filled badge, button, important alert) takes the dark text tone in both modes, with white
		// text: Text has at least 4.5:1 against white, so the pair holds, and a fill stays calm on a dark page.
		// On picks the text colour, so it holds for a theme that changes the tone too.
		fillC := "var(--kit-signal-" + s.Name + "-fill)"
		on := On(fillC)
		hover := "color-mix(in oklab," + fillC + " 85%,#000)"
		fmt.Fprintf(&b, "%s{background-color:%s!important;color:%s!important}", strings.Join(fill, ","), fillC, on)
		fmt.Fprintf(&b, "%s{--tblr-alert-color:%s}", strings.Join(alert, ","), t)
		fmt.Fprintf(&b, "%s{--tblr-alert-variant-color:%s}", strings.Join(important, ","), fillC)
		fmt.Fprintf(&b, "%s{--tblr-btn-color:%[2]s;--tblr-btn-bg:%[3]s;--tblr-btn-border-color:%[3]s;--tblr-btn-hover-color:%[2]s;--tblr-btn-hover-bg:%[4]s;--tblr-btn-hover-border-color:%[4]s;--tblr-btn-active-color:%[2]s;--tblr-btn-active-bg:color-mix(in oklab,%[3]s 75%%,#000)}", strings.Join(btn, ","), on, fillC, hover)
		fmt.Fprintf(&b, "%s{--tblr-btn-color:%s;--tblr-btn-hover-color:%s;--tblr-btn-hover-bg:%s;--tblr-btn-hover-border-color:%[4]s}", strings.Join(outline, ","), t, on, fillC)
	}
	b.WriteString(aaRules())
	b.WriteString(touchFields)
	return b.String()
}

// FgColors are Tabler's colours whose text colour on a fill (--tblr-<colour>-fg) SignalCSS sets with On.
var FgColors = []string{"primary", "secondary", "success", "info", "warning", "danger", "muted", "blue", "azure",
	"indigo", "purple", "pink", "red", "orange", "yellow", "lime", "green", "teal", "cyan"}

// On is the text colour on a fill of the CSS colour c: black or white, whichever reaches AA. It reads the
// relative luminance of WCAG 2.1 straight from the colour (Y of CIE XYZ, color(from c xyz-d65 …)): below
// Y = 0.179 white has the better contrast, above it black, and at that point both have 4.58:1, so the better
// one always reaches 4.5:1. Tabler's own --tblr-<colour>-fg switches to dark text only above an OKLCH
// lightness of 0.669, where white text has about 3:1. The browser resolves On where it is used, so it
// follows light-dark() in c.
func On(c string) string {
	k := "clamp(0,(0.1791 - y) * 1000,1)" // 1: white, 0: black
	return "color(from " + c + " xyz-d65 calc(0.9505 * " + k + ") " + k + " calc(1.089 * " + k + "))"
}

// aaRules raise Tabler's contrast to AA where its defaults fall short (GS-07):
//   - the text on fills of every colour (On) and on gray fills (Tabler sets it to the gray itself);
//   - the active page of a pagination (white in Tabler, also on a light primary colour);
//   - the secondary gray: gray-500 has 4.4:1 on the gray ground, halfway to gray-600 it has 4.5:1 on the
//     grounds of every base; in dark mode halfway from gray-400 to gray-300, for the active rows of lists;
//   - the text tones of the primary colour and the grays in dark mode (lightness 0.75 instead of 0.7);
//   - ribbons (Tabler writes them in the primary colour's text colour, also on a red ribbon) and the
//     description of a price (a fixed gray in Tabler, the same in dark mode);
//   - the messages of form validation: the signal tone, not the dot.
//
// The custom properties sit on every element that sets a colour mode, so they follow the mode of a dark
// navbar too.
func aaRules() string {
	var b strings.Builder
	b.WriteString(":root,[data-bs-theme]{")
	for _, c := range FgColors {
		fmt.Fprintf(&b, "--tblr-%s-fg:%s;", c, On("var(--tblr-"+c+")"))
	}
	// Tabler sets --tblr-gray-<shade>-fg to the gray itself, so text on a gray fill is invisible.
	for _, g := range []int{50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950} {
		fmt.Fprintf(&b, "--tblr-gray-%d-fg:%s;", g, On(fmt.Sprintf("var(--tblr-gray-%d)", g)))
	}
	b.WriteString("--tblr-secondary:light-dark(color-mix(in oklab,var(--tblr-gray-500),var(--tblr-gray-600)),color-mix(in oklab,var(--tblr-gray-400),var(--tblr-gray-300)));")
	b.WriteString("--tblr-muted:light-dark(color-mix(in oklab,var(--tblr-gray-500),var(--tblr-gray-600)),color-mix(in oklab,var(--tblr-gray-400),var(--tblr-gray-300)));")
	// Tabler's text tones (--tblr-<colour>-text) reach a lightness of only 0.7 in dark mode: 4.3:1 on a tint.
	for _, c := range []string{"primary", "secondary", "muted"} {
		fmt.Fprintf(&b, "--tblr-%[1]s-text:light-dark(oklch(from var(--tblr-%[1]s) min(l,0.47) calc(c * 0.84) h),oklch(from var(--tblr-%[1]s) max(l,0.75) calc(c * 0.84) h));", c)
	}
	b.WriteString("--tblr-form-invalid-color:var(--kit-signal-red-text);--tblr-form-valid-color:var(--kit-signal-green-text)}")
	// Tabler writes the description of a price in a fixed gray, the same in dark mode.
	b.WriteString(".pricing-price-description{color:var(--tblr-secondary-text)}")
	b.WriteString(".pagination{--tblr-pagination-active-color:var(--tblr-primary-fg)}")
	for _, c := range FgColors {
		fmt.Fprintf(&b, ".ribbon.bg-%s{color:var(--tblr-%[1]s-fg)}", c)
	}
	return b.String()
}

// touchFields gives fields 16 px on touch screens and below 1200 px: iOS Safari zooms in on a field
// below 16 px when it gets focus, and the page stays zoomed. :is() lifts the selector to (0,1,1), so it
// beats .form-control-sm. Desktop with a mouse keeps Tabler's sizes; zooming stays allowed.
const touchFields = `@media (max-width:1199.98px),(pointer:coarse){` +
	`:is(input:not([type=checkbox],[type=radio],[type=range],[type=button],[type=submit],[type=reset],[type=image],[type=color],[type=hidden]),select,textarea){font-size:max(16px,1rem)}` +
	`.form-control-sm,.form-select-sm{min-height:36px}}`

var signalSheet = csp.SheetFunc("themes/signals", SignalCSS)

// SignalStyles renders SignalCSS once per page (with the nonce of templ.WithNonce). Put it in the head
// after Tabler's stylesheets and the theme.
func SignalStyles() templ.Component { return signalSheet }
