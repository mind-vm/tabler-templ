package main

import (
	"net/http"
	"net/url"
	"slices"
	"sync"
	"time"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/blocks/game"
	"github.com/mind-vm/tabler-templ/htmx"
	"github.com/mind-vm/tabler-templ/toast"
)

// The quests demo keeps which quests were claimed in memory, for all visitors: it is a demo of the claim
// form (a POST that works without JavaScript, answered with a redirect, or with htmx by the quest and a
// reward toast), not of a store.

const gameCSRF = "demo-token"

type demoQuest struct {
	ID     string
	Quest  game.Quest
	Amount int64
}

var gameClaims = struct {
	sync.Mutex
	done []string
}{}

func gameClaimed(id string) bool {
	gameClaims.Lock()
	defer gameClaims.Unlock()
	return slices.Contains(gameClaims.done, id)
}

// gameQuestList is a list of demo quests relative to now; the claimable ones turn done once they are claimed.
func gameQuestList(now time.Time, htmxClaims bool) []demoQuest {
	prefix, post := "q", "/gamification/claim"
	if htmxClaims {
		prefix = "h"
	}
	claim := func(id string) *game.Claim { return &game.Claim{Action: post, Value: id} }
	qs := []demoQuest{
		{ID: prefix + "-login", Amount: 20, Quest: game.Quest{Title: "Daily login", Description: "Visit the community today.", Icon: "ti-login", Progress: 1, Goal: 1, Reward: "+20 XP", Due: now.Add(5 * time.Hour), State: game.QuestClaimable}},
		{ID: prefix + "-threads", Amount: 80, Quest: game.Quest{Title: "Reply to 3 threads", Description: "Help others with an answer.", Icon: "ti-messages", Progress: 3, Goal: 3, Reward: "+80 XP", Due: now.Add(2*24*time.Hour + 3*time.Hour), State: game.QuestClaimable}},
	}
	if !htmxClaims {
		qs = append(qs,
			demoQuest{ID: "q-messages", Quest: game.Quest{Title: "Write 5 messages", Description: "Join a conversation.", Icon: "ti-message", Progress: 3, Goal: 5, Reward: "+50 XP", Due: now.Add(2*time.Hour + 30*time.Minute)}},
			demoQuest{ID: "q-newcomer", Quest: game.Quest{Title: "Help a newcomer", Description: "Welcome someone in the lobby.", Icon: "ti-heart-handshake", Progress: 1, Goal: 3, Reward: "+120 XP", Due: now.Add(3 * 24 * time.Hour)}},
			demoQuest{ID: "q-tour", Quest: game.Quest{Title: "Take the welcome tour", Icon: "ti-walk", Progress: 4, Goal: 4, Reward: "+30 XP", State: game.QuestDone}},
			demoQuest{ID: "q-weekend", Quest: game.Quest{Title: "Weekend challenge", Description: "Post three photos.", Icon: "ti-camera", Progress: 2, Goal: 10, Reward: "+200 XP", Due: now.Add(-2 * 24 * time.Hour)}},
		)
	}
	for i := range qs {
		if qs[i].Quest.State == game.QuestClaimable {
			qs[i].Quest.Claim = claim(qs[i].ID)
			if gameClaimed(qs[i].ID) {
				qs[i].Quest.State, qs[i].Quest.Claim = game.QuestDone, nil
			}
		}
	}
	return qs
}

func gameQuests(qs []demoQuest) []game.Quest {
	out := make([]game.Quest, len(qs))
	for i, q := range qs {
		out[i] = q.Quest
	}
	return out
}

// gameQuestHidden is the hidden field every claim form carries, here a stand-in for a CSRF token.
func gameQuestHidden() templ.Component {
	return templ.Raw(`<input type="hidden" name="csrf" value="` + gameCSRF + `">`)
}

// gameClaimHandler claims a quest. Without htmx it redirects back to the page (Post/Redirect/Get), which
// shows the reward toast; with htmx it answers with the changed quest and the toast.
func gameClaimHandler(w http.ResponseWriter, r *http.Request) {
	if r.PostFormValue("csrf") != gameCSRF {
		http.Error(w, "bad token", http.StatusForbidden)
		return
	}
	id := r.PostFormValue("quest")
	var found *demoQuest
	for _, htmxClaims := range []bool{false, true} {
		for _, q := range gameQuestList(time.Now(), htmxClaims) {
			if q.ID == id && q.Quest.State == game.QuestClaimable {
				found = &q
			}
		}
	}
	if found == nil {
		http.Error(w, "nothing to claim", http.StatusUnprocessableEntity)
		return
	}
	gameClaims.Lock()
	gameClaims.done = append(gameClaims.done, id)
	gameClaims.Unlock()
	if !htmx.IsHTMX(r) {
		q, back := url.Values{}, "/gamification"
		if ref, err := url.Parse(r.Referer()); err == nil {
			q = ref.Query()
			if ref.Path == "/gamification/community" {
				back = ref.Path
			}
		}
		q.Set("claimed", id)
		htmx.Redirect(w, r, back+"?"+q.Encode()+"#quests")
		return
	}
	found.Quest.State, found.Quest.Claim = game.QuestDone, nil
	htmx.Respond(w, r, game.QuestItem(game.QuestsProps{HTMX: true, Hidden: gameQuestHidden()}, found.Quest),
		htmx.ToastWith(toast.Props{}, game.RewardBody(game.RewardProps{Amount: found.Amount, Text: found.Quest.Title,
			Level: &game.LevelProps{Level: 12, XP: 1250 + found.Amount, Need: 2000, From: 1250}})))
}

// gameRewardToast is the toast of the page after a claim without htmx, or nil.
func gameRewardToast(r *http.Request) templ.Component {
	id := r.URL.Query().Get("claimed")
	if id == "" {
		return nil
	}
	for _, q := range gameQuestList(time.Now(), false) {
		if q.ID == id {
			return game.Reward(game.RewardProps{ID: "reward", Show: true, Amount: q.Amount, Text: q.Quest.Title})
		}
	}
	return nil
}

func gameQuestReset(w http.ResponseWriter, r *http.Request) {
	gameClaims.Lock()
	gameClaims.done = nil
	gameClaims.Unlock()
	http.Redirect(w, r, "/gamification#quests", http.StatusSeeOther)
}
