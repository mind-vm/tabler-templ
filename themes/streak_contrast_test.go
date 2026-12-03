package themes

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/game"
)

// The streak's day discs: done is the badge's colour pair (TestLevelBadgeContrast), frozen is the body
// colour on the primary at 10 % over the surface, missed, today and future are the body colour on the surface
// (the weekday names too). The flame is the gold tier's text colour
// on the surface (TestTierContrastAA), and the at-risk hint is the body colour on the gold dot at 14 %. The
// rings are not the only carrier of a state: every state has its glyph and a read-out.
func TestStreakContrast(t *testing.T) {
	var b bytes.Buffer
	require.NoError(t, game.Styles().Render(context.Background(), &b))
	css := b.String()
	assert.Equal(t, "gold", Tiers[0].Name)
	for _, want := range []string{
		`.kit-game-day-frozen .kit-game-day-mark{border-color:var(--tblr-primary);color:var(--tblr-body-color);background:color-mix(in oklab,var(--tblr-primary) 10%,var(--tblr-bg-surface,#fff))}`,
		`.kit-game-day-done .kit-game-day-mark{border-color:var(--tblr-primary);color:var(--tblr-primary-fg,#fff);background:var(--tblr-primary)}`,
		`color:oklch(from var(--tblr-primary) clamp(0,(0.59 - l)*1000,1) 0 0)`,
		`color:var(--tblr-body-color);background:var(--tblr-bg-surface,#fff)}`,
		`color:var(--kit-tier-gold-text,` + Tiers[0].Text + `)`,
		`color-mix(in oklab,var(--kit-tier-gold,` + Tiers[0].Dot + `) 14%,var(--tblr-bg-surface,#fff))`,
	} {
		assert.Contains(t, css, want)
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
			body := rgb(grays[7])
			gold := Tiers[0].Dot
			if dark {
				body = rgb(grays[2])
				gold = Tiers[0].DarkDot
			}
			for _, s := range gameSurfaces(th, dark) {
				surface := channels(s)
				where := th.Label + " on " + s
				assert.GreaterOrEqual(t, contrastOf(body, surface), 4.5, "%s: today", where)
				assert.GreaterOrEqual(t, contrastOf(body, mix(gold, s, 0.14)), 4.5, "%s: the hint", where)
				for _, p := range gamePrimaries(t, th) {
					c := p.light
					if dark {
						c = p.dark
					}
					assert.GreaterOrEqual(t, contrastOf(body, mixOklab(c, surface, 0.10)), 4.5, "%s: frozen day, primary %s", where, p.name)
				}
			}
		}
	}
}
