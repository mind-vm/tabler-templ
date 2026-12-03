package game

import (
	"context"
	"fmt"

	"github.com/mind-vm/tabler-templ/kit"
)

// RewardProps describe a reward toast: "+50 XP" after a quest or an action.
type RewardProps struct {
	ID string
	// Amount is the reward, shown as "+50 XP" with the number grouped by the locale; Unit defaults to the
	// text Game.XP. Amount 0 shows no amount.
	Amount int64
	Unit   string
	Title  string // the toast's title, default Game.RewardTitle ("Reward")
	Text   string // what it was for, e.g. "Daily login"
	Icon   string // a Tabler icon, default "ti-sparkles"
	// Level adds a small level bar under the text.
	Level *LevelProps
	// Show makes the toast visible on load (a page after a redirect); htmx.ToastWith shows it itself.
	Show     bool
	Autohide bool
}

func (p RewardProps) amount(ctx context.Context) string {
	return "+" + amount(ctx, p.Amount, kit.Or(p.Unit, kit.T(ctx).Game.XP))
}

func (p RewardProps) glyph() string {
	if p.Icon == "" {
		return "ti-sparkles"
	}
	return p.Icon
}

func (p RewardProps) title(ctx context.Context) string {
	return kit.Or(p.Title, kit.T(ctx).Game.RewardTitle)
}

// read is what a screen reader hears: "Reward: +50 XP".
func (p RewardProps) read(ctx context.Context) string {
	return fmt.Sprintf(kit.T(ctx).Game.Reward, p.amount(ctx))
}

// smallLevel is the level bar of the toast, always small.
func (p RewardProps) smallLevel() LevelProps {
	l := *p.Level
	l.Size = SizeSmall
	return l
}
