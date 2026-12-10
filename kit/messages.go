package kit

import (
	"context"
	"reflect"
)

// Messages are the few texts the kit renders itself (mostly aria-labels). An app sets them once per
// request with WithMessages; a component's own props still override them per call. The kit has no
// translation files: an app with several languages picks the Messages for the request's language.
type Messages struct {
	Close    string
	Pages    string
	PrevPage string
	NextPage string
	// Pagination with text labels, first/last links and page numbers ("Page 3").
	Previous  string
	Next      string
	First     string
	Last      string
	FirstPage string
	LastPage  string
	Page      string
	// Sidebar: the button that collapses it to icons (desktop) and the one that opens it (mobile).
	ToggleSidebar string
	OpenMenu      string
	// Blocks: list page (search, reset, "1–25 of 80", empty result) and page shell (breadcrumb label).
	Search      string
	SearchLabel string
	Reset       string
	Of          string
	NoResults   string
	Breadcrumbs string
	// Page shell: the link that skips to the content, first on the page.
	SkipToContent string
	// Language menu (blocks/language): the aria-label of its button.
	Language string
	// Page shell with partial navigation (shell.Boost): announced to screen readers when a page was swapped
	// in; fmt with the new title: "Page loaded: Customers".
	PageLoaded string
	// Detail block: the edit button, the dialog's cancel button and its hint for a section dialog.
	Edit        string
	Cancel      string
	SectionHint string
	// Row edit block: the hint above the rows and the buttons of a row.
	RowsHint  string
	SaveRow   string
	DeleteRow string
	AddRow    string
	// Package deadline: the time left or overdue, with the units (fmt with a number).
	DeadlineLeft    string // "%s left"
	DeadlineOverdue string // "overdue by %s"
	Minutes         string // "%d min"
	Hours           string // "%d h"
	Days            string // "%d days"
	DaysSince       string // days after DeadlineOverdue where the language needs another form; empty: Days
	DateTime        string // Go layout of a date with time, e.g. "02.01.2006, 15:04 Uhr" (GS-73)
	// Package upload: the buttons, the empty name and the hint over a drop area.
	ChooseFile string
	TakePhoto  string
	NoFile     string
	DropHere   string
	// Package flowit: the aria-label of the editor.
	FlowEditor string
	// Typed confirmation (detail.TypedConfirm): the label and the error, fmt with the word to type.
	TypeToConfirm string // "To confirm, type “%s”"
	TypedMismatch string // "Please type exactly: %s"
	// Package mark: text from outside and internal notes.
	MarkExternal string
	MarkInternal string
	// Create page and history.
	Create    string
	NoEntries string
	// Sign-in page.
	SignIn   string
	Username string
	Password string
	Remember string
	// Password field: the button that shows or hides the password.
	ShowPassword string
	HidePassword string
	// Password strength meter.
	PasswordStrength string
	// Read out after the label of a required field, e.g. " (required)".
	Required string
	// Split view and action bar: the back link on small screens, the inspector toggle, unsaved changes.
	Back           string
	ToggleDetails  string
	UnsavedChanges string
	// htmx: the message for a failed request whose details stay on the server, and for a lost connection.
	ErrorGeneric string
	Offline      string
	// htmx: the dialog for hx-confirm and hx-prompt (htmx.Setup): its title and its confirm button; Cancel
	// is above, TypeToConfirm the hint under the input of data-kit-confirm-match.
	ConfirmTitle string
	Confirm      string
	// Package trending: the hidden read-out before the change ("Increased by 9.5%").
	TrendUp   string
	TrendDown string
	TrendSame string
	// Tables (blocks/listpage): the hint after a sorted column's label, the phones' "Sort by" select, the
	// page size.
	SortBy      string
	SortedAsc   string
	SortedDesc  string
	RowsPerPage string
	// Tables: row selection and bulk actions. SelectedOf is a Plural for the ticked rows ("%d" is their
	// number, "{total}" the rows of the page): "2 of 25 selected".
	SelectAllPage  string
	SelectRow      string
	SelectedOf     Plural
	ClearSelection string
	// Yes confirms the question a bulk action asks in an MCP App (the sandbox has no dialogs); Cancel is above.
	Yes string
	// Tables: the status for screen readers while a list loads.
	Loading string
	// Components: the labels they fall back to when the prop is empty.
	MoreActions    string // card.Dropdown's button
	Slide          string // carousel indicator, followed by the number: "Slide 2"
	ColorValue     string // colorpicker's input
	Map            string // mapview's region
	DropzoneHint   string // dropzone's drop target, for keyboard users
	UploadFile     string // dropzone's fallback file input
	Progress       string // steps' list
	Sounds         string // sound.Toggle
	Copied         string // clipboard's feedback
	SelectDate     string // datepicker's placeholder
	Chart          string // chart/svg's label
	Help           string // form.Help's button
	ClearSignature string // signature's clear button
	Toggle         string // switchicon's button
	Rating         string // rating's select
	SelectRating   string // rating's empty option
	Step           string // steps/progress read-out of a step: "Step %d"
	StepCurrent    string // appended to it: " (current)"
	StepDone       string // " (completed)"
	RemoveItem     string // tag's remove button, fmt with the tag's text: "Remove %s"
	Complete       string // progress bar's read-out, fmt with the percentage: "%s Complete"
	OfTotal        string // progress segment's read-out: "%s of total"
	ScrollToLatest string // chat.ScrollAnchor's button
	// Package blocks/assistant: the assistant's own texts, a group of their own for their number.
	Assistant AssistantTexts
	// Calendar: the texts of package calendar.
	Calendar CalendarTexts
	// Command: the texts of package command (the command palette and its shortcut help).
	Command CommandTexts
	// Combobox: the texts of form.Combobox.
	Combobox ComboboxTexts
	// Time: the texts of form.TimeInput and TimeRange. Repeater: the texts of form.Repeater.
	Time     TimeTexts
	Repeater RepeaterTexts
	// App blocks: auth, layout, filter (blocks/search) and modals have groups of their own; the rest are single texts.
	Auth   AuthTexts
	Layout LayoutTexts
	Filter FilterTexts
	Modals ModalsTexts
	// APIKeys: the texts of package blocks/apikeys.
	APIKeys APIKeysTexts
	// Settings: the theme settings panel's default sections.
	Settings SettingsTexts
	// MCPApp: the texts of package mcpapp's bridge.
	MCPApp MCPAppTexts
	// Game: the texts of package blocks/game (levels, XP, and the blocks that follow).
	Game GameTexts
	// Cookie banner's link, legal page's headings, error page's title and button, the loader's heading,
	// and the CRM deals' button.
	LearnMore   string
	Permissions string
	Limitations string
	Conditions  string
	ErrorTitle  string
	TakeMeHome  string
	PageLoader  string
	DealActions string
}

