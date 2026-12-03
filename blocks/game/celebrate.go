package game

import (
	"context"
	"fmt"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/confetti"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

// Kind is what a Celebrate card celebrates. The zero value is a win.
type Kind string

const (
	KindWin         Kind = ""
	KindLevelUp     Kind = "level-up"
	KindAchievement Kind = "achievement"
	KindBirthday    Kind = "birthday"
)

// CelebrateProps are the options of Celebrate. The app decides when to show the card (after the request
// that earned it); the kit only draws it.
type CelebrateProps struct {
	Kind Kind
	// Title is the heading; default per kind from the Game texts ("You won!", "Level up!", "Achievement
	// unlocked", "Happy birthday!").
	Title string
	// Text is the paragraph below the title (default for a level-up: "You reached level 13").
	Text templ.Component
	// Emoji or Icon (a Tabler icon) is the picture above the title; default 🏆 for a win and 🍾 🎉 for a
	// birthday. A level-up shows the level badge and an achievement its tile instead.
	Emoji, Icon string
	Level       int          // KindLevelUp: the large level badge
	Achievement *Achievement // KindAchievement: its tile
	// Reward is a prize or a code in a highlighted line, e.g. "NWYR20" or "+250 XP".
	Reward string
	// Gradient is the card's gradient, a name of card.Props.Gradient. Default gold for a win, primary for a
	// level-up and an achievement, rainbow for a birthday.
	Gradient string
	// Actions is the row of buttons below; the app brings them (a claim button, a link).
	Actions templ.Component
	// Confetti bursts confetti when the card is rendered; nil: none. Tabler's script draws nothing for
	// people who have asked for reduced motion.
	Confetti   *confetti.Props
	Class      string
	Attributes templ.Attributes
}

func (p CelebrateProps) gradient() string {
	if p.Gradient != "" {
		return p.Gradient
	}
	switch p.Kind {
	case KindBirthday:
		return "rainbow"
	case KindLevelUp, KindAchievement:
		return "primary"
	}
	return "gold"
}

func (p CelebrateProps) title(ctx context.Context) string {
	if p.Title != "" {
		return p.Title
	}
	m := kit.T(ctx).Game
	switch p.Kind {
	case KindLevelUp:
		return m.LevelUp
	case KindAchievement:
		return m.Unlocked
	case KindBirthday:
		return m.Birthday
	}
	return m.YouWin
}

// levelReached is the default text of a level-up.
func (p CelebrateProps) levelReached(ctx context.Context) string {
	if p.Kind != KindLevelUp || p.Text != nil || p.Level <= 0 {
		return ""
	}
	return fmt.Sprintf(kit.T(ctx).Game.LevelReached, locale.From(ctx).Int(int64(p.Level)))
}

func (p CelebrateProps) emoji() string {
	if p.Emoji != "" || p.Icon != "" {
		return p.Emoji
	}
	switch p.Kind {
	case KindWin:
		return "🏆"
	case KindBirthday:
		return "🍾 🎉"
	}
	return ""
}

func (p CelebrateProps) classes() string {
	k := string(p.Kind)
	if k == "" {
		k = "win"
	}
	return kit.Classes("card card-gradient card-gradient-"+p.gradient(), "kit-game-celebrate kit-game-celebrate-"+k, p.Class)
}
