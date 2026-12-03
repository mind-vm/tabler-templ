package game_test

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/avatar"
	"github.com/mind-vm/tabler-templ/blocks/game"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

var sheet = regexp.MustCompile(`(?s)<style[^>]*>.*?</style>`)

// render is the block's HTML without its sheet.
func render(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	return sheet.ReplaceAllString(renderRaw(t, ctx, c), "")
}

func renderRaw(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, c.Render(ctx, &b))
	return b.String()
}

var german = locale.With(kit.WithMessages(context.Background(), kit.German), locale.German)

var level = game.LevelProps{Level: 12, XP: 1250, Need: 2000, Title: "Night Owl"}

func TestLevelReadOutInEnglish(t *testing.T) {
	h := render(t, context.Background(), game.Level(level))
	assert.Contains(t, h, `aria-valuenow="62.5"`)
	assert.Contains(t, h, `aria-valuetext="1,250 of 2,000 XP"`)
	assert.Contains(t, h, `aria-label="Level 12"`)
	assert.Contains(t, h, `<span class="visually-hidden">Level 12</span>`)
	assert.Contains(t, h, "Night Owl")
	assert.Contains(t, h, "750 XP to level 13")
	assert.NotContains(t, h, "total")
}

func TestLevelReadOutInGermanWithGroupedNumbers(t *testing.T) {
	p := level
	p.Total = 12500
	h := render(t, german, game.Level(p))
	assert.Contains(t, h, `aria-valuetext="1.250 von 2.000 XP"`)
	assert.Contains(t, h, "Noch 750 XP bis Level 13")
	assert.Contains(t, h, "12.500 XP insgesamt")
	assert.Contains(t, h, `aria-label="Level 12"`)
	assert.NotContains(t, h, "1,250")
}

func TestLevelTitleDefaultsToTheLevel(t *testing.T) {
	p := level
	p.Title = ""
	h := render(t, context.Background(), game.Level(p))
	assert.Contains(t, h, `<span class="kit-game-level-title">Level 12</span>`)
	assert.Contains(t, h, `aria-hidden="true">12</span>`, "the badge is hidden from screen readers: the title says it")
}

func TestLevelUnit(t *testing.T) {
	p := level
	p.Unit = "coins"
	h := render(t, context.Background(), game.Level(p))
	assert.Contains(t, h, `aria-valuetext="1,250 of 2,000 coins"`)
	assert.Contains(t, h, "750 coins to level 13")
}

func TestLevelMaxLevel(t *testing.T) {
	p := game.LevelProps{Level: 50, XP: 99999, Need: 0, From: 500, Total: 1250000}
	h := render(t, context.Background(), game.Level(p))
	assert.Contains(t, h, `aria-valuenow="100"`)
	assert.Contains(t, h, `aria-valuetext="Max level"`)
	assert.Contains(t, h, "1,250,000 XP total")
	assert.NotContains(t, h, "to level", "there is no next level")
	assert.NotContains(t, h, "kit-game-from", "a full bar does not grow")
	de := render(t, german, game.Level(p))
	assert.Contains(t, de, `aria-valuetext="Höchstes Level"`)
	assert.Contains(t, de, "1.250.000 XP insgesamt")
}

func TestLevelValueStaysInTheBar(t *testing.T) {
	assert.Contains(t, render(t, context.Background(), game.Level(game.LevelProps{Level: 1, XP: 3000, Need: 2000})), `aria-valuenow="100"`)
	assert.Contains(t, render(t, context.Background(), game.Level(game.LevelProps{Level: 1, XP: -5, Need: 2000})), `aria-valuenow="0"`)
}

// From makes the bar grow once from there: a custom property in a style attribute, which the CSP allows,
// and the class the animation hangs on. Without a gain there is neither.
func TestLevelFromSetsTheCustomProperty(t *testing.T) {
	p := level
	p.From = 1000
	h := render(t, context.Background(), game.Level(p))
	assert.Contains(t, h, `style="--kit-game-from:50%;"`)
	assert.Contains(t, h, `class="kit-game-level kit-game-grow"`)
	for _, from := range []int64{0, 1250, 1800} {
		p.From = from
		h := render(t, context.Background(), game.Level(p))
		assert.NotContains(t, h, "--kit-game-from", "From %d", from)
		assert.NotContains(t, h, "kit-game-grow", "From %d", from)
	}
}

func TestLevelSizes(t *testing.T) {
	for size, want := range map[game.Size]string{game.SizeSmall: "kit-game-level-sm", game.SizeLarge: "kit-game-level-lg"} {
		p := level
		p.Size = size
		p.Total = 5000
		h := render(t, context.Background(), game.Level(p))
		assert.Contains(t, h, want)
		assert.Contains(t, h, strings.Replace(want, "level", "badge", 1))
		assert.Equal(t, size != game.SizeSmall, strings.Contains(h, "XP to level"), "the small level has no foot")
	}
	assert.NotContains(t, render(t, context.Background(), game.Level(level)), "kit-game-level-sm")
}

