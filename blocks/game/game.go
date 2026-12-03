// Package game renders the blocks of a game, community or learning app: XP and levels now, and in the
// following PRs of issue #141 the leaderboard, achievements, streak, quests and the celebration card.
//
// The app computes XP, levels, ranks and streaks (it owns its level curve); the kit only renders what it is
// given, with the numbers and texts of the request's locale. Everything works without JavaScript and under a
// strict Content-Security-Policy; the animations are CSS only and run only for people who have not asked for
// reduced motion.
//
//	@game.Level(game.LevelProps{Level: 12, XP: 1250, Need: 2000, From: 1200, Title: "Night Owl"})
//	@game.LevelBadge(12)                                  // the number chip, e.g. in the user menu
//	@game.AvatarRing(avatar.Props{Initials: "AL"}, props) // an avatar with a progress ring and its level
//
//	@game.Quests(game.QuestsProps{Title: "Quests", Hidden: csrf}, quests)       // claim = POST form, works without JS
//	htmx.Respond(w, r, game.QuestItem(props, q), htmx.ToastWith(toast.Props{}, game.RewardBody(game.RewardProps{Amount: 50})))
//
// The colours are the theme's primary colour and the kit's tier tokens (--kit-tier-*, themes.Tiers). A theme
// can give the level badge a glow and legendary badges a shine with the custom properties --kit-game-glow
// (a box-shadow) and --kit-game-shine; Arcade does. Without them nothing is added.
package game

import (
	"context"
	"fmt"
	"strconv"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

// Size is the size of a block. The zero value is the default.
type Size string

const (
	SizeDefault Size = ""
	SizeSmall   Size = "sm" // navbar and rows
	SizeLarge   Size = "lg" // profile
)

// LevelProps describe a player's level. The app computes them.
type LevelProps struct {
	Level int
	// XP is the experience in this level and Need what the level takes. Need 0 means the top level: the bar
	// is full and reads "Max level".
	XP, Need int64
	// From is the XP before the last gain: the bar grows from there to XP, once, with CSS. 0 (or a value
	// that is not below XP): no animation.
	From  int64
	Total int64  // lifetime XP, shown muted; 0 hides it
	Title string // the rank's name, e.g. "Night Owl"; default "Level 12"
	Unit  string // default the text Game.XP ("XP")
	// LevelUp pops the badge, for the page that follows the level-up.
	LevelUp    bool
	Size       Size
	Class      string
	Attributes templ.Attributes
}

// BadgeProps are the options of LevelBadge.
type BadgeProps struct {
	Size    Size
	LevelUp bool // pop in
	// Decorative hides the badge from screen readers, where the level is written out beside it.
	Decorative bool
	Class      string
	Attributes templ.Attributes
}

// percent is the share of the level that is done, 0 to 100; the top level is full.
func percent(xp, need int64) float64 {
	if need <= 0 {
		return 100
	}
	return min(100, max(0, float64(xp)*100/float64(need)))
}

// cssNum writes v for a CSS number, in every language, with at most two decimals.
func cssNum(v float64) string {
	return strconv.FormatFloat(float64(int64(v*100+0.5))/100, 'f', -1, 64)
}

func (p LevelProps) pct() float64 { return percent(p.XP, p.Need) }

func (p LevelProps) top() bool { return p.Need <= 0 }

// grows tells whether the bar grows from From.
func (p LevelProps) grows() bool { return !p.top() && p.From > 0 && p.From < p.XP }

func levelText(ctx context.Context, level int) string {
	return fmt.Sprintf(kit.T(ctx).Game.Level, locale.From(ctx).Int(int64(level)))
}

func unit(ctx context.Context, p LevelProps) string { return kit.Or(p.Unit, kit.T(ctx).Game.XP) }

// amount is n with the unit: "350 XP".
func amount(ctx context.Context, n int64, u string) string { return locale.From(ctx).Int(n) + " " + u }

// xpText is the progress in the level: "1,250 of 2,000 XP"; the top level says so.
func xpText(ctx context.Context, p LevelProps) string {
	if p.top() {
		return kit.T(ctx).Game.MaxLevel
	}
	l := locale.From(ctx)
	return fmt.Sprintf(kit.T(ctx).Game.XPOf, l.Int(p.XP), l.Int(p.Need)) + " " + unit(ctx, p)
}

// toNext is what is left: "350 XP to level 13".
func toNext(ctx context.Context, p LevelProps) string {
	return fmt.Sprintf(kit.T(ctx).Game.ToNext, amount(ctx, max(0, p.Need-p.XP), unit(ctx, p)), locale.From(ctx).Int(int64(p.Level+1)))
}

func total(ctx context.Context, p LevelProps) string {
	return fmt.Sprintf(kit.T(ctx).Game.Total, amount(ctx, p.Total, unit(ctx, p)))
}

func sizeClass(prefix string, s Size) string {
	if s == SizeDefault {
		return ""
	}
	return prefix + string(s)
}

func badgeClasses(p BadgeProps) string {
	return kit.Classes("kit-game-badge", sizeClass("kit-game-badge-", p.Size), kit.If(p.LevelUp, "kit-game-pop"), p.Class)
}

func levelClasses(p LevelProps) string {
	return kit.Classes("kit-game-level", sizeClass("kit-game-level-", p.Size), kit.If(p.grows(), "kit-game-grow"), p.Class)
}

func ringClasses(p LevelProps) string {
	return kit.Classes("kit-game-ring", sizeClass("kit-game-ring-", p.Size), p.Class)
}

// barAttrs sets the custom property the bar grows from. A style attribute is allowed by the kit's CSP.
func barAttrs(p LevelProps) templ.Attributes {
	if !p.grows() {
		return nil
	}
	return templ.Attributes{"style": "--kit-game-from:" + cssNum(percent(p.From, p.Need)) + "%"}
}

// ringAttrs sets the custom property the ring is drawn from.
func ringAttrs(p LevelProps) templ.Attributes {
	return templ.Attributes{"style": "--kit-game-pct:" + cssNum(p.pct())}
}
