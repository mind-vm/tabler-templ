package themes

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/game"
	"github.com/mind-vm/tabler-templ/theme"
)

// Gamification (issue #141): the tier colours (gold, silver, bronze, epic) and the level badge keep AA
// (WCAG 2.1) in every theme, in light and dark mode, and over every primary colour of the theme panel.

func TestTiersCSS(t *testing.T) {
	css := SignalCSS()
	for _, tier := range Tiers {
		assert.Contains(t, css, "--kit-tier-"+tier.Name+":"+tier.Dot+";--kit-tier-"+tier.Name+"-text:"+tier.Text+";--kit-tier-"+tier.Name+"-on:"+tier.On+";")
		assert.Contains(t, css, "--kit-tier-"+tier.Name+":"+tier.DarkDot+";--kit-tier-"+tier.Name+"-text:"+tier.DarkText+";--kit-tier-"+tier.Name+"-on:"+tier.DarkOn+";")
	}
	assert.Contains(t, css, "}[data-bs-theme=dark]{", "the dark tones are in the dark block")
	assert.Equal(t, []string{"gold", "silver", "bronze", "epic"}, func() (n []string) {
		for _, tier := range Tiers {
			n = append(n, tier.Name)
		}
		return
	}())
}

// The surfaces of a theme: the islands and the ground (its gray 50), and in dark mode its dark surfaces and
// Tabler's.
func gameSurfaces(th Theme, dark bool) []string {
	grays := th.Grays
	if len(grays) != 11 {
		base := string(th.Settings.Base)
		if base == "" {
			base = "neutral"
		}
		grays = TailwindGrays(base)
	}
	if dark {
		return append([]string{hexOf(rgbOf(grays[8])), hexOf(rgbOf(grays[9]))}, DarkBackgrounds...)
	}
	return append([]string{"#FFFFFF", hexOf(rgbOf(grays[0]))}, LightBackgrounds...)
}

func TestTierContrastAA(t *testing.T) {
	for _, th := range All {
		for _, dark := range []bool{false, true} {
			for _, s := range gameSurfaces(th, dark) {
				for _, tier := range Tiers {
					text, dot := tier.Text, tier.Dot
					if dark {
						text, dot = tier.DarkText, tier.DarkDot
					}
					where := th.Label + " " + tier.Name + " on " + s
					assert.GreaterOrEqual(t, Contrast(text, s), 4.5, "%s: text %s", where, text)
					assert.GreaterOrEqual(t, Contrast(dot, s), 3.0, "%s: dot %s", where, dot)
					// Text in a pill: 10 % of the dot over the surface.
					assert.GreaterOrEqual(t, contrastOf(channels(text), mix(dot, s, 0.10)), 4.5, "%s: text in a pill", where)
				}
			}
		}
	}
	for _, tier := range Tiers {
		assert.GreaterOrEqual(t, Contrast(tier.On, tier.Dot), 4.5, "%s: the number on its medal", tier.Name)
		assert.GreaterOrEqual(t, Contrast(tier.DarkOn, tier.DarkDot), 4.5, "%s: the number on its medal, dark", tier.Name)
	}
}

type gamePrimary struct {
	name        string
	light, dark [3]float64
}

// gamePrimaries are the primary colours the level badge sits on in th: the theme's own, then every colour
// of the panel (a picked colour turns the theme's own primary off), inverted included.
func gamePrimaries(t *testing.T, th Theme) []gamePrimary {
	grays := th.Grays
	if len(grays) != 11 {
		base := string(th.Settings.Base)
		if base == "" {
			base = "neutral"
		}
		grays = TailwindGrays(base)
	}
	pick := func(c theme.Color) gamePrimary {
		if c == theme.Inverted {
			return gamePrimary{string(c), rgb(grays[8]), rgb("oklch(98.51% 0 0deg)")} // gray-800; in dark mode gray-50
		}
		if c == "" {
			c = theme.Blue
		}
		p, ok := tablerPrimaries[c]
		require.True(t, ok, "%s: Tabler colour %q", th.Label, c)
		return gamePrimary{string(c), rgb(p), rgb(p)}
	}
	var ps []gamePrimary
	if th.Primary != "" {
		p := gamePrimary{"own", rgb(th.Primary), rgb(th.Primary)}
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
	return append(ps, pick(theme.Inverted))
}

// badgeText is the colour the game sheet gives text on the primary colour: white below the lightness
// 0.59 (OKLab), black above, so it keeps 4.5:1 on any primary. Tabler's --tblr-primary-fg is white on
// most of the panel's colours, and does not (yellow 2.0:1, lime 2.3:1, orange 2.9:1).
func badgeText(primary [3]float64) [3]float64 {
	if oklab(primary)[0] < 0.59 {
		return [3]float64{255, 255, 255}
	}
	return [3]float64{0, 0, 0}
}

func TestLevelBadgeContrast(t *testing.T) {
	var b bytes.Buffer
	require.NoError(t, game.Styles().Render(context.Background(), &b))
	// The formula badgeText computes.
	assert.Contains(t, b.String(), `color:oklch(from var(--tblr-primary) clamp(0,(0.59 - l)*1000,1) 0 0)`)
	assert.Contains(t, b.String(), `color:var(--tblr-primary-fg,#fff)`, "the fallback where relative colours are not known")

	for _, th := range All {
		for _, p := range gamePrimaries(t, th) {
			assert.GreaterOrEqual(t, contrastOf(badgeText(p.light), p.light), 4.5, "%s, primary %s, light", th.Label, p.name)
			assert.GreaterOrEqual(t, contrastOf(badgeText(p.dark), p.dark), 4.5, "%s, primary %s, dark", th.Label, p.name)
		}
	}
}

// Arcade sets the two hooks of the game sheet in one line, from its own glow.
func TestArcadeGameHooks(t *testing.T) {
	css := Arcade.CSS()
	assert.Contains(t, css, `--kit-game-glow:0 0 0 1px color-mix(in oklab,var(--tblr-primary) 60%,transparent),0 4px 18px -4px var(--kit-arcade-glow)`)
	assert.Contains(t, css, `--kit-game-shine:1`)
	for _, th := range All {
		if th.Name != "arcade" {
			assert.NotContains(t, th.CSS(), "--kit-game-", th.Label)
		}
	}
}
