// Package themes holds ready-made looks for Tabler, in the spirit of shadcn/ui's themes: each Theme is an
// accent color, a gray base, a font and a corner radius, for light and dark mode. Some are combinations of
// Tabler's own theme settings (package theme); others bring their own palette from Tailwind CSS's colors,
// which shadcn builds on, and a web font. A theme only sets Tabler's CSS custom properties: the markup of
// the components stays Tabler's.
//
//	p := layout.PageProps{Title: "Orders", Head: head(), …}
//	themes.Rose.Apply(&p)            // the look, its CSS and fonts in the head
//
// Users can switch themes in layout.ThemeSettings with Section(); the choice is saved in the browser.
// An app defines its own theme the same way, as a Theme value.
package themes

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/mind-vm/tabler-templ/cdn"
	"github.com/mind-vm/tabler-templ/theme"
)

// Attribute is the attribute on <html> that names the theme.
const Attribute = "data-bs-theme-pack"

// FontsVersion is the version of the Fontsource packages the fonts load from (jsDelivr).
const FontsVersion = "5.3.0"

// Font is a web font from Fontsource, loaded from cdn.Base (jsDelivr or the app's own copy): the variable
// font @fontsource-variable/<Package>, or with Weights the static font @fontsource/<Package> in those weights,
// for families Fontsource has no variable font of.
type Font struct {
	Family  string // the CSS family, e.g. "Inter Variable"
	Package string // e.g. "inter"
	Weights []int  // static weights, e.g. 400, 600; empty for a variable font
}

// NPM is the font's npm package: @fontsource-variable/<Package>, or @fontsource/<Package> for a static font.
func (f Font) NPM() string {
	if len(f.Weights) > 0 {
		return "@fontsource/" + f.Package
	}
	return "@fontsource-variable/" + f.Package
}

// Stylesheets are the font's files in its package: index.css, or one <weight>.css per weight.
func (f Font) Stylesheets() []string {
	if len(f.Weights) == 0 {
		return []string{"index.css"}
	}
	var ss []string
	for _, w := range f.Weights {
		ss = append(ss, strconv.Itoa(w)+".css")
	}
	return ss
}

// URLs are the font's stylesheets on cdn.Base; the browser downloads a font file only when the font is used.
func (f Font) URLs() []string {
	var us []string
	for _, s := range f.Stylesheets() {
		us = append(us, cdn.URL(f.NPM(), FontsVersion, s))
	}
	return us
}

// URL is the font's first stylesheet; a static font has one per weight (URLs).
func (f Font) URL() string {
	return f.URLs()[0]
}

// Fonts the themes use.
var (
	Inter         = Font{Family: "Inter Variable", Package: "inter"}
	Geist         = Font{Family: "Geist Variable", Package: "geist"}
	GeistMono     = Font{Family: "Geist Mono Variable", Package: "geist-mono"}
	DMSans        = Font{Family: "DM Sans Variable", Package: "dm-sans"}
	Nunito        = Font{Family: "Nunito Variable", Package: "nunito"}
	Manrope       = Font{Family: "Manrope Variable", Package: "manrope"}
	Outfit        = Font{Family: "Outfit Variable", Package: "outfit"}
	Figtree       = Font{Family: "Figtree Variable", Package: "figtree"}
	Lora          = Font{Family: "Lora Variable", Package: "lora"}
	JetBrainsMono = Font{Family: "JetBrains Mono Variable", Package: "jetbrains-mono"}
	Rubik         = Font{Family: "Rubik Variable", Package: "rubik"}
	IBMPlexSans   = Font{Family: "IBM Plex Sans Variable", Package: "ibm-plex-sans"}
	IBMPlexMono   = Font{Family: "IBM Plex Mono", Package: "ibm-plex-mono", Weights: []int{400, 500, 600, 700}} // no variable font
)

