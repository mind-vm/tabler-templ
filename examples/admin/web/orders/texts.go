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

	// The detail page (A-4).
	OrderTitle                                      string // %d: the number, the page's heading and <title>
	SecCustomer, SecItems, SecHistory               string // the cards' titles
	FieldName, FieldEmail, FieldPlaced, FieldShipTo string
	ColProduct, ColSKU, ColQty, ColUnit, ColLine    string // the lines' table
	TotalRow                                        string
	Final                                           string // under the head: no move is left
	ConfirmCancelOne, ConfirmRefundOne              string // asked before the destructive moves
	EventPlaced                                     string // the order was placed (nobody's action)
	EventMoved                                      string // %s from, %s to
	MovedTo                                         string // flash after a move: %d number, %s new status
	Conflict                                        string // 409: %d number, %s the status it is in now
	BadMove                                         string // 422: the form named no valid move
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

	OrderTitle:  "Order #%d",
	SecCustomer: "Customer", SecItems: "Items", SecHistory: "History",
	FieldName: "Full name", FieldEmail: "E-mail", FieldPlaced: "Placed on", FieldShipTo: "Ship to",
	ColProduct: "Product", ColSKU: "SKU", ColQty: "Qty", ColUnit: "Unit price", ColLine: "Amount",
	TotalRow:         "Total",
	Final:            "This order is closed: no further status change is possible.",
	ConfirmCancelOne: "Cancel this order?", ConfirmRefundOne: "Refund this order?",
	EventPlaced: "Order placed",
	EventMoved:  "changed the status: %s → %s",
	MovedTo:     "Order #%d set to “%s”.",
	Conflict:    "Order #%d was changed by someone else in the meantime. It is now “%s”; your change was not made. Check the order, then try again if it still applies.",
	BadMove:     "That status change does not exist, nothing was changed.",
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

	OrderTitle:  "Bestellung #%d",
	SecCustomer: "Kunde", SecItems: "Positionen", SecHistory: "Verlauf",
	FieldName: "Name", FieldEmail: "E-Mail", FieldPlaced: "Bestellt am", FieldShipTo: "Lieferadresse",
	ColProduct: "Produkt", ColSKU: "Artikelnr.", ColQty: "Menge", ColUnit: "Einzelpreis", ColLine: "Betrag",
	TotalRow:         "Summe",
	Final:            "Diese Bestellung ist abgeschlossen: Ein weiterer Statuswechsel ist nicht möglich.",
	ConfirmCancelOne: "Diese Bestellung stornieren?", ConfirmRefundOne: "Diese Bestellung erstatten?",
	EventPlaced: "Bestellung aufgegeben",
	EventMoved:  "hat den Status geändert: %s → %s",
	MovedTo:     "Bestellung #%d auf „%s“ gesetzt.",
	Conflict:    "Die Bestellung #%d wurde inzwischen von jemand anderem geändert. Sie ist jetzt „%s“; Ihre Änderung wurde nicht übernommen. Prüfen Sie die Bestellung und versuchen Sie es bei Bedarf erneut.",
	BadMove:     "Diesen Statuswechsel gibt es nicht, es wurde nichts geändert.",
}

// textsOf returns the texts for the request's language: German for "de" and "de-DE", English for the rest (like i18n.For).
func textsOf(ctx context.Context) *texts {
	if strings.HasPrefix(strings.ToLower(locale.From(ctx).Tag), "de") {
		return &de
	}
	return &en
}
