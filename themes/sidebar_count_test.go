package themes

import (
	"bytes"
	"context"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/sidebar"
	"github.com/mind-vm/tabler-templ/theme"
)

// Issue #117: the neutral and primary counts of sidebar.Item keep 4.5:1 (WCAG 2.1 AA) in every theme, in light
// and dark mode, on the sidebar's surfaces, on the current page's link and under their own 10 % tint.

// tablerPrimaries are Tabler's accent colours (tabler-themes.css 1.7.3): a theme picks one with
// Settings.Primary, and users can pick any of them in the theme panel, over every theme. They are the same in
// light and dark mode; inverted (gray-800, in dark mode gray-50) follows the grays.
var tablerPrimaries = map[theme.Color]string{
	theme.Blue:   "oklch(54.6% 0.1724 254.2deg)",
	theme.Azure:  "oklch(66.26% 0.1358 246.81deg)",
	theme.Indigo: "oklch(55.66% 0.2082 268.35deg)",
	theme.Purple: "oklch(57.83% 0.2186 319.15deg)",
	theme.Pink:   "oklch(58.81% 0.201 5.25deg)",
	theme.Red:    "oklch(58.29% 0.1941 25.59deg)",
	theme.Orange: "oklch(68.51% 0.1954 44.57deg)",
	theme.Yellow: "oklch(77.02% 0.1658 71.02deg)",
	theme.Lime:   "oklch(70.99% 0.1897 131.53deg)",
	theme.Green:  "oklch(67.38% 0.1885 145.43deg)",
	theme.Teal:   "oklch(64.32% 0.1338 164.7deg)",
	theme.Cyan:   "oklch(65.52% 0.1105 212.17deg)",
}

func rgb(c string) [3]float64 {
	if strings.HasPrefix(c, "#") {
		return channels(c)
	}
	return channels(hexOf(rgbOf(c)))
}

