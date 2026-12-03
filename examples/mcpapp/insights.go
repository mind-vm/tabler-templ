package mcpapp

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/mind-vm/tabler-templ/blocks/assistant"
	"github.com/mind-vm/tabler-templ/locale"
)

// ChartResourceURI is the insights view: charts and assistant result blocks.
const ChartResourceURI = "ui://orders/insights"

// insightTexts are the insights view's texts in the demo's two languages.
type insightTexts struct {
	Loading, Title, Open, Overdue, OpenValue, Biggest, Customer, Order, Amount, Status, States,
	Done, CompleteOverdue, Explain, ExplainPrompt, ShareContext, ContextIntro, NoOverdue string
}

var (
	insightsEN = insightTexts{"Loading insights…", "Open orders by customer", "Open orders", "Overdue", "Open value", "Biggest open orders",
		"Customer", "Order", "Amount", "Status", "Orders by status", "Done", "Complete overdue orders", "Explain the overdue orders",
		"Explain why these orders are overdue and what to do first.", "Tell the assistant", "The user is looking at the order insights:", "No overdue orders."}
	insightsDE = insightTexts{"Auswertung wird geladen …", "Offene Bestellungen nach Kunde", "Offene Bestellungen", "Überfällig", "Offener Wert", "Größte offene Bestellungen",
		"Kunde", "Bestellung", "Betrag", "Status", "Bestellungen nach Status", "Erledigt", "Überfällige abschließen", "Überfällige erklären",
		"Erkläre, warum diese Bestellungen überfällig sind und was zuerst zu tun ist.", "Dem Assistenten mitteilen", "Der Nutzer sieht die Auswertung der Bestellungen:", "Keine überfälligen Bestellungen."}
)

func insightTextsOf(ctx context.Context) insightTexts {
	if strings.HasPrefix(locale.From(ctx).Tag, "de") {
		return insightsDE
	}
	return insightsEN
}

// insights is what the view shows, counted from the orders.
type insights struct {
	open, overdue, done int
	openValue           int
	biggest             []Order // open orders, the largest first
}

func insightsOf(os []Order) insights {
	var in insights
	for _, o := range os {
		switch o.status() {
		case "done":
			in.done++
		case "overdue":
			in.overdue++
			in.open++
			in.openValue += o.Amount
			in.biggest = append(in.biggest, o)
		default:
			in.open++
			in.openValue += o.Amount
			in.biggest = append(in.biggest, o)
		}
	}
	slices.SortStableFunc(in.biggest, func(a, b Order) int { return b.Amount - a.Amount })
	return in
}

// blocks are the result blocks of the view in the shapes of the assistant package (the payloads of
// thinking-core's blocks): the figures, an ECharts bar chart of the biggest open orders and the table of
// the same orders.
func (in insights) blocks(ctx context.Context) []assistant.Block {
	t, lt := insightTextsOf(ctx), textsOf(ctx)
	label := map[string]string{"open": lt.StatusOpen, "overdue": lt.StatusOverdue, "done": lt.StatusDone}
	top := in.biggest[:min(6, len(in.biggest))]
	var data, rows []map[string]any
	for _, o := range top {
		data = append(data, map[string]any{"customer": o.Customer, "amount": o.Amount})
		rows = append(rows, map[string]any{t.Order: o.ID, t.Customer: o.Customer, t.Amount: o.Amount, t.Status: label[o.status()]})
	}
	return []assistant.Block{
		{Type: "stats", DOMID: "insight-stats", Payload: assistant.Normalize(map[string]any{"cols": 3, "items": []map[string]any{
			{"label": t.Open, "value": in.open},
			{"label": t.Overdue, "value": in.overdue},
			{"label": t.OpenValue, "value": in.openValue, "unit": "€"},
		}})},
		{Type: "chart", DOMID: "insight-chart", ChartID: "insight-orders", Payload: assistant.Normalize(map[string]any{
			"variant": "bar", "title": t.Title, "x": "customer", "series": []string{"amount"}, "unit": "€", "data": data,
		})},
		{Type: "table", DOMID: "insight-table", Payload: assistant.Normalize(map[string]any{
			"title": t.Biggest, "columns": []string{t.Order, t.Customer, t.Amount, t.Status}, "rows": rows,
		})},
	}
}

// summary is what the model reads instead of the view.
func (in insights) summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d open orders worth %d EUR, %d of them overdue; %d done.\n", in.open, in.openValue, in.overdue, in.done)
	for _, o := range in.biggest[:min(6, len(in.biggest))] {
		fmt.Fprintf(&b, "- %s %s, %d EUR, due %s, %s\n", o.ID, o.Customer, o.Amount, o.Due, o.status())
	}
	return b.String()
}

// overdueIDs are the orders complete_overdue marks as done.
func (in insights) overdueIDs() []string {
	var ids []string
	for _, o := range in.biggest {
		if o.status() == "overdue" {
			ids = append(ids, o.ID)
		}
	}
	return ids
}
