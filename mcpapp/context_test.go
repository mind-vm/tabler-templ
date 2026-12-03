package mcpapp

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

func hostMeta(loc, theme, tz string) map[string]any {
	return map[string]any{MetaHost: map[string]any{"locale": loc, "theme": theme, "timeZone": tz}}
}

func TestHostFrom(t *testing.T) {
	assert.Equal(t, Host{Locale: "de-DE", Theme: "dark", TimeZone: "Europe/Berlin"}, HostFrom(hostMeta("de-DE", "dark", "Europe/Berlin")))
	assert.Equal(t, Host{}, HostFrom(nil))
	assert.Equal(t, Host{}, HostFrom(map[string]any{MetaHost: "nope"}))
	assert.Equal(t, Host{Locale: "fr"}, HostFrom(hostMeta("fr", "sepia", "")), "an unknown theme is dropped")
	assert.Equal(t, Host{}, HostFrom(map[string]any{MetaHost: map[string]any{"locale": 7}}))
}

func TestContext(t *testing.T) {
	bg := context.Background()
	tag := func(ctx context.Context) string { return locale.From(ctx).Tag }

	// The host's language is matched with the default locales: exact, by primary language, else the first.
	assert.Equal(t, "de-DE", tag(Context(bg, hostMeta("de-DE", "", ""))))
	assert.Equal(t, "de-DE", tag(Context(bg, hostMeta("de", "", ""))))
	assert.Equal(t, "de-DE", tag(Context(bg, hostMeta("de-AT", "", ""))))
	assert.Equal(t, "en", tag(Context(bg, hostMeta("en-US", "", ""))))
	assert.Equal(t, "en", tag(Context(bg, hostMeta("fr-FR", "", ""))), "no match: the first locale")
	assert.Equal(t, "en", tag(Context(bg, nil)), "the model's call has no host locale")

	// The first of the given locales is the fallback.
	assert.Equal(t, "de-DE", tag(Context(bg, nil, locale.German, locale.English)))
	assert.Equal(t, "de-DE", tag(Context(bg, hostMeta("fr", "", ""), locale.German, locale.English)))
	assert.Equal(t, "en", tag(Context(bg, hostMeta("en-GB", "", ""), locale.German, locale.English)))

	// Components follow: kit.T and the formats.
	ctx := Context(bg, hostMeta("de-DE", "dark", "Europe/Berlin"))
	assert.Equal(t, kit.German.Close, kit.T(ctx).Close)
	assert.Equal(t, "1.234,50 €", locale.From(ctx).Money(1234.5, "EUR"))
	assert.Equal(t, Host{Locale: "de-DE", Theme: "dark", TimeZone: "Europe/Berlin"}, HostOf(ctx))
	assert.True(t, Dark(ctx))
	assert.False(t, Dark(Context(bg, hostMeta("de", "light", ""))))
	assert.False(t, Dark(bg))
	assert.Equal(t, Host{}, HostOf(bg))
}
