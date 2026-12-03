package game_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/avatar"
	"github.com/mind-vm/tabler-templ/blocks/game"
	"github.com/mind-vm/tabler-templ/kit"
)

func entries() []game.Entry {
	return []game.Entry{
		{Name: "Ada", Score: 12500, Note: "Level 12", Href: "/u/ada", Change: 2},
		{Name: "Grace", Score: 11200, Change: -1},
		{Name: "Linus", Score: 9800},
		{Name: "Margaret", Score: 4210, Change: 1},
	}
}

func TestLeaderboardIsAnOrderedListWithPlaces(t *testing.T) {
	h := render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{}, entries()))
	assert.Contains(t, h, `<ol class="kit-game-rows" aria-label="Leaderboard">`)
	assert.Contains(t, h, `<li value="1" class="kit-game-row"`)
	assert.Contains(t, h, `<li value="4" class="kit-game-row"`)
	assert.Contains(t, h, `<span class="visually-hidden">Rank 3</span>`)
	assert.Contains(t, h, "12,500 XP")
	assert.Contains(t, h, `<a class="kit-game-name" href="/u/ada">Ada</a>`)
	assert.NotContains(t, h, "aria-current")
	assert.NotContains(t, h, "kit-game-you")
}

func TestLeaderboardMedalsForTheTopThree(t *testing.T) {
	h := render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{}, entries()))
	for _, n := range []string{"1", "2", "3"} {
		assert.Contains(t, h, `<span class="kit-game-medal kit-game-medal-`+n+`" aria-hidden="true">`+n+`</span>`)
	}
	assert.Equal(t, 3, strings.Count(h, "kit-game-medal kit-game-medal-"), "no medal for place 4")
	assert.Contains(t, h, `<span aria-hidden="true">4</span>`)
	none := render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{NoMedals: true}, entries()))
	assert.NotContains(t, none, "kit-game-medal")
	assert.Contains(t, none, `<span aria-hidden="true">1</span>`)
}

func TestLeaderboardTiesShareAPlace(t *testing.T) {
	h := render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{}, []game.Entry{
		{Rank: 1, Name: "A", Score: 5}, {Rank: 1, Name: "B", Score: 5}, {Rank: 3, Name: "C", Score: 4}}))
	assert.Equal(t, 2, strings.Count(h, `<li value="1"`))
	assert.Contains(t, h, `<li value="3"`)
	assert.NotContains(t, h, `<li value="2"`)
}

func TestLeaderboardOwnRowIsHighlightedAndAnnounced(t *testing.T) {
	e := entries()
	e[2].Self = true
	h := render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{}, e))
	assert.Equal(t, 1, strings.Count(h, `aria-current="true"`))
	assert.Contains(t, h, `<li value="3" class="kit-game-row kit-game-self" aria-current="true">`)
	assert.Contains(t, h, `<span class="kit-game-you">You</span>`)
	assert.NotContains(t, h, "kit-game-gap", "the own row is in the list: nothing is pinned")
	de := render(t, german, game.Leaderboard(game.LeaderboardProps{}, e))
	assert.Contains(t, de, `<span class="kit-game-you">Sie</span>`)
	assert.Contains(t, de, `aria-label="Bestenliste"`)
	assert.Contains(t, de, "Platz 3")
	assert.Contains(t, de, "12.500 XP")
	assert.NotContains(t, de, "12,500")
}

func TestLeaderboardPinsOwnRowBelowAGap(t *testing.T) {
	self := game.Entry{Rank: 128, Name: "Me", Score: 640, Change: -4}
	h := render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{Self: &self}, entries()))
	gap := strings.Index(h, `class="kit-game-gap" role="presentation" aria-hidden="true"`)
	own := strings.Index(h, `<li value="128" class="kit-game-row kit-game-self" aria-current="true">`)
	assert.Greater(t, gap, 0)
	assert.Greater(t, own, gap, "below the gap")
	assert.Equal(t, 1, strings.Count(h, `aria-current="true"`))
}

