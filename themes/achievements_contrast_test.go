package themes

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/game"
)

// Achievements (issue #141, PR 3): the text of every state keeps AA in every theme, in light and dark mode
// and over every primary colour of the panel: the rarity pills (common, rare, epic, legendary), the locked
// and secret tiles, the "New" ribbon and the peak of the legendary shine.

func achievementsCSS(t *testing.T) string {
	var b bytes.Buffer
	require.NoError(t, game.Styles().Render(context.Background(), &b))
	return b.String()
}

func TestAchievementContrast(t *testing.T) {
	css := achievementsCSS(t)
	// The formulas this test computes: the secondary text, the pill and the shine.
	for _, want := range []string{
		"--kit-ach-sub:light-dark(var(--tblr-gray-700),var(--tblr-gray-300))",
		"background:color-mix(in oklab,var(--kit-ach) 10%,transparent)",
		"color-mix(in srgb,var(--kit-ach) calc(var(--kit-game-shine,0)*30%),transparent)",
		".kit-ach-locked{--kit-ach:var(--tblr-gray-500);--kit-ach-text:var(--kit-ach-sub)",
	} {
		require.Contains(t, css, want)
	}
	blue := Signals[3]
	require.Equal(t, "blue", blue.Name)
	var gold Tier
	for _, tier := range Tiers {
		if tier.Name == "gold" {
			gold = tier
		}
	}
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
			sub, gray := rgb(grays[7]), rgb(grays[5]) // gray-700 and gray-500
			if dark {
				sub = rgb(grays[3]) // gray-300
			}
			rareText, rareDot := blue.Text, blue.Dot
			epic, goldText, goldDot := Tiers[3], gold.Text, gold.Dot
			epicText, epicDot := epic.Text, epic.Dot
			if dark {
				rareText, rareDot = blue.DarkText, blue.DarkDot
				epicText, epicDot = epic.DarkText, epic.DarkDot
				goldText, goldDot = gold.DarkText, gold.DarkDot
			}
			for _, s := range gameSurfaces(th, dark) {
				surface := channels(s)
				where := th.Label + " dark=" + map[bool]string{false: "false", true: "true"}[dark] + " on " + s
				// Text in the secondary gray: description, status, share, progress, summary, locked and secret tiles.
				assert.GreaterOrEqual(t, contrastOf(sub, surface), 4.5, "%s: secondary text", where)
				// The pills: 10 % of the rarity colour under their text.
				pill := func(name string, text [3]float64, dot [3]float64) [3]float64 {
					p := over(dot, surface, 0.10)
					assert.GreaterOrEqual(t, contrastOf(text, p), 4.5, "%s: %s pill", where, name)
					return p
				}
				pill("common and locked", sub, gray)
				pill("rare", channels(rareText), channels(rareDot))
				pill("epic", channels(epicText), channels(epicDot))
				gp := pill("legendary", channels(goldText), channels(goldDot))
				// The icon sits on the same tint; the shine at its peak adds 30 % of the colour once more.
				// The glyph is a graphic (aria-hidden, the text beside it says the same): 3:1.
				peak := over(channels(goldDot), gp, 0.30)
				assert.GreaterOrEqual(t, contrastOf(channels(goldText), peak), 3.0, "%s: legendary icon in the shine", where)
				// A locked medal sits on the muted ground; its gray glyph is a graphic (3:1).
				assert.GreaterOrEqual(t, contrastOf(sub, surface), 3.0, "%s: locked glyph", where)
			}
		}
		// The "New" ribbon is the primary colour with the text the badge computes.
		for _, p := range gamePrimaries(t, th) {
			assert.GreaterOrEqual(t, contrastOf(badgeText(p.light), p.light), 4.5, "%s, primary %s: New ribbon, light", th.Label, p.name)
			assert.GreaterOrEqual(t, contrastOf(badgeText(p.dark), p.dark), 4.5, "%s, primary %s: New ribbon, dark", th.Label, p.name)
		}
	}
	assert.Contains(t, css, ".kit-ach .ribbon{color:var(--tblr-primary-fg,#fff)}")
	assert.Contains(t, css, "@supports (color:oklch(from red l c h)){.kit-ach .ribbon{color:oklch(from var(--tblr-primary) clamp(0,(0.59 - l)*1000,1) 0 0)}}")
}