func TestLevelBadge(t *testing.T) {
	h := render(t, context.Background(), game.LevelBadge(7))
	assert.Contains(t, h, `class="kit-game-badge"`)
	assert.Contains(t, h, `<span class="visually-hidden">Level 7</span> <span aria-hidden="true">7</span>`)
	assert.Contains(t, render(t, german, game.LevelBadge(1234)), `visually-hidden">Level 1.234</span>`)
	assert.Contains(t, render(t, context.Background(), game.LevelBadge(7, game.BadgeProps{Size: game.SizeLarge, LevelUp: true, Class: "ms-2"})),
		`class="kit-game-badge kit-game-badge-lg kit-game-pop ms-2"`)
	d := render(t, context.Background(), game.LevelBadge(7, game.BadgeProps{Decorative: true}))
	assert.Contains(t, d, `aria-hidden="true"`)
	assert.NotContains(t, d, "visually-hidden")
}

func TestAvatarRing(t *testing.T) {
	h := render(t, context.Background(), game.AvatarRing(avatar.Props{Initials: "AL", Size: avatar.SizeLarge}, level))
	assert.Contains(t, h, `class="kit-game-ring-bar"`)
	assert.Contains(t, h, `role="progressbar"`)
	assert.Contains(t, h, `aria-valuetext="1,250 of 2,000 XP"`)
	assert.Contains(t, h, `aria-label="Level 12"`)
	assert.Contains(t, h, `style="--kit-game-pct:62.5;"`)
	assert.Contains(t, h, `class="avatar avatar-lg`)
	assert.Contains(t, h, "AL")
	assert.Contains(t, render(t, german, game.AvatarRing(avatar.Props{}, level)), `aria-valuetext="1.250 von 2.000 XP"`)
}

// Text overrides keep working: an app's own Messages win over the kit's.
func TestMessagesOverride(t *testing.T) {
	m := kit.English
	m.Game.Level = "Rang %s"
	h := render(t, kit.WithMessages(context.Background(), m), game.LevelBadge(3))
	assert.Contains(t, h, "Rang 3")
}

// Every animation sits inside prefers-reduced-motion: no-preference, so reduced motion (and the default) is still.
func TestAnimationsOnlyForNoPreference(t *testing.T) {
	css := renderRaw(t, context.Background(), game.Styles())
	css = css[strings.Index(css, ">")+1 : strings.LastIndex(css, "<")]
	const guard = "@media (prefers-reduced-motion:no-preference){"
	outside, guarded, blocks := css, "", 0
	for {
		i := strings.Index(outside, guard)
		if i < 0 {
			break
		}
		open := 1
		j := i + len(guard)
		for ; j < len(outside) && open > 0; j++ {
			switch outside[j] {
			case '{':
				open++
			case '}':
				open--
			}
		}
		require.Zero(t, open, "the media block is closed")
		guarded += outside[i:j]
		outside = outside[:i] + outside[j:]
		blocks++
	}
	require.GreaterOrEqual(t, blocks, 1)
	assert.NotContains(t, outside, "@keyframes")
	assert.NotContains(t, outside, "animation")
	assert.NotContains(t, outside, "transition")
	assert.NotContains(t, guarded, "prefers-reduced-motion:reduce")
	assert.GreaterOrEqual(t, strings.Count(guarded, "@keyframes"), 3)
	assert.Equal(t, strings.Count(css, "@keyframes"), strings.Count(guarded, "@keyframes"), "every keyframe is guarded")
	// No colour is written into the sheet but the fallbacks of the tier tokens: the theme's tokens only.
	bare := regexp.MustCompile(`var\(--kit-(tier|signal)-[a-z-]+,#[0-9a-fA-F]{3,6}\)`).ReplaceAllString(css, "")
	assert.NotRegexp(t, regexp.MustCompile(`#[0-9a-fA-F]{6}\b`), bare)
}

// The tier fallbacks in the sheet are the values of themes.Tiers (the themes package tests that SignalCSS
// writes the same); here: the sheet has one for every token it reads.
func TestTierFallbacksPresent(t *testing.T) {
	css := renderRaw(t, context.Background(), game.Styles())
	for _, want := range []string{"var(--kit-tier-gold,#B07A00)", "var(--kit-tier-silver,#7A828E)", "var(--kit-tier-bronze,#A8612A)",
		"var(--kit-tier-gold-on,#1F1500)", "var(--kit-tier-silver-on,#0F172A)", "var(--kit-tier-bronze-on,#FFFFFF)"} {
		assert.Contains(t, css, want)
	}
}

// The two hooks of a theme default to nothing.
func TestThemeHooksDefaultToNothing(t *testing.T) {
	css := renderRaw(t, context.Background(), game.Styles())
	assert.Contains(t, css, "box-shadow:var(--kit-game-glow,none)")
}

func TestStylesRenderOncePerPage(t *testing.T) {
	ctx := templ.InitializeContext(context.Background())
	a := renderRaw(t, ctx, game.LevelBadge(1))
	b := renderRaw(t, ctx, game.LevelBadge(2))
	assert.Contains(t, a, "<style")
	assert.NotContains(t, b, "<style")
}
