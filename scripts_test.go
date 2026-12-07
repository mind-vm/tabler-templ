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
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/blocks/actionbar"
	"github.com/mind-vm/tabler-templ/blocks/assistant"
	"github.com/mind-vm/tabler-templ/blocks/invoice"
	"github.com/mind-vm/tabler-templ/blocks/layout"
	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/blocks/maps"
	"github.com/mind-vm/tabler-templ/blocks/marketing"
	"github.com/mind-vm/tabler-templ/blocks/modals"
	"github.com/mind-vm/tabler-templ/blocks/split"
	"github.com/mind-vm/tabler-templ/blocks/tables"
	"github.com/mind-vm/tabler-templ/chart"
	"github.com/mind-vm/tabler-templ/chat"
	"github.com/mind-vm/tabler-templ/command"
	"github.com/mind-vm/tabler-templ/form"
	"github.com/mind-vm/tabler-templ/lightbox"
	"github.com/mind-vm/tabler-templ/mapview"
	"github.com/mind-vm/tabler-templ/modal"
	"github.com/mind-vm/tabler-templ/player"
)

var (
	inlineScript = regexp.MustCompile(`(?s)<script\b([^>]*)>(.*?)</script>`)
	guardOf      = regexp.MustCompile(`if \(k\["((?:once|start):[^"]+)"\]\) return;`)
)

// Every kit script that runs code is guarded by name (window.kitInit): rendered a second time, in another
// request or in swapped content, its listeners are not added again. Within one render each name appears
// once, however often the component is called.
func TestEveryScriptIsGuardedPerPage(t *testing.T) {
	list := listpage.New(httptest.NewRequest("GET", "/", nil), listpage.Config{HTMX: true, Live: true, Columns: []listpage.Column{{Key: "a", Label: "A", Sort: true}}})
	adv := tables.AdvancedProps{ID: "emp", Columns: []tables.Column{{Field: "sort-name", Label: "Name"}}}
	for name, c := range map[string]templ.Component{
		"modal/dialog":      templ.Join(modal.DialogScript(), modal.DialogScript()),
		"command":           templ.Join(command.Palette(command.Props{}), command.Trigger(command.TriggerProps{}), command.Shortcuts(command.ShortcutsProps{})),
		"form/password":     form.PasswordToggleScript(),
		"form/combobox":     templ.Join(form.Combobox(form.ComboboxProps{Name: "m"}), form.Combobox(form.ComboboxProps{Name: "n"})),
		"modals/enables":    modals.ConfirmDelete(modals.ConfirmDeleteProps{Check: "Yes"}),
		"modals/match":      modals.ChangePassword(modals.ChangePasswordProps{}),
		"actionbar":         actionbar.Bar(actionbar.Props{}),
		"layout/workspace":  templ.Join(layout.WorkspaceSwitcher(layout.WorkspaceSwitcherProps{SearchFrom: 1}, []layout.Workspace{{Name: "A"}}), layout.WorkspaceSwitcher(layout.WorkspaceSwitcherProps{ID: "w2", SearchFrom: 1}, []layout.Workspace{{Name: "B"}})),
		"layout/theme":      layout.ThemeToggle(layout.ThemeToggleProps{}),
		"layout/settings":   layout.ThemeSettings(layout.ThemeSettingsProps{}),
		"split":             split.Script(),
		"invoice":           templ.Join(invoice.PrintButton(), invoice.PrintButton()),
		"lightbox":          lightbox.Link(lightbox.Props{}),
		"listpage":          listpage.Card(list),
		"maps":              maps.Script(),
		"mapview":           mapview.Script(),
		"player":            player.Script(),
		"chart":             templ.Join(chart.Script(), chart.Script()),
		"chat/scroll":       templ.Join(chat.ScrollAnchor(chat.ScrollAnchorProps{}), chat.ScrollAnchor(chat.ScrollAnchorProps{Window: true})),
		"marketing/typed":   marketing.Typed(marketing.TypedProps{ID: "t", Strings: []string{"a"}}),
		"tables":            templ.Join(tables.AdvancedScript(adv), tables.AdvancedScript(adv)),
		"assistant/script":  assistant.Script(),
		"assistant/actions": templ.Join(assistant.ActionScript(), assistant.ActionScript()),
	} {
		t.Run(name, func(t *testing.T) {
			for i := 0; i < 2; i++ { // the page, then a response swapped in
				h := render(t, templ.WithNonce(templ.InitializeContext(context.Background()), "n1"), c)
				names := guardOf.FindAllStringSubmatch(h, -1)
				if !assert.NotEmpty(t, names, "a script with the window.kitInit guard") {
					return
				}
				seen := map[string]bool{}
				for _, m := range names {
					assert.False(t, seen[m[1]], "%s rendered twice in one render", m[1])
					seen[m[1]] = true
				}
				for _, s := range inlineScript.FindAllStringSubmatch(h, -1) {
					if strings.Contains(s[1], "application/json") || strings.Contains(s[1], "src=") || strings.TrimSpace(s[2]) == "" {
						continue
					}
					assert.Contains(t, s[2], "window.kitInit", "a script without the guard: %.80s", s[2])
				}
			}
		})
	}
}

