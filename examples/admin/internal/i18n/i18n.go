// Package i18n holds Kontor's own texts in English and German (AD-13). The texts are a Go struct, like
// kit.Messages: the compiler finds a field that is missing, and a test fails when one is empty. There are
// no translation files. The texts of the kit's own components (buttons, pagination, empty search ...) come
// from the locale (kit.Messages) and are not repeated here.
//
//	t := i18n.T(ctx)            // the texts for the request's locale
//	t.Nav.Orders                // "Bestellungen"
//
// German says "Sie". Text with a number takes a kit.Plural and is formatted with locale.From(ctx).N.
package i18n

import (
	"context"
	"strings"

	"github.com/mind-vm/tabler-templ/locale"
)

// Locales are the languages of the app, the first one is the fallback (locale.Match).
var Locales = []locale.Locale{locale.English, locale.German}

// Texts are all texts of the app. Every field must be set in both languages (TestComplete).
type Texts struct {
	AppName     string
	Tagline     string // under the brand in the sidebar
	Description string // meta description of every page
	Skip        string // the link past the navigation
	MainNav     string // aria-label of the sidebar

	Nav struct {
		Dashboard, Orders, Products, Customers string
		Shop, Catalog                          string // the sidebar's group labels
	}

	// Empty states of the areas, until their pages are built.
	Soon struct {
		Title string // "Coming soon"
		Text  string // what will be here
	}
	Areas struct {
		Dashboard, Orders, Products, Customers AreaTexts
	}

	Errors struct {
		NotFoundTitle, NotFoundText   string
		ServerTitle, ServerText       string
		ForbiddenTitle, ForbiddenText string
		MethodTitle, MethodText       string
		Home                          string // the button back to the dashboard
	}

	Status struct {
		Open, Paid, Shipped, Delivered, Cancelled, Refunded string
	}
	Role struct {
		Admin, Staff, Viewer string
	}
	// Problems are the form errors of shop.Problem codes.
	Problem struct {
		Required, TooLong, SKUFormat, Price, Stock string
	}
	ReadOnly string // the notice for the viewer role

	// Auth are the texts of sign-in, sign-out and the user menu.
	Auth struct {
		Title                             string // heading of the sign-in page
		Invalid, Locked                   string // the field error after a failed attempt
		EmailRequired, PasswordRequired   string
		SignedIn                          string // flash, takes the person's name (%s)
		SignedOut                         string // flash on the sign-in page
		SignOut, UserMenu                 string // the menu item, and the aria-label of the user button
		DemoTitle, DemoText, DemoPassword string // the card with the demo accounts
	}
}

// AreaTexts is what the placeholder page of an area says.
type AreaTexts struct {
	Heading string // the page heading and the sidebar entry's page title
	Empty   string // the empty state's text
}

// For returns the texts of a locale by its language tag: German for "de" and "de-DE", English for the rest.
func For(l locale.Locale) *Texts {
	if strings.HasPrefix(strings.ToLower(l.Tag), "de") {
		return &de
	}
	return &en
}

// T returns the texts for the locale in ctx (locale.With).
func T(ctx context.Context) *Texts { return For(locale.From(ctx)) }

// LangCookie is the cookie that remembers the language menu's choice (locale.Pick reads it, locale.Switch
// writes it); without it the request's Accept-Language header decides.
const LangCookie = "lang"

var en = Texts{
	AppName:     "Kontor",
	Tagline:     "Shop back office",
	Description: "Kontor is the back office of an online shop: orders, products and customers.",
	Skip:        "Skip to content",
	MainNav:     "Main navigation",
	ReadOnly:    "You can look at everything here, but not change anything.",
}

var de = Texts{
	AppName:     "Kontor",
	Tagline:     "Büro des Online-Ladens",
	Description: "Kontor ist das Büro eines Online-Ladens: Bestellungen, Produkte und Kunden.",
	Skip:        "Zum Inhalt springen",
	MainNav:     "Hauptnavigation",
	ReadOnly:    "Sie können hier alles ansehen, aber nichts ändern.",
}

