package game_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/blocks/game"
	"github.com/mind-vm/tabler-templ/kit"
)

var earnedAt = time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)

func TestAchievementEarned(t *testing.T) {
	a := game.Achievement{Title: "First steps", Description: "Finish the tour.", Icon: "ti-flame", Rarity: game.RarityRare, Earned: true, EarnedAt: earnedAt, Share: 62.4}
	h := render(t, context.Background(), game.AchievementTile(a))
	assert.Contains(t, h, `class="kit-ach kit-ach-rare kit-ach-earned"`)
	assert.Contains(t, h, "First steps")
	assert.Contains(t, h, "Finish the tour.")
	assert.Contains(t, h, "ti-flame")
	assert.Contains(t, h, "ti-circle-check")
	assert.Contains(t, h, "Earned on ")
	assert.Contains(t, h, "2026")
	assert.Contains(t, h, `<span class="kit-ach-rarity">Rare</span>`, "the rarity is written out, not only coloured")
	assert.Contains(t, h, "62% of members have this", "no decimals above 10 %")
	assert.NotContains(t, h, "progressbar")
	assert.NotContains(t, h, "ribbon")
	assert.NotContains(t, h, "kit-ach-shine", "only legendary ones shine")
}

func TestAchievementEarnedWithoutDate(t *testing.T) {
	h := render(t, context.Background(), game.AchievementTile(game.Achievement{Title: "T", Earned: true}))
	assert.Contains(t, h, "Earned")
	assert.NotContains(t, h, "Earned on")
	assert.Contains(t, h, "ti-trophy", "the default icon")
	assert.Contains(t, h, `kit-ach-common`)
}

func TestAchievementLockedShowsProgress(t *testing.T) {
	a := game.Achievement{Title: "Regular", Description: "Visit 5 days.", Progress: 3, Goal: 5, Share: 4.3}
	h := render(t, context.Background(), game.AchievementTile(a))
	assert.Contains(t, h, `class="kit-ach kit-ach-common kit-ach-locked"`)
	assert.Contains(t, h, "ti-lock")
	assert.Contains(t, h, "Locked")
	assert.Contains(t, h, `role="progressbar"`)
	assert.Contains(t, h, `aria-valuetext="3 of 5"`)
	assert.Contains(t, h, `aria-valuenow="60"`)
	assert.Contains(t, h, `<span class="kit-ach-count">3 of 5</span>`)
	assert.Contains(t, h, "4.3% of members have this", "one decimal below 10 %")
	// An earned one shows no progress, whatever it was.
	a.Earned = true
	assert.NotContains(t, render(t, context.Background(), game.AchievementTile(a)), "progressbar")
	// No goal, no bar.
	a.Earned, a.Goal = false, 0
	assert.NotContains(t, render(t, context.Background(), game.AchievementTile(a)), "progressbar")
}

func TestAchievementSecret(t *testing.T) {
	a := game.Achievement{Title: "The Cake", Description: "It is a lie.", Rarity: game.RarityLegendary, Secret: true, Progress: 1, Goal: 2, Share: 1, Icon: "ti-cake", Href: "/a/cake"}
	h := render(t, context.Background(), game.AchievementTile(a))
	assert.Contains(t, h, "Hidden achievement")
	assert.Contains(t, h, "Keep playing to find out.")
	assert.Contains(t, h, "ti-question-mark")
	assert.Contains(t, h, "Locked")
	for _, secret := range []string{"The Cake", "It is a lie.", "Legendary", "progressbar", "ti-cake", "members", "/a/cake"} {
		assert.NotContains(t, h, secret, "a secret achievement does not give %q away", secret)
	}
	a.Earned, a.EarnedAt = true, earnedAt
	h = render(t, context.Background(), game.AchievementTile(a))
	assert.Contains(t, h, "The Cake")
	assert.Contains(t, h, "Legendary")
	assert.Contains(t, h, `href="/a/cake"`)
	assert.NotContains(t, h, "Hidden achievement", "earned: revealed")
}

func TestAchievementNewRibbon(t *testing.T) {
	h := render(t, context.Background(), game.AchievementTile(game.Achievement{Title: "T", Earned: true, New: true}))
	assert.Contains(t, h, `class="ribbon"`)
	assert.Contains(t, h, ">New<")
	assert.Contains(t, h, "kit-ach-new")
	assert.Contains(t, render(t, german, game.AchievementTile(game.Achievement{Title: "T", Earned: true, New: true})), ">Neu<")
}

func TestAchievementLegendaryShines(t *testing.T) {
	earned := render(t, context.Background(), game.AchievementTile(game.Achievement{Title: "T", Rarity: game.RarityLegendary, Earned: true}))
	assert.Contains(t, earned, "kit-ach-legendary kit-ach-earned")
	assert.Contains(t, earned, "kit-ach-shine")
	locked := render(t, context.Background(), game.AchievementTile(game.Achievement{Title: "T", Rarity: game.RarityLegendary}))
	assert.NotContains(t, locked, "kit-ach-shine", "a locked one does not shine")
	assert.Contains(t, locked, "Legendary")
}

