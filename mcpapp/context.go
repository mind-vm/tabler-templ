package mcpapp

import (
	"context"

	"github.com/mind-vm/tabler-templ/locale"
)

// MetaHost is the key under which the bridge sends the host's context in the _meta of every tools/call:
// an object {locale, theme, timeZone} taken from the host context of the handshake (and its changes).
// The model's own calls carry none of it.
const MetaHost = "io.github.mind-vm/tabler-templ/host"

// Host is what the host told the view about itself, as the bridge passes it to the server.
type Host struct {
	Locale   string // BCP 47, e.g. "de-DE"
	Theme    string // "light" or "dark"
	TimeZone string // IANA, e.g. "Europe/Berlin"
}

// HostFrom reads the Host from the _meta of a tools/call (params._meta; the SDK's Params.Meta). Missing
// or malformed parts are empty.
func HostFrom(meta map[string]any) Host {
	m, _ := meta[MetaHost].(map[string]any)
	s := func(k string) string { v, _ := m[k].(string); return v }
	h := Host{Locale: s("locale"), Theme: s("theme"), TimeZone: s("timeZone")}
	if h.Theme != "light" && h.Theme != "dark" {
		h.Theme = ""
	}
	return h
}

type hostKey struct{}

// Context returns ctx for rendering the result of a tools/call in the host's language: the host's locale
// (from the _meta, see MetaHost) is matched with locales by locale.Match and set with locale.With, so
// every component and fragment follows it, and the host's theme and time zone are kept for HostOf. The
// first of locales is the fallback, for a call without host locale (the model's own) or one that none of
// them fits; without locales these are English, then German.
//
//	ctx = mcpapp.Context(ctx, req.Params.Meta, locale.German, locale.English)
func Context(ctx context.Context, meta map[string]any, locales ...locale.Locale) context.Context {
	if len(locales) == 0 {
		locales = []locale.Locale{locale.English, locale.German}
	}
	h := HostFrom(meta)
	l := locales[0]
	if h.Locale != "" {
		l = locale.Match(h.Locale, locales...)
	}
	return context.WithValue(locale.With(ctx, l), hostKey{}, h)
}

// HostOf returns the Host that Context stored; the zero value without one.
func HostOf(ctx context.Context) Host {
	h, _ := ctx.Value(hostKey{}).(Host)
	return h
}

// Dark reports whether the host shows the view in its dark theme (a fragment may pick a chart's colors
// by it; Tabler's own components follow data-bs-theme on their own).
func Dark(ctx context.Context) bool { return HostOf(ctx).Theme == "dark" }
