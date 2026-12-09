package apikeys

import (
	"context"
	"fmt"
	"time"

	"github.com/mind-vm/tabler-templ/form"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

// Key is what the list shows of an API key. The kit never sees the full key: your server shows it once,
// at creation, through Created, and keeps only a hash, the prefix and the last four characters.
type Key struct {
	ID     string // names the revoke dialog and is posted when revoking
	Name   string
	Prefix string // the visible start, e.g. "sk_live"
	Last4  string // the last four characters
	// Scopes are the permissions the key has, shown as badges (ListProps.ScopeLabels can name them).
	Scopes     []string
	CreatedAt  time.Time
	LastUsedAt *time.Time // nil: never used
	ExpiresAt  *time.Time // nil: does not expire
}

// Masked is the key as the list shows it, e.g. "sk_live_…a1b2".
func (k Key) Masked() string {
	if k.Prefix == "" {
		return "…" + k.Last4
	}
	return k.Prefix + "_…" + k.Last4
}

// Expired reports whether the key has expired at now.
func (k Key) Expired(now time.Time) bool { return k.ExpiresAt != nil && !k.ExpiresAt.After(now) }

// RevokeID is the id of the key's revoke dialog.
func RevokeID(k Key) string { return "apikey-revoke-" + k.ID }

// CreateID is the id of the create dialog (CreateDialog) the list's button opens.
const CreateID = "apikey-create"

// The values of the expiry field of CreateDialog; map them to a time on the server.
const (
	ExpiresNever = "never"
	Expires30    = "30d"
	Expires90    = "90d"
	Expires365   = "365d"
)

// Field names of the create form.
const (
	FieldName    = "name"
	FieldScopes  = "scopes" // one value per ticked scope
	FieldExpires = "expires"
)

// span is a duration in the largest whole unit, with the kit's texts: minutes below an hour, hours
// below two days, else days. Days take the German dative that "vor" needs.
func span(m kit.Messages, d time.Duration) string {
	switch {
	case d < time.Hour:
		return fmt.Sprintf(m.Minutes, max(1, int(d.Minutes())))
	case d < 48*time.Hour:
		return fmt.Sprintf(m.Hours, int(d.Hours()))
	}
	days := int(d.Hours() / 24)
	if m.DaysSince != "" {
		return fmt.Sprintf(m.DaysSince, days)
	}
	return fmt.Sprintf(m.Days, days)
}

// ago is "5 min ago" at now.
func ago(ctx context.Context, t, now time.Time) string {
	m := kit.T(ctx)
	return fmt.Sprintf(m.APIKeys.Ago, span(m, max(0, now.Sub(t))))
}

// until is "in 3 days" for a key that expires within a week, else the date.
func until(ctx context.Context, t, now time.Time) (text string, soon bool) {
	m := kit.T(ctx)
	if d := t.Sub(now); d < 7*24*time.Hour {
		return fmt.Sprintf(m.APIKeys.In, span(m, d)), true
	}
	return locale.From(ctx).Date(t), false
}

func now(p ListProps) time.Time {
	if p.Now.IsZero() {
		return time.Now()
	}
	return p.Now
}

func scopeLabel(p ListProps, s string) string {
	if l, ok := p.ScopeLabels[s]; ok {
		return l
	}
	return s
}

func expiries(ctx context.Context, p CreateProps) []form.Option {
	if len(p.Expiries) > 0 {
		return p.Expiries
	}
	m := kit.T(ctx).APIKeys
	return []form.Option{{Value: ExpiresNever, Label: m.ExpiresNever}, {Value: Expires30, Label: m.Expires30},
		{Value: Expires90, Label: m.Expires90}, {Value: Expires365, Label: m.Expires365}}
}

// withDefault is s, or def when s is empty (for ids and values, not for texts).
func withDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// hasScopes reports whether any key has scopes. Without, the list leaves out the permissions column: an
// app that has no permissions would show an empty one on every row.
func hasScopes(keys []Key) bool {
	for _, k := range keys {
		if len(k.Scopes) > 0 {
			return true
		}
	}
	return false
}