func init() {
	en.Nav.Dashboard, en.Nav.Orders, en.Nav.Products, en.Nav.Customers = "Dashboard", "Orders", "Products", "Customers"
	en.Nav.Shop, en.Nav.Catalog = "Shop", "Catalog"
	en.Soon.Title, en.Soon.Text = "Coming soon", "This area is not built yet."
	en.Areas.Dashboard = AreaTexts{"Dashboard", "The figures of the shop will appear here."}
	en.Areas.Orders = AreaTexts{"Orders", "Orders will be listed here."}
	en.Areas.Products = AreaTexts{"Products", "Products will be listed here."}
	en.Areas.Customers = AreaTexts{"Customers", "Customers will be listed here."}
	en.Errors.NotFoundTitle, en.Errors.NotFoundText = "Page not found", "The page you are looking for does not exist or has moved."
	en.Errors.ServerTitle, en.Errors.ServerText = "Something went wrong", "That was our mistake. Please try again in a moment."
	en.Errors.ForbiddenTitle, en.Errors.ForbiddenText = "Not allowed", "Your role does not allow this."
	en.Errors.MethodTitle, en.Errors.MethodText = "Not possible here", "This address does not take that kind of request."
	en.Errors.Home = "Back to the dashboard"
	en.Status.Open, en.Status.Paid, en.Status.Shipped = "Open", "Paid", "Shipped"
	en.Status.Delivered, en.Status.Cancelled, en.Status.Refunded = "Delivered", "Cancelled", "Refunded"
	en.Role.Admin, en.Role.Staff, en.Role.Viewer = "Administrator", "Staff", "Read only"
	en.Problem.Required, en.Problem.TooLong = "Please fill in this field.", "This is too long."
	en.Problem.SKUFormat, en.Problem.Price = "Use letters and digits, a hyphen and a number, e.g. KAF-100.", "Enter an amount such as 12.50."
	en.Problem.Stock = "Enter a whole number, zero or more."

	de.Nav.Dashboard, de.Nav.Orders, de.Nav.Products, de.Nav.Customers = "Übersicht", "Bestellungen", "Produkte", "Kunden"
	de.Nav.Shop, de.Nav.Catalog = "Laden", "Sortiment"
	de.Soon.Title, de.Soon.Text = "Kommt bald", "Dieser Bereich ist noch nicht gebaut."
	de.Areas.Dashboard = AreaTexts{"Übersicht", "Hier erscheinen die Zahlen des Ladens."}
	de.Areas.Orders = AreaTexts{"Bestellungen", "Hier erscheinen die Bestellungen."}
	de.Areas.Products = AreaTexts{"Produkte", "Hier erscheinen die Produkte."}
	de.Areas.Customers = AreaTexts{"Kunden", "Hier erscheinen die Kunden."}
	de.Errors.NotFoundTitle, de.Errors.NotFoundText = "Seite nicht gefunden", "Die Seite gibt es nicht oder sie ist umgezogen."
	de.Errors.ServerTitle, de.Errors.ServerText = "Etwas ist schiefgegangen", "Das war unser Fehler. Bitte versuchen Sie es gleich noch einmal."
	de.Errors.ForbiddenTitle, de.Errors.ForbiddenText = "Nicht erlaubt", "Ihre Rolle erlaubt das nicht."
	de.Errors.MethodTitle, de.Errors.MethodText = "Hier nicht möglich", "Diese Adresse nimmt diese Art von Anfrage nicht an."
	de.Errors.Home = "Zurück zur Übersicht"
	de.Status.Open, de.Status.Paid, de.Status.Shipped = "Offen", "Bezahlt", "Versendet"
	de.Status.Delivered, de.Status.Cancelled, de.Status.Refunded = "Zugestellt", "Storniert", "Erstattet"
	de.Role.Admin, de.Role.Staff, de.Role.Viewer = "Administration", "Mitarbeit", "Nur Lesen"
	de.Problem.Required, de.Problem.TooLong = "Bitte füllen Sie dieses Feld aus.", "Das ist zu lang."
	de.Problem.SKUFormat, de.Problem.Price = "Buchstaben und Ziffern, ein Bindestrich und eine Nummer, z. B. KAF-100.", "Geben Sie einen Betrag wie 12,50 ein."
	de.Problem.Stock = "Geben Sie eine ganze Zahl ein, null oder mehr."

	en.Auth.Title = "Sign in to Kontor"
	en.Auth.Invalid, en.Auth.Locked = "The e-mail address or the password is wrong.", "Too many attempts. Please wait a moment and try again."
	en.Auth.EmailRequired, en.Auth.PasswordRequired = "Please enter your e-mail address.", "Please enter your password."
	en.Auth.SignedIn, en.Auth.SignedOut = "Signed in as %s.", "You are signed out."
	en.Auth.SignOut, en.Auth.UserMenu = "Sign out", "Account menu"
	en.Auth.DemoTitle, en.Auth.DemoText, en.Auth.DemoPassword = "Demo accounts", "Every account has its own role. All of them use the password", "Password"

	de.Auth.Title = "Bei Kontor anmelden"
	de.Auth.Invalid, de.Auth.Locked = "E-Mail-Adresse oder Passwort ist falsch.", "Zu viele Versuche. Bitte warten Sie einen Moment und versuchen Sie es erneut."
	de.Auth.EmailRequired, de.Auth.PasswordRequired = "Bitte geben Sie Ihre E-Mail-Adresse ein.", "Bitte geben Sie Ihr Passwort ein."
	de.Auth.SignedIn, de.Auth.SignedOut = "Angemeldet als %s.", "Sie sind abgemeldet."
	de.Auth.SignOut, de.Auth.UserMenu = "Abmelden", "Kontomenü"
	de.Auth.DemoTitle, de.Auth.DemoText, de.Auth.DemoPassword = "Demo-Konten", "Jedes Konto hat eine andere Rolle. Alle haben das Passwort", "Passwort"
}
