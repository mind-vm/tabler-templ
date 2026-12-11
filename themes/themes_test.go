package themes

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/auth"
	"github.com/mind-vm/tabler-templ/blocks/layout"
	"github.com/mind-vm/tabler-templ/blocks/marketing"
	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/blocks/signin"
	"github.com/mind-vm/tabler-templ/internal/csp"
	"github.com/mind-vm/tabler-templ/theme"
)

func TestThemes(t *testing.T) {
	seen := map[string]bool{}
	for _, th := range All {
		if seen[th.Name] {
			t.Errorf("%s twice", th.Name)
		}
		seen[th.Name] = true
		if got, ok := Find(strings.ReplaceAll(strings.ToLower(th.Label), " ", "-")); !ok || got.Name != th.Name {
			t.Errorf("Find(%q)", th.Label)
		}
		if th.Primary != "" && !strings.HasPrefix(th.Primary, "oklch(") {
			t.Errorf("%s: primary %q", th.Name, th.Primary)
		}
		if th.Grays != nil && len(th.Grays) != 11 {
			t.Errorf("%s: %d grays", th.Name, len(th.Grays))
		}
		for _, g := range th.Grays {
			if g == "" {
				t.Errorf("%s: a gray is missing from the palette", th.Name)
			}
		}
	}
	if len(palettes) < 20 {
		t.Errorf("%d palettes", len(palettes))
	}
}

func TestCSS(t *testing.T) {
	css := Violet.CSS()
	for _, want := range []string{`[data-bs-theme-pack="violet"]:not([data-bs-theme-primary]){--tblr-primary:light-dark(oklch(`,
		`:not([data-bs-theme-base]){--tblr-gray-50:`, `"Geist Variable"`, `--tblr-font-monospace:"Geist Mono Variable"`} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %s in %s", want, css)
		}
	}
	if Zinc.CSS() != "" || Tabler.CSS() != "" {
		t.Error("themes made of Tabler's settings need no CSS")
	}
	if rgb := rgbOf("oklch(54.6% 0.1724 254.2deg)"); rgb != "6, 111, 209" { // Tabler's blue
		t.Errorf("rgb %s", rgb)
	}
}

func TestApply(t *testing.T) {
	p := layout.PageProps{Appearance: theme.Settings{Radius: theme.Radius0}}
	Midnight.Apply(&p)
	if p.Theme != "dark" || p.HTMLAttributes[Attribute] != "midnight" || p.Appearance.Base != theme.Slate || p.Appearance.Radius != theme.Radius0 {
		t.Errorf("%+v", p)
	}
	var b bytes.Buffer
	if err := p.Head.Render(templ.InitializeContext(context.Background()), &b); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"@fontsource-variable/manrope@", "<style>", "tabler-theme-pack"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("head misses %s", want)
		}
	}
	if s := Section(); len(s.Settings[0].Options) != len(All) || s.Settings[0].Options[0].Value != "default" {
		t.Errorf("section %+v", s.Settings[0].Options[0])
	}
}

func TestApplyMarketing(t *testing.T) {
	p := marketing.PageProps{Appearance: theme.Settings{Radius: theme.Radius2}}
	Graphite.ApplyMarketing(&p)
	if p.HTMLAttributes[Attribute] != "graphite" || p.Appearance.Base != theme.Neutral || p.Appearance.Radius != theme.Radius2 || p.Head == nil {
		t.Errorf("%+v", p)
	}
}

// Head without arguments renders the CSS of all themes as a sheet, so static.WithKitCSS can put it into the
// bundle instead of every page.
func TestStylesIsASheet(t *testing.T) {
	var b strings.Builder
	require.NoError(t, Styles().Render(templ.InitializeContext(context.Background()), &b))
	assert.Contains(t, b.String(), `[data-bs-theme-pack="graphite"]`)
	assert.Contains(t, csp.All(), `[data-bs-theme-pack="graphite"]`)
}

// A theme's corners hold with only its attribute on <html> (data-bs-theme-pack, e.g. through kit.css),
// unless the page sets data-bs-theme-radius itself (found by Vergabe).
func TestCSSRadius(t *testing.T) {
	assert.Contains(t, Violet.CSS(), `[data-bs-theme-pack="violet"]:not([data-bs-theme-radius]){--tblr-border-radius-scale:1.5}`)
	assert.Contains(t, Graphite.CSS(), `:not([data-bs-theme-radius]){--tblr-border-radius-scale:0.5}`)
	assert.Empty(t, Zinc.CSS(), "Tabler's own corners need no rule")
}

