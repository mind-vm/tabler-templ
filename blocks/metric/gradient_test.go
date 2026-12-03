package metric_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/blocks/metric"
)

func renderGradient(t *testing.T, p metric.GradientProps) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, metric.Gradient(p).Render(context.Background(), &b))
	return b.String()
}

func TestGradientDefaults(t *testing.T) {
	h := renderGradient(t, metric.GradientProps{Title: "Total", Value: "$4,300", Progress: 62})
	assert.Contains(t, h, `class="card card-gradient card-gradient-primary card-gradient-start"`)
	assert.Contains(t, h, `<h2 class="subheader mb-1 text-body">Total`)
	assert.Contains(t, h, `<div class="h3 m-0">$4,300</div>`)
	assert.Contains(t, h, "ti-star")
	assert.Contains(t, h, "bg-primary-lt")
	assert.Contains(t, h, `role="progressbar"`)
	assert.Contains(t, h, `aria-valuenow="62"`)
	assert.Contains(t, h, `aria-label="Total"`)
}

func TestGradientColorIconAndReadOut(t *testing.T) {
	h := renderGradient(t, metric.GradientProps{Color: "green", Icon: "ti-coin", Title: "XP", Value: "1,250", Progress: 62.5,
		ProgressText: "1,250 of 2,000 XP", ProgressLabel: "XP this week", Class: "h-100"})
	assert.Contains(t, h, "card-gradient-green card-gradient-start h-100")
	assert.Contains(t, h, "ti-coin")
	assert.Contains(t, h, "bg-green-lt")
	assert.Contains(t, h, `aria-valuetext="1,250 of 2,000 XP"`)
	assert.Contains(t, h, `aria-label="XP this week"`)
}

// gold and rainbow are gradients, not colours of the icon and the bar.
func TestGradientNamedGradients(t *testing.T) {
	g := renderGradient(t, metric.GradientProps{Color: "gold", Title: "a", Value: "b"})
	assert.Contains(t, g, "card-gradient-gold")
	assert.Contains(t, g, "bg-yellow-lt")
	assert.NotContains(t, g, "bg-gold")
	r := renderGradient(t, metric.GradientProps{Color: "rainbow", Title: "a", Value: "b"})
	assert.Contains(t, r, "card-gradient-rainbow")
	assert.NotContains(t, r, "bg-rainbow")
}