func TestLeaderboardPinnedRowWithoutAGapWhenItFollows(t *testing.T) {
	self := game.Entry{Rank: 5, Name: "Me", Score: 100}
	h := render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{Self: &self}, entries()))
	assert.NotContains(t, h, "kit-game-gap")
	assert.Contains(t, h, `<li value="5" class="kit-game-row kit-game-self"`)
	// Self is not pinned twice when the list has the own row.
	e := entries()
	e[3].Self = true
	h = render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{Self: &self}, e))
	assert.Equal(t, 1, strings.Count(h, "aria-current"))
	assert.NotContains(t, h, `value="5"`)
}

func TestLeaderboardRankChangeReadsOut(t *testing.T) {
	h := render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{}, entries()))
	assert.Contains(t, h, `<span class="visually-hidden">Rank up by </span>2`)
	assert.Contains(t, h, `<span class="visually-hidden">Rank down by </span>1`)
	assert.Contains(t, h, "text-green")
	assert.Contains(t, h, "text-red")
	assert.Equal(t, 3, strings.Count(h, "kit-game-change"), "no change shows nothing")
	assert.NotContains(t, h, "%", "places, not percent")
	de := render(t, german, game.Leaderboard(game.LeaderboardProps{}, entries()))
	assert.Contains(t, de, `Aufgestiegen um </span>2`)
	assert.Contains(t, de, `Abgestiegen um </span>1`)
}

func TestLeaderboardPodium(t *testing.T) {
	e := entries()
	e[1].Self = true
	h := render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{Podium: true}, e))
	assert.Contains(t, h, `<ol class="kit-game-podium" aria-label="Top 3">`)
	pod := h[strings.Index(h, "kit-game-podium"):strings.Index(h, "kit-game-rows")]
	assert.Contains(t, pod, "kit-game-pod-1")
	assert.Contains(t, pod, "kit-game-pod-3")
	assert.Equal(t, 3, strings.Count(pod, "<li "))
	assert.Contains(t, pod, `kit-game-pod kit-game-pod-2`)
	assert.Contains(t, pod, `aria-current="true"`)
	assert.True(t, strings.Index(pod, "Ada") < strings.Index(pod, "Grace"), "DOM order is rank order; CSS orders the steps")
	rows := h[strings.Index(h, "kit-game-rows"):]
	assert.Equal(t, 1, strings.Count(rows, "<li "), "the list goes on with place four")
	assert.Contains(t, rows, "Margaret")
}

func TestLeaderboardUnitTitleAndPeriod(t *testing.T) {
	p := game.LeaderboardProps{Title: "Top coders", Unit: "pts", Period: templ.Raw(`<a href="?p=week">Week</a>`)}
	h := render(t, context.Background(), game.Leaderboard(p, entries()))
	assert.Contains(t, h, "Top coders")
	assert.Contains(t, h, "12,500 pts")
	assert.Contains(t, h, `<a href="?p=week">Week</a>`)
	assert.NotContains(t, h, `class="kit-game-board card"`)
	p.Card = true
	c := render(t, context.Background(), game.Leaderboard(p, entries()))
	assert.Contains(t, c, `class="kit-game-board card"`)
	assert.Contains(t, c, `<h3 class="card-title">Top coders</h3>`)
	assert.Contains(t, c, `<div class="card-actions">`)
}

func TestLeaderboardEmptyAndAvatars(t *testing.T) {
	assert.Contains(t, render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{}, nil)), "No entries yet")
	assert.Contains(t, render(t, german, game.Leaderboard(game.LeaderboardProps{}, nil)), "Noch keine Einträge")
	e := []game.Entry{{Name: "Ada", Avatar: avatar.Props{Initials: "AL"}}}
	assert.Contains(t, render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{}, e)), `avatar avatar-sm`)
	assert.Contains(t, render(t, context.Background(), game.Leaderboard(game.LeaderboardProps{Podium: true}, e)), `avatar avatar-lg`)
}

func TestLeaderboardMessagesOverride(t *testing.T) {
	m := kit.English
	m.Game.You = "Me"
	e := entries()
	e[0].Self = true
	assert.Contains(t, render(t, kit.WithMessages(context.Background(), m), game.Leaderboard(game.LeaderboardProps{}, e)), `kit-game-you">Me<`)
}