// Swapped content carries no inline script data: the settings of a table are a JSON block, found by the
// one script of the page.
func TestAdvancedTableSettingsAreData(t *testing.T) {
	adv := tables.AdvancedProps{ID: "emp", Columns: []tables.Column{{Field: "sort-name", Label: "Name"}}}
	h := render(t, templ.WithNonce(context.Background(), "n1"), tables.AdvancedScript(adv))
	assert.Contains(t, h, `<script type="application/json" data-kit-list-config>{"id":"emp","keys":["sort-name"],`)
	assert.Equal(t, 1, strings.Count(h, "<script nonce="), "one executable script")
}

// The sources of the kit: every <script> that has code goes through the lifecycle helpers (internal/plugin:
// Once for document and window listeners, Start for elements). A listener on document or window is only
// allowed inside a plugin.Once or plugin.Start script, so a new script that binds one loose fails here.
// The files that must stay as they are are listed, each with its reason.
func TestKitScriptsGoThroughThePluginHelpers(t *testing.T) {
	exempt := map[string]string{
		"htmx/setup.templ":               "guarded by window.kitHtmxSetup and reads its settings from its own element (currentScript)",
		"themes/themes.templ":            "restores the theme on <html> in the head, binds nothing",
		"confetti/confetti.go":           "bursts once per render by design, one DOMContentLoaded listener that removes itself",
		"examples/reference/themes.go":   "the reference app's own head script",
		"mcpapp/inline.go":               "the MCP App's bundle, a document of its own",
		"mcpapp/document.templ":          "the MCP App's data block",
		"examples/mcpapp/views.templ":    "the example MCP App's own script",
		"examples/reference/parts.templ": "the reference app's inlineScript helper",
	}
	loose := regexp.MustCompile(`\b(document|window)\.addEventListener\(`)
	rawScript := regexp.MustCompile(`<script\s*\{\s*csp\.Nonce|csp\.Open\(`)
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch path {
			case ".git", "cmd", "docs", "node_modules", "scripts", "internal":
				return filepath.SkipDir
			}
			return nil
		}
		if !(strings.HasSuffix(path, ".templ") || strings.HasSuffix(path, ".go")) ||
			strings.HasSuffix(path, "_templ.go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if _, ok := exempt[path]; ok {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		src := string(b)
		helper := packageUsesHelpers(t, filepath.Dir(path))
		for i, line := range strings.Split(src, "\n") {
			l := strings.TrimSpace(line)
			if strings.HasPrefix(l, "//") {
				continue
			}
			// A script element with code: only a library (src=) is written by hand.
			if rawScript.MatchString(line) && !strings.Contains(line, " src=") {
				t.Errorf("%s:%d: a script with code outside plugin.Once and plugin.Start: %s", path, i+1, l)
			}
			if !helper && loose.MatchString(line) {
				t.Errorf("%s:%d: a listener on document or window in a package without plugin.Once or plugin.Start: %s", path, i+1, l)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// packageUsesHelpers is whether a source file of dir calls plugin.Once or plugin.Start (the scripts of a
// package may sit in another file than the component that renders them).
func packageUsesHelpers(t *testing.T, dir string) bool {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(dir, "*.templ"))
	more, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, f := range append(files, more...) {
		if strings.HasSuffix(f, "_templ.go") || strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "plugin.Once(") || strings.Contains(string(b), "plugin.Start(") {
			return true
		}
	}
	return false
}
