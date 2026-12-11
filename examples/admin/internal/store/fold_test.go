package store

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
)

// The stores search with listpage.FoldSQLite: a query in any spelling (ue, ü, Ü; capitals; ss, ß, ẞ) finds
// the row in any spelling, on SQLite, whose lower() knows ASCII only.
func TestSearchFoldsGermanLettersOnSQLite(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	for i, c := range [][2]string{{"Ünal Müller", "Köln"}, {"Anna Mueller", "Bonn"}, {"Åsa Strauß", "Äsch"}, {"Max Lee", "Essen"}} {
		_, err := s.DB.Exec(`INSERT INTO customers (name, email, city, created_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)`,
			c[0], "p"+string(rune('a'+i))+"@example.test", c[1])
		require.NoError(t, err)
	}
	find := func(q string) []string {
		l := listpage.New(httptestRequest(q), listpage.Config{})
		rows, err := s.Customers(ctx, shop.CustomerQuery{Patterns: l.Patterns(), Limit: 50})
		require.NoError(t, err)
		var names []string
		for _, r := range rows {
			names = append(names, r.Name)
		}
		return names
	}
	both := []string{"Anna Mueller", "Ünal Müller"}
	for _, q := range []string{"mueller", "müller", "MÜLLER", "MUELLER", "Müller", "mÜller"} {
		assert.ElementsMatch(t, both, find(q), q)
	}
	// A capital umlaut at the start of the text and in the middle: both fold.
	assert.Equal(t, []string{"Ünal Müller"}, find("ünal"))
	assert.Equal(t, []string{"Ünal Müller"}, find("UENAL"))
	assert.Equal(t, []string{"Åsa Strauß"}, find("STRAUSS"))
	assert.Equal(t, []string{"Åsa Strauß"}, find("strauß"))
	assert.Equal(t, []string{"Åsa Strauß"}, find("äsch"))
	assert.Equal(t, []string{"Åsa Strauß"}, find("ÄSCH"))
	assert.Empty(t, find("nobody"))

	// Products use the same fold.
	_, err := s.DB.Exec(`INSERT INTO products (sku, name, price_cents, stock, created_at) VALUES ('K-1', 'ÄPFEL Größe', 100, 1, CURRENT_TIMESTAMP)`)
	require.NoError(t, err)
	for _, q := range []string{"äpfel", "aepfel", "ÄPFEL", "grösse", "GROESSE", "gröẞe"} {
		l := listpage.New(httptestRequest(q), listpage.Config{})
		rows, _, err := s.Products(ctx, shop.ProductQuery{Patterns: l.Patterns(), Limit: 10})
		require.NoError(t, err)
		assert.Len(t, rows, 1, q)
	}
}

func httptestRequest(q string) *http.Request {
	return httptest.NewRequest("GET", "/x?q="+url.QueryEscape(q), nil)
}