// An app page (blocks/shell) takes a theme like the other pages: attributes on <html> and the head.
func TestApplyShell(t *testing.T) {
	p := shell.Props{Title: "x", Appearance: theme.Settings{Radius: theme.Radius0}}
	Midnight.ApplyShell(&p)
	var b bytes.Buffer
	require.NoError(t, shell.Page(p).Render(templ.InitializeContext(context.Background()), &b))
	h := b.String()
	for _, want := range []string{`data-bs-theme-pack="midnight"`, `data-bs-theme="dark"`, `data-bs-theme-radius="0"`, `data-bs-theme-base="slate"`, `lang="en"`, "tabler-theme-pack"} {
		assert.Contains(t, h, want)
	}
}

// The sign-in page (blocks/signin) takes a theme like auth.Page (asked for in #98).
func TestApplySignin(t *testing.T) {
	p := signin.Props{AppName: "x", Appearance: theme.Settings{Radius: theme.Radius0}}
	Midnight.ApplySignin(&p)
	var b bytes.Buffer
	require.NoError(t, signin.Page(p).Render(templ.InitializeContext(context.Background()), &b))
	h := b.String()
	for _, want := range []string{`data-bs-theme-pack="midnight"`, `data-bs-theme="dark"`, `data-bs-theme-radius="0"`, `data-bs-theme-base="slate"`, `lang="en"`, "tabler-theme-pack"} {
		assert.Contains(t, h, want)
	}
}

// Fixed links only the theme's own fonts and CSS and leaves out the panel's script (found by Vergabe: the
// sign-in pages linked the fonts of every theme).
func TestFixed(t *testing.T) {
	p := auth.PageProps{}
	Violet.Fixed().ApplyAuth(&p)
	var b bytes.Buffer
	require.NoError(t, p.Head.Render(templ.InitializeContext(context.Background()), &b))
	h := b.String()
	assert.Equal(t, 2, strings.Count(h, `rel="stylesheet"`), "Geist and Geist Mono: %s", h)
	assert.Contains(t, h, `[data-bs-theme-pack="violet"]`)
	assert.NotContains(t, h, `[data-bs-theme-pack="graphite"]`)
	assert.NotContains(t, h, "tabler-theme-pack")
	assert.Equal(t, "violet", p.HTMLAttributes[Attribute])

	csp.SetExternal(true)
	defer csp.SetExternal(false)
	b.Reset()
	require.NoError(t, p.Head.Render(templ.InitializeContext(context.Background()), &b))
	assert.NotContains(t, b.String(), "<style", "with kit.css the CSS is in the bundle")
}

// Arcade brings rules of its own (Rules) beyond the custom properties, each under the theme's selector, and
// its swatch shows the dark surfaces it opens with.
func TestArcadeRules(t *testing.T) {
	css := Arcade.CSS()
	sel := `[data-bs-theme-pack="arcade"]`
	for _, want := range []string{sel + ` body{background-image:radial-gradient(`, sel + ` .btn-primary:not(:disabled)`,
		sel + `{--kit-game-glow:`, `--kit-game-shine:1}`,
		sel + ` .progress-bar:not([class*="bg-"]){background-image:linear-gradient(`, `--tblr-font-sans-serif:"Rubik Variable"`} {
		assert.Contains(t, css, want)
	}
	assert.NotContains(t, css, "&", "every & is the selector")
	assert.Equal(t, "dark", Arcade.Mode)
	assert.Contains(t, Arcade.Swatch(), `fill="`+arcadeGrays[9]+`"`, "dark page in the tile")
	assert.Empty(t, Rose.Rules)
}

// GS-07 in Arcade (light and dark): white text on the primary colour, the accent as text on the surfaces (outline
// buttons, links, text-primary) and the primary colour as a line or area on them.
func TestArcadeContrast(t *testing.T) {
	hex := func(c string) string {
		var s strings.Builder
		s.WriteString("#")
		for _, x := range strings.Split(rgbOf(c), ", ") {
			v, _ := strconv.Atoi(x)
			fmt.Fprintf(&s, "%02X", v)
		}
		return s.String()
	}
	for _, mode := range []struct {
		primary, accent string
		surfaces        []string
	}{
		{Arcade.Primary, Arcade.Accent, []string{"#FFFFFF", hex(arcadeGrays[0]), hex(arcadeGrays[1])}},
		{Arcade.PrimaryDark, Arcade.AccentDark, []string{hex(arcadeGrays[8]), hex(arcadeGrays[9])}},
	} {
		p := hex(mode.primary)
		assert.GreaterOrEqual(t, Contrast("#FFFFFF", p), 4.5, "white on %s", p)
		for _, bg := range mode.surfaces {
			assert.GreaterOrEqual(t, Contrast(hex(mode.accent), bg), 4.5, "accent on %s", bg)
			assert.GreaterOrEqual(t, Contrast(p, bg), 3.0, "primary on %s", bg)
		}
	}
	assert.Contains(t, Arcade.CSS(), `[data-bs-theme-pack="arcade"]:not([data-bs-theme-primary]) :is(.btn-outline-primary,.btn-ghost-primary){--tblr-btn-color:var(--tblr-link-color)`)
}

