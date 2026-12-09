package store

import (
	"context"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
)

var today = time.Date(2026, 11, 15, 14, 30, 0, 0, time.UTC)

// open makes a fresh database file for one test (AD-19: a file in t.TempDir(), not a shared one).
func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "kontor.db"))
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func tables(t *testing.T, s *Store) []string {
	t.Helper()
	rows, err := s.DB.Query(`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	require.NoError(t, err)
	defer rows.Close()
	var names []string
	for rows.Next() {
		var n string
		require.NoError(t, rows.Scan(&n))
		names = append(names, n)
	}
	return names
}

// Migrations apply on an empty file and create the whole schema, including order_events.
func TestMigrateEmptyDatabase(t *testing.T) {
	s := open(t)
	assert.Equal(t, []string{"customers", "order_events", "order_items", "orders", "products", "schema_migrations", "users"}, tables(t, s))
	v, err := Version(context.Background(), s.DB)
	require.NoError(t, err)
	ms, _ := migrations()
	assert.Equal(t, ms[len(ms)-1].Version, v)
}

// Running Migrate again changes nothing and does not run a file twice (CREATE TABLE would fail the second time).
func TestMigrateTwice(t *testing.T) {
	s := open(t)
	before := tables(t, s)
	require.NoError(t, Migrate(context.Background(), s.DB))
	require.NoError(t, Migrate(context.Background(), s.DB))
	assert.Equal(t, before, tables(t, s))
	var n int
	require.NoError(t, s.DB.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n))
	ms, _ := migrations()
	assert.Equal(t, len(ms), n, "one record per file")
}

// Reopening the file keeps its data and does not migrate again.
func TestReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "k.db")
	ctx := context.Background()
	s, err := Open(ctx, path)
	require.NoError(t, err)
	require.NoError(t, s.Seed(ctx, today))
	require.NoError(t, s.Close())
	s, err = Open(ctx, path)
	require.NoError(t, err)
	defer s.Close()
	empty, err := s.Empty(ctx)
	require.NoError(t, err)
	assert.False(t, empty)
}

// The database enforces what the domain says: foreign keys are on, the status is checked.
func TestConstraints(t *testing.T) {
	s := open(t)
	_, err := s.DB.Exec(`INSERT INTO orders (customer_id, status, total_cents, ship_to, placed_at) VALUES (999, 'open', 1, 'x', CURRENT_TIMESTAMP)`)
	assert.Error(t, err, "no such customer: foreign_keys must be on for every connection")

	require.NoError(t, s.Seed(context.Background(), today))
	_, err = s.DB.Exec(`UPDATE orders SET status = 'lost' WHERE id = 1`)
	assert.Error(t, err, "the CHECK constraint lists the six statuses")
	_, err = s.DB.Exec(`INSERT INTO users (name, email, role, created_at) VALUES ('x', 'ada@kontor.test', 'admin', CURRENT_TIMESTAMP)`)
	assert.Error(t, err, "e-mail is unique")
}

// dump is a hash over every row of every table in a fixed order: two seeds are the same when it matches.
func dump(t *testing.T, s *Store) string {
	t.Helper()
	h := sha256.New()
	for _, table := range []string{"users", "customers", "products", "orders", "order_items", "order_events"} {
		rows, err := s.DB.Query(`SELECT * FROM ` + table + ` ORDER BY id`)
		require.NoError(t, err)
		cols, _ := rows.Columns()
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		for rows.Next() {
			require.NoError(t, rows.Scan(ptrs...))
			fmt.Fprintln(h, table, vals)
		}
		require.NoError(t, rows.Err())
		rows.Close()
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func seeded(t *testing.T, d time.Time) *Store {
	s := open(t)
	require.NoError(t, s.Seed(context.Background(), d))
	return s
}

// Same -today, same data, in two separate files: no clock, no map order, no unseeded randomness.
func TestSeedDeterministic(t *testing.T) {
	a, b := seeded(t, today), seeded(t, today)
	assert.Equal(t, dump(t, a), dump(t, b))
	// The time of day of today is ignored: the flag is a date.
	c := seeded(t, today.Add(-14*time.Hour))
	assert.Equal(t, dump(t, a), dump(t, c))
}

// Another day gives another window, otherwise a fixed "today" would be a lie.
func TestSeedFollowsToday(t *testing.T) {
	a, b := seeded(t, today), seeded(t, today.AddDate(0, 0, 1))
	assert.NotEqual(t, dump(t, a), dump(t, b))
	var last string
	require.NoError(t, b.DB.QueryRow(`SELECT MAX(placed_at) FROM orders`).Scan(&last))
	assert.Equal(t, "2026-11-16", last[:10])
}

// The seed covers 120 days up to and including today, never the future, and ties up consistently.
func TestSeedShape(t *testing.T) {
	s := seeded(t, today)
	var first, last string
	var days, orders int
	require.NoError(t, s.DB.QueryRow(`SELECT MIN(placed_at), MAX(placed_at), COUNT(DISTINCT date(placed_at)), COUNT(*) FROM orders`).Scan(&first, &last, &days, &orders))
	assert.Equal(t, "2026-07-19", first[:10], "day 120 counting today as day 1")
	assert.Equal(t, "2026-11-15", last[:10])
	assert.Equal(t, SeedDays, days, "an order on every day")
	assert.Greater(t, orders, 400)

	count := func(query string) int {
		var n int
		require.NoError(t, s.DB.QueryRow(query).Scan(&n))
		return n
	}
	assert.Equal(t, 0, count(`SELECT COUNT(*) FROM order_events WHERE at >= '2026-11-16'`), "no event in the future")
	assert.Equal(t, 0, count(`SELECT COUNT(*) FROM orders o WHERE total_cents != (SELECT SUM(quantity * unit_price_cents) FROM order_items WHERE order_id = o.id)`), "the total is the sum of the lines")
	assert.Equal(t, 0, count(`SELECT COUNT(*) FROM orders o WHERE status != (SELECT to_status FROM order_events WHERE order_id = o.id ORDER BY at DESC, id DESC LIMIT 1)`), "the status is where the history ended")
	assert.Equal(t, 0, count(`SELECT COUNT(*) FROM orders o WHERE (SELECT COUNT(*) FROM order_events WHERE order_id = o.id AND from_status IS NULL) != 1`), "one event placed it")
	assert.Greater(t, count(`SELECT COUNT(*) FROM products WHERE stock < 10`), 0, "some products run low")
	assert.Greater(t, count(`SELECT COUNT(*) FROM customers WHERE created_at > '2026-10-16'`), 0, "some customers are new")

	// every status occurs, so every filter of the later pages has something to show
	n, err := s.Q.CountOrdersByStatus(context.Background())
	require.NoError(t, err)
	got := map[shop.OrderStatus]int64{}
	for _, row := range n {
		got[shop.OrderStatus(row.Status)] = row.N
	}
	for _, st := range shop.Statuses {
		assert.Positive(t, got[st], st)
	}
}

// Every recorded step is a step the state machine allows, so the history shows nothing the app could not do.
func TestSeedEventsFollowTheStateMachine(t *testing.T) {
	s := seeded(t, today)
	rows, err := s.DB.Query(`SELECT from_status, to_status FROM order_events WHERE from_status IS NOT NULL`)
	require.NoError(t, err)
	defer rows.Close()
	steps := 0
	for rows.Next() {
		var from, to string
		require.NoError(t, rows.Scan(&from, &to))
		assert.True(t, shop.OrderStatus(from).CanMoveTo(shop.OrderStatus(to)), "%s -> %s", from, to)
		steps++
	}
	assert.Positive(t, steps)
}

func TestSeedRefusesDataAndKeepsAccounts(t *testing.T) {
	s := seeded(t, today)
	ctx := context.Background()
	assert.ErrorIs(t, s.Seed(ctx, today), ErrNotEmpty)

	u, err := s.UserByEmail(ctx, "grace@kontor.test")
	require.NoError(t, err)
	assert.Equal(t, shop.RoleStaff, u.Role)
	_, err = s.UserByEmail(ctx, "nobody@kontor.test")
	assert.ErrorIs(t, err, shop.ErrNotFound)

	open, err := s.OpenOrders(ctx)
	require.NoError(t, err)
	var want int
	require.NoError(t, s.DB.QueryRow(`SELECT COUNT(*) FROM orders WHERE status = 'open'`).Scan(&want))
	assert.Equal(t, want, open)
	assert.Positive(t, open)
}

// A failing seed leaves nothing behind: the next run starts from an empty database.
func TestSeedIsOneTransaction(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	// A customer e-mail clash after the staff were created makes the seed fail half way.
	_, err := s.DB.Exec(`INSERT INTO customers (name, email, city, created_at) VALUES ('x', 'anna.mueller@example.test', 'x', CURRENT_TIMESTAMP)`)
	require.NoError(t, err)
	require.Error(t, s.Seed(ctx, today), "the e-mail of the first seeded customer is taken")
	var n int
	require.NoError(t, s.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n))
	assert.Zero(t, n, "the staff of the failed seed are rolled back")
}

func TestReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "k.db")
	s, err := Open(context.Background(), path)
	require.NoError(t, err)
	require.NoError(t, s.Close())
	require.NoError(t, Reset(path))
	require.NoError(t, Reset(path), "a missing file is fine")
	s, err = Open(context.Background(), path)
	require.NoError(t, err)
	defer s.Close()
}
