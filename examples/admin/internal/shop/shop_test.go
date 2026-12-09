package shop

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The state machine as the issue states it (AD-8). The table lists every allowed pair; the test walks all
// 36 pairs, so one extra or missing transition fails (e.g. paid -> cancelled, or delivered -> refunded).
func TestStatusTransitions(t *testing.T) {
	allowed := map[[2]OrderStatus]bool{
		{StatusOpen, StatusPaid}:         true,
		{StatusOpen, StatusCancelled}:    true,
		{StatusPaid, StatusShipped}:      true,
		{StatusPaid, StatusRefunded}:     true,
		{StatusShipped, StatusDelivered}: true,
	}
	for _, from := range Statuses {
		for _, to := range Statuses {
			assert.Equal(t, allowed[[2]OrderStatus{from, to}], from.CanMoveTo(to), "%s -> %s", from, to)
		}
	}
}

func TestStatusNextAgreesWithCanMoveTo(t *testing.T) {
	for _, from := range Statuses {
		for _, to := range from.Next() {
			assert.True(t, from.CanMoveTo(to))
			assert.True(t, to.Valid(), "Next returned an unknown status %q", to)
		}
		assert.Equal(t, len(from.Next()) == 0, from.Final())
	}
	assert.False(t, OrderStatus("").Valid())
	assert.False(t, OrderStatus("OPEN").Valid(), "the database stores lower case")
	assert.Nil(t, OrderStatus("bogus").Next(), "an unknown status goes nowhere")
	assert.Equal(t, StatusPaid, StatusOpen.Next()[0], "the forward step comes first (the primary button)")
}

func TestStatusRevenue(t *testing.T) {
	for _, s := range Statuses {
		want := s != StatusCancelled && s != StatusRefunded
		assert.Equal(t, want, s.CountsAsRevenue(), s)
	}
}

// Role x action as a table (AD-9): admin everything, staff everything but refunds, viewer nothing.
func TestRoleCan(t *testing.T) {
	want := map[Role]map[Action]bool{
		RoleAdmin: {ActionAdvanceOrder: true, ActionCancelOrder: true, ActionRefundOrder: true, ActionCreateProduct: true, ActionEditProduct: true},
		RoleStaff: {ActionAdvanceOrder: true, ActionCancelOrder: true, ActionRefundOrder: false, ActionCreateProduct: true, ActionEditProduct: true},
		RoleViewer: {ActionAdvanceOrder: false, ActionCancelOrder: false, ActionRefundOrder: false, ActionCreateProduct: false,
			ActionEditProduct: false},
	}
	require.Len(t, want, len(Roles), "the table covers every role")
	for _, r := range Roles {
		require.Len(t, want[r], len(Actions), "the table covers every action for %s", r)
		for _, a := range Actions {
			assert.Equal(t, want[r][a], r.Can(a), "%s %s", r, a)
		}
	}
	for _, a := range Actions {
		assert.False(t, Role("").Can(a), "no role: no right (%s)", a)
		assert.False(t, Role("root").Can(a), "an unknown role: no right (%s)", a)
	}
}

// A role may move an order only along a transition that exists AND that its rights cover. Staff may not
// refund even though paid -> refunded exists; admin may not skip a step even though it may do everything.
func TestRoleCanMove(t *testing.T) {
	assert.True(t, RoleStaff.CanMove(StatusOpen, StatusPaid))
	assert.True(t, RoleStaff.CanMove(StatusOpen, StatusCancelled))
	assert.False(t, RoleStaff.CanMove(StatusPaid, StatusRefunded))
	assert.True(t, RoleAdmin.CanMove(StatusPaid, StatusRefunded))
	assert.False(t, RoleAdmin.CanMove(StatusOpen, StatusDelivered), "no skipping")
	assert.False(t, RoleAdmin.CanMove(StatusDelivered, StatusRefunded), "delivered is final")
	assert.False(t, RoleAdmin.CanMove(StatusPaid, StatusOpen), "no way back")
	for _, from := range Statuses {
		for _, to := range Statuses {
			assert.False(t, RoleViewer.CanMove(from, to), "viewer %s -> %s", from, to)
		}
	}
}

func TestActionFor(t *testing.T) {
	_, ok := ActionFor(StatusOpen)
	assert.False(t, ok, "nothing moves into open")
	for _, to := range Statuses[1:] {
		a, ok := ActionFor(to)
		assert.True(t, ok, to)
		assert.NotEmpty(t, a)
	}
}