// oklab and back, for color-mix(in oklab, …).
func toLinear(v float64) float64 {
	v /= 255
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func oklab(c [3]float64) [3]float64 {
	r, g, b := toLinear(c[0]), toLinear(c[1]), toLinear(c[2])
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return [3]float64{
		0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

func fromOklab(c [3]float64) [3]float64 {
	l := math.Pow(c[0]+0.3963377774*c[1]+0.2158037573*c[2], 3)
	m := math.Pow(c[0]-0.1055613458*c[1]-0.0638541728*c[2], 3)
	s := math.Pow(c[0]-0.0894841775*c[1]-1.2914855480*c[2], 3)
	lin := [3]float64{
		4.0767416621*l - 3.3077115913*m + 0.2309699292*s,
		-1.2684380046*l + 2.6097574011*m - 0.3413193965*s,
		-0.0041960863*l - 0.7034186147*m + 1.7076147010*s,
	}
	var out [3]float64
	for i, x := range lin {
		x = math.Max(0, math.Min(1, x))
		if x <= 0.0031308 {
			x *= 12.92
		} else {
			x = 1.055*math.Pow(x, 1/2.4) - 0.055
		}
		out[i] = x * 255
	}
	return out
}

// mixOklab is color-mix(in oklab, a share, b).
func mixOklab(a, b [3]float64, share float64) [3]float64 {
	x, y := oklab(a), oklab(b)
	return fromOklab([3]float64{x[0]*share + y[0]*(1-share), x[1]*share + y[1]*(1-share), x[2]*share + y[2]*(1-share)})
}

// over lays fg with alpha over bg, as the browser composites a translucent colour.
func over(fg, bg [3]float64, alpha float64) [3]float64 {
	return [3]float64{fg[0]*alpha + bg[0]*(1-alpha), fg[1]*alpha + bg[1]*(1-alpha), fg[2]*alpha + bg[2]*(1-alpha)}
}

func TestSidebarCountRules(t *testing.T) {
	var b bytes.Buffer
	require.NoError(t, sidebar.Styles().Render(context.Background(), &b))
	css := b.String()
	// The formulas the contrast test below computes.
	for _, want := range []string{
		`.kit-sidebar-badge.bg-secondary-lt{color:light-dark(var(--tblr-gray-600),var(--tblr-gray-300))!important}`,
		`.kit-sidebar-badge.bg-primary-lt{color:light-dark(color-mix(in oklab,var(--tblr-primary) 65%,#000),color-mix(in oklab,var(--tblr-primary) 45%,#fff))!important}`,
		`.kit-sidebar[data-collapsed] .kit-sidebar-badge:not(.bg-red-lt){background:currentColor!important}`,
	} {
		assert.Contains(t, css, want)
	}
	// Arcade's accent rule is more specific than the sidebar's and wins for the primary count.
	assert.Contains(t, Arcade.CSS(), `:not([data-bs-theme-primary]) :is(.text-primary,.bg-primary-lt,.link-primary){color:var(--tblr-link-color)!important}`)
}

func TestSidebarCountContrast(t *testing.T) {
	white, black := channels("#FFFFFF"), channels("#000000")
	for _, th := range All {
		grays := th.Grays
		if len(grays) != 11 {
			base := string(th.Settings.Base)
			if base == "" {
				base = "neutral"
			}
			grays = TailwindGrays(base) // Tabler's bases are Tailwind's grays
		}
		g := func(shade int) [3]float64 {
			for i, s := range []int{50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950} {
				if s == shade {
					return rgb(grays[i])
				}
			}
			panic(shade)
		}
		// The theme's own primary colour, then every colour of the panel over the theme (a picked colour
		// turns the theme's own primary rules off: :not([data-bs-theme-primary])).
		type primary struct {
			name       string
			light      [3]float64
			dark       [3]float64
			accentWins bool // the theme's Rules colour .bg-primary-lt with its accent (Arcade)
		}
		pick := func(c theme.Color) primary {
			if c == theme.Inverted {
				return primary{name: string(c), light: g(800), dark: rgb("oklch(98.51% 0 0deg)")}
			}
			if c == "" {
				c = theme.Blue
			}
			p, ok := tablerPrimaries[c]
			require.True(t, ok, "%s: Tabler colour %q", th.Label, c)
			return primary{name: string(c), light: rgb(p), dark: rgb(p)}
		}
		var ps []primary
		if th.Primary != "" {
			p := primary{name: "own", light: rgb(th.Primary), dark: rgb(th.Primary), accentWins: strings.Contains(th.Rules, ".bg-primary-lt")}
			if th.PrimaryDark != "" {
				p.dark = rgb(th.PrimaryDark)
			}
			ps = append(ps, p)
		} else {
			ps = append(ps, pick(th.Settings.Primary))
		}
		for c := range tablerPrimaries {
			ps = append(ps, pick(c))
		}
		ps = append(ps, pick(theme.Inverted))

		for _, mode := range []struct {
			dark                 bool
			surfaces             []string
			body, gray, sec, mix [3]float64
			share                float64 // of the primary colour in the text
		}{
			{false, append([]string{"#FFFFFF", hexOf(rgbOf(grays[0]))}, LightBackgrounds...), g(700), g(600), g(500), black, 0.65},
			{true, append([]string{hexOf(rgbOf(grays[8])), hexOf(rgbOf(grays[9]))}, DarkBackgrounds...), g(200), g(300), g(400), white, 0.45},
		} {
			for _, s := range mode.surfaces {
				surface := channels(s)
				active := over(mode.body, surface, 0.07) // the current page's link
				for _, ground := range [][3]float64{surface, active} {
					c := contrastOf(mode.gray, over(mode.sec, ground, 0.10))
					assert.GreaterOrEqual(t, c, 4.5, "%s dark=%v: neutral count on %s is %.2f:1", th.Label, mode.dark, s, c)
					for _, p := range ps {
						bg, accent := p.light, th.Accent
						if mode.dark {
							bg, accent = p.dark, th.AccentDark
						}
						text := mixOklab(bg, mode.mix, mode.share)
						if p.accentWins {
							text = rgb(accent)
						}
						c := contrastOf(text, over(bg, ground, 0.10))
						assert.GreaterOrEqual(t, c, 4.5, "%s dark=%v, primary %s: count on %s is %.2f:1", th.Label, mode.dark, p.name, s, c)
					}
				}
			}
		}
	}
}
