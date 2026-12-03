package themes

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/game"
)

// Quests and the reward toast (issue #141, PR 5): the text of every state keeps AA in every theme, in light
// and dark mode, over every primary colour of the panel and every surface: the secondary text (gray-700,
// in dark mode gray-300), the claimable quest (6 % of the primary colour, text in the page's text colour),
// the reward pill (gold text on 10 % gold, also on the claimable tint), the expired quest and the reward
// toast's amount and icon.
func TestQuestContrast(t *testing.T) {
	var b bytes.Buffer
	require.NoError(t, game.Styles().Render(context.Background(), &b))
	css := b.String()
	// The formulas this test computes.
	for _, want := range []string{
		".kit-quests{--kit-quest-sub:light-dark(var(--tblr-gray-700),var(--tblr-gray-300))",
		".kit-quest-claimable{--kit-quest-sub:var(--tblr-body-color);border-color:var(--tblr-primary);background:color-mix(in oklab,var(--tblr-primary) 6%,var(--tblr-bg-surface,#fff))}",
		".kit-quest-reward{flex:none;padding:.0625rem .5rem;border-radius:var(--tblr-border-radius-pill,99px);font-size:.8125rem;font-weight:600;font-variant-numeric:tabular-nums;color:var(--kit-tier-gold-text,#7A5200);background:color-mix(in oklab,var(--kit-tier-gold,#B07A00) 10%,transparent)}",
		".kit-quest-expired .kit-quest-reward{color:var(--kit-quest-sub);background:var(--tblr-bg-surface-secondary)}",
		"color:var(--kit-tier-gold-text,#7A5200);background:color-mix(in oklab,var(--kit-tier-gold,#B07A00) 14%,transparent)",
		".kit-reward-amount{font-size:1.25rem;font-weight:700;line-height:1.2;font-variant-numeric:tabular-nums;color:var(--kit-tier-gold-text,#7A5200)}",
	} {
		require.Contains(t, css, want)
	}
	var gold Tier
	for _, tier := range Tiers {
		if tier.Name == "gold" {
			gold = tier
		}
	}
	require.Equal(t, "gold", gold.Name)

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
			sub, body := rgb(grays[7]), rgb(grays[7]) // gray-700 is Tabler's text colour in light mode
			goldText, goldDot := gold.Text, gold.Dot
			if dark {
				sub, body = rgb(grays[3]), rgb(grays[2]) // gray-300; gray-200
				goldText, goldDot = gold.DarkText, gold.DarkDot
			}
			mode := map[bool]string{false: "light", true: "dark"}[dark]
			for _, s := range gameSurfaces(th, dark) {
				surface := channels(s)
				where := th.Label + " " + mode + " on " + s
				assert.GreaterOrEqual(t, contrastOf(sub, surface), 4.5, "%s: description, count, status, summary, expired reward", where)
				pill := over(channels(goldDot), surface, 0.10)
				assert.GreaterOrEqual(t, contrastOf(channels(goldText), pill), 4.5, "%s: reward pill", where)
				// The toast: the amount on the surface, the icon on 14 % gold.
				assert.GreaterOrEqual(t, contrastOf(channels(goldText), surface), 4.5, "%s: reward amount", where)
				assert.GreaterOrEqual(t, contrastOf(channels(goldText), over(channels(goldDot), surface, 0.14)), 3.0, "%s: reward icon", where)
				for _, p := range gamePrimaries(t, th) {
					c := p.light
					if dark {
						c = p.dark
					}
					tint := mixOklab(c, surface, 0.06)
					w := where + ", primary " + p.name
					assert.GreaterOrEqual(t, contrastOf(body, tint), 4.5, "%s: claimable quest text", w)
					assert.GreaterOrEqual(t, contrastOf(channels(goldText), over(channels(goldDot), tint, 0.10)), 4.5, "%s: reward pill on the claimable quest", w)
				}
			}
		}
	}
}
