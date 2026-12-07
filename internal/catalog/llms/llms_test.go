package main

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const root = "../../.."

// llms.txt is generated in part: a new or renamed package or exported component must show up in it.
func TestLLMsUpToDate(t *testing.T) {
	want, err := Update(root)
	require.NoError(t, err)
	have, err := os.ReadFile(root + "/llms.txt")
	require.NoError(t, err)
	assert.Equal(t, string(want), string(have), "llms.txt is stale: run go run ./internal/catalog/llms")
}

// The generated section lists real packages with their templ components, and is stable between runs.
func TestGeneratedListsComponents(t *testing.T) {
	a, err := Generated(root)
	require.NoError(t, err)
	b, err := Generated(root)
	require.NoError(t, err)
	assert.Equal(t, a, b, "output must be deterministic")

	// button.Button is a templ component, kit.Classes a plain function, blocks/shell a block.
	assert.Contains(t, a, "[`button`](button)")
	assert.Contains(t, a, "[`blocks/shell`](blocks/shell)")
	var button, kit string
	for _, l := range strings.Split(a, "\n") {
		switch {
		case strings.HasPrefix(l, "- [`button`]"):
			button = l
		case strings.HasPrefix(l, "- [`kit`]"):
			kit = l
		}
	}
	assert.Regexp(t, `templ: .*\bButton\b`, button)
	assert.NotContains(t, kit, "templ:", "kit has no templ components; its helpers are plain functions")
	assert.Regexp(t, `Go: .*\bClasses\b`, kit)
}

func TestMissingMarkersFail(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(dir+"/llms.txt", []byte("no markers here"), 0o644))
	_, err := Update(dir)
	assert.Error(t, err)
}
