// Package accounts is who may use Kontor: sign-in with password, server-side sessions in a cookie, and the
// link from a sign-in account to the staff account (name and role) of the app. Passwords, hashing, sessions
// and the brake on wrong guesses are authit's (github.com/mind-vm/authit, SQLite store, SP-18); this package
// wires it and keeps the rest of the app from knowing it. The staff table is the app's own: authit knows
// e-mail and password, the app's users row knows name and role and points to authit's id (auth_user_id).
//
// Sessions are opaque: the cookie holds a random token, the session lives in the database, so signing out
// ends it at once and a copied cookie is worth nothing afterwards. No key signs anything, so there is no
// secret to configure; authit wants a signer all the same and gets a throwaway one per start.
//
// authit keeps its tables (auth_*) in the same SQLite file as the app's, with its own migration history.
package accounts

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/mind-vm/authit/audit"
	"github.com/mind-vm/authit/authithttp"
	authitjwt "github.com/mind-vm/authit/jwt"
	"github.com/mind-vm/authit/ratelimit"
	"github.com/mind-vm/authit/sqlitestore"
	authitstore "github.com/mind-vm/authit/store"
	"github.com/mind-vm/authit/user"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store"
)

// SessionTTL is how long a session lives (and its cookie); it does not slide.
const SessionTTL = 7 * 24 * time.Hour

// CookieName is the session cookie (HttpOnly, SameSite=Lax, Secure on HTTPS requests).
const CookieName = "kontor_session"

// Why a sign-in failed. The page shows one message for ErrInvalid whatever was wrong, so nobody can find out
// which addresses have an account.
var (
	ErrInvalid = errors.New("accounts: wrong e-mail address or password")
	ErrLocked  = errors.New("accounts: too many attempts")
)

// Service signs people in and out and finds who a request belongs to.
type Service struct {
	store  *store.Store
	auth   *sqlitestore.Store
	users  *user.Service
	cookie authithttp.SessionCookieOptions
	log    *slog.Logger
	now    func() time.Time
}

// Options tune the service; the zero value is what the app uses.
type Options struct {
	Log *slog.Logger
	// Now is the app's clock (the -today flag); it stamps new accounts, never a session's expiry (authit
	// uses the real clock for that).
	Now func() time.Time
	// Attempts and Every set the brake on sign-in attempts per address and e-mail: that many in a row, then
	// one per Every. Zero means 10 and 6 seconds; a negative Attempts turns the brake off (tests).
	Attempts int
	Every    time.Duration
}

// New builds the service on the app's database: it creates authit's tables (idempotent) beside the app's.
func New(ctx context.Context, s *store.Store, o Options) (*Service, error) {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if err := sqlitestore.Migrate(ctx, s.DB); err != nil {
		return nil, fmt.Errorf("accounts: migrate authit: %w", err)
	}
	auth := sqlitestore.New(s.DB)
	signer, err := authitjwt.NewHMACSigner([]byte(rand.Text()+rand.Text()), authitjwt.Defaults{Issuer: "kontor"})
	if err != nil {
		return nil, fmt.Errorf("accounts: %w", err)
	}
	var brake ratelimit.Limiter
	if o.Attempts >= 0 {
		attempts, every := o.Attempts, o.Every
		if attempts == 0 {
			attempts = 10
		}
		if every == 0 {
			every = 6 * time.Second
		}
		brake = ratelimit.NewMemory(ratelimit.MemoryConfig{Burst: attempts, Interval: every})
	}
	users, err := user.NewService(user.Stores{
		Users: auth, RefreshTokens: auth, PasswordResets: auth, EmailVerifications: auth,
		TOTP: auth, PendingTwoFactor: auth, Lockouts: auth, Tx: auth,
	}, signer, nil, user.Config{
		SessionMode:          user.SessionModeOpaque,
		RefreshTokenTTL:      SessionTTL,
		SessionSlidingWindow: -1,
		// Nobody can verify an address here (no mail), and the demo accounts are made by the app.
		EmailVerification: user.EmailVerificationOptional,
		RateLimiter:       brake,
		AuditLogger:       audit.SlogLogger{Logger: o.Log},
	})
	if err != nil {
		return nil, fmt.Errorf("accounts: %w", err)
	}
	return &Service{
		store: s, auth: auth, users: users, log: o.Log, now: o.Now,
		// AllowHTTP: Secure is set on HTTPS requests only, so http://localhost and http://dolphin work in
		// development. A TLS proxy in front would also set TrustForwardedProto.
		cookie: authithttp.SessionCookieOptions{Name: CookieName, MaxAge: SessionTTL, AllowHTTP: true},
	}, nil
}

