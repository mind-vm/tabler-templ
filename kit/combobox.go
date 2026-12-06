package kit

// ComboboxTexts are the texts of form.Combobox.
type ComboboxTexts struct {
	Placeholder string // the trigger while nothing is chosen and the Combobox has no Placeholder of its own
	Search      string // the search field's placeholder and name
	// Results is read out after each search ("5 results") and shown, in its Zero form, when nothing
	// matches; a Plural, fmt with the number.
	Results Plural
	Reason  string // names a disabled option's reason for screen readers, fmt with the reason: "Not available: %s"
}

var (
	comboboxEnglish = ComboboxTexts{Placeholder: "Select …", Search: "Search …",
		Results: Plural{Zero: "No results", One: "%d result", Other: "%d results"}, Reason: "Not available: %s"}
	comboboxGerman = ComboboxTexts{Placeholder: "Auswählen …", Search: "Suchen …",
		Results: Plural{Zero: "Keine Treffer", One: "%d Treffer", Other: "%d Treffer"}, Reason: "Nicht verfügbar: %s"}
)
