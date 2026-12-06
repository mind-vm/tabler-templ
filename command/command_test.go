package command_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/command"
	"github.com/mind-vm/tabler-templ/htmx"
	"github.com/mind-vm/tabler-templ/locale"
)

func render(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, c.Render(templ.InitializeContext(ctx), &b))
	return b.String()
}

var groups = []command.Group{
	{Label: "Pages", Items: []command.Item{
		{Text: "Dashboard", Icon: "ti-home", Href: "/", Hint: "Start", Keywords: "home"},
		{Text: "New chat", Href: "/new", Shortcut: "mod+shift+o"},
	}},
	{Items: []command.Item{
		{Text: "Sign out", Action: "/logout", Values: map[string]string{"csrf": "t0k", "a": "1"}},
		{Text: "Toggle theme", Attributes: templ.Attributes{"hx-post": "/theme"}},
	}},
	{Label: "Empty"},
}

func TestPaletteIsAnAriaCombobox(t *testing.T) {
	h := render(t, t.Context(), command.Palette(command.Props{Groups: groups}))
	for _, want := range []string{
		`<dialog id="command-palette" class="kit-command" aria-label="Command palette" data-kit-command`,
		`data-command-hotkey="mod+k"`,
		`role="combobox"`, `aria-expanded="true"`, `aria-controls="command-palette-list"`, `aria-autocomplete="list"`,
		`id="command-palette-list" role="listbox"`,
		`role="group" aria-label="Pages"`,
		`<a role="option" class="kit-command-item" href="/" tabindex="-1" aria-selected="false" data-command-keywords="home">`,
		`aria-keyshortcuts="Control+Shift+O Meta+Shift+O"`, `data-command-keys="mod+shift+o"`,
		`<kbd class="kbd-group kit-command-keys" data-command-kbd="mod+shift+o"><kbd>Ctrl</kbd><kbd>Shift</kbd><kbd>O</kbd></kbd>`,
		`<form role="none" method="post" action="/logout" class="kit-command-form"><input type="hidden" name="a" value="1"> <input type="hidden" name="csrf" value="t0k"> <button type="submit" role="option"`,
		`<button type="button" role="option" class="kit-command-item" tabindex="-1" aria-selected="false" hx-post="/theme">`,
		`role="status" aria-live="polite" data-command-status`,
		`data-command-empty hidden>No results</div>`,
		`<style`, `window.kitInit`,
	} {
		assert.Contains(t, h, want, want)
	}
	assert.NotContains(t, h, "Empty", "a group without items is not rendered")
	assert.NotContains(t, h, "hx-get", "no Source, no htmx attributes")
	assert.Contains(t, h, `&#34;recent&#34;:5,`)
}

func TestSourceIsAskedThroughHtmx(t *testing.T) {
	h := render(t, t.Context(), command.Palette(command.Props{ID: "p", Source: "/search", SourceParam: "term"}))
	for _, want := range []string{
		`name="term"`, `hx-get="/search"`, `hx-trigger="input changed delay:150ms"`, `hx-target="#p-remote"`, `hx-sync="this:replace"`,
		`hx-indicator="#p-busy"`, `id="p-remote" data-command-remote`, `id="p-busy"`,
	} {
		assert.Contains(t, h, want)
	}
	assert.NotContains(t, h, "delay:150ms, kit-command-open")
	h = render(t, t.Context(), command.Palette(command.Props{Source: "/s", SourceOnOpen: true}))
	assert.Contains(t, h, `hx-trigger="input changed delay:150ms, kit-command-open"`)
	assert.Contains(t, h, `name="q"`)
	assert.Contains(t, h, `&#34;suggest&#34;:true`)
}

func TestSourceTargetsExistOnThePage(t *testing.T) {
	h := render(t, t.Context(), command.Palette(command.Props{Source: "/search"}))
	htmx.CheckSelectors(t, h)
}

func TestResultsAreEscapedAndSafe(t *testing.T) {
	h := render(t, t.Context(), command.Results(command.Group{Label: "Chats", Items: []command.Item{
		{Text: `<img src=x onerror=alert(1)>`, Href: "javascript:alert(1)", Hint: `a"b`},
	}}))
	assert.NotContains(t, h, "<img")
	assert.NotContains(t, h, "javascript:alert")
	assert.Contains(t, h, "&lt;img")
	assert.Equal(t, "", strings.TrimSpace(render(t, t.Context(), command.Results())), "nothing clears the results")
	assert.NotContains(t, render(t, t.Context(), command.Results(command.Group{Label: "X"})), "Chats")
}

