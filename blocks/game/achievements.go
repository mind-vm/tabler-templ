package game

import (
	"context"
	"fmt"
	"time"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

// Rarity is how rare an achievement is. It sets the colour: common the grays, rare the blue signal, epic the
// epic tier (violet) and legendary the gold tier; legendary ones also shine in a theme that asks for it.
// The zero value is common.
type Rarity string

const (
	RarityCommon    Rarity = ""
	RarityRare      Rarity = "rare"
	RarityEpic      Rarity = "epic"
	RarityLegendary Rarity = "legendary"
)

// Achievement is one achievement of a player. The app decides what is earned and how far the player is.
type Achievement struct {
	Title, Description string
	Icon               string // a Tabler icon, e.g. "ti-flame"; default "ti-trophy"
	Image              string // a picture instead of the icon (its URL)
	Rarity             Rarity
	Earned             bool
	EarnedAt           time.Time // shown with Earned; the zero time shows only "Earned"
	// Progress toward Goal is shown while the achievement is locked, as a bar and "3 of 5".
	Progress, Goal int64
	// Secret hides title, description, rarity and progress as "Hidden achievement" until it is earned.
	Secret bool
	// Share is the percentage of members who have it, 0 to 100 (12.5 is "12.5 %"); 0 hides it.
	Share float64
	// New puts the "New" ribbon on it: it was earned (or added) since the last visit.
	New  bool
	Href string
}

// AchievementsProps are the options of Achievements.
type AchievementsProps struct {
	Title string // a heading with "3 of 12 earned"; empty: only the list, labelled "Achievements"
	// Compact shows only the icons, in a row; the texts are read out and shown as a tooltip.
	Compact bool
	Card    bool
	// Min is the narrowest a tile gets, as a CSS length (default "16rem"); the tiles fill the width.
	Min        string
	Class      string
	Attributes templ.Attributes
}

func (a Achievement) hidden() bool { return a.Secret && !a.Earned }

func (a Achievement) rarity() Rarity {
	if a.hidden() {
		return RarityCommon
	}
	switch a.Rarity {
	case RarityRare, RarityEpic, RarityLegendary:
		return a.Rarity
	}
	return RarityCommon
}

func (a Achievement) hasProgress() bool { return !a.Earned && !a.hidden() && a.Goal > 0 }

func (a Achievement) pct() float64 { return percent(a.Progress, a.Goal) }

func (a Achievement) title(ctx context.Context) string {
	if a.hidden() {
		return kit.T(ctx).Game.Secret
	}
	return a.Title
}

func (a Achievement) description(ctx context.Context) string {
	if a.hidden() {
		return kit.T(ctx).Game.SecretHint
	}
	return a.Description
}

func (a Achievement) glyph() string {
	switch {
	case a.hidden():
		return "ti-question-mark"
	case a.Icon != "":
		return a.Icon
	}
	return "ti-trophy"
}

func (a Achievement) shine() bool { return a.Earned && a.rarity() == RarityLegendary }

func rarityText(ctx context.Context, r Rarity) string {
	t := kit.T(ctx).Game.Rarity
	switch r {
	case RarityRare:
		return t.Rare
	case RarityEpic:
		return t.Epic
	case RarityLegendary:
		return t.Legendary
	}
	return t.Common
}

// status is what the tile says about the player: "Earned on Dec 3, 2026" or "Locked".
func (a Achievement) status(ctx context.Context) string {
	g := kit.T(ctx).Game
	switch {
	case !a.Earned:
		return g.Locked
	case a.EarnedAt.IsZero():
		return g.Earned
	}
	return fmt.Sprintf(g.EarnedOn, locale.From(ctx).Date(a.EarnedAt))
}

func (a Achievement) progressText(ctx context.Context) string {
	l := locale.From(ctx)
	return fmt.Sprintf(kit.T(ctx).Game.ProgressOf, l.Int(a.Progress), l.Int(a.Goal))
}

// shareText is "12.5 % of members have this": one decimal below 10 %, none above.
func (a Achievement) shareText(ctx context.Context) string {
	l := locale.From(ctx)
	d := 0
	if a.Share < 10 {
		d = 1
	}
	return fmt.Sprintf(kit.T(ctx).Game.ShareOf, l.Pct(min(100, a.Share), d))
}

func (a Achievement) rarityName() string {
	if r := a.rarity(); r != RarityCommon {
		return string(r)
	}
	return "common"
}

func (a Achievement) classes() string {
	return kit.Classes("kit-ach", "kit-ach-"+a.rarityName(), kit.If(a.Earned, "kit-ach-earned"), kit.If(!a.Earned, "kit-ach-locked"),
		kit.If(a.New, "kit-ach-new"), kit.If(a.shine(), "kit-ach-shine"))
}

func earnedCount(items []Achievement) (n int) {
	for _, a := range items {
		if a.Earned {
			n++
		}
	}
	return
}

func summary(ctx context.Context, items []Achievement) string {
	l := locale.From(ctx)
	return fmt.Sprintf(kit.T(ctx).Game.EarnedCount, l.Int(int64(earnedCount(items))), l.Int(int64(len(items))))
}

func gridClasses(p AchievementsProps) string {
	return kit.Classes("kit-ach-grid", kit.If(p.Compact, "kit-ach-compact"), p.Class)
}

// gridAttrs sets the narrowest tile as a custom property. A style attribute is allowed by the kit's CSP.
func gridAttrs(p AchievementsProps) templ.Attributes {
	if p.Min == "" || p.Compact {
		return nil
	}
	return templ.Attributes{"style": "--kit-ach-min:" + p.Min}
}
