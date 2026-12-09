package accounts

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store"
)

func newService(t *testing.T, o Options) (*Service, *store.Store) {
	t.Helper()
	s, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "k.db"))
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })
	o.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	svc, err := New(context.Background(), s, o)
	require.NoError(t, err)
	return svc, s
}

func req() *http.Request { return httptest.NewRequest("POST", "/signin", nil) }

// The seed writes staff rows without sign-in accounts; binding gives each demo account its own, once. Run again
// it changes nothing, and it never gives a password to an account that is not a demo account.
func TestBindDemoUsers(t *testing.T) {
	ctx := context.Background()
	svc, s := newService(t, Options{})
	require.NoError(t, s.Seed(ctx, time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)))
	other, err := s.CreateUser(ctx, "Pat Other", "pat@example.test", shop.RoleStaff, time.Now())
	require.NoError(t, err)

	unbound, err := s.UnboundUsers(ctx)
	require.NoError(t, err)
	require.Len(t, unbound, len(store.DemoUsers)+1, "the seed leaves its accounts unbound for A-2")

	require.NoError(t, svc.BindDemoUsers(ctx))
	ids := map[string]bool{}
	for _, d := range store.DemoUsers {
		_, u, err := svc.SignIn(ctx, d.Email, store.DemoPassword, req())
		require.NoError(t, err, d.Email)
		assert.Equal(t, d.Role, u.Role)
		got, err := s.UserByEmail(ctx, d.Email)
		require.NoError(t, err)
		assert.Equal(t, got.ID, u.ID)
		ids[d.Email] = true
	}
	_, _, err = svc.SignIn(ctx, other.Email, store.DemoPassword, req())
	assert.ErrorIs(t, err, ErrInvalid, "an account that is not a demo account got no password")
	left, err := s.UnboundUsers(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{other.Email}, []string{left[0].Email}, "only that one is left")
	assert.Len(t, left, 1)

	require.NoError(t, svc.BindDemoUsers(ctx), "idempotent")
	_, _, err = svc.SignIn(ctx, store.DemoUsers[0].Email, store.DemoPassword, req())
	assert.NoError(t, err)
}

// A sign-in account without staff record (name, role) has no place in the app: signing in is refused like a
// wrong password, and no session stays behind.
func TestSignInNeedsAStaffRecord(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t, Options{})
	_, err := svc.users.Register(ctx, "ghost@example.test", "a long enough password")
	require.NoError(t, err)
	token, _, err := svc.SignIn(ctx, "ghost@example.test", "a long enough password", req())
	assert.ErrorIs(t, err, ErrInvalid)
	assert.Empty(t, token)

	// What was issued in between is ended again: no session for that account stays valid.
	acc, err := svc.auth.GetUserByEmail(ctx, "ghost@example.test")
	require.NoError(t, err)
	list, err := svc.users.ListSessions(ctx, acc.ID, "")
	require.NoError(t, err)
	assert.Empty(t, list, "the session started for the check was ended")
}

// Create makes both halves and ties them; a second account with the same address is refused and leaves no
// staff row behind; a password under authit's policy is refused.
func TestCreate(t *testing.T) {
	ctx := context.Background()
	svc, s := newService(t, Options{})
	u, err := svc.Create(ctx, "  Sam Clerk ", "Sam@Example.test", shop.RoleStaff, "correct horse battery")
	require.NoError(t, err)
	assert.Equal(t, "Sam Clerk", u.Name)
	_, got, err := svc.SignIn(ctx, "sam@example.test", "correct horse battery", req())
	require.NoError(t, err)
	assert.Equal(t, u.ID, got.ID)
	acc, err := svc.auth.GetUserByEmail(ctx, "sam@example.test")
	require.NoError(t, err)
	list, err := svc.users.ListSessions(ctx, acc.ID, "")
	require.NoError(t, err)
	assert.Len(t, list, 1, "a sign-in starts a session (and ListSessions is a fair probe for the test above)")

	_, err = svc.Create(ctx, "Sam Again", "sam@example.test", shop.RoleAdmin, "correct horse battery")
	assert.Error(t, err)
	_, err = svc.Create(ctx, "Short", "short@example.test", shop.RoleStaff, "short")
	assert.Error(t, err, "authit's policy wants a long password")
	_, err = s.UserByEmail(ctx, "short@example.test")
	assert.ErrorIs(t, err, shop.ErrNotFound, "a refused account leaves no staff row")
	_, err = svc.Create(ctx, "Role", "role@example.test", shop.Role("root"), "correct horse battery")
	assert.Error(t, err)
}

// Guessing is slowed down: after the allowed attempts in a row even the right password is refused for a
// while, so a script cannot try passwords at the speed of the server.
func TestBrakeOnAttempts(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t, Options{Attempts: 3, Every: time.Hour})
	_, err := svc.Create(ctx, "Sam Clerk", "sam@example.test", shop.RoleStaff, "correct horse battery")
	require.NoError(t, err)
	for range 3 {
		_, _, err = svc.SignIn(ctx, "sam@example.test", "wrong wrong wrong", req())
		require.ErrorIs(t, err, ErrInvalid)
	}
	_, _, err = svc.SignIn(ctx, "sam@example.test", "correct horse battery", req())
	assert.ErrorIs(t, err, ErrLocked)
}
