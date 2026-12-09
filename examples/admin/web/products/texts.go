package products

import (
	"context"
	"strings"

	"github.com/mind-vm/tabler-templ/locale"
)

// texts are the words of the product pages in English and German, kept next to the pages (the areas of the
// app do not share one text file, so parallel changes do not collide). The pattern is internal/i18n's: a
// struct, so the compiler finds a missing field, and TestTextsComplete finds an empty one. The problem texts
// of the form fields come from internal/i18n (shop.Problem); the kit's own words (Search, Reset, "No
// results") from the locale.
type texts struct {
	Heading     string // page heading and breadcrumb of the list
	Search      string // placeholder of the search field
	New         string // the button, and the heading of the create page
	EditHeading string // heading of the edit page, takes the name (%s)
	ViewHeading string // heading for the read-only role, takes the name (%s)
	Back        string // the button back to the list (read-only form)

	Col struct {
		Name, SKU, Price, Stock string
	}
	StockFilter string // "all" entry of the stock filter
	Level       struct {
		OK, Low, Out string
	}

	Form struct {
		Section                 string // title of the card around the fields
		Name, SKU, Price, Stock string // labels
		SKUHint, PriceHint      string
		StockHint               string
		Save, Create            string // the submit buttons
		Errors                  string // the alert above a form with errors
		SKUTaken                string // field error: another product has this SKU
		ReadOnlyHint            string
	}

	Flash struct {
		Created, Saved string // take the product's name (%s)
	}
}

// textsFor returns the texts for the locale of the request.
func textsFor(ctx context.Context) *texts {
	if strings.HasPrefix(strings.ToLower(locale.From(ctx).Tag), "de") {
		return &de
	}
	return &en
}

var en = texts{
	Heading:     "Products",
	Search:      "Name or SKU",
	New:         "New product",
	EditHeading: "Edit %s",
	ViewHeading: "Product: %s",
	Back:        "Back to products",
	StockFilter: "Any stock",
}

var de = texts{
	Heading:     "Produkte",
	Search:      "Name oder Artikelnummer",
	New:         "Neues Produkt",
	EditHeading: "%s bearbeiten",
	ViewHeading: "Produkt: %s",
	Back:        "Zurück zu den Produkten",
	StockFilter: "Jeder Bestand",
}

func init() {
	en.Col.Name, en.Col.SKU, en.Col.Price, en.Col.Stock = "Name", "SKU", "Price", "Stock"
	en.Level.OK, en.Level.Low, en.Level.Out = "In stock", "Low", "Sold out"
	en.Form.Section = "Product"
	en.Form.Name, en.Form.SKU, en.Form.Price, en.Form.Stock = "Name", "SKU", "Price", "Stock"
	en.Form.SKUHint = "Format: ABC-123."
	en.Form.PriceHint = "In euros, e.g. 12.50."
	en.Form.StockHint = "Units on the shelf; zero means sold out."
	en.Form.Save, en.Form.Create = "Save", "Create product"
	en.Form.Errors = "The product was not saved. Please correct the marked fields."
	en.Form.SKUTaken = "Another product has this SKU already."
	en.Form.ReadOnlyHint = "Your role may look at this product, not change it."
	en.Flash.Created, en.Flash.Saved = "Product “%s” was created.", "Product “%s” was saved."

	de.Col.Name, de.Col.SKU, de.Col.Price, de.Col.Stock = "Name", "Art.-Nr.", "Preis", "Bestand"
	de.Level.OK, de.Level.Low, de.Level.Out = "Auf Lager", "Knapp", "Ausverkauft"
	de.Form.Section = "Produkt"
	de.Form.Name, de.Form.SKU, de.Form.Price, de.Form.Stock = "Name", "Artikelnummer", "Preis", "Bestand"
	de.Form.SKUHint = "Muster: ABC-123."
	de.Form.PriceHint = "In Euro, z. B. 12,50."
	de.Form.StockHint = "Stück im Regal; null heißt ausverkauft."
	de.Form.Save, de.Form.Create = "Speichern", "Produkt anlegen"
	de.Form.Errors = "Das Produkt wurde nicht gespeichert. Bitte korrigieren Sie die markierten Felder."
	de.Form.SKUTaken = "Diese Artikelnummer hat schon ein anderes Produkt."
	de.Form.ReadOnlyHint = "Ihre Rolle darf dieses Produkt ansehen, aber nicht ändern."
	de.Flash.Created, de.Flash.Saved = "Das Produkt „%s“ wurde angelegt.", "Das Produkt „%s“ wurde gespeichert."
}
