package kit

// CalendarTexts are the texts of the event calendar (package calendar), which FullCalendar would
// otherwise write from its own English or a locale bundle. English holds FullCalendar's defaults, so a
// page in English passes nothing to the script.
type CalendarTexts struct {
	Today    string // the button that jumps to today
	Month    string // the month view's button
	Week     string // the week view's button
	Day      string // the day view's button
	List     string // the list view's button
	AllDay   string // the header of the all-day row
	NoEvents string // the list view's empty text
	More     string // after "+3" on a day with more events than fit
}

var (
	calendarEnglish = CalendarTexts{Today: "today", Month: "month", Week: "week", Day: "day", List: "list",
		AllDay: "all-day", NoEvents: "No events to display", More: "more"}
	calendarGerman = CalendarTexts{Today: "Heute", Month: "Monat", Week: "Woche", Day: "Tag", List: "Liste",
		AllDay: "Ganztägig", NoEvents: "Keine Termine", More: "weitere"}
)
