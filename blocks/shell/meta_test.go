package shell_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/meta"
)

func renderShell(t *testing.T, ctx context.Context) string {
	t.Helper()
	var b bytes.Buffer
	ctx = templ.WithChildren(ctx, templ.Raw("<p>x</p>"))
	require.NoError(t, shell.Page(props()).Render(ctx, &b))
	return b.String()
}

// The rule: a meta title replaces the shell's Title (one <title>); without one the shell's stays.
func TestShellMetaTitleRule(t *testing.T) {
	h := renderShell(t, context.Background())
	assert.Equal(t, 1, strings.Count(h, "<title>"))
	assert.Contains(t, h, "<title>Kunden · Acme</title>")

	d := meta.With(context.Background(), meta.Page{Description: "Beschreibung"})
	h = renderShell(t, d)
	assert.Contains(t, h, "<title>Kunden · Acme</title>", "meta without a title leaves the shell's title")
	assert.Contains(t, h, `name="description" content="Beschreibung"`)

	h = renderShell(t, meta.With(d, meta.Page{Title: "Seite", TitleTemplate: "%s | Acme"}))
	assert.Equal(t, 1, strings.Count(h, "<title>"))
	assert.Contains(t, h, "<title>Seite | Acme</title>")
}