// Theme is a look.
type Theme struct {
	Name        string // its value of Attribute, e.g. "rose"; "" for Tabler's own look
	Label       string // e.g. "Rose"
	Description string
	// Settings are Tabler's theme settings the look uses; they are attributes on <html> like any other
	// setting, so a user's own choice in the panel still wins.
	Settings theme.Settings
	// Mode is the default color mode: "light", "dark" or "" for the browser's preference.
	Mode string
	// Primary is the accent color for light mode and PrimaryDark for dark mode (default Primary), any CSS
	// color, when Settings.Primary has no Tabler color for it. PrimaryFg is the text on it.
	Primary, PrimaryDark, PrimaryFg string
	// Accent is the primary colour's tone for links and the focus ring when Primary is too light for them
	// (text needs 4.5:1, a line 3:1; GS-07 of the design concept), e.g. the 700 shade; AccentDark the same in
	// dark mode. Empty Accent: Primary; empty AccentDark: Tabler's dark link (primary with 40 % white).
	Accent, AccentDark string
	// Grays is a gray palette (shades 50 to 950) when Settings.Base has none for it.
	Grays []string
	Font  *Font // the body font, instead of Settings.Font
	Mono  *Font // the monospace font
	// Rules are CSS rules of the theme's own beyond the custom properties, e.g. a patterned page ground or
	// glowing buttons. "&" stands for the theme's selector ([data-bs-theme-pack="<name>"]); every rule
	// must start with it, so the rules apply only under the theme: "& body{…}".
	Rules string

	fixed bool // Fixed: the head links only this theme
}

// Tailwind is a color of Tailwind CSS's palettes, e.g. Tailwind("rose", 600).
func Tailwind(name string, shade int) string {
	return palettes[name][shade]
}

// TailwindGrays is a Tailwind palette as Grays, e.g. TailwindGrays("mauve").
func TailwindGrays(name string) []string {
	var gs []string
	for _, s := range []int{50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950} {
		gs = append(gs, palettes[name][s])
	}
	return gs
}

// Attrs are the theme's attributes for <html>: its name and its Tabler settings.
func (t Theme) Attrs() map[string]any {
	a := map[string]any{}
	for k, v := range t.Settings.Attrs() {
		a[k] = v
	}
	if t.Name != "" {
		a[Attribute] = t.Name
	}
	return a
}

func (t Theme) fonts() []Font {
	var fs []Font
	if t.Font != nil {
		fs = append(fs, *t.Font)
	}
	if t.Mono != nil {
		fs = append(fs, *t.Mono)
	}
	return fs
}

