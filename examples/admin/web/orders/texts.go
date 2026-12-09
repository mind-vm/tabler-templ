package orders

import (
	"context"
	"strings"

	"github.com/mind-vm/tabler-templ/locale"
)

// texts are the words of the order pages, in English and German. They live next to the pages (not in
// internal/i18n), so the pages of one area do not edit the same file; the rules are those of i18n: every field is
// set in both languages and German is not a copy (texts_test.go). A-4 adds its own fields here or its own struct
// in its own file. The names of the statuses, the area heading and the kit's own words (search, pages, selected)
// come from i18n and the kit.
type texts struct {
	Placeholder string // of the search field
	Caption     string // names the table for screen readers

	AllStatuses string // the status filter's "all"
	AnyTime     string // the period filter's "all"
	Last7       string
	Last30      string
	Last90      string

	ColOrder, ColCustomer, ColDate, ColTotal, ColStatus string

	EmptyTitle, EmptyText         string // no orders at all
	NoResultsTitle, NoResultsText string // search or filters match nothing
	Reset                         string

	// The bulk actions, one per status an order can be moved to.
	ToPaid, ToShipped, ToDelivered, ToCancelled, ToRefunded string
	ConfirmCancel, ConfirmRefund                            string // asked before the destructive ones

	// What a bulk change tells the person afterwards (a flash). %d is a number, %s the new status.
	NoneSelected string
	MovedOne     string // %s
	MovedMany    string // %d, %s
	SkippedOne   string // appended to the above
	SkippedMany  string // %d
	NoneMoved    string // %s: nothing changed, none of the orders could become it
	BadAction    string // a status that is not an action
}

var en = texts{
	Placeholder: "Order number, customer or e-mail",
	Caption:     "Orders",

	AllStatuses: "All statuses",
	AnyTime:     "Any time",
	Last7:       "Last 7 days",
	Last30:      "Last 30 days",
	Last90:      "Last 90 days",

	ColOrder: "Order", ColCustomer: "Customer", ColDate: "Date", ColTotal: "Total", ColStatus: "Status",

	EmptyTitle:     "No orders yet",
	EmptyText:      "Orders placed in the shop appear here.",
	NoResultsTitle: "No orders found",
	NoResultsText:  "Nothing matches your search and filters. Check the spelling, use fewer words or widen the period.",
	Reset:          "Reset search and filters",

	ToPaid: "Mark as paid", ToShipped: "Mark as shipped", ToDelivered: "Mark as delivered", ToCancelled: "Cancel", ToRefunded: "Refund",
	ConfirmCancel: "Cancel the selected orders?", ConfirmRefund: "Refund the selected orders?",

	NoneSelected: "No order is selected.",
	MovedOne:     "1 order set to “%s”.",
	MovedMany:    "%d orders set to “%s”.",
	SkippedOne:   " 1 order was skipped: its status does not allow this.",
	SkippedMany:  " %d orders were skipped: their status does not allow this.",
	NoneMoved:    "No order was changed: the selected orders cannot become “%s”.",
	BadAction:    "This action does not exist.",
}

var de = texts{
	Placeholder: "Bestellnummer, Kunde oder E-Mail",
	Caption:     "Bestellungen",

	AllStatuses: "Alle Status",
	AnyTime:     "Jederzeit",
	Last7:       "Letzte 7 Tage",
	Last30:      "Letzte 30 Tage",
	Last90:      "Letzte 90 Tage",

	ColOrder: "Bestellung", ColCustomer: "Kunde", ColDate: "Datum", ColTotal: "Summe", ColStatus: "Status",

	EmptyTitle:     "Noch keine Bestellungen",
	EmptyText:      "Bestellungen aus dem Shop erscheinen hier.",
	NoResultsTitle: "Keine Bestellungen gefunden",
	NoResultsText:  "Zu Ihrer Suche und den Filtern passt nichts. Prüfen Sie die Schreibweise, suchen Sie mit weniger Wörtern oder wählen Sie einen größeren Zeitraum.",
	Reset:          "Suche und Filter zurücksetzen",

	ToPaid: "Als bezahlt markieren", ToShipped: "Als versendet markieren", ToDelivered: "Als geliefert markieren", ToCancelled: "Stornieren", ToRefunded: "Erstatten",
	ConfirmCancel: "Die ausgewählten Bestellungen stornieren?", ConfirmRefund: "Die ausgewählten Bestellungen erstatten?",

	NoneSelected: "Es ist keine Bestellung ausgewählt.",
	MovedOne:     "Eine Bestellung auf „%s“ gesetzt.",
	MovedMany:    "%d Bestellungen auf „%s“ gesetzt.",
	SkippedOne:   " Eine Bestellung wurde übersprungen: Der Status erlaubt das nicht.",
	SkippedMany:  " %d Bestellungen wurden übersprungen: Der Status erlaubt das nicht.",
	NoneMoved:    "Keine Bestellung wurde geändert: Die ausgewählten Bestellungen können nicht „%s“ werden.",
	BadAction:    "Diese Aktion gibt es nicht.",
}

// textsOf returns the texts for the request's language: German for "de" and "de-DE", English for the rest (like i18n.For).
func textsOf(ctx context.Context) *texts {
	if strings.HasPrefix(strings.ToLower(locale.From(ctx).Tag), "de") {
		return &de
	}
	return &en
}
