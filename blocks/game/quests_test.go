package game_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/blocks/game"
)

var questNow = time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

func quests() []game.Quest {
	return []game.Quest{
		{Title: "Write 5 messages", Description: "Join in.", Icon: "ti-message", Progress: 3, Goal: 5, Reward: "+50 XP", Due: questNow.Add(2 * time.Hour)},
		{Title: "Daily login", Progress: 1, Goal: 1, Reward: "+20 XP", State: game.QuestClaimable, Due: questNow.Add(5 * time.Hour),
			Claim: &game.Claim{Action: "/claim", Value: "daily"}},
		{Title: "Tour", Progress: 4, Goal: 4, Reward: "+30 XP", State: game.QuestDone},
		{Title: "Weekend", Progress: 2, Goal: 10, Reward: "+200 XP", Due: questNow.Add(-48 * time.Hour)},
	}
}

func TestQuestsStates(t *testing.T) {
	h := render(t, context.Background(), game.Quests(game.QuestsProps{Now: questNow}, quests()))
	assert.Equal(t, 4, strings.Count(h, "<li "))
	assert.Contains(t, h, `<ul class="kit-quests" aria-label="Quests">`)
	for _, c := range []string{"kit-quest kit-quest-open", "kit-quest kit-quest-claimable", "kit-quest kit-quest-done", "kit-quest kit-quest-expired"} {
		assert.Contains(t, h, `class="`+c+`"`, c)
	}
	// Open: the bar reads "3 of 5", the time left comes from deadline.
	assert.Contains(t, h, `aria-valuetext="3 of 5"`)
	assert.Contains(t, h, `aria-valuenow="60"`)
	assert.Contains(t, h, `data-deadline="near"`)
	// The reward is shown and read out.
	assert.Contains(t, h, `<span aria-hidden="true">+50 XP</span>`)
	assert.Contains(t, h, `<span class="visually-hidden">Reward: +50 XP</span>`)
	// Claimed and expired are written out, not only styled; only the claimable one has a form.
	assert.Contains(t, h, "Claimed")
	assert.Contains(t, h, "Expired")
	assert.Contains(t, h, "Completed")
	assert.Equal(t, 1, strings.Count(h, "<form"))
	assert.Equal(t, 3, strings.Count(h, `role="progressbar"`), "not for the claimed quest")
	assert.Contains(t, h, "bg-secondary", "the expired bar is gray")
}

func TestQuestsOpenPastDueIsExpired(t *testing.T) {
	h := render(t, context.Background(), game.QuestItem(game.QuestsProps{Now: questNow}, game.Quest{Title: "Late", Goal: 2, Due: questNow.Add(-time.Minute)}))
	assert.Contains(t, h, "kit-quest-expired")
	assert.NotContains(t, h, "data-deadline", "no time left to show")
	// A claimable quest keeps its claim after the deadline.
	c := game.Quest{Title: "Late", State: game.QuestClaimable, Due: questNow.Add(-time.Minute), Claim: &game.Claim{Action: "/c", Value: "x"}}
	assert.Contains(t, render(t, context.Background(), game.QuestItem(game.QuestsProps{Now: questNow}, c)), "<form")
}

func TestQuestClaimFormWorksWithoutJavaScript(t *testing.T) {
	p := game.QuestsProps{Now: questNow, Hidden: templ.Raw(`<input type="hidden" name="csrf" value="tok">`)}
	h := render(t, context.Background(), game.Quests(p, quests()))
	assert.Contains(t, h, `<form method="post" action="/claim" class="kit-quest-claim">`)
	assert.Contains(t, h, `<input type="hidden" name="csrf" value="tok">`)
	assert.Contains(t, h, `<input type="hidden" name="quest" value="daily">`)
	assert.Contains(t, h, `<button type="submit" class="btn btn-primary">`)
	assert.Contains(t, h, "Claim reward")
	assert.NotContains(t, h, "hx-", "htmx only when the app opts in")
	assert.Equal(t, 1, strings.Count(h, "csrf"), "one field per claim form")
	q := quests()
	q[1].Claim.Name = "id"
	assert.Contains(t, render(t, context.Background(), game.Quests(p, q)), `name="id" value="daily"`)
}

