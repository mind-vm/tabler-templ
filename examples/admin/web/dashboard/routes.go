// Package dashboard is the start page of Kontor: four figures (revenue today against yesterday, open orders,
// products running low, new customers against the 30 days before), two SVG charts (revenue per day, orders by
// status), the orders that wait for somebody and the products that are nearly gone.
//
// Every figure comes from the orders, customers and products in the database, relative to the app's "today"
// (Frame.Today, fixed by -today): shop.DashboardStore. Cancelled and refunded orders are not revenue, as in the
// customer totals. The page asks for fresh figures every 30 seconds with htmx; the answer to that request is
// the region alone (htmx.Respond), and the response varies on HX-Request.
//
// The charts are inline SVG (chart/svg): no chart library, nothing from outside, a strict Content-Security-Policy
// is enough. The page only reads, so every role may see it.
package dashboard

import (
	"context"
	"net/http"

	"github.com/mind-vm/tabler-templ/chart"
	"github.com/mind-vm/tabler-templ/chart/svg"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/i18n"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
	"github.com/mind-vm/tabler-templ/htmx"
	"github.com/mind-vm/tabler-templ/locale"
	"github.com/mind-vm/tabler-templ/trending"
)

// Register mounts the area's routes. The frame's store must also be a shop.DashboardStore (internal/store's is).
func Register(mux *http.ServeMux, f *frame.Frame) {
	src, ok := f.Store.(shop.DashboardStore)
	if !ok {
		panic("dashboard: the store does not implement shop.DashboardStore")
	}
	h := &handler{f: f, src: src}
	mux.HandleFunc("GET "+frame.PathDashboard+"{$}", h.show)
}

type handler struct {
	f   *frame.Frame
	src shop.DashboardStore
}

// show is GET /: the page, or, for the polling request, the region alone.
func (h *handler) show(w http.ResponseWriter, r *http.Request) {
	d, err := h.src.Dashboard(r.Context(), h.f.Today())
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	body := view(d, frame.PathDashboard)
	if htmx.IsHTMX(r) {
		w.Header().Set("Cache-Control", "no-store")
		htmx.Respond(w, r, body)
		return
	}
	htmx.Vary(w)
	t := tx(r.Context())
	h.f.Render(w, r, 0, frame.Page{Area: frame.AreaDashboard, Title: t.Heading, Heading: t.Heading}, body)
}

// trend is the change from prev to cur as the metric card shows it, nil when there is nothing to compare with.
func trend(cur, prev int64) *trending.Props {
	pct, ok := shop.Change(cur, prev)
	if !ok {
		return nil
	}
	return metricTrend(pct)
}

func metricTrend(pct float64) *trending.Props {
	// one decimal at most: "+8,3 %", and no "-0,0"
	return &trending.Props{Value: float64(int(pct*10+sign(pct)*0.5)) / 10}
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

// revenueOf is the revenue of the days in euros, for a chart.
func revenueOf(days []shop.DayFigure) []float64 {
	out := make([]float64, len(days))
	for i, d := range days {
		out[i] = float64(d.RevenueCents) / 100
	}
	return out
}

// totalRevenue is the revenue of all the days in cents.
func totalRevenue(days []shop.DayFigure) (sum int64) {
	for _, d := range days {
		sum += d.RevenueCents
	}
	return
}

// labels are the days as the axis shows them: "2 Nov", "2. Nov" in German.
func labels(ctx context.Context, days []shop.DayFigure) []string {
	loc := locale.From(ctx)
	layout := "2 Jan"
	if tx(ctx) == &de {
		layout = "2. Jan"
	}
	out := make([]string, len(days))
	for i, d := range days {
		out[i] = loc.Format(d.Day, layout)
	}
	return out
}

// numberFormat is how the charts write numbers: 1.234,5 in German, 1,234.5 otherwise.
func numberFormat(ctx context.Context) svg.Format {
	if tx(ctx) == &de {
		return svg.German
	}
	return svg.English
}

// statusColor is the Tabler color of an order status, the same as the badge in the order list.
func statusColor(s shop.OrderStatus) string {
	switch s {
	case shop.StatusOpen:
		return "yellow"
	case shop.StatusPaid:
		return "blue"
	case shop.StatusShipped:
		return "cyan"
	case shop.StatusDelivered:
		return "green"
	case shop.StatusRefunded:
		return "orange"
	}
	return "secondary" // cancelled
}

// statusSeries is one slice of the donut per status that has orders, in the order of an order's life.
func statusSeries(ctx context.Context, d shop.Dashboard) []chart.Serie {
	names := i18n.T(ctx)
	var out []chart.Serie
	for _, s := range shop.Statuses {
		if n := d.Status[s]; n > 0 {
			out = append(out, chart.Serie{Name: names.StatusLabel(s), Data: []float64{float64(n)}, Color: statusColor(s)})
		}
	}
	return out
}
