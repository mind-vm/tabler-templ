package game_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/blocks/game"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

// Wednesday, 2026-12-02.
var wed = time.Date(2026, 12, 2, 15, 0, 0, 0, time.UTC)

func week(l locale.Locale) []game.Day {
	return game.Week(l, wed, func(d time.Time) game.DayState {
		switch d.Weekday() {
		case time.Monday:
			return game.DayDone
		case time.Tuesday:
			return game.DayFrozen
		}
		return ""
	})
}

func TestWeekStartsWithTheLocalesFirstWeekday(t *testing.T) {
	en := week(locale.English)
	assert.Equal(t, time.Sunday, en[0].Date.Weekday())
	de := week(locale.German)
	assert.Equal(t, time.Monday, de[0].Date.Weekday())
	assert.Equal(t, time.Sunday, de[6].Date.Weekday())
	states := []game.DayState{}
	for _, d := range de {
		states = append(states, d.State)
	}
	assert.Equal(t, []game.DayState{game.DayDone, game.DayFrozen, game.DayToday, game.DayFuture, game.DayFuture, game.DayFuture, game.DayFuture}, states)
	assert.True(t, de[2].Today)
	// Without a state function the past is missed.
	assert.Equal(t, game.DayMissed, game.Week(locale.German, wed, nil)[0].State)
}

func TestStreakWeekStripReadsOutEveryDay(t *testing.T) {
	h := render(t, context.Background(), game.Streak(game.StreakProps{Count: 12, Best: 30, Days: week(locale.English)}))
	assert.Contains(t, h, "12-day streak")
	assert.Contains(t, h, "Best: 30 days")
	assert.Contains(t, h, `<ol class="kit-game-week" aria-label="This week">`)
	assert.Contains(t, h, "Monday: completed")
	assert.Contains(t, h, "Tuesday: streak freeze")
	assert.Contains(t, h, "Wednesday: today")
	assert.Contains(t, h, "Thursday: upcoming")
	assert.Equal(t, 1, strings.Count(h, `aria-current="date"`))
	assert.Contains(t, h, `<span class="kit-game-day-name" aria-hidden="true">Mon</span>`)
	assert.Contains(t, h, "ti-check")
	assert.Contains(t, h, "ti-snowflake")
	assert.Contains(t, h, "ti-flame")
	assert.NotContains(t, h, "kit-game-risk")
	assert.NotContains(t, h, "card")
}

func TestStreakGlyphPerState(t *testing.T) {
	d := func(s game.DayState) []game.Day { return []game.Day{{Date: wed, State: s}} }
	for state, icon := range map[game.DayState]string{game.DayDone: "ti-check", game.DayMissed: "ti-x", game.DayFrozen: "ti-snowflake", game.DayToday: "ti-flame"} {
		h := render(t, context.Background(), game.Streak(game.StreakProps{Days: d(state)}))
		assert.Contains(t, h, icon, state)
		assert.Contains(t, h, "kit-game-day-"+string(state))
	}
	h := render(t, context.Background(), game.Streak(game.StreakProps{Days: d(game.DayFuture)}))
	assert.NotContains(t, h, `ti-x`, "a future day is a dashed ring")
	assert.Contains(t, h, "kit-game-day-future")
}

func TestStreakDoneTodayKeepsAriaCurrent(t *testing.T) {
	h := render(t, context.Background(), game.Streak(game.StreakProps{Days: []game.Day{{Date: wed, State: game.DayDone, Today: true}}}))
	assert.Contains(t, h, `aria-current="date"`)
	assert.Contains(t, h, "Wednesday: completed, today")
}

func TestStreakAtRiskAndCard(t *testing.T) {
	h := render(t, context.Background(), game.Streak(game.StreakProps{Count: 3, AtRisk: true, Card: true, Title: "Streak"}))
	assert.Contains(t, h, "Be active today to keep your streak")
	assert.Contains(t, h, "kit-game-risky")
	assert.Contains(t, h, `<h3 class="card-title">Streak</h3>`)
	assert.NotContains(t, h, "kit-game-week", "no days, no strip")
	assert.NotContains(t, h, "Best:")
}

func TestStreakPlurals(t *testing.T) {
	en := context.Background()
	de := locale.With(en, locale.German)
	for _, c := range []struct {
		ctx  context.Context
		n    int
		want string
	}{
		{en, 0, "No streak yet"}, {en, 1, "1-day streak"}, {en, 5, "5-day streak"},
		{de, 0, "Noch keine Serie"}, {de, 1, "1 Tag in Folge"}, {de, 5, "5 Tage in Folge"},
	} {
		assert.Contains(t, render(t, c.ctx, game.Streak(game.StreakProps{Count: c.n})), c.want)
	}
	assert.Contains(t, render(t, en, game.Streak(game.StreakProps{Count: 1, Best: 1})), "Best: 1 day<")
	assert.Contains(t, render(t, de, game.Streak(game.StreakProps{Count: 1, Best: 2})), "Rekord: 2 Tage")
}

func TestStreakGerman(t *testing.T) {
	de := locale.With(context.Background(), locale.German)
	h := render(t, de, game.Streak(game.StreakProps{Count: 4, AtRisk: true, Days: week(locale.German)}))
	for _, want := range []string{`aria-label="Diese Woche"`, "Montag: erledigt", "Dienstag: Serienschutz", "Mittwoch: heute", "Donnerstag: folgt noch",
		"Bleiben Sie heute aktiv, um Ihre Serie zu halten"} {
		assert.Contains(t, h, want)
	}
	first := strings.Index(h, "Mo.</span>")
	assert.Greater(t, first, 0, "short weekday from the locale")
	assert.Less(t, first, strings.Index(h, "So.</span>"), "Monday first")
}

func TestStreakTextOverride(t *testing.T) {
	m := kit.English
	m.Game.AtRisk = "Hurry"
	assert.Contains(t, render(t, kit.WithMessages(context.Background(), m), game.Streak(game.StreakProps{AtRisk: true})), "Hurry")
}
