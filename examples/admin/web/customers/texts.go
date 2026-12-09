package customers

import (
	"context"
	"strings"

	"github.com/mind-vm/tabler-templ/locale"
)

// texts are the words of the customer pages in English and German. They live here, next to the pages, and not in
// internal/i18n, so that the areas can be built in parallel without touching one file (the same pattern as
// i18n.Texts: a struct the compiler checks, and a test that fails when a field is empty in one language). The
// names of statuses, roles and areas come from internal/i18n and are not repeated.
type texts struct {
	Heading string // the list's page heading, the title of the sidebar entry's page

	// The list.
	Search      string // placeholder of the search field
	ListCaption string // the table's name for screen readers
	ListNone    string // no customers at all
	ListNoMatch string // the search finds none
	Cols        struct{ Customer, City, Orders, Spent, Since string }

	// The detail page.
	Section struct{ Customer, Orders string }
	Fields  struct{ Email, City, Country, Since string }
	Metrics struct {
		Spent   string
		Average string
		Note    string // what the figures leave out
	}
	History struct {
		Caption string
		Cols    struct{ Order, Placed, Status, Total string }
		Empty   struct{ Title, Text string } // a customer without orders
	}
}

var en = texts{
	Heading:     "Customers",
	Search:      "Name, e-mail or city",
	ListCaption: "Customers with their orders and revenue",
	ListNone:    "There are no customers yet.",
	ListNoMatch: "No customer matches your search.",
}

var de = texts{
	Heading:     "Kunden",
	Search:      "Name, E-Mail oder Ort",
	ListCaption: "Kunden mit ihren Bestellungen und ihrem Umsatz",
	ListNone:    "Es gibt noch keine Kunden.",
	ListNoMatch: "Kein Kunde passt zu Ihrer Suche.",
}

func init() {
	en.Cols.Customer, en.Cols.City, en.Cols.Orders, en.Cols.Spent, en.Cols.Since = "Customer", "City", "Orders", "Revenue", "Customer since"
	en.Section.Customer, en.Section.Orders = "Customer", "Orders"
	en.Fields.Email, en.Fields.City, en.Fields.Country, en.Fields.Since = "E-mail", "City", "Country", "Customer since"
	en.Metrics.Spent, en.Metrics.Average = "Revenue", "Average order value"
	en.Metrics.Note = "Cancelled and refunded orders are not counted."
	en.History.Caption = "Orders of this customer"
	en.History.Cols.Order, en.History.Cols.Placed, en.History.Cols.Status, en.History.Cols.Total = "Order", "Placed", "Status", "Total"
	en.History.Empty.Title, en.History.Empty.Text = "No orders yet", "This customer has not ordered anything."

	de.Cols.Customer, de.Cols.City, de.Cols.Orders, de.Cols.Spent, de.Cols.Since = "Kunde", "Ort", "Bestellungen", "Umsatz", "Kunde seit"
	de.Section.Customer, de.Section.Orders = "Kunde", "Bestellungen"
	de.Fields.Email, de.Fields.City, de.Fields.Country, de.Fields.Since = "E-Mail", "Ort", "Land", "Kunde seit"
	de.Metrics.Spent, de.Metrics.Average = "Umsatz", "Ø Bestellwert"
	de.Metrics.Note = "Stornierte und erstattete Bestellungen zählen nicht mit."
	de.History.Caption = "Bestellungen dieses Kunden"
	de.History.Cols.Order, de.History.Cols.Placed, de.History.Cols.Status, de.History.Cols.Total = "Bestellung", "Bestellt am", "Status", "Summe"
	de.History.Empty.Title, de.History.Empty.Text = "Noch keine Bestellungen", "Dieser Kunde hat noch nichts bestellt."
}

// tx returns the texts for the locale of ctx: German for "de" and "de-DE", English for the rest (like i18n.For).
func tx(ctx context.Context) *texts {
	if strings.HasPrefix(strings.ToLower(locale.From(ctx).Tag), "de") {
		return &de
	}
	return &en
}