// SignIn checks e-mail and password and starts a session; the token goes to SetCookie. The error is ErrInvalid
// (wrong e-mail or password, an account without staff record, or a second factor this app does not offer),
// ErrLocked (too many attempts) or a real failure.
func (s *Service) SignIn(ctx context.Context, email, password string, r *http.Request) (token string, u shop.User, err error) {
	res, err := s.users.Authenticate(ctx, email, password, r.UserAgent(), clientIP(r))
	switch {
	case errors.Is(err, user.ErrInvalidCredentials):
		return "", shop.User{}, ErrInvalid
	case errors.Is(err, user.ErrAccountLocked), errors.Is(err, ratelimit.ErrRateLimited):
		return "", shop.User{}, ErrLocked
	case err != nil:
		return "", shop.User{}, fmt.Errorf("accounts: sign in: %w", err)
	case res.Tokens == nil: // asks for a second factor, which Kontor has no page for
		return "", shop.User{}, ErrInvalid
	}
	token = res.Tokens.AccessToken
	u, err = s.store.UserByAuthID(ctx, res.User.ID)
	if err != nil {
		// A sign-in account without a staff record has no role, so no access: end the session just started.
		if lerr := s.users.Logout(ctx, token); lerr != nil {
			s.log.Error("end session without staff account", "err", lerr)
		}
		if errors.Is(err, shop.ErrNotFound) {
			return "", shop.User{}, ErrInvalid
		}
		return "", shop.User{}, err
	}
	return token, u, nil
}

// SetCookie writes the session cookie of a successful SignIn.
func (s *Service) SetCookie(w http.ResponseWriter, r *http.Request, token string) error {
	return authithttp.SetSessionCookie(w, r, token, s.cookie)
}

// SignOut ends the request's session on the server (the cookie is worthless from now on) and clears the
// cookie. A request without a session is no error.
func (s *Service) SignOut(w http.ResponseWriter, r *http.Request) error {
	if token, ok := authithttp.SessionCookie(r, s.cookie); ok {
		if err := s.users.Logout(r.Context(), token); err != nil {
			return fmt.Errorf("accounts: sign out: %w", err)
		}
	}
	return authithttp.ClearSessionCookie(w, r, s.cookie)
}

// Lookup finds who the request's session cookie belongs to. ok is false for no cookie, an unknown, ended or
// expired session and an account without staff record. err is only a failure to check (the database).
func (s *Service) Lookup(r *http.Request) (u shop.User, ok bool, err error) {
	token, has := authithttp.SessionCookie(r, s.cookie)
	if !has {
		return shop.User{}, false, nil
	}
	claims, err := s.users.ValidateSession(r.Context(), token)
	if errors.Is(err, user.ErrInvalidToken) {
		return shop.User{}, false, nil
	}
	if err != nil {
		return shop.User{}, false, fmt.Errorf("accounts: check session: %w", err)
	}
	u, err = s.store.UserByAuthID(r.Context(), claims.Subject)
	if errors.Is(err, shop.ErrNotFound) {
		return shop.User{}, false, nil
	}
	if err != nil {
		return shop.User{}, false, err
	}
	return u, true, nil
}

// Create adds a staff account that can sign in: the app's row (name, role) and the sign-in account (e-mail,
// password), bound together. The password must meet authit's policy (12 characters at least).
func (s *Service) Create(ctx context.Context, name, email string, role shop.Role, password string) (shop.User, error) {
	if !role.Valid() {
		return shop.User{}, fmt.Errorf("accounts: unknown role %q", role)
	}
	email = authitstore.NormalizeEmail(email)
	a, err := s.users.Register(ctx, email, password)
	if err != nil {
		return shop.User{}, fmt.Errorf("accounts: %w", err)
	}
	u, err := s.store.CreateUser(ctx, strings.TrimSpace(name), email, role, s.now())
	if err != nil {
		return shop.User{}, err
	}
	if err := s.store.BindAuthUser(ctx, u.ID, a.ID); err != nil {
		return shop.User{}, err
	}
	return u, nil
}

// BindDemoUsers gives the seed's demo accounts (store.DemoUsers, password store.DemoPassword) their sign-in
// accounts. The seed writes the staff rows only (the store does not know authit), so this runs after it, at
// every start: it does nothing for accounts that are bound already, and it touches no other account.
func (s *Service) BindDemoUsers(ctx context.Context) error {
	unbound, err := s.store.UnboundUsers(ctx)
	if err != nil {
		return err
	}
	demo := map[string]bool{}
	for _, d := range store.DemoUsers {
		demo[d.Email] = true
	}
	for _, u := range unbound {
		if !demo[u.Email] {
			continue
		}
		a, err := s.users.Register(ctx, u.Email, store.DemoPassword)
		if errors.Is(err, user.ErrEmailTaken) { // a sign-in account without its link: pick it up
			var found *authitstore.User
			if found, err = s.auth.GetUserByEmail(ctx, u.Email); err == nil {
				a = *found
			}
		}
		if err != nil {
			return fmt.Errorf("accounts: demo account %s: %w", u.Email, err)
		}
		if err := s.store.BindAuthUser(ctx, u.ID, a.ID); err != nil {
			return err
		}
	}
	return nil
}

// clientIP is the address of the connection without its port; authit uses it for the brake and the session list.
func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

type ctxKey struct{}

// With returns ctx carrying the signed-in user; the auth layer of the app does this for every protected request.
func With(ctx context.Context, u shop.User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

// From returns the signed-in user of a request's context. ok is false only outside the auth layer (the sign-in
// page, the static files); every page behind it has one.
func From(ctx context.Context) (shop.User, bool) {
	u, ok := ctx.Value(ctxKey{}).(shop.User)
	return u, ok
}
