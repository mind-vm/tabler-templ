package themes

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/game"
)

// The game sheet repeats the values of Tiers as the fallbacks of the tier tokens, as package mark does.
func TestGameSheetTierFallbacks(t *testing.T) {
	var b bytes.Buffer
	require.NoError(t, game.Styles().Render(context.Background(), &b))
	css := b.String()
	for _, tier := range Tiers {
		if tier.Name == "epic" {
			continue // the achievements use it
		}
		assert.Contains(t, css, "var(--kit-tier-"+tier.Name+","+tier.Dot+")", tier.Name)
		assert.Contains(t, css, "var(--kit-tier-"+tier.Name+"-on,"+tier.On+")", tier.Name)
	}
}

// The leaderboard's own row is the primary colour at 6 % over the surface (color-mix in oklab), and the
// podium's steps are a tier at 14 %. The page's text colour (Tabler: gray-700, in dark mode gray-200) and
// its secondary text (75 % of it; the own row uses the text colour for it) keep AA on them, in every theme, light and dark, over every primary of the
// panel and every surface.
func TestLeaderboardTintContrast(t *testing.T) {
	var b bytes.Buffer
	require.NoError(t, game.Styles().Render(context.Background(), &b))
	assert.Contains(t, b.String(), `background:color-mix(in oklab,var(--tblr-primary) 6%,var(--tblr-bg-surface,#fff))`)
	assert.Contains(t, b.String(), `.kit-game-self{--tblr-secondary-color:var(--tblr-body-color);`, "muted text on the own row is the text colour")
	assert.Contains(t, b.String(), `color-mix(in oklab,var(--kit-game-tier,var(--tblr-secondary)) 14%,var(--tblr-bg-surface,#fff))`)

	for _, th := range All {
		grays := th.Grays
		if len(grays) != 11 {
			base := string(th.Settings.Base)
			if base == "" {
				base = "neutral"
			}
			grays = TailwindGrays(base)
		}
		for _, dark := range []bool{false, true} {
			body := rgb(grays[7])
			if dark {
				body = rgb(grays[2])
			}
			for _, s := range gameSurfaces(th, dark) {
				surface := channels(s)
				check := func(tint [3]float64, where string, secondary bool) {
					assert.GreaterOrEqual(t, contrastOf(body, tint), 4.5, "%s: text on %s", th.Label, where)
					if secondary {
						assert.GreaterOrEqual(t, contrastOf(over(body, tint, 0.75), tint), 4.5, "%s: secondary text on %s", th.Label, where)
					}
				}
				for _, p := range gamePrimaries(t, th) {
					c := p.light
					if dark {
						c = p.dark
					}
					check(mixOklab(c, surface, 0.06), "the own row, primary "+p.name+" over "+s, false)
				}
				for _, tier := range Tiers[:3] {
					dot := tier.Dot
					if dark {
						dot = tier.DarkDot
					}
					check(mixOklab(channels(dot), surface, 0.14), tier.Name+" step over "+s, false)
				}
			}
		}
	}
}