// CSS is the theme's own rules: custom properties that apply while the user has not picked that setting
// themselves (a data-bs-theme-* attribute on <html> wins).
func (t Theme) CSS() string {
	if t.Name == "" {
		return ""
	}
	sel := `[` + Attribute + `="` + t.Name + `"]`
	var b strings.Builder
	if t.Primary != "" {
		dark := t.PrimaryDark
		if dark == "" {
			dark = t.Primary
		}
		fmt.Fprintf(&b, "%s:not([data-bs-theme-primary]){--tblr-primary:light-dark(%s,%s);", sel, t.Primary, dark)
		if rgb := rgbOf(t.Primary); rgb != "" {
			fmt.Fprintf(&b, "--tblr-primary-rgb:%s;", rgb)
		}
		if t.PrimaryFg != "" {
			fmt.Fprintf(&b, "--tblr-primary-fg:%s;", t.PrimaryFg)
		}
		b.WriteString("}")
	}
	if t.Accent != "" {
		dark := t.AccentDark
		if dark == "" { // Tabler's own dark link: the primary colour lightened with 40 % white
			dark = "color-mix(in oklab, var(--tblr-white) 40%, var(--tblr-primary))"
		}
		// No --tblr-link-color-rgb: Tabler 1.8 neither emits nor reads it.
		fmt.Fprintf(&b, "%s:not([data-bs-theme-primary]){--tblr-link-color:light-dark(%[2]s,%[3]s);--tblr-link-hover-color:light-dark(%[2]s,%[3]s);--tblr-focus-ring-color:light-dark(%[2]s,%[3]s)}", sel, t.Accent, dark)
	}
	if len(t.Grays) == 11 {
		fmt.Fprintf(&b, "%s:not([data-bs-theme-base]){", sel)
		for i, s := range []int{50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950} {
			fmt.Fprintf(&b, "--tblr-gray-%d:%s;", s, t.Grays[i])
		}
		b.WriteString("}")
	}
	if r := t.Settings.Radius; r != "" && r != theme.Radius1 {
		fmt.Fprintf(&b, "%s:not([data-bs-theme-radius]){--tblr-border-radius-scale:%s}", sel, r)
	}
	if t.Font != nil {
		fmt.Fprintf(&b, "%s:not([data-bs-theme-font]){--tblr-font-sans-serif:%q,system-ui,-apple-system,\"Segoe UI\",Roboto,sans-serif;--tblr-body-font-family:var(--tblr-font-sans-serif)}", sel, t.Font.Family)
	}
	if t.Mono != nil {
		fmt.Fprintf(&b, "%s{--tblr-font-monospace:%q,ui-monospace,SFMono-Regular,Menlo,monospace}", sel, t.Mono.Family)
	}
	b.WriteString(strings.ReplaceAll(t.Rules, "&", sel))
	return b.String()
}

// rgbOf converts an oklch() color to "r, g, b" for Tabler's --tblr-primary-rgb; "" for other colors.
func rgbOf(c string) string {
	if !strings.HasPrefix(c, "oklch(") {
		return ""
	}
	f := strings.Fields(strings.NewReplacer("oklch(", "", ")", "", "%", "", "deg", "").Replace(c))
	if len(f) < 3 {
		return ""
	}
	num := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
	l, ch, h := num(f[0])/100, num(f[1]), num(f[2])*math.Pi/180
	a, bb := ch*math.Cos(h), ch*math.Sin(h)
	l_ := math.Pow(l+0.3963377774*a+0.2158037573*bb, 3)
	m_ := math.Pow(l-0.1055613458*a-0.0638541728*bb, 3)
	s_ := math.Pow(l-0.0894841775*a-1.2914855480*bb, 3)
	lin := [3]float64{
		4.0767416621*l_ - 3.3077115913*m_ + 0.2309699292*s_,
		-1.2684380046*l_ + 2.6097574011*m_ - 0.3413193965*s_,
		-0.0041960863*l_ - 0.7034186147*m_ + 1.7076147010*s_,
	}
	var out []string
	for _, x := range lin {
		if x <= 0.0031308 {
			x *= 12.92
		} else {
			x = 1.055*math.Pow(x, 1/2.4) - 0.055
		}
		out = append(out, strconv.Itoa(int(math.Round(math.Max(0, math.Min(1, x))*255))))
	}
	return strings.Join(out, ", ")
}

func ptr(f Font) *Font { return &f }

