package kit

// CommandTexts are the texts of the command palette (package command).
type CommandTexts struct {
	Label       string // the dialog's name for screen readers
	Placeholder string // the search field, and the text of command.Trigger
	// Results is read out after each search ("5 results"); a Plural, fmt with the number.
	Results   Plural
	Recent    string // the heading of the items opened last
	Searching string // read out while a Source answers
	Navigate  string // footer hint after the arrow keys
	Open      string // footer hint after Enter
	// Keyboard shortcuts (command.Shortcuts): the dialog's title, the help entry, the palette's own entry, and
	// the names of the keys that differ by platform (on a Mac the script writes ⌘ ⇧ ⌥ instead).
	ShortcutsTitle string
	ShowShortcuts  string
	OpenPalette    string
	KeyCtrl        string
	KeyShift       string
	KeyAlt         string
}

var (
	commandEnglish = CommandTexts{Label: "Command palette", Placeholder: "Search or jump to …",
		Results: Plural{Zero: "No results", One: "%d result", Other: "%d results"},
		Recent:  "Recent", Searching: "Searching …", Navigate: "Navigate", Open: "Open",
		ShortcutsTitle: "Keyboard shortcuts", ShowShortcuts: "Show keyboard shortcuts", OpenPalette: "Open the command palette",
		KeyCtrl: "Ctrl", KeyShift: "Shift", KeyAlt: "Alt"}
	commandGerman = CommandTexts{Label: "Befehlspalette", Placeholder: "Suchen oder springen zu …",
		Results: Plural{Zero: "Keine Treffer", One: "%d Treffer", Other: "%d Treffer"},
		Recent:  "Zuletzt geöffnet", Searching: "Suche läuft …", Navigate: "Wählen", Open: "Öffnen",
		ShortcutsTitle: "Tastenkürzel", ShowShortcuts: "Tastenkürzel anzeigen", OpenPalette: "Befehlspalette öffnen",
		KeyCtrl: "Strg", KeyShift: "Umschalt", KeyAlt: "Alt"}
)
