package main

import (
	"path/filepath"
	"strings"
	"testing"

	"os"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const root = "../../.."

// The pages are generated: a new or changed component, prop or doc comment must show up in them.
func TestComponentPagesUpToDate(t *testing.T) {
	want, err := Generate(root)
	require.NoError(t, err)
	for name, text := range want {
		have, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		require.NoError(t, err, "%s is missing: run go run ./internal/catalog/componentmd", name)
		assert.Equal(t, strings.TrimRight(text, "\n")+"\n", string(have), "%s is stale: run go run ./internal/catalog/componentmd", name)
	}
	have, _ := filepath.Glob(filepath.Join(root, Dir, "*.md"))
	assert.Len(t, have, len(want), "docs/components has pages of removed packages: run go run ./internal/catalog/componentmd")
}

// A page lists the props of a component with their types, and is deterministic.
func TestPageContent(t *testing.T) {
	a, err := Generate(root)
	require.NoError(t, err)
	b, err := Generate(root)
	require.NoError(t, err)
	assert.Equal(t, a, b)

	page := a[Dir+"/button.md"]
	assert.Contains(t, page, "github.com/mind-vm/tabler-templ/button")
	assert.Regexp(t, `(?m)^### Button$`, page)
	assert.Regexp(t, "\\| `Variant` \\| `Variant` \\|", page, "Props table: field, type")
	assert.Contains(t, page, "VariantPrimary")
	assert.NotContains(t, page, "_templ", "generated internals stay out")
	assert.Contains(t, a[Dir+"/blocks-shell.md"], "# blocks/shell")
	assert.Contains(t, a[Dir+"/index.md"], "(blocks-shell.md)")
}