func TestAchievementInGerman(t *testing.T) {
	a := game.Achievement{Title: "Stammgast", Rarity: game.RarityEpic, Earned: true, EarnedAt: earnedAt, Share: 3.5, New: true}
	h := render(t, german, game.AchievementTile(a))
	assert.Contains(t, h, "Erreicht am 28.11.2026")
	assert.Contains(t, h, ">Episch<")
	assert.Contains(t, h, "3,5\u00a0% der Mitglieder haben diesen Erfolg")
	l := render(t, german, game.AchievementTile(game.Achievement{Title: "T", Progress: 1200, Goal: 5000}))
	assert.Contains(t, l, "Gesperrt")
	assert.Contains(t, l, `aria-valuetext="1.200 von 5.000"`)
	s := render(t, german, game.AchievementTile(game.Achievement{Title: "T", Secret: true}))
	assert.Contains(t, s, "Geheimer Erfolg")
	assert.Contains(t, s, "Spielen Sie weiter")
}

func TestAchievementsList(t *testing.T) {
	items := []game.Achievement{
		{Title: "A", Earned: true, EarnedAt: earnedAt},
		{Title: "B", Goal: 4, Progress: 1},
		{Title: "C"},
	}
	h := render(t, context.Background(), game.Achievements(game.AchievementsProps{Title: "Achievements"}, items))
	assert.Contains(t, h, `<ul class="kit-ach-grid" aria-label="Achievements">`)
	assert.Equal(t, 3, strings.Count(h, "<li>"))
	assert.Contains(t, h, "1 of 3 earned")
	assert.NotContains(t, h, `class="card"`)
	assert.Contains(t, render(t, german, game.Achievements(game.AchievementsProps{Title: "Erfolge", Card: true, Min: "12rem"}, items)), "1 von 3 erreicht")
	c := render(t, context.Background(), game.Achievements(game.AchievementsProps{Card: true, Min: "12rem"}, items))
	assert.Contains(t, c, `class="card"`)
	assert.Contains(t, c, `style="--kit-ach-min:12rem;"`)
	assert.NotContains(t, c, "kit-ach-summary", "no title, no summary")
	assert.Contains(t, c, `aria-label="Achievements"`)
}

func TestAchievementsCompact(t *testing.T) {
	items := []game.Achievement{{Title: "A", Rarity: game.RarityEpic, Earned: true, New: true}, {Title: "B"}}
	h := render(t, context.Background(), game.Achievements(game.AchievementsProps{Compact: true}, items))
	assert.Contains(t, h, `class="kit-ach-grid kit-ach-compact"`)
	assert.Contains(t, h, `title="A, Earned"`)
	assert.Contains(t, h, `visually-hidden">A, Epic, Earned</span>`)
	assert.Contains(t, h, `visually-hidden">B, Common, Locked</span>`)
	assert.Contains(t, h, "kit-ach-dot")
	assert.NotContains(t, h, "kit-ach-title", "icons only")
}

func TestAchievementMessagesOverride(t *testing.T) {
	m := kit.English
	m.Game.Locked = "Closed"
	m.Game.Rarity.Rare = "Scarce"
	ctx := kit.WithMessages(context.Background(), m)
	h := render(t, ctx, game.AchievementTile(game.Achievement{Title: "T", Rarity: game.RarityRare}))
	assert.Contains(t, h, "Closed")
	assert.Contains(t, h, "Scarce")
}

// The rarity colours are the kit's tokens (tier and signal), and the locked medal goes gray while its text
// keeps the gray of the other secondary texts.
func TestAchievementSheetTokens(t *testing.T) {
	css := renderRaw(t, context.Background(), game.Styles())
	for _, want := range []string{
		"--kit-ach:var(--kit-signal-blue,#2563EB);--kit-ach-text:var(--kit-signal-blue-text,#1D4ED8)",
		"--kit-ach:var(--kit-tier-epic,#7C3AED);--kit-ach-text:var(--kit-tier-epic-text,#6D28D9)",
		"--kit-ach:var(--kit-tier-gold,#B07A00);--kit-ach-text:var(--kit-tier-gold-text,#7A5200)",
		"--kit-ach-sub:light-dark(var(--tblr-gray-700),var(--tblr-gray-300))",
		".kit-ach-locked .kit-ach-icon{filter:grayscale(1)",
		"color:oklch(from var(--tblr-primary) clamp(0,(0.59 - l)*1000,1) 0 0)",
		"color-mix(in srgb,var(--kit-ach) calc(var(--kit-game-shine,0)*30%),transparent)",
	} {
		assert.Contains(t, css, want)
	}
	assert.NotContains(t, css[strings.Index(css, ".kit-ach-grid"):], "opacity:", "text is not faded with opacity")
}
