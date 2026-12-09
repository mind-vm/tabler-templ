package apikeys_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/apikeys"
	"github.com/mind-vm/tabler-templ/form"
	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

func render(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, c.Render(ctx, &b))
	return b.String()
}

var now = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

func at(d time.Duration) *time.Time { t := now.Add(d); return &t }

var keys = []apikeys.Key{
	{ID: "k1", Name: "Production", Prefix: "sk_live", Last4: "a1b2", Scopes: []string{"read", "write"}, CreatedAt: now.Add(-40 * 24 * time.Hour), LastUsedAt: at(-3 * time.Hour)},
	{ID: "k2", Name: "CI", Prefix: "sk_test", Last4: "c3d4", Scopes: []string{"read"}, CreatedAt: now.Add(-24 * time.Hour), ExpiresAt: at(-time.Hour)},
	{ID: "k3", Name: "Soon", Last4: "e5f6", CreatedAt: now.Add(-24 * time.Hour), ExpiresAt: at(3 * 24 * time.Hour)},
}

func list(p apikeys.ListProps) apikeys.ListProps { p.Now = now; return p }

func TestListShowsMaskedKeysOnly(t *testing.T) {
	h := render(t, t.Context(), apikeys.List(list(apikeys.ListProps{ScopeLabels: map[string]string{"read": "Read"}}), keys))
	assert.Contains(t, h, `sk_live_…a1b2`)
	assert.Contains(t, h, `sk_test_…c3d4`)
	assert.Contains(t, h, `>…e5f6<`, "without a prefix only the end shows")
	assert.Contains(t, h, `Production`)
	assert.Contains(t, h, `Read</span>`, "a labelled scope")
	assert.Contains(t, h, `write</span>`, "an unlabelled scope shows as it is")
	assert.Contains(t, h, `role="list"`)
	assert.NotContains(t, h, `sk_live_a1b2`, "the full key never appears")
	assert.NotContains(t, h, `<input`, "no field holds a key")
}

func TestListTimesEnglish(t *testing.T) {
	h := render(t, t.Context(), apikeys.List(list(apikeys.ListProps{}), keys))
	m := kit.English.APIKeys
	assert.Contains(t, h, fmt.Sprintf(m.Ago, fmt.Sprintf(kit.English.Hours, 3)))
	assert.Contains(t, h, m.NeverUsed)
	assert.Contains(t, h, m.NoExpiry)
	assert.Contains(t, h, m.Expired+`</span>`)
	assert.Contains(t, h, fmt.Sprintf(m.In, fmt.Sprintf(kit.English.Days, 3)))
	assert.Contains(t, h, `class="text-orange"`, "a key about to expire is marked")
}

func TestListTimesGerman(t *testing.T) {
	de := kit.WithMessages(locale.With(t.Context(), locale.German), kit.German)
	h := render(t, de, apikeys.List(list(apikeys.ListProps{}), keys))
	g := kit.German.APIKeys
	assert.Contains(t, h, g.NeverUsed)
	assert.Contains(t, h, g.NoExpiry)
	assert.Contains(t, h, g.Expired)
	assert.Contains(t, h, fmt.Sprintf(g.Ago, fmt.Sprintf(kit.German.Hours, 3)))
	assert.NotContains(t, h, kit.English.APIKeys.NeverUsed)
}

func TestListEmpty(t *testing.T) {
	h := render(t, t.Context(), apikeys.List(apikeys.ListProps{}, nil))
	assert.Contains(t, h, `No API keys yet`)
	assert.Contains(t, h, `data-bs-target="#apikey-create"`, "the empty state offers to create a key")
	assert.NotContains(t, h, `role="list"`)
	h = render(t, t.Context(), apikeys.List(apikeys.ListProps{NoCreate: true}, nil))
	assert.NotContains(t, h, `apikey-create`)
}

func TestRevokeNeedsConfirmation(t *testing.T) {
	url := func(k apikeys.Key) string { return "/keys/" + k.ID + "/revoke" }
	h := render(t, t.Context(), apikeys.List(list(apikeys.ListProps{RevokeURL: url,
		RevokeAttributes: func(k apikeys.Key) templ.Attributes { return templ.Attributes{"hx-post": url(k)} },
		Fields:           templ.Raw(`<input type="hidden" name="csrf" value="tok">`)}), keys))
	// The row's button only opens the dialog; the POST is in the dialog's form.
	assert.Contains(t, h, `data-bs-target="#apikey-revoke-k1"`)
	assert.Contains(t, h, `aria-label="Revoke key Production"`)
	assert.Contains(t, h, `id="apikey-revoke-k1"`)
	assert.Contains(t, h, `<form class="modal-content"`)
	assert.Contains(t, h, `action="/keys/k1/revoke"`)
	assert.Contains(t, h, `hx-post="/keys/k1/revoke"`)
	assert.Contains(t, h, `method="post"`)
	assert.Contains(t, h, `name="csrf" value="tok"`)
	assert.Contains(t, h, `type="submit" class="btn btn-danger"`)
	assert.Equal(t, 3, strings.Count(h, `<form class="modal-content"`), "one dialog per key")

	h = render(t, t.Context(), apikeys.List(list(apikeys.ListProps{}), keys))
	assert.NotContains(t, h, `data-bs-target="#apikey-revoke`, "without RevokeURL there is no revoke button")
}