func TestQuestClaimWithHTMX(t *testing.T) {
	h := render(t, context.Background(), game.Quests(game.QuestsProps{Now: questNow, HTMX: true}, quests()))
	assert.Contains(t, h, `hx-post="/claim"`)
	assert.Contains(t, h, `hx-target="closest li"`)
	assert.Contains(t, h, `hx-swap="outerHTML"`)
	assert.Equal(t, 1, strings.Count(h, "hx-post"), "only the claimable quest posts")
	assert.Contains(t, h, `method="post"`, "still a form that posts without JavaScript")
}

func TestQuestsCountsArePlurals(t *testing.T) {
	p := game.QuestsProps{Title: "Quests", Now: questNow}
	h := render(t, context.Background(), game.Quests(p, quests()))
	assert.Contains(t, h, "1 quest open · 1 reward ready")
	more := append(quests(), game.Quest{Title: "More", Due: questNow.Add(time.Hour)}, game.Quest{Title: "Again", State: game.QuestClaimable})
	h = render(t, context.Background(), game.Quests(p, more))
	assert.Contains(t, h, "2 quests open · 2 rewards ready")
	de := render(t, german, game.Quests(p, quests()))
	assert.Contains(t, de, "1 Aufgabe offen · 1 Belohnung bereit")
	assert.Contains(t, render(t, german, game.Quests(p, more)), "2 Aufgaben offen · 2 Belohnungen bereit")
	assert.NotContains(t, render(t, context.Background(), game.Quests(game.QuestsProps{Now: questNow}, more)), "quests open", "only with a Title")
	c := render(t, context.Background(), game.Quests(game.QuestsProps{Title: "Quests", Card: true, Now: questNow}, more))
	assert.Contains(t, c, `<h3 class="card-title">Quests</h3>`)
}

func TestQuestsGerman(t *testing.T) {
	h := render(t, german, game.Quests(game.QuestsProps{Now: questNow}, append(quests(), game.Quest{Title: "Big", Progress: 1250, Goal: 2000, Due: questNow.Add(time.Hour)})))
	assert.Contains(t, h, `aria-label="Aufgaben"`)
	assert.Contains(t, h, "Belohnung abholen")
	assert.Contains(t, h, "Abgeholt")
	assert.Contains(t, h, "Abgelaufen")
	assert.Contains(t, h, "Abgeschlossen")
	assert.Contains(t, h, "Belohnung: +50 XP")
	assert.Contains(t, h, `aria-valuetext="3 von 5"`)
	assert.Contains(t, h, `aria-valuetext="1.250 von 2.000"`)
	assert.NotContains(t, h, "Claim")
}

func TestRewardToast(t *testing.T) {
	h := render(t, context.Background(), game.Reward(game.RewardProps{ID: "r", Amount: 12500, Text: "Daily login", Show: true,
		Level: &game.LevelProps{Level: 12, XP: 1250, Need: 2000, From: 1000}}))
	assert.Contains(t, h, `role="status"`)
	assert.Contains(t, h, `aria-live="polite"`)
	assert.NotContains(t, h, `role="alert"`)
	assert.Contains(t, h, `id="r"`)
	assert.Contains(t, h, "toast show kit-reward")
	assert.Contains(t, h, `<span aria-hidden="true">+12,500 XP</span>`)
	assert.Contains(t, h, `<span class="visually-hidden">Reward: +12,500 XP</span>`)
	assert.Contains(t, h, "Daily login")
	assert.Contains(t, h, `<strong class="me-auto">Reward</strong>`)
	assert.Contains(t, h, "kit-game-level-sm", "the level bar is small")
	de := render(t, german, game.Reward(game.RewardProps{Amount: 12500, Unit: "Punkte"}))
	assert.Contains(t, de, "+12.500 Punkte")
	assert.Contains(t, de, "Belohnung: +12.500 Punkte")
	assert.Contains(t, de, `<strong class="me-auto">Belohnung</strong>`)
	b := render(t, context.Background(), game.RewardBody(game.RewardProps{Text: "Thanks"}))
	assert.NotContains(t, b, "kit-reward-amount", "no amount, none shown")
	assert.NotContains(t, b, "toast")
}

// The reward's float and pop are keyframes of the sheet; that the sheet only has them behind no-preference
// is TestAnimationsOnlyForNoPreference.
func TestRewardMotionExists(t *testing.T) {
	css := renderRaw(t, context.Background(), game.Styles())
	assert.Contains(t, css, "@keyframes kit-reward-float")
	assert.Contains(t, css, ".kit-reward-amount{animation:kit-reward-float")
}
