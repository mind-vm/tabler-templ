package game

import (
	"context"
	"fmt"
	"strconv"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/avatar"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
	"github.com/mind-vm/tabler-templ/trending"
)

// Entry is a row of the leaderboard. The app ranks; the kit renders.
type Entry struct {
	// Rank is the place; ties share one. 0 means the entry's position in the list.
	Rank   int
	Name   string
	Href   string // the name links there
	Avatar avatar.Props
	Score  int64
	Note   string // muted, under the name: "Level 12 · 42 quests"
	// Change is the places gained (+) or lost (-) since the last period. 0 shows nothing.
	Change int
	// Self marks the viewer's own row: tinted, labelled "You" and announced with aria-current.
	Self bool
}

// LeaderboardProps are the options of Leaderboard.
type LeaderboardProps struct {
	Title string // default the text Game.Leaderboard
	// Period is a switch of the period, e.g. links "Week / Month / All time"; it sits at the title.
	Period templ.Component
	Unit   string // of the score; default the text Game.XP ("XP")
	// Self is the viewer's own entry. When no row of the list is the viewer's, it is pinned below a gap.
	Self *Entry
	// Podium shows the top three as a podium above the list, which then goes on with place four.
	Podium bool
	// NoMedals leaves the medals of the top three out.
	NoMedals   bool
	Card       bool
	Class      string
	Attributes templ.Attributes
}

// board is what the templates draw: the entries with their places, split at the podium.
type board struct {
	podium, rows []Entry
	pinned       *Entry // own entry outside the list
	gap          bool   // places are missing before the pinned entry
}

func place(i int, e Entry) Entry {
	if e.Rank <= 0 {
		e.Rank = i + 1
	}
	return e
}

func layout(p LeaderboardProps, entries []Entry) board {
	var b board
	hasSelf := false
	last := 0
	for i, e := range entries {
		e = place(i, e)
		hasSelf = hasSelf || e.Self
		last = e.Rank
		if p.Podium && i < 3 {
			b.podium = append(b.podium, e)
		} else {
			b.rows = append(b.rows, e)
		}
	}
	if p.Self != nil && !hasSelf {
		s := place(len(entries), *p.Self)
		s.Self = true
		b.pinned = &s
		b.gap = s.Rank > last+1
	}
	return b
}

func (b board) empty() bool { return len(b.podium) == 0 && len(b.rows) == 0 && b.pinned == nil }

func (p LeaderboardProps) title(ctx context.Context) string {
	return kit.Or(p.Title, kit.T(ctx).Game.Leaderboard)
}

func (p LeaderboardProps) unit(ctx context.Context) string {
	return kit.Or(p.Unit, kit.T(ctx).Game.XP)
}

func rowClasses(e Entry, podium bool) string {
	return kit.Classes("kit-game-row", kit.If(e.Self, "kit-game-self"), kit.If(podium, "kit-game-pod kit-game-pod-"+strconv.Itoa(e.Rank)))
}

// medalled tells whether the entry wears a medal.
func medalled(p LeaderboardProps, e Entry) bool { return !p.NoMedals && e.Rank >= 1 && e.Rank <= 3 }

func rankText(ctx context.Context, e Entry) string {
	return fmt.Sprintf(kit.T(ctx).Game.Rank, locale.From(ctx).Int(int64(e.Rank)))
}

func scoreText(ctx context.Context, p LeaderboardProps, e Entry) string {
	return amount(ctx, e.Score, p.unit(ctx))
}

// changeProps is the rank change as trending reads it: up in green, down in red, the number of places.
func changeProps(ctx context.Context, e Entry) trending.Props {
	m := kit.T(ctx).Game
	n := e.Change
	if n < 0 {
		n = -n
	}
	return trending.Props{Value: float64(e.Change), Text: locale.From(ctx).Int(int64(n)), Unit: "-", Up: m.RankUp, Down: m.RankDown, Class: "kit-game-change"}
}

func selfAttrs(e Entry) templ.Attributes {
	if !e.Self {
		return nil
	}
	return templ.Attributes{"aria-current": "true"}
}

func itoa(n int) string { return strconv.Itoa(n) }

func num(ctx context.Context, n int) string { return locale.From(ctx).Int(int64(n)) }

func rowAvatar(e Entry) avatar.Props {
	a := e.Avatar
	if a.Size == avatar.SizeDefault {
		a.Size = avatar.SizeSmall
	}
	return a
}

func podiumAvatar(e Entry) avatar.Props {
	a := e.Avatar
	if a.Size == avatar.SizeDefault {
		a.Size = avatar.SizeLarge
	}
	return a
}