func TestCreateDialog(t *testing.T) {
	h := render(t, t.Context(), apikeys.CreateDialog(apikeys.CreateProps{Action: "/keys", FormAttributes: templ.Attributes{"hx-post": "/keys"},
		Scopes: []apikeys.Scope{{Value: "read", Label: "Read", Description: "List things", Checked: true}, {Value: "write", Label: "Write"}}}))
	assert.Contains(t, h, `id="apikey-create"`)
	assert.Contains(t, h, `action="/keys"`)
	assert.Contains(t, h, `hx-post="/keys"`)
	assert.Contains(t, h, `name="name"`)
	assert.Contains(t, h, `value="read" checked`)
	assert.Contains(t, h, `value="write"`)
	assert.NotContains(t, h, `value="write" checked`)
	assert.Equal(t, 2, strings.Count(h, `name="scopes"`))
	assert.Contains(t, h, `name="expires"`)
	assert.Contains(t, h, `<option value="never" selected>`)
	assert.Contains(t, h, `<option value="90d">`)

	h = render(t, t.Context(), apikeys.CreateDialog(apikeys.CreateProps{Action: "/keys", Name: "x", Error: "Name is taken", Expires: apikeys.Expires30,
		Expiries: []form.Option{{Value: apikeys.Expires30, Label: "30"}}}))
	assert.Contains(t, h, `Name is taken`)
	assert.Contains(t, h, `<option value="30d" selected>30</option>`)
	assert.NotContains(t, h, `value="90d"`)
}

func TestCreatedShowsTheKeyOnceWithCopy(t *testing.T) {
	h := render(t, t.Context(), apikeys.Created(apikeys.CreatedProps{Name: "Production", Secret: "sk_live_SECRET123", DoneHref: "/keys"}))
	assert.Contains(t, h, `value="sk_live_SECRET123"`)
	assert.Contains(t, h, `readonly`)
	assert.Contains(t, h, `data-bs-toggle="clipboard"`)
	assert.Contains(t, h, `data-bs-target="#apikey-created-secret"`)
	assert.Contains(t, h, `role="alert"`)
	assert.Contains(t, h, `Production`)
	assert.Contains(t, h, `href="/keys"`)

	de := kit.WithMessages(t.Context(), kit.German)
	h = render(t, de, apikeys.Created(apikeys.CreatedProps{Secret: "k"}))
	assert.Contains(t, h, kit.German.APIKeys.CreatedWarning)
}

func TestMasked(t *testing.T) {
	assert.Equal(t, "sk_live_…a1b2", apikeys.Key{Prefix: "sk_live", Last4: "a1b2"}.Masked())
	assert.Equal(t, "…a1b2", apikeys.Key{Last4: "a1b2"}.Masked())
}

func TestAttributes(t *testing.T) {
	h := render(t, t.Context(), apikeys.List(list(apikeys.ListProps{ID: "mine", Class: "x", Attributes: templ.Attributes{"data-k": "v"}}), keys))
	assert.Contains(t, h, `id="mine"`)
	assert.Contains(t, h, `data-k="v"`)
	h = render(t, t.Context(), apikeys.Created(apikeys.CreatedProps{Secret: "k", Attributes: templ.Attributes{"data-k": "v"}}))
	assert.Contains(t, h, `data-k="v"`)
}

// An app without permissions (no Scopes on any key) gets no empty "Permissions" column; as soon as one key
// has scopes, every row has the column, so the rows stay aligned.
func TestScopesColumnOnlyWhenAKeyHasScopes(t *testing.T) {
	ohne := []apikeys.Key{{ID: "a", Name: "A", CreatedAt: now}, {ID: "b", Name: "B", CreatedAt: now}}
	h := render(t, t.Context(), apikeys.List(list(apikeys.ListProps{}), ohne))
	assert.Equal(t, 0, strings.Count(h, `data-apikey-scopes`), "no key has scopes: no column")
	assert.Equal(t, 2, strings.Count(h, `data-apikey=`), "the keys are still listed")

	h = render(t, t.Context(), apikeys.List(list(apikeys.ListProps{}), keys))
	assert.Equal(t, len(keys), strings.Count(h, `data-apikey-scopes`), "one key has scopes: every row has the column, also k3 without")
}