// Head without arguments links no font; the script carries the stylesheets by theme and adds one when its
// theme is applied. A page of one theme links that theme's fonts.
func TestFontsOnDemand(t *testing.T) {
	var b strings.Builder
	require.NoError(t, Head().Render(templ.InitializeContext(context.Background()), &b))
	assert.NotContains(t, b.String(), `<link`)
	assert.Contains(t, b.String(), `data-fonts=`)
	assert.Contains(t, b.String(), `manrope@`)
	assert.Contains(t, b.String(), `MutationObserver`)
	p := layout.PageProps{}
	Midnight.Apply(&p)
	b.Reset()
	require.NoError(t, p.Head.Render(templ.InitializeContext(context.Background()), &b))
	assert.Equal(t, len(Midnight.fonts()), strings.Count(b.String(), `<link `), "only the active theme's fonts are linked")
}

// Control Room is dark by default with square corners, and its rules (each under the theme's selector)
// drop the card shadow and set labels in uppercase monospace; its fonts are a vendor group of their own.
func TestControlRoom(t *testing.T) {
	css := ControlRoom.CSS()
	sel := `[data-bs-theme-pack="control-room"]`
	for _, want := range []string{sel + `:not([data-bs-theme-radius]){--tblr-border-radius-scale:0}`,
		sel + ` .card{--tblr-card-box-shadow:none;`, sel + ` :is(.subheader,`, `text-transform:uppercase`,
		`font-variant-numeric:tabular-nums`, `--tblr-font-sans-serif:"IBM Plex Sans Variable"`, `--tblr-font-monospace:"IBM Plex Mono"`} {
		assert.Contains(t, css, want)
	}
	assert.NotContains(t, css, "&", "every & is the selector")
	assert.Equal(t, "dark", ControlRoom.Mode)
	got, ok := Find("control-room")
	assert.True(t, ok)
	assert.Equal(t, ControlRoom.Label, got.Label)

	p := shell.Props{Title: "x"}
	ControlRoom.ApplyShell(&p)
	var b bytes.Buffer
	require.NoError(t, shell.Page(p).Render(templ.InitializeContext(context.Background()), &b))
	for _, want := range []string{`data-bs-theme-pack="control-room"`, `data-bs-theme="dark"`, `data-bs-theme-radius="0"`,
		`@fontsource-variable/ibm-plex-sans@` + FontsVersion + `/index.css`, `@fontsource/ibm-plex-mono@` + FontsVersion + `/600.css`} {
		assert.Contains(t, b.String(), want)
	}
}

// WCAG 2.1 AA in Control Room, light and dark: the text on the primary colour (white in light mode,
// near-black in dark mode), the accent and the secondary text on the surfaces, the primary colour as a line
// on them, and the signal colours on its near-black surfaces, which are darker than Tabler's.
func TestControlRoomContrast(t *testing.T) {
	g := func(i int) string { return hexOf(rgbOf(controlRoomGrays[i])) }
	fg := strings.Split(strings.TrimSuffix(strings.TrimPrefix(ControlRoom.PrimaryFg, "light-dark("), ")"), ", ")
	require.Len(t, fg, 2, "PrimaryFg is light-dark(light, dark)")
	for _, mode := range []struct {
		primary, onPrimary, accent, secondary string
		surfaces                              []string
	}{
		{hexOf(rgbOf(ControlRoom.Primary)), fg[0], hexOf(rgbOf(ControlRoom.Accent)), g(5), []string{"#FFFFFF", g(0), g(1)}},
		{hexOf(rgbOf(ControlRoom.PrimaryDark)), fg[1], hexOf(rgbOf(ControlRoom.AccentDark)), g(4), []string{g(8), g(9)}},
	} {
		assert.GreaterOrEqual(t, Contrast(mode.onPrimary, mode.primary), 4.5, "%s on %s", mode.onPrimary, mode.primary)
		for _, bg := range mode.surfaces {
			assert.GreaterOrEqual(t, Contrast(mode.accent, bg), 4.5, "accent on %s", bg)
			assert.GreaterOrEqual(t, Contrast(mode.secondary, bg), 4.5, "secondary text on %s", bg)
			assert.GreaterOrEqual(t, Contrast(mode.primary, bg), 3.0, "primary on %s", bg)
		}
	}
	for _, s := range Signals {
		dot := s.DarkDot
		if dot == "" {
			dot = s.Dot
		}
		for _, bg := range []string{g(8), g(9)} {
			assert.GreaterOrEqual(t, Contrast(s.DarkText, bg), 4.5, "%s text on %s", s.Name, bg)
			assert.GreaterOrEqual(t, Contrast(dot, bg), 3.0, "%s dot on %s", s.Name, bg)
		}
	}
}