// The themes. Tabler, Zinc, Slate, Ocean, Forest and Paper are combinations of Tabler's own settings; the
// others bring a Tailwind palette and a web font, Arcade and ControlRoom their own palette and rules (Rules).
var (
	Tabler = Theme{Label: "Tabler", Description: "Tabler's own look: blue on neutral gray."}
	Zinc   = Theme{Name: "zinc", Label: "Zinc", Description: "Black and white on cool gray, like shadcn/ui's default.",
		Settings: theme.Settings{Primary: theme.Inverted, Base: theme.Zinc, Radius: theme.Radius1}}
	Slate = Theme{Name: "slate", Label: "Slate", Description: "Indigo on blue-gray.",
		Settings: theme.Settings{Primary: theme.Indigo, Base: theme.Slate}}
	Ocean = Theme{Name: "ocean", Label: "Ocean", Description: "Azure on blue-gray, with rounder corners.",
		Settings: theme.Settings{Primary: theme.Azure, Base: theme.Slate, Radius: theme.Radius15}}
	Forest = Theme{Name: "forest", Label: "Forest", Description: "Green on warm gray, with tighter corners.",
		Settings: theme.Settings{Primary: theme.Green, Base: theme.Stone, Radius: theme.Radius05}}
	Paper = Theme{Name: "paper", Label: "Paper", Description: "Black and white, serif type and square corners, like print.",
		Settings: theme.Settings{Primary: theme.Inverted, Base: theme.Stone, Font: theme.Serif, Radius: theme.Radius0}}

	Rose = Theme{Name: "rose", Label: "Rose", Description: "Rose on zinc, set in Inter.",
		Settings: theme.Settings{Base: theme.Zinc}, Primary: Tailwind("rose", 600), PrimaryDark: Tailwind("rose", 500), Accent: Tailwind("rose", 700), Font: ptr(Inter)}
	Violet = Theme{Name: "violet", Label: "Violet", Description: "Violet on mauve, set in Geist, with round corners.",
		Settings: theme.Settings{Radius: theme.Radius15}, Primary: Tailwind("violet", 600), PrimaryDark: Tailwind("violet", 500),
		Grays: TailwindGrays("mauve"), Font: ptr(Geist), Mono: ptr(GeistMono)}
	Amber = Theme{Name: "amber", Label: "Amber", Description: "Amber with dark text on warm gray, set in Nunito.",
		Settings: theme.Settings{Base: theme.Stone, Radius: theme.Radius15}, Primary: Tailwind("amber", 500), PrimaryDark: Tailwind("amber", 400),
		PrimaryFg: Tailwind("amber", 950), Accent: Tailwind("amber", 800), Font: ptr(Nunito)}
	Emerald = Theme{Name: "emerald", Label: "Emerald", Description: "Emerald on olive gray, set in DM Sans.",
		Primary: Tailwind("emerald", 600), PrimaryDark: Tailwind("emerald", 500), Accent: Tailwind("emerald", 700), Grays: TailwindGrays("olive"), Font: ptr(DMSans)}
	Graphite = Theme{Name: "graphite", Label: "Graphite", Description: "Monochrome with Geist and Geist Mono, small corners.",
		Settings: theme.Settings{Base: theme.Neutral, Radius: theme.Radius05}, Primary: Tailwind("neutral", 900), PrimaryDark: Tailwind("neutral", 50),
		PrimaryFg: "light-dark(var(--tblr-light), var(--tblr-dark))", Font: ptr(Geist), Mono: ptr(GeistMono)}
	Sunset = Theme{Name: "sunset", Label: "Sunset", Description: "Orange on taupe, set in Outfit, with the roundest corners.",
		Settings: theme.Settings{Radius: theme.Radius2}, Primary: Tailwind("orange", 600), PrimaryDark: Tailwind("orange", 500),
		Accent: Tailwind("orange", 700), Grays: TailwindGrays("taupe"), Font: ptr(Outfit)}
	Midnight = Theme{Name: "midnight", Label: "Midnight", Description: "Dark by default: indigo on blue-gray, set in Manrope.",
		Mode: "dark", Settings: theme.Settings{Base: theme.Slate}, Primary: Tailwind("indigo", 600), PrimaryDark: Tailwind("indigo", 400),
		Font: ptr(Manrope), Mono: ptr(JetBrainsMono)}
	Arcade = Theme{Name: "arcade", Label: "Arcade", Description: "Dark by default, for gamified and community apps: blue-violet on night-blue gray, a dotted ground, glowing buttons and gradient progress bars, set in Rubik.",
		Mode: "dark", Settings: theme.Settings{Radius: theme.Radius15},
		Primary: "oklch(54% 0.22 277deg)", PrimaryDark: "oklch(56% 0.22 278deg)", Accent: "oklch(48% 0.22 277deg)", AccentDark: "oklch(78% 0.13 285deg)",
		Grays: arcadeGrays, Font: ptr(Rubik), Mono: ptr(JetBrainsMono), Rules: arcadeRules}
	// ControlRoom (Kontrollraum) is the look of operations consoles: dark by default, near-black surfaces,
	// one turquoise accent, square corners, hairlines instead of shadows, labels in uppercase monospace and
	// figures in tabular or monospace digits. Its Go name drops the space of its label.
	ControlRoom = Theme{Name: "control-room", Label: "Control Room", Description: "Dark by default, for operations consoles: one turquoise accent on near-black, square corners, hairlines instead of shadows, labels in uppercase monospace and tabular figures, set in IBM Plex Sans and IBM Plex Mono.",
		Mode: "dark", Settings: theme.Settings{Radius: theme.Radius0},
		Primary: "oklch(48.4% 0.085 186.1deg)", PrimaryDark: "oklch(79.7% 0.124 188.4deg)", PrimaryFg: "light-dark(#FFFFFF, #08090A)",
		Accent: "oklch(48.4% 0.085 186.1deg)", AccentDark: "oklch(81.6% 0.111 188.7deg)",
		Grays: controlRoomGrays, Font: ptr(IBMPlexSans), Mono: ptr(IBMPlexMono), Rules: controlRoomRules}
)

