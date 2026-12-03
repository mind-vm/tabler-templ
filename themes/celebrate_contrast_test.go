package themes

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/game"
)

// The celebration card and metric.Gradient sit on Tabler's card-gradient-*: the card's own background laid over
// the gradient, 86 % at the edge where the gradient starts and 100 % from 40 % of the way. The worst case for
// the text is therefore 14 % of a gradient colour over the surface. Body text (the card text, the reward, the value
// and the subheader of metric.Gradient) needs 4.5:1 on it. The muted text (75 % of the body colour) would not reach
// it on every gradient, so neither block uses it. Checked in every theme, in light and dark, for the gold and
// rainbow gradients and the primary colour of every panel.
var celebrateGradients = map[string][]string{
	"gold":    {"#9d4100", "#bf7122", "#f59f00", "#ffd700"},
	"rainbow": {"#78c5d6", "#459ba8", "#79c267", "#c5d647", "#f5d63d", "#f08b33", "#e868a2", "#be61a5"},
}

func TestCelebrateGradientContrast(t *testing.T) {
	var b bytes.Buffer
	require.NoError(t, game.Styles().Render(context.Background(), &b))
	for _, want := range []string{
		`.kit-game-celebrate-text{max-width:36rem;margin:0 auto 1rem;color:var(--tblr-body-color)}`,
		`color:var(--tblr-body-color);background:var(--tblr-bg-surface,#fff)}`,
	} {
		assert.Contains(t, b.String(), want)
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
			if dark {
				body = rgb(grays[2])
			}
			for _, s := range gameSurfaces(th, dark) {
				surface := channels(s)
				check := func(name string, colour [3]float64) {
					where := th.Label + " on " + s + ", gradient " + name
					tinted := over(colour, surface, 0.14)
					assert.GreaterOrEqual(t, contrastOf(body, tinted), 4.5, "%s: body text", where)
				}
				for name, stops := range celebrateGradients {
					for _, hex := range stops {
						check(name+" "+hex, channels(hex))
					}
				}
				for _, p := range gamePrimaries(t, th) {
					c := p.light
					if dark {
						c = p.dark
					}
					check("primary "+p.name, c)
				}
			}
		}
	}
}
