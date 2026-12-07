package layout_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/layout"
	"github.com/mind-vm/tabler-templ/kit"
)

var workspaces = []layout.Workspace{
	{ID: "acme", Name: "Acme Inc", Plan: "Pro", Href: "/w/acme", Active: true},
	{ID: "side", Name: "Side Project", Plan: "Free", Href: "/w/side", Logo: "/logo.png"},
	{ID: "lab", Name: "Lab", Href: "/w/lab"},
}

func TestWorkspaceSwitcher(t *testing.T) {
	h := render(t, layout.WorkspaceSwitcher(layout.WorkspaceSwitcherProps{CreateHref: "/w/new"}, workspaces))
	assert.Contains(t, h, `aria-label="Switch workspace: Acme Inc"`)
	assert.Contains(t, h, `data-bs-toggle="dropdown"`)
	assert.Contains(t, h, `Workspaces</div>`)
	assert.Contains(t, h, `href="/w/side"`)
	assert.Contains(t, h, `background-image: url(/logo.png)`)
	assert.Contains(t, h, `>AI<`, "initials of the name")
	assert.Equal(t, 1, strings.Count(h, `aria-current="true"`), "only the active entry")
	assert.Contains(t, h, `ti-check`)
	assert.Contains(t, h, `href="/w/new"`)
	assert.Contains(t, h, `Create workspace`)
	assert.NotContains(t, h, `data-kit-ws-search`, "three workspaces need no search")
	assert.NotContains(t, h, `<script`)
	assert.NotContains(t, h, `<form`, "links by default")
}

func TestWorkspaceSwitcherSearchFrom(t *testing.T) {
	many := make([]layout.Workspace, 8)
	for i := range many {
		many[i] = layout.Workspace{ID: fmt.Sprint(i), Name: fmt.Sprintf("Team %d", i), Href: "/w"}
	}
	h := render(t, layout.WorkspaceSwitcher(layout.WorkspaceSwitcherProps{}, many))
	assert.Contains(t, h, `data-kit-ws-search`, "from 8 on by default")
	assert.Contains(t, h, `data-kit-ws-text="team 3"`)
	assert.Contains(t, h, `<script`)
	assert.NotContains(t, render(t, layout.WorkspaceSwitcher(layout.WorkspaceSwitcherProps{}, many[:7])), `data-kit-ws-search`)
	assert.Contains(t, render(t, layout.WorkspaceSwitcher(layout.WorkspaceSwitcherProps{SearchFrom: 3}, many[:3])), `data-kit-ws-search`)
	assert.NotContains(t, render(t, layout.WorkspaceSwitcher(layout.WorkspaceSwitcherProps{SearchFrom: -1}, many)), `data-kit-ws-search`)
}

func TestWorkspaceSwitcherPost(t *testing.T) {
	h := render(t, layout.WorkspaceSwitcher(layout.WorkspaceSwitcherProps{Action: "/switch", Fields: templ.Raw(`<input type="hidden" name="csrf" value="t">`)}, workspaces))
	assert.Contains(t, h, `method="post"`)
	assert.Contains(t, h, `action="/switch"`)
	assert.Contains(t, h, `name="csrf" value="t"`)
	assert.Contains(t, h, `<button type="submit" name="workspace" value="side"`)
	assert.NotContains(t, h, `href="/w/side"`)
}

func TestWorkspaceSwitcherNavbarAndAttributes(t *testing.T) {
	h := render(t, layout.WorkspaceSwitcher(layout.WorkspaceSwitcherProps{Navbar: true, End: true, ID: "ws", Class: "me-2",
		Attributes: templ.Attributes{"data-x": "1"}, CreateHref: "#", CreateAttributes: templ.Attributes{"data-bs-toggle": "modal"}}, workspaces))
	assert.Contains(t, h, `nav-item`)
	assert.Contains(t, h, `me-2`)
	assert.Contains(t, h, `id="ws"`)
	assert.Contains(t, h, `data-x="1"`)
	assert.Contains(t, h, `dropdown-menu-end`)
	assert.Contains(t, h, `data-bs-toggle="modal"`)
	assert.Contains(t, h, `nav-link`)
}

func TestWorkspaceSwitcherGerman(t *testing.T) {
	de := kit.WithMessages(t.Context(), kit.German)
	h := renderIn(t, de, layout.WorkspaceSwitcher(layout.WorkspaceSwitcherProps{SearchFrom: 1, CreateHref: "/n"}, workspaces))
	g := kit.German.Layout
	for _, want := range []string{g.SwitchWorkspace, g.CreateWorkspace, g.SearchWorkspaces, g.NoWorkspaces} {
		assert.Contains(t, h, want)
	}
	assert.NotContains(t, h, kit.English.Layout.CreateWorkspace)
}

func renderIn(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, c.Render(ctx, &b))
	return b.String()
}