// controlRoomGrays are near-neutral grays with a faint blue cast. In dark mode the page (900) and the
// cards (800) are near-black, the hairlines 700 and the secondary text 400; in light mode the page is 50,
// the hairlines 200 and the secondary text 500 (4.5:1 on white and on the page).
var controlRoomGrays = []string{
	"oklch(98.5% 0.001 286.4deg)", "oklch(96.7% 0.002 247.8deg)", "oklch(92.2% 0.004 271.4deg)", "oklch(82.9% 0.008 260.7deg)",
	"oklch(64.9% 0.015 262.4deg)", "oklch(50.2% 0.014 264.4deg)", "oklch(33.9% 0.01 254deg)", "oklch(26.4% 0.006 258.4deg)",
	"oklch(16.8% 0.003 248deg)", "oklch(13.9% 0.003 246.3deg)", "oklch(10.8% 0.004 285.8deg)",
}

// controlRoomRules: no card shadows but a solid hairline, tabular digits in tables, datagrids and badges
// (not in running text: tabular figures widen the hyphens of some fonts too), labels (subheaders,
// pretitles, datagrid titles, dropdown headers, table heads) in uppercase monospace, and the figures of
// metric cards (.h1 and .display-* in a card body; .h2 and .h3 there are often headings) in the monospace
// font. The primary colour is
// dark in light mode (white text on it) and light in dark mode (near-black text on it), so it is readable
// as text on the surfaces in both.
const controlRoomRules = `&{--tblr-shadow-card:none}` +
	`& :is(.table,.datagrid-content,.badge){font-variant-numeric:tabular-nums}` +
	`& .card{--tblr-card-box-shadow:none;--tblr-card-border-color:var(--tblr-border-color)}` +
	`& :is(.subheader,.page-pretitle,.datagrid-title,.dropdown-header,.table thead th){font-family:var(--tblr-font-monospace);text-transform:uppercase;letter-spacing:.08em}` +
	`& .card-body :is(.h1,.display-1,.display-2,.display-3,.display-4,.display-5,.display-6){font-family:var(--tblr-font-monospace);letter-spacing:-.02em}`

