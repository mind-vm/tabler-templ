package chat_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/chat"
	"github.com/mind-vm/tabler-templ/locale"
)

func render(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, c.Render(templ.InitializeContext(templ.WithChildren(ctx, templ.Raw("<p>child</p>"))), &b))
	return b.String()
}

func TestScrollAnchorWrapsTheChildrenAndHoldsAHiddenLabelledButton(t *testing.T) {
	h := render(t, t.Context(), chat.ScrollAnchor(chat.ScrollAnchorProps{}))
	assert.Contains(t, h, `<div class="kit-scroll-anchor" data-kit-scroll-anchor><p>child</p><div class="kit-scroll-anchor-end">`)
	assert.Contains(t, h, `<button type="button" class="btn btn-sm btn-primary kit-scroll-anchor-button" hidden>`)
	assert.Contains(t, h, `<span>Scroll to latest</span>`)
	assert.Contains(t, h, `<span class="kit-scroll-anchor-dot" aria-hidden="true" hidden></span>`)
	open := h[:strings.Index(h, "<p>child")] // the script mentions the attributes too
	for _, not := range []string{"data-window", "data-inset", "data-keep"} {
		assert.NotContains(t, open, not)
	}
}

func TestScrollAnchorOptionsClassAndAttributes(t *testing.T) {
	h := render(t, t.Context(), chat.ScrollAnchor(chat.ScrollAnchorProps{
		Window: true, Inset: "#composer", KeepPosition: true, Class: "my-anchor",
		Attributes: templ.Attributes{"id": "log", "data-x": "1"},
	}))
	assert.Contains(t, h, `class="kit-scroll-anchor my-anchor"`)
	for _, want := range []string{`data-window`, `data-keep`, `data-inset="#composer"`, `id="log"`, `data-x="1"`} {
		assert.Contains(t, h, want)
	}
}

func TestScrollAnchorTextsFollowTheLanguage(t *testing.T) {
	de := render(t, locale.With(t.Context(), locale.German), chat.ScrollAnchor(chat.ScrollAnchorProps{}))
	assert.Contains(t, de, `<span>Zum Neuesten</span>`)
	assert.NotContains(t, de, "Scroll to latest")
}

func TestScrollAnchorStartsOnceWithoutInlineHandlersUnderANonce(t *testing.T) {
	ctx := templ.WithNonce(t.Context(), "n1")
	h := render(t, ctx, templ.Join(chat.ScrollAnchor(chat.ScrollAnchorProps{}), chat.ScrollAnchor(chat.ScrollAnchorProps{Window: true})))
	assert.Equal(t, 1, strings.Count(h, "<script nonce=\"n1\">"), "one script per page, however many anchors")
	assert.Equal(t, 1, strings.Count(h, "<style"), "one sheet per page")
	assert.Contains(t, h, `k["start:chat-scroll"]`)
	assert.Contains(t, h, "prefers-reduced-motion", "the script honours the reader's motion setting")
	assert.Contains(t, h, "overflow-anchor:none")
	assert.NotContains(t, h, " onclick=")
	assert.NotContains(t, h, ` style="`)
}
