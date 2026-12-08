package kit

// TimeTexts are the texts of form.TimeInput and form.TimeRange.
type TimeTexts struct {
	From string // the first field of a range (its accessible name)
	To   string // the second field
	// OutOfRange is the validation message for a time outside Min and Max, fmt with the allowed range
	// ("09:00 – 18:00"); OffStep for a time that is not on the Step, fmt with the step ("15 min");
	// EndBeforeStart for a range whose end precedes its start; Invalid for text that is no time.
	OutOfRange     string
	OffStep        string
	EndBeforeStart string
	Invalid        string
}

// RepeaterTexts are the texts of form.Repeater.
type RepeaterTexts struct {
	Add        string // the add button
	Remove     string // a row's remove button, fmt with the row number: "Remove row %d"
	MoveUp     string // fmt with the row number: "Move row %d up"
	MoveDown   string
	Drag       string // the drag handle, fmt with the row number: "Drag row %d"
	Row        string // a row's label, fmt with its number: "Row %d"
	Added      string // read out after adding, fmt with the row number: "Row %d added"
	Removed    string // read out after removing, fmt with the row number
	Moved      string // read out after moving, fmt with the row number and the new position: "Row %d moved to position %d"
	MaxReached string // shown when no row can be added
}

var (
	timeEnglish = TimeTexts{From: "From", To: "To", OutOfRange: "Choose a time between %s.", OffStep: "Choose a time in steps of %s.",
		EndBeforeStart: "The end must not be before the start.", Invalid: "Enter a time as HH:MM."}
	timeGerman = TimeTexts{From: "Von", To: "Bis", OutOfRange: "Bitte eine Uhrzeit zwischen %s wählen.", OffStep: "Bitte eine Uhrzeit im Abstand von %s wählen.",
		EndBeforeStart: "Das Ende darf nicht vor dem Beginn liegen.", Invalid: "Bitte eine Uhrzeit als HH:MM eingeben."}

	repeaterEnglish = RepeaterTexts{Add: "Add row", Remove: "Remove row %d", MoveUp: "Move row %d up", MoveDown: "Move row %d down",
		Drag: "Drag row %d", Row: "Row %d", Added: "Row %d added", Removed: "Row %d removed",
		Moved: "Row %d moved to position %d", MaxReached: "No more rows can be added."}
	repeaterGerman = RepeaterTexts{Add: "Zeile hinzufügen", Remove: "Zeile %d entfernen", MoveUp: "Zeile %d nach oben", MoveDown: "Zeile %d nach unten",
		Drag: "Zeile %d verschieben", Row: "Zeile %d", Added: "Zeile %d hinzugefügt", Removed: "Zeile %d entfernt",
		Moved: "Zeile %d an Position %d verschoben", MaxReached: "Es können keine weiteren Zeilen hinzugefügt werden."}
)
