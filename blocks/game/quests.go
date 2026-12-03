package game

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

// QuestState is where a quest stands. The app decides it; an open quest whose Due has passed shows as
// expired. The zero value is open.
type QuestState string

const (
	QuestOpen      QuestState = ""          // active: progress and the time left
	QuestClaimable QuestState = "claimable" // completed, the reward waits for its claim
	QuestDone      QuestState = "done"      // the reward was claimed
	QuestExpired   QuestState = "expired"   // the time ran out
)

// Claim is the POST form of a claimable quest. It works without JavaScript: the handler answers with a
// redirect (see htmx.Redirect) or, with QuestsProps.HTMX, with the quest and a reward toast.
type Claim struct {
	Action string // the URL the form posts to
	// Name and Value are a hidden field that tells the handler which quest, e.g. "quest" and "daily-3".
	// Name defaults to "quest".
	Name, Value string
}

// Quest is one quest (challenge) of a player. The app counts the progress and decides the state.
type Quest struct {
	Title, Description string
	Icon               string // a Tabler icon; default "ti-target"
	// Progress toward Goal is shown as a bar and "3 of 5"; Goal 0 shows neither.
	Progress, Goal int64
	Reward         string    // what the quest gives, e.g. "+50 XP"
	Due            time.Time // the deadline; the zero time has none
	State          QuestState
	Claim          *Claim
	Href           string
}

// QuestsProps are the options of Quests.
type QuestsProps struct {
	Title string // a heading with "2 quests open · 1 reward ready"; empty: only the list, labelled "Quests"
	// Hidden is rendered in every claim form, e.g. the CSRF field.
	Hidden templ.Component
	// HTMX makes the claim form post with htmx: the quest is replaced by the response. Without it (or
	// without JavaScript) the form posts normally.
	HTMX bool
	// Now is the time the deadlines are measured from; the zero time is time.Now().
	Now        time.Time
	Card       bool
	Class      string
	Attributes templ.Attributes
}

func (p QuestsProps) now() time.Time {
	if p.Now.IsZero() {
		return time.Now()
	}
	return p.Now
}

func (q Quest) state(p QuestsProps) QuestState {
	if q.State == QuestOpen && !q.Due.IsZero() && !p.now().Before(q.Due) {
		return QuestExpired
	}
	return q.State
}

func (q Quest) glyph() string {
	if q.Icon == "" {
		return "ti-target"
	}
	return q.Icon
}

func (q Quest) hasProgress(st QuestState) bool { return q.Goal > 0 && st != QuestDone }

func (q Quest) pct() float64 { return percent(q.Progress, q.Goal) }

func (q Quest) progressText(ctx context.Context) string {
	l := locale.From(ctx)
	return fmt.Sprintf(kit.T(ctx).Game.ProgressOf, l.Int(min(q.Progress, q.Goal)), l.Int(q.Goal))
}

func (q Quest) rewardText(ctx context.Context) string {
	return fmt.Sprintf(kit.T(ctx).Game.Reward, q.Reward)
}

func (q Quest) status(ctx context.Context, st QuestState) string {
	g := kit.T(ctx).Game
	switch st {
	case QuestClaimable:
		return g.QuestDone
	case QuestDone:
		return g.Claimed
	case QuestExpired:
		return g.QuestExpired
	}
	return ""
}

func (q Quest) classes(st QuestState) string {
	name := string(st)
	if st == QuestOpen {
		name = "open"
	}
	return kit.Classes("kit-quest", "kit-quest-"+name)
}

func (q Quest) timed(st QuestState) bool {
	return !q.Due.IsZero() && (st == QuestOpen || st == QuestClaimable)
}

func (q Quest) barColor(st QuestState) string {
	if st == QuestExpired {
		return "secondary"
	}
	return ""
}

func (c Claim) name() string {
	if c.Name == "" {
		return "quest"
	}
	return c.Name
}

// claimAttrs are the attributes of the claim form: htmx replaces the quest's list item with the response.
func claimAttrs(p QuestsProps, c Claim) templ.Attributes {
	if !p.HTMX {
		return nil
	}
	return templ.Attributes{"hx-post": c.Action, "hx-target": "closest li", "hx-swap": "outerHTML", "hx-disabled-elt": "find button"}
}

// count is "2 quests open · 1 reward ready".
func (p QuestsProps) count(ctx context.Context, quests []Quest) string {
	var open, ready int
	for _, q := range quests {
		switch q.state(p) {
		case QuestOpen:
			open++
		case QuestClaimable:
			ready++
		}
	}
	l, g := locale.From(ctx), kit.T(ctx).Game
	parts := []string{l.N(g.QuestsOpen, open)}
	if ready > 0 {
		parts = append(parts, l.N(g.QuestsReady, ready))
	}
	return strings.Join(parts, " · ")
}

func questListClasses(p QuestsProps) string { return kit.Classes("kit-quests", p.Class) }
