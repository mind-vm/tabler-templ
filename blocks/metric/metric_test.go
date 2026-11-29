package metric_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/metric"
)

// The value does not break inside a number and its unit; the trend wraps below it instead.
func TestCardValueDoesNotWrap(t *testing.T) {
	var b strings.Builder
	require.NoError(t, metric.Card(metric.Props{Label: "Revenue", Value: "414.213 €", Trend: metric.Trend(8)}).Render(context.Background(), &b))
	h := b.String()
	assert.Contains(t, h, `<div class="d-flex flex-wrap align-items-baseline`)
	assert.Regexp(t, `<div class="h1 me-2 text-nowrap\s+mb-0">414.213 €</div>`, h)
}
