package dashboard

import (
	"context"
	"strings"

	"github.com/mind-vm/tabler-templ/locale"
)

// texts are the words of the dashboard in English and German, next to the page (the same pattern as
// web/customers: a struct the compiler checks and a test that fails when a field is empty in one language).
// The names of statuses and areas come from internal/i18n.
type texts struct {
	Heading string
	AsOf    string // introduces the day the figures are for

	Revenue   struct{ Label, Note, NoBase string }
	Open      struct{ Label, Note string }
	Low       struct{ Label, Note string }
	Customers struct{ Label, Note string }

	Chart struct {
		RevenueTitle, RevenueLabel, RevenueSeries string
		StatusTitle, StatusLabel                  string
		RevenueEmpty, StatusEmpty                 string
	}

	Waiting struct {
		Title, Caption, All                    string
		Order, Customer, Status, Placed, Total string
		EmptyTitle, EmptyText                  string
	}
	Stock struct {
		Title, Caption, All   string
		Product, Sku, Stock   string
		Low                   string
		EmptyTitle, EmptyText string
		Out                   string
	}
}

var en = texts{
	Heading: "Dashboard",
	AsOf:    "Figures for",
}

var de = texts{
	Heading: "Übersicht",
	AsOf:    "Zahlen für den",
}

func init() {
	en.Revenue.Label, en.Revenue.Note, en.Revenue.NoBase = "Revenue today", "orders today", "no orders yesterday to compare with"
	en.Open.Label, en.Open.Note = "Open orders", "waiting to be paid or cancelled"
	en.Low.Label, en.Low.Note = "Low stock", "sold out"
	en.Customers.Label, en.Customers.Note = "New customers, 30 days", "in the 30 days before"

	en.Chart.RevenueTitle, en.Chart.RevenueLabel, en.Chart.RevenueSeries = "Revenue, last 30 days", "Revenue per day in euros, last 30 days", "Revenue"
	en.Chart.StatusTitle, en.Chart.StatusLabel = "Orders by status, 30 days", "Orders of the last 30 days by status"
	en.Chart.RevenueEmpty, en.Chart.StatusEmpty = "No revenue in the last 30 days.", "No orders in the last 30 days."

	en.Waiting.Title, en.Waiting.Caption, en.Waiting.All = "Waiting for you", "Open and paid orders, oldest first", "Show all:"
	en.Waiting.Order, en.Waiting.Customer, en.Waiting.Status, en.Waiting.Placed, en.Waiting.Total = "Order", "Customer", "Status", "Placed", "Total"
	en.Waiting.EmptyTitle, en.Waiting.EmptyText = "Nothing is waiting", "Every order has been dealt with."
	en.Stock.Title, en.Stock.Caption, en.Stock.All = "Low in stock", "Products at or below the low-stock limit, emptiest first", "Show all:"
	en.Stock.Product, en.Stock.Sku, en.Stock.Stock = "Product", "SKU", "In stock"
	en.Stock.EmptyTitle, en.Stock.EmptyText = "Stock is fine", "No product is running low."
	en.Stock.Out, en.Stock.Low = "Sold out", "Low"

	de.Revenue.Label, de.Revenue.Note, de.Revenue.NoBase = "Umsatz heute", "Bestellungen heute", "gestern keine Bestellungen zum Vergleichen"
	de.Open.Label, de.Open.Note = "Offene Bestellungen", "warten auf Zahlung oder Stornierung"
	de.Low.Label, de.Low.Note = "Knapp im Lager", "ausverkauft"
	de.Customers.Label, de.Customers.Note = "Neue Kunden, 30 Tage", "in den 30 Tagen davor"

	de.Chart.RevenueTitle, de.Chart.RevenueLabel, de.Chart.RevenueSeries = "Umsatz, letzte 30 Tage", "Umsatz je Tag in Euro, letzte 30 Tage", "Umsatz"
	de.Chart.StatusTitle, de.Chart.StatusLabel = "Bestellungen nach Status, 30 Tage", "Bestellungen der letzten 30 Tage nach Status"
	de.Chart.RevenueEmpty, de.Chart.StatusEmpty = "Kein Umsatz in den letzten 30 Tagen.", "Keine Bestellungen in den letzten 30 Tagen."

	de.Waiting.Title, de.Waiting.Caption, de.Waiting.All = "Wartet auf Sie", "Offene und bezahlte Bestellungen, älteste zuerst", "Alle anzeigen:"
	de.Waiting.Order, de.Waiting.Customer, de.Waiting.Status, de.Waiting.Placed, de.Waiting.Total = "Bestellung", "Kunde", "Status", "Bestellt am", "Summe"
	de.Waiting.EmptyTitle, de.Waiting.EmptyText = "Nichts wartet", "Alle Bestellungen sind bearbeitet."
	de.Stock.Title, de.Stock.Caption, de.Stock.All = "Knapp im Lager", "Produkte an oder unter der Meldegrenze, die leersten zuerst", "Alle anzeigen:"
	de.Stock.Product, de.Stock.Sku, de.Stock.Stock = "Produkt", "Art.-Nr.", "Bestand"
	de.Stock.EmptyTitle, de.Stock.EmptyText = "Der Bestand reicht", "Kein Produkt wird knapp."
	de.Stock.Out, de.Stock.Low = "Ausverkauft", "Knapp"
}

// tx returns the texts for the locale of ctx: German for "de" and "de-DE", English for the rest (like i18n.For).
func tx(ctx context.Context) *texts {
	if strings.HasPrefix(strings.ToLower(locale.From(ctx).Tag), "de") {
		return &de
	}
	return &en
}