func TestOptions(t *testing.T) {
	h := render(t, t.Context(), command.Palette(command.Props{NoHotkey: true, NoRecent: true, Class: "x", Attributes: templ.Attributes{"data-a": "b", "id": "no"}}))
	assert.NotContains(t, h, `data-command-hotkey="`)
	assert.NotContains(t, h, `&#34;recent&#34;:5`)
	assert.Contains(t, h, `class="kit-command x"`)
	assert.Contains(t, h, `data-a="b"`)
	assert.Equal(t, 1, strings.Count(h, ` id="command-palette"`))
}

func TestTrigger(t *testing.T) {
	h := render(t, t.Context(), command.Trigger(command.TriggerProps{}))
	assert.Contains(t, h, `data-command-open="command-palette"`)
	assert.Contains(t, h, `aria-haspopup="dialog"`)
	assert.Contains(t, h, `aria-keyshortcuts="Control+K Meta+K"`)
	assert.Contains(t, h, `Search or jump to …`)
	assert.Contains(t, h, `<kbd>Ctrl</kbd><kbd>K</kbd>`)
	h = render(t, t.Context(), command.Trigger(command.TriggerProps{For: "x", Text: "Find", NoKeys: true}))
	assert.Contains(t, h, `data-command-open="x"`)
	assert.NotContains(t, h, "<kbd")
	assert.Equal(t, templ.Attributes{"data-command-open": "p"}, command.Open("p"))
}

func TestShortcuts(t *testing.T) {
	g := command.ShortcutsOf("Pages", groups...)
	assert.Equal(t, command.ShortcutGroup{Label: "Pages", Shortcuts: []command.Shortcut{{Keys: "mod+shift+o", Text: "New chat"}}}, g)
	h := render(t, t.Context(), command.Shortcuts(command.ShortcutsProps{Groups: []command.ShortcutGroup{g, {Label: "None"}}}))
	for _, want := range []string{`id="command-shortcuts"`, `aria-labelledby="command-shortcuts-title"`, `data-command-hotkey="mod+/"`,
		`Keyboard shortcuts</h3>`, `Open the command palette`, `Show keyboard shortcuts`, `<kbd>Ctrl</kbd><kbd>/</kbd>`, `New chat`} {
		assert.Contains(t, h, want)
	}
	assert.NotContains(t, h, "None")
	h = render(t, t.Context(), command.Shortcuts(command.ShortcutsProps{NoDefaults: true, NoHotkey: true}))
	assert.NotContains(t, h, "Open the command palette")
	assert.NotContains(t, h, `data-command-hotkey="`)
}

func TestGerman(t *testing.T) {
	de := locale.With(t.Context(), locale.German)
	h := render(t, de, templ.Join(command.Palette(command.Props{Source: "/s"}), command.Trigger(command.TriggerProps{}), command.Shortcuts(command.ShortcutsProps{})))
	for _, want := range []string{`aria-label="Befehlspalette"`, `placeholder="Suchen oder springen zu …"`, `>Keine Treffer</div>`,
		`&#34;one&#34;:&#34;%d Treffer&#34;`, `&#34;recent&#34;:&#34;Zuletzt geöffnet&#34;`, `Tastenkürzel</h3>`, `<kbd>Strg</kbd><kbd>K</kbd>`, `aria-label="Schließen"`} {
		assert.Contains(t, h, want)
	}
	assert.NotContains(t, h, "Command palette")
	assert.NotContains(t, h, "Keyboard shortcuts")
}

func TestScriptRunsOncePerPageAndCarriesTheNonce(t *testing.T) {
	ctx := templ.WithNonce(templ.InitializeContext(t.Context()), "n1")
	h := render(t, ctx, templ.Join(command.Palette(command.Props{}), command.Trigger(command.TriggerProps{}), command.Shortcuts(command.ShortcutsProps{})))
	assert.Equal(t, 1, strings.Count(h, `if (k["once:command"]) return;`), "one script for all three")
	assert.Contains(t, h, `<script nonce="n1">`)
	assert.Contains(t, h, `<style nonce="n1">`)
	assert.Equal(t, 1, strings.Count(h, "<style"))
	assert.NotRegexp(t, `\son[a-z]+=`, h)
}