// arcadeGrays are night-blue grays (hue 280): the dark surfaces of chat and game apps, with a violet cast.
var arcadeGrays = []string{
	"oklch(97.5% 0.006 280deg)", "oklch(94.5% 0.012 280deg)", "oklch(89% 0.018 280deg)", "oklch(80% 0.024 280deg)",
	"oklch(68% 0.03 280deg)", "oklch(55% 0.035 280deg)", "oklch(42% 0.04 280deg)", "oklch(31% 0.045 280deg)",
	"oklch(23.5% 0.042 280deg)", "oklch(18.5% 0.036 280deg)", "oklch(14% 0.03 280deg)",
}

// arcadeRules: a dotted ground behind the page, the primary colour glowing on buttons and the focus ring,
// and progress bars as a blue-to-violet gradient, like an XP bar. Text in the primary colour (outline and
// ghost buttons, text-primary, bg-primary-lt) takes the accent instead: it keeps 4.5:1 on the dark surfaces,
// where the primary colour, dark enough for white text on it, does not (GS-07).
const arcadeRules = `&{--kit-arcade-glow:color-mix(in oklab,var(--tblr-primary) 45%,transparent);--kit-arcade-violet:light-dark(oklch(52% 0.24 300deg),oklch(62% 0.24 305deg))}` +
	`&{--kit-game-glow:0 0 0 1px color-mix(in oklab,var(--tblr-primary) 60%,transparent),0 4px 18px -4px var(--kit-arcade-glow);--kit-game-shine:1}` +
	`& body{background-image:radial-gradient(circle at 1px 1px,light-dark(color-mix(in oklab,var(--tblr-primary) 22%,transparent),color-mix(in oklab,var(--tblr-gray-300) 22%,transparent)) 1px,transparent 1.5px);background-size:22px 22px;background-attachment:fixed}` +
	`& .card{box-shadow:light-dark(0 1px 2px rgba(30,20,80,.06),0 1px 0 color-mix(in oklab,var(--tblr-white) 4%,transparent) inset,0 8px 24px rgba(0,0,0,.25))}` +
	`& .btn-primary:not(:disabled):not(.disabled){box-shadow:0 0 0 1px color-mix(in oklab,var(--tblr-primary) 60%,transparent),0 4px 18px -4px var(--kit-arcade-glow)}` +
	`& .btn-primary:not(:disabled):not(.disabled):hover{box-shadow:0 0 0 1px var(--tblr-primary),0 6px 24px -4px var(--kit-arcade-glow);transform:translateY(-1px)}` +
	`& .btn{transition:box-shadow .15s,transform .15s,background-color .15s,border-color .15s,color .15s}` +
	`& .progress-bar:not([class*="bg-"]){background-image:linear-gradient(90deg,var(--tblr-primary),var(--kit-arcade-violet))}` +
	`&:not([data-bs-theme-primary]) :is(.btn-outline-primary,.btn-ghost-primary){--tblr-btn-color:var(--tblr-link-color);--tblr-btn-disabled-color:var(--tblr-link-color)}` +
	`&:not([data-bs-theme-primary]) :is(.text-primary,.bg-primary-lt,.link-primary){color:var(--tblr-link-color)!important}` +
	`& .avatar{box-shadow:0 0 0 2px light-dark(var(--tblr-white),var(--tblr-gray-800))}` +
	`@media (prefers-reduced-motion:reduce){& .btn-primary:not(:disabled):not(.disabled):hover{transform:none}}`

func init() {
	for _, t := range All {
		for _, f := range t.fonts() {
			cdn.Register("theme:"+t.Name, f.NPM(), FontsVersion, f.Stylesheets()...)
		}
	}
}

// All are the themes in the order the panel shows them.
var All = []Theme{Tabler, Zinc, Slate, Ocean, Forest, Paper, Rose, Violet, Amber, Emerald, Graphite, Sunset, Midnight, Arcade, ControlRoom}

// Find returns the theme with that name ("" or "tabler" is Tabler's own look).
func Find(name string) (Theme, bool) {
	if name == "tabler" {
		name = ""
	}
	for _, t := range All {
		if t.Name == name {
			return t, true
		}
	}
	return Theme{}, false
}