// PluralForm is the grammatical number a count takes, after the CLDR plural categories.
type PluralForm int

const (
	PluralOther PluralForm = iota // the default form, and the only one many texts need
	PluralZero
	PluralOne
	PluralTwo
	PluralFew
	PluralMany
)

// Plural is a text with a form per count, e.g. {One: "%d source", Other: "%d sources"}. English and
// German fill One and Other (and Zero where it reads better: "No results"); a language with more forms
// fills Few and Many. A form left empty reads as Other. Use it for new texts that carry a number, so a
// count of 1 does not read "1 sources"; locale.Locale.N picks the form for the language.
type Plural struct {
	Zero, One, Two, Few, Many, Other string
}

// Form returns the text of form f, or Other when that form is empty.
func (p Plural) Form(f PluralForm) string {
	s := ""
	switch f {
	case PluralZero:
		s = p.Zero
	case PluralOne:
		s = p.One
	case PluralTwo:
		s = p.Two
	case PluralFew:
		s = p.Few
	case PluralMany:
		s = p.Many
	}
	if s == "" {
		return p.Other
	}
	return s
}

var (
	English = Messages{Close: "Close", Pages: "Pages", PrevPage: "Previous page", NextPage: "Next page",
		Previous: "Previous", Next: "Next", First: "First", Last: "Last", FirstPage: "First page", LastPage: "Last page", Page: "Page",
		ToggleSidebar: "Collapse or expand the sidebar", OpenMenu: "Open menu",
		Search: "Search", SearchLabel: "Search", Reset: "Reset", Of: "of", NoResults: "No results.", Breadcrumbs: "Breadcrumbs", SkipToContent: "Skip to content", Language: "Language", PageLoaded: "Page loaded: %s",
		Edit: "Edit", Cancel: "Cancel", SectionHint: "Only this section is saved.",
		RowsHint: "Each row is saved on its own.", SaveRow: "Save row", DeleteRow: "Delete row", AddRow: "Add",
		MarkExternal: "from outside", MarkInternal: "internal, never sent",
		ChooseFile: "Choose file", TakePhoto: "Take photo", NoFile: "No file chosen", DropHere: "Drop to upload", FlowEditor: "Flow editor",
		TypeToConfirm: "To confirm, type “%s”", TypedMismatch: "Please type exactly: %s",
		DeadlineLeft: "%s left", DeadlineOverdue: "overdue by %s", Minutes: "%d min", Hours: "%d h", Days: "%d days", DateTime: "2006-01-02 15:04",
		Create: "Create", NoEntries: "No entries.",
		SignIn: "Sign in", Username: "User name", Password: "Password", Remember: "Stay signed in",
		ShowPassword: "Show password", HidePassword: "Hide password", PasswordStrength: "Password strength",
		Required: " (required)",
		Back:     "Back", ToggleDetails: "Show or hide details", UnsavedChanges: "Unsaved changes",
		ErrorGeneric: "Something went wrong. Please try again.", Offline: "No connection to the server.",
		ConfirmTitle: "Please confirm", Confirm: "Confirm",
		TrendUp: "Increased by", TrendDown: "Decreased by", TrendSame: "No change,",
		SortBy: "Sort by", SortedAsc: "sorted ascending", SortedDesc: "sorted descending", RowsPerPage: "Rows per page",
		SelectAllPage: "Select all rows on this page", SelectRow: "Select row", ClearSelection: "Clear selection", Yes: "Yes", Loading: "Loading …",
		SelectedOf:  Plural{Zero: "None of {total} selected", One: "%d of {total} selected", Other: "%d of {total} selected"},
		MoreActions: "More actions", Slide: "Slide", ColorValue: "Color value", Map: "Map",
		DropzoneHint: "Click or drag files to upload", UploadFile: "Upload file", Progress: "Progress", Sounds: "Sounds",
		Copied: "Copied", SelectDate: "Select a date", Chart: "Chart", Help: "Help", ClearSignature: "Clear signature",
		Toggle: "Toggle", Rating: "Rating", SelectRating: "Select a rating", RemoveItem: "Remove %s", Complete: "%s Complete", OfTotal: "%s of total",
		ScrollToLatest: "Scroll to latest",
		Step:           "Step %d", StepCurrent: " (current)", StepDone: " (completed)",
		Assistant: assistantEnglish, Calendar: calendarEnglish, Command: commandEnglish, Combobox: comboboxEnglish, Time: timeEnglish, Repeater: repeaterEnglish,
		Auth: authEnglish, Layout: layoutEnglish, Filter: filterEnglish, Modals: modalsEnglish, Settings: settingsEnglish, Game: gameEnglish, MCPApp: mcpappEnglish, APIKeys: apiKeysEnglish,
		LearnMore: "Learn more", Permissions: "Permissions", Limitations: "Limitations", Conditions: "Conditions",
		ErrorTitle: "Oops… You just found an error page", TakeMeHome: "Take me home", PageLoader: "Page loader", DealActions: "Deal actions"}
	German = Messages{Close: "Schließen", Pages: "Seiten", PrevPage: "Vorige Seite", NextPage: "Nächste Seite",
		Previous: "Zurück", Next: "Weiter", First: "Erste", Last: "Letzte", FirstPage: "Erste Seite", LastPage: "Letzte Seite", Page: "Seite",
		ToggleSidebar: "Seitenleiste ein- oder ausklappen", OpenMenu: "Menü öffnen",
		Search: "Suchen", SearchLabel: "Suchen", Reset: "Zurücksetzen", Of: "von", NoResults: "Keine Treffer.", Breadcrumbs: "Brotkrumen", SkipToContent: "Zum Inhalt", Language: "Sprache", PageLoaded: "Seite geladen: %s",
		Edit: "Bearbeiten", Cancel: "Abbrechen", SectionHint: "Gespeichert wird nur dieser Abschnitt.",
		RowsHint: "Jede Zeile wird für sich gespeichert.", SaveRow: "Zeile speichern", DeleteRow: "Zeile löschen", AddRow: "Hinzufügen",
		MarkExternal: "von außen", MarkInternal: "intern, nie gesendet",
		ChooseFile: "Datei wählen", TakePhoto: "Foto aufnehmen", NoFile: "Keine Datei gewählt", DropHere: "Zum Hochladen loslassen", FlowEditor: "Ablauf-Editor",
		TypeToConfirm: "Zur Bestätigung „%s“ tippen", TypedMismatch: "Bitte genau so tippen: %s",
		DeadlineLeft: "noch %s", DeadlineOverdue: "überfällig seit %s", Minutes: "%d Min.", Hours: "%d Std.", Days: "%d Tage", DaysSince: "%d Tagen", DateTime: "02.01.2006, 15:04 Uhr",
		Create: "Anlegen", NoEntries: "Keine Einträge.",
		SignIn: "Anmelden", Username: "Benutzername", Password: "Passwort", Remember: "Angemeldet bleiben",
		ShowPassword: "Passwort zeigen", HidePassword: "Passwort verbergen", PasswordStrength: "Passwortstärke",
		Required: " (Pflichtfeld)",
		Back:     "Zurück", ToggleDetails: "Details ein- oder ausblenden", UnsavedChanges: "Ungespeicherte Änderungen",
		ErrorGeneric: "Etwas ist schiefgegangen. Bitte versuchen Sie es noch einmal.", Offline: "Keine Verbindung zum Server.",
		ConfirmTitle: "Bitte bestätigen", Confirm: "Bestätigen",
		TrendUp: "Gestiegen um", TrendDown: "Gesunken um", TrendSame: "Unverändert,",
		SortBy: "Sortieren nach", SortedAsc: "aufsteigend sortiert", SortedDesc: "absteigend sortiert", RowsPerPage: "Zeilen pro Seite",
		SelectAllPage: "Alle Zeilen dieser Seite auswählen", SelectRow: "Zeile auswählen", ClearSelection: "Auswahl aufheben", Yes: "Ja", Loading: "Wird geladen …",
		SelectedOf:  Plural{Zero: "Keine von {total} ausgewählt", One: "%d von {total} ausgewählt", Other: "%d von {total} ausgewählt"},
		MoreActions: "Weitere Aktionen", Slide: "Folie", ColorValue: "Farbwert", Map: "Karte",
		DropzoneHint: "Klicken Sie oder ziehen Sie Dateien zum Hochladen hierher", UploadFile: "Datei hochladen", Progress: "Fortschritt", Sounds: "Töne",
		Copied: "Kopiert", SelectDate: "Datum wählen", Chart: "Diagramm", Help: "Hilfe", ClearSignature: "Unterschrift löschen",
		Toggle: "Umschalten", Rating: "Bewertung", SelectRating: "Bewertung wählen", RemoveItem: "%s entfernen", Complete: "%s abgeschlossen", OfTotal: "%s vom Ganzen",
		ScrollToLatest: "Zum Neuesten",
		Step:           "Schritt %d", StepCurrent: " (aktuell)", StepDone: " (abgeschlossen)",
		Assistant: assistantGerman, Calendar: calendarGerman, Command: commandGerman, Combobox: comboboxGerman, Time: timeGerman, Repeater: repeaterGerman,
		Auth: authGerman, Layout: layoutGerman, Filter: filterGerman, Modals: modalsGerman, Settings: settingsGerman, Game: gameGerman, MCPApp: mcpappGerman, APIKeys: apiKeysGerman,
		LearnMore: "Mehr erfahren", Permissions: "Berechtigungen", Limitations: "Einschränkungen", Conditions: "Bedingungen",
		ErrorTitle: "Ups… Sie haben eine Fehlerseite gefunden", TakeMeHome: "Zur Startseite", PageLoader: "Seite lädt", DealActions: "Deal-Aktionen"}
)

