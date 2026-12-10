package tablertempl_test

import (
	"context"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/assets"
	"github.com/mind-vm/tabler-templ/blocks/detail"
	"github.com/mind-vm/tabler-templ/blocks/game"
	"github.com/mind-vm/tabler-templ/blocks/invoice"
	"github.com/mind-vm/tabler-templ/blocks/layout"
	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/blocks/maps"
	"github.com/mind-vm/tabler-templ/blocks/rowedit"
	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/blocks/sidepanel"
	"github.com/mind-vm/tabler-templ/chart"
	"github.com/mind-vm/tabler-templ/chart/svg"
	"github.com/mind-vm/tabler-templ/confetti"
	"github.com/mind-vm/tabler-templ/datepicker"
	"github.com/mind-vm/tabler-templ/flowit"
	"github.com/mind-vm/tabler-templ/form"
	"github.com/mind-vm/tabler-templ/htmx"
	"github.com/mind-vm/tabler-templ/icon"
	"github.com/mind-vm/tabler-templ/lightbox"
	"github.com/mind-vm/tabler-templ/mapview"
	"github.com/mind-vm/tabler-templ/modal"
	"github.com/mind-vm/tabler-templ/motion"
	"github.com/mind-vm/tabler-templ/player"
	"github.com/mind-vm/tabler-templ/sidebar"
	"github.com/mind-vm/tabler-templ/sound"
	"github.com/mind-vm/tabler-templ/themes"
	"github.com/mind-vm/tabler-templ/upload"
	"github.com/mind-vm/tabler-templ/vectormap"
)

var openTag = regexp.MustCompile(`<(script|style)\b[^>]*>`)

// TestNonceRendered renders the packages' scripts and styles with templ's nonce: every <script> and
// <style> carries it.
func TestNonceRendered(t *testing.T) {
	for name, c := range map[string]templ.Component{
		"assets":     templ.Join(assets.Head(), assets.Theme(), assets.Scripts()),
		"chart":      templ.Join(chart.Library(), chart.Script()),
		"chart/svg":  svg.Styles(),
		"confetti":   confetti.Burst(confetti.Props{}),
		"datepicker": templ.Join(datepicker.Library(), datepicker.Script()),
		"detail":     templ.Join(detail.Styles(), detail.Script(detail.ScriptConfig{})),
		"game": templ.Join(game.Styles(), game.Quests(game.QuestsProps{HTMX: true}, []game.Quest{{Title: "Q", State: game.QuestClaimable, Claim: &game.Claim{Action: "/claim", Value: "q"}}}),
			game.Reward(game.RewardProps{Amount: 50, Show: true})),
		"flowit":   flowit.Library(),
		"form":     form.PasswordToggleScript(),
		"htmx":     templ.Join(htmx.Library(), htmx.Setup()),
		"icon":     icon.Styles(),
		"invoice":  invoice.PrintButton(),
		"layout":   templ.Join(layout.ThemeSettings(layout.ThemeSettingsProps{}), layout.ThemeToggle(layout.ThemeToggleProps{})),
		"lightbox": lightbox.Library(),
		"listpage": templ.Join(listpage.Card(listpage.New(httptest.NewRequest("GET", "/", nil), listpage.Config{Columns: []listpage.Column{{Key: "a", Label: "A", Sort: true}}})),
			listpage.Table(listpage.New(httptest.NewRequest("GET", "/", nil), listpage.Config{}), listpage.TableProps{BulkForm: "bulk"}),
			listpage.BulkBar(listpage.New(httptest.NewRequest("GET", "/", nil), listpage.Config{}), listpage.BulkProps{ID: "bulk", Action: "/b"})),
		"listpage/htmx": listpage.Card(listpage.New(httptest.NewRequest("GET", "/", nil), listpage.Config{HTMX: true, Live: true, Columns: []listpage.Column{{Key: "a", Label: "A", Sort: true}}})),
		"maps":          maps.Script(),
		"mapview":       templ.Join(mapview.Library(), mapview.Script()),
		"modal":         modal.DialogScript(),
		"motion":        motion.Library(),
		"sound":         templ.Join(sound.Script(sound.Config{}), sound.Styles()),
		"player":        templ.Join(player.Library(), player.Script()),
		"rowedit":       templ.Join(rowedit.Styles(), rowedit.Script()),
		"shell":         shell.Styles(),
		"sidepanel":     templ.Join(sidepanel.Styles(), sidepanel.Script()),
		"sidebar":       templ.Join(sidebar.Styles(), sidebar.Script()),
		"themes":        themes.Head(themes.All...),
		"upload":        templ.Join(upload.Styles(), upload.Script()),
		"vectormap":     vectormap.Library("world"),
	} {
		// A fresh context each: the once-per-page CSS (icon inside shell …) must not count as rendered.
		html := render(t, templ.WithNonce(context.Background(), "n0nce"), c)
		tags := openTag.FindAllString(html, -1)
		if len(tags) == 0 {
			t.Errorf("%s: no <script> or <style>", name)
		}
		for _, tag := range tags {
			if !strings.Contains(tag, `nonce="n0nce"`) {
				t.Errorf("%s: %s without the nonce", name, tag)
			}
		}
	}
}

// TestNonceSource checks the packages' sources (not the demo): every line that writes a <script> or <style>
// goes through package internal/csp, which adds templ's nonce.
func TestNonceSource(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch path {
			case ".git", "cmd", "docs", "internal/csp", "internal/tools":
				return filepath.SkipDir
			}
			return nil
		}
		if !(strings.HasSuffix(path, ".templ") || strings.HasSuffix(path, ".go")) ||
			strings.HasSuffix(path, "_templ.go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			if (strings.Contains(line, "<script") || strings.Contains(line, "<style")) && !strings.Contains(line, "csp.") && !strings.Contains(line, `<script type="application/json"`) { // JSON data is not executed
				t.Errorf("%s:%d: <script> or <style> without csp: %s", path, i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

var inlineHandler = regexp.MustCompile(`\son[a-z]+\s*=\s*["'{]`)

// TestNoInlineHandlers checks the packages, examples and the starter kit's templates (not the demo): no onclick=, onsubmit= …, which a
// Content-Security-Policy blocks and hx-boost skips. A question before a form is sent is data-kit-confirm
// (rowedit.Script), a typed confirmation detail.TypedConfirm (found by Buchhalter: return confirm(…) in
// onsubmit was passed over).
func TestNoInlineHandlers(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch path {
			case ".git", "cmd/demo", "docs", "node_modules", "scripts":
				return filepath.SkipDir
			}
			return nil
		}
		// The starter kit's templates (cmd/new/template) end in .tmpl; they become an app's own code.
		name := strings.TrimSuffix(path, ".tmpl")
		if !(strings.HasSuffix(name, ".templ") || strings.HasSuffix(name, ".html")) {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			if inlineHandler.MatchString(line) {
				t.Errorf("%s:%d: inline event handler, use a script with a nonce (or data-kit-confirm): %s", path, i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