func TestParseCents(t *testing.T) {
	ok := map[string]int64{
		"12,50": 1250, "12.50": 1250, "12": 1200, "0,99": 99, "5,5": 550, " 7,00 ": 700,
		"1.250,00": 125000, "1,250.00": 125000, "1.250.000": 125000000, "999": 99900, "0": 0,
	}
	for in, want := range ok {
		got, err := ParseCents(in)
		require.NoError(t, err, in)
		assert.Equal(t, want, got, in)
	}
	for _, in := range []string{"", " ", "abc", "12,5x", "-3", "+3", "€12", "12 €", "1.250", "12.", ".5", "1,2345", "1.2.3", "1.250,5.0", "12,50,00", "1,25.000", "99999999999999999999"} {
		_, err := ParseCents(in)
		assert.ErrorIs(t, err, ErrAmount, "%q must be refused", in)
	}
}

func TestProductValidate(t *testing.T) {
	good := ProductInput{Name: " Kaffee ", SKU: "kf-100", Price: "12,50", Stock: "3"}
	p, bad := good.Validate()
	require.Empty(t, bad)
	assert.Equal(t, Product{Name: "Kaffee", SKU: "KF-100", PriceCents: 1250, Stock: 3}, p, "trimmed, SKU upper-cased, price in cents")

	_, bad = ProductInput{Name: "Kaffee", SKU: "KF-100", Price: "12.50", Stock: "0"}.Validate()
	assert.Empty(t, bad, "an empty shelf is a valid stock")

	cases := []struct {
		name  string
		in    ProductInput
		field string
		want  Problem
	}{
		{"empty name", ProductInput{Name: "  ", SKU: "KF-100", Price: "1", Stock: "1"}, FieldName, ProblemRequired},
		{"long name", ProductInput{Name: strings.Repeat("x", MaxNameLength+1), SKU: "KF-100", Price: "1", Stock: "1"}, FieldName, ProblemTooLong},
		{"empty sku", ProductInput{Name: "A", SKU: "", Price: "1", Stock: "1"}, FieldSKU, ProblemRequired},
		{"sku without number", ProductInput{Name: "A", SKU: "KAFFEE", Price: "1", Stock: "1"}, FieldSKU, ProblemSKUFormat},
		{"sku with space", ProductInput{Name: "A", SKU: "KF 100", Price: "1", Stock: "1"}, FieldSKU, ProblemSKUFormat},
		{"empty price", ProductInput{Name: "A", SKU: "KF-100", Price: "", Stock: "1"}, FieldPrice, ProblemRequired},
		{"price text", ProductInput{Name: "A", SKU: "KF-100", Price: "abc", Stock: "1"}, FieldPrice, ProblemPrice},
		{"price zero", ProductInput{Name: "A", SKU: "KF-100", Price: "0", Stock: "1"}, FieldPrice, ProblemPrice},
		{"price too high", ProductInput{Name: "A", SKU: "KF-100", Price: "2.000.000", Stock: "1"}, FieldPrice, ProblemPrice},
		{"negative stock", ProductInput{Name: "A", SKU: "KF-100", Price: "1", Stock: "-1"}, FieldStock, ProblemStock},
		{"fractional stock", ProductInput{Name: "A", SKU: "KF-100", Price: "1", Stock: "1,5"}, FieldStock, ProblemStock},
		{"empty stock", ProductInput{Name: "A", SKU: "KF-100", Price: "1", Stock: ""}, FieldStock, ProblemRequired},
	}
	for _, c := range cases {
		_, bad := c.in.Validate()
		assert.Equal(t, c.want, bad[c.field], c.name)
		assert.Len(t, bad, 1, "%s: only the wrong field is reported: %v", c.name, bad)
	}

	_, bad = ProductInput{}.Validate()
	assert.Len(t, bad, 4, "an empty form reports every field")
}

// Only the viewer is read-only (and a role nobody knows, which may do nothing either).
func TestRoleReadOnly(t *testing.T) {
	assert.False(t, RoleAdmin.ReadOnly())
	assert.False(t, RoleStaff.ReadOnly())
	assert.True(t, RoleViewer.ReadOnly())
	assert.True(t, Role("intern").ReadOnly())
}

// The stock levels at their borders: zero is out, the limit itself is still low, one more is fine. A
// negative count (the CHECK forbids it in the database) is out as well, not "in stock".
func TestLevelOf(t *testing.T) {
	for stock, want := range map[int]StockLevel{-1: LevelOut, 0: LevelOut, 1: LevelLow, LowStock: LevelLow, LowStock + 1: LevelOK, 500: LevelOK} {
		assert.Equal(t, want, LevelOf(stock), "stock %d", stock)
	}
}