type messagesKey struct{}

// WithMessages returns a context whose components render m. Fields that are empty fall back to English
// (a nested group field by field, a Plural as a whole) here, once per request, so T does no work and
// an app's own Messages keep working when a new version of the kit adds texts.
func WithMessages(ctx context.Context, m Messages) context.Context {
	fillEmpty(reflect.ValueOf(&m).Elem(), reflect.ValueOf(English))
	return context.WithValue(ctx, messagesKey{}, m)
}

// T returns the context's Messages, English by default.
func T(ctx context.Context) Messages {
	if m, ok := ctx.Value(messagesKey{}).(Messages); ok {
		return m
	}
	return English
}

// fillEmpty copies the texts of src into the empty strings of dst, walking nested structs. A Plural
// is empty, and copied, only when none of its forms is set: an empty Zero or Two is meant.
func fillEmpty(dst, src reflect.Value) {
	switch dst.Kind() {
	case reflect.String:
		if dst.String() == "" {
			dst.Set(src)
		}
	case reflect.Struct:
		if dst.Type() == reflect.TypeOf(Plural{}) {
			if dst.Interface().(Plural) == (Plural{}) {
				dst.Set(src)
			}
			return
		}
		for i := range dst.NumField() {
			if dst.Field(i).CanSet() {
				fillEmpty(dst.Field(i), src.Field(i))
			}
		}
	}
}

// Or returns s, or fallback when s is empty.
func Or(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}
