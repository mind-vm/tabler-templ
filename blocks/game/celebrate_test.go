package game_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/blocks/game"
	"github.com/mind-vm/tabler-templ/confetti"
)

func TestCelebrateKindsAndDefaultGradients(t *testing.T) {
	for _, c := range []struct {
		p        game.CelebrateProps
		class    string
		gradient string
		title    string
	}{
		{game.CelebrateProps{}, "kit-game-celebrate-win", "card-gradient-gold", "You won!"},
		{game.CelebrateProps{Kind: game.KindLevelUp, Level: 13}, "kit-game-celebrate-level-up", "card-gradient-primary", "Level up!"},
		{game.CelebrateProps{Kind: game.KindAchievement, Achievement: &game.Achievement{Title: "Night owl", Earned: true}}, "kit-game-celebrate-achievement", "card-gradient-primary", "Achievement unlocked"},
		{game.CelebrateProps{Kind: game.KindBirthday}, "kit-game-celebrate-birthday", "card-gradient-rainbow", "Happy birthday!"},
	} {
		h := render(t, context.Background(), game.Celebrate(c.p))
		assert.Contains(t, h, "card card-gradient "+c.gradient+" kit-game-celebrate "+c.class, c.class)
		assert.Contains(t, h, `<h2 class="h1">`+c.title+`</h2>`, c.class)
		assert.NotContains(t, h, "<script", c.class)
	}
}

func TestCelebrateGradientOverride(t *testing.T) {
	h := render(t, context.Background(), game.Celebrate(game.CelebrateProps{Gradient: "azure"}))
	assert.Contains(t, h, "card-gradient-azure")
	assert.NotContains(t, h, "card-gradient-gold")
}

func TestCelebrateLevelUp(t *testing.T) {
	h := render(t, context.Background(), game.Celebrate(game.CelebrateProps{Kind: game.KindLevelUp, Level: 1234}))
	assert.Contains(t, h, "kit-game-badge-lg kit-game-pop")
	assert.Contains(t, h, "You reached level 1,234")
	g := render(t, german, game.Celebrate(game.CelebrateProps{Kind: game.KindLevelUp, Level: 1234}))
	assert.Contains(t, g, "Neues Level!")
	assert.Contains(t, g, "Sie haben Level 1.234 erreicht")
	custom := render(t, context.Background(), game.Celebrate(game.CelebrateProps{Kind: game.KindLevelUp, Level: 2, Text: templ.Raw("Custom text")}))
	assert.Contains(t, custom, "Custom text")
	assert.NotContains(t, custom, "You reached")
}

func TestCelebrateAchievementShowsItsTile(t *testing.T) {
	h := render(t, context.Background(), game.Celebrate(game.CelebrateProps{Kind: game.KindAchievement,
		Achievement: &game.Achievement{Title: "Night owl", Description: "Be active after midnight.", Rarity: game.RarityEpic, Earned: true}}))
	assert.Contains(t, h, "Night owl")
	assert.Contains(t, h, "Be active after midnight.")
	assert.Contains(t, h, "kit-ach-epic")
	assert.Contains(t, render(t, german, game.Celebrate(game.CelebrateProps{Kind: game.KindAchievement})), "Erfolg freigeschaltet")
}

func TestCelebrateWinAndBirthdayPictures(t *testing.T) {
	assert.Contains(t, render(t, context.Background(), game.Celebrate(game.CelebrateProps{})), `<div class="display-3 lh-1 mb-2" aria-hidden="true">🏆</div>`)
	assert.Contains(t, render(t, context.Background(), game.Celebrate(game.CelebrateProps{Kind: game.KindBirthday})), "🍾 🎉")
	e := render(t, context.Background(), game.Celebrate(game.CelebrateProps{Emoji: "🎁"}))
	assert.Contains(t, e, "🎁")
	assert.NotContains(t, e, "🏆")
	i := render(t, context.Background(), game.Celebrate(game.CelebrateProps{Icon: "ti-gift"}))
	assert.Contains(t, i, "kit-game-celebrate-icon")
	assert.NotContains(t, i, "🏆")
}

func TestCelebrateRewardTextAndActions(t *testing.T) {
	h := render(t, context.Background(), game.Celebrate(game.CelebrateProps{Title: "Winner", Reward: "NWYR20", Text: templ.Raw("<p>Enjoy 20% off.</p>"),
		Actions: templ.Raw(`<a class="btn" href="/claim">Claim</a>`)}))
	assert.Contains(t, h, `<h2 class="h1">Winner</h2>`)
	assert.Contains(t, h, "<strong>NWYR20</strong>")
	assert.Contains(t, h, "Enjoy 20% off.")
	assert.Contains(t, h, `href="/claim"`)
	bare := render(t, context.Background(), game.Celebrate(game.CelebrateProps{}))
	assert.NotContains(t, bare, "kit-game-celebrate-reward")
	assert.NotContains(t, bare, "mt-4")
}

// Confetti only when asked for; the script carries the page's nonce and nothing is inline in an attribute.
func TestCelebrateConfettiOnlyWhenSet(t *testing.T) {
	assert.NotContains(t, render(t, context.Background(), game.Celebrate(game.CelebrateProps{})), "Confetti")
	ctx := templ.WithNonce(context.Background(), "n0nce")
	h := render(t, ctx, game.Celebrate(game.CelebrateProps{Confetti: &confetti.Props{Count: 120}}))
	assert.Equal(t, 1, strings.Count(h, "tabler.Confetti"))
	assert.Contains(t, h, `<script nonce="n0nce">`)
	assert.Contains(t, h, `"count":120`)
	assert.NotRegexp(t, ` on[a-z]+=`, h)
	assert.NotContains(t, h, "javascript:")
}
