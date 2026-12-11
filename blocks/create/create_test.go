package create_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/create"
)

func footer(t *testing.T, p create.FooterProps) string {
	t.Helper()
	var sb strings.Builder
	require.NoError(t, create.Footer(p).Render(context.Background(), &sb))
	return sb.String()
}

func TestFooterSubmit(t *testing.T) {
	h := footer(t, create.FooterProps{Cancel: "/list", Hint: "hint"})
	assert.Contains(t, h, "btn-primary", "the submit button is there by default")
	assert.Contains(t, h, `href="/list"`)
}

func TestFooterWithoutSubmit(t *testing.T) {
	h := footer(t, create.FooterProps{Cancel: "/list", Hint: "hint", NoSubmit: true})
	assert.NotContains(t, h, "btn-primary")
	assert.NotContains(t, h, "<button")
	assert.Contains(t, h, `href="/list"`, "Cancel remains")
	assert.Contains(t, h, "kit-create-hint", "the hint remains")
}
