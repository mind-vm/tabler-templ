package kit

// AssistantTexts are the texts package blocks/assistant renders: the composer, the steps, the questions
// the agent asks, the result blocks and the interactive parts. They are the group Messages.Assistant, so
// locale.With sets them with the rest; an empty field falls back to English. blocks/assistant.Texts is this type.
type AssistantTexts struct {
	Placeholder   string // the composer's placeholder
	Send          string
	Working       string
	Revised       string // badge on a replaced block
	NoRows        string
	RowsShown     string // fmt with the shown and the total count: "Showing %d of %s rows."
	Unknown       string // title of a block of unknown type, before the type
	Script        string // a step's title, before its number
	Ran           string
	Retried       string // a step whose result is an error
	Failed        string // title of Failure
	Asking        string
	SendAnswers   string
	Yes           string
	No            string
	Other         string
	OtherHint     string
	YourAnswer    string
	ChooseSeveral string
	YouAnswered   string
	MissingAnswer string // fmt with the question: "Answer “%s” first."
	Usage         string // fmt with steps, prompt and completion tokens, blocks
	Thinking      string // a running Thinking's title
	ThoughtFor    string // fmt with the duration: "Thought for %s"
	Sources       string // fmt with the count: "%d sources"
	FollowUps     string
	ToolCalls     string // fmt with the count: "%d tool calls"
	Copy          string
	Copied        string
	Chunks        string // fmt with the count: "%d chunks"
	Characters    string // fmt with the count: "%d characters"
	Insights      string
	Of            string // fmt with the position and the count: "%d / %d"
	Previous      string
	Next          string
	Accept        string
	Alternatives  string
	Confidence    string // fmt with Texts.High, Medium or Low: "%s confidence"
	High          string
	Medium        string
	Low           string
	Chose         string // a decided Recommendation, before the choice
	Skip          string
	Continue      string
	Back          string
	Skipped       string
	Reject        string
	AcceptAll     string
	RejectAll     string
	Accepted      string
	Rejected      string
	Pending       string // fmt with the count: "%d pending"
	Model         string // aria-label of the model picker
	Selection     string // aria-label of the selection toolbar
	Context       string // title of a context block without one
	Screen        string // title of a screen block without one
	ActionOpen    string // an action card's title, before the action's: "Open page"
	ActionFill    string
	ActionShow    string
	RunAgain      string // the card's button
	Filled        string // banner over a form the assistant filled in
	NotOnPage     string // fmt with the action's title: "%s is not on this page."
	NotFilled     string // fmt with the fields: "Not filled in: %s. Please enter by hand."
	Unchanged     string // the form already held the values
	Refused       string // ActionRefused's title, before the action's name
	// Read-out of a stats block's trend, hidden, before the change: "Increased by", "Decreased by",
	// "No change,".
	Up   string
	Down string
	Same string
	// Attachments of the composer.
	Attach       string // the paperclip button's label
	RemoveFile   string // fmt with the file name: "Remove %s"
	DropFiles    string // shown over the composer while files are dragged over it
	FileTooLarge string // fmt with the file name and the limit: "%s is larger than %s."
	TooManyFiles string // fmt with the limit: "At most %d files."
	Attached     string // fmt with the count: "%d files attached" (read out)
	// Tasks.
	TasksDone    string // fmt with the finished and the total count: "%d of %d"
	TaskPending  string // read out before a task's title
	TaskRunning  string
	TaskDone     string
	TaskFailed   string
	StreamingNow string // aria-label of the answer while it is written
}

// assistantEnglish and assistantGerman are Messages.Assistant of English and German.
var assistantEnglish = AssistantTexts{
	Placeholder:   "Ask something…",
	Send:          "Send",
	Working:       "working",
	Revised:       "revised",
	NoRows:        "No rows.",
	RowsShown:     "Showing %d of %s rows.",
	Unknown:       "Unrecognised block: ",
	Script:        "Script",
	Ran:           "ran",
	Retried:       "error → retried",
	Failed:        "The run failed",
	Asking:        "The agent is asking",
	SendAnswers:   "Send answers",
	Yes:           "Yes",
	No:            "No",
	Other:         "Other…",
	OtherHint:     "Type your own answer",
	YourAnswer:    "Your answer",
	ChooseSeveral: " (choose several)",
	YouAnswered:   "You answered",
	MissingAnswer: "Answer “%s” first.",
	Usage:         "%d steps · %d+%d tokens · %d blocks",
	Thinking:      "Thinking",
	ThoughtFor:    "Thought for %s",
	Sources:       "%d sources",
	FollowUps:     "Follow-ups",
	ToolCalls:     "%d tool calls",
	Copy:          "Copy",
	Copied:        "Copied",
	Chunks:        "%d chunks",
	Characters:    "%d characters",
	Insights:      "Insights",
	Of:            "%d / %d",
	Previous:      "Previous",
	Next:          "Next",
	Accept:        "Accept",
	Alternatives:  "Alternatives",
	Confidence:    "%s confidence",
	High:          "High",
	Medium:        "Medium",
	Low:           "Low",
	Chose:         "You chose",
	Skip:          "Skip",
	Continue:      "Continue",
	Back:          "Back",
	Skipped:       "skipped",
	Reject:        "Reject",
	AcceptAll:     "Accept all",
	RejectAll:     "Reject all",
	Accepted:      "Accepted",
	Rejected:      "Rejected",
	Pending:       "%d pending",
	Model:         "Model",
	Selection:     "Ask about the selection",
	Context:       "Context",
	Screen:        "Agent's screen",
	ActionOpen:    "Open page",
	ActionFill:    "Fill in",
	ActionShow:    "Show",
	RunAgain:      "Run again",
	Filled:        "Filled in by the assistant: check the values and save yourself.",
	NotOnPage:     "%s is not on this page.",
	NotFilled:     "Not filled in: %s. Please enter by hand.",
	Unchanged:     "The form already holds these values; nothing changed.",
	Refused:       "Not allowed",
	Up:            "Increased by",
	Down:          "Decreased by",
	Same:          "No change,",
	Attach:        "Attach files",
	RemoveFile:    "Remove %s",
	DropFiles:     "Drop files to attach them",
	FileTooLarge:  "%s is larger than %s.",
	TooManyFiles:  "At most %d files.",
	Attached:      "%d files attached",
	TasksDone:     "%d of %d",
	TaskPending:   "Pending",
	TaskRunning:   "Running",
	TaskDone:      "Done",
	TaskFailed:    "Failed",
	StreamingNow:  "Answer is being written",
}

var assistantGerman = AssistantTexts{
	Placeholder:   "Frage stellen …",
	Send:          "Senden",
	Working:       "arbeitet",
	Revised:       "überarbeitet",
	NoRows:        "Keine Zeilen.",
	RowsShown:     "%d von %s Zeilen.",
	Unknown:       "Unbekannter Baustein: ",
	Script:        "Skript",
	Ran:           "gelaufen",
	Retried:       "Fehler → wiederholt",
	Failed:        "Der Lauf ist fehlgeschlagen",
	Asking:        "Der Assistent fragt",
	SendAnswers:   "Antworten senden",
	Yes:           "Ja",
	No:            "Nein",
	Other:         "Andere …",
	OtherHint:     "Eigene Antwort eingeben",
	YourAnswer:    "Ihre Antwort",
	ChooseSeveral: " (mehrere möglich)",
	YouAnswered:   "Ihre Antwort",
	MissingAnswer: "Bitte zuerst „%s“ beantworten.",
	Usage:         "%d Schritte · %d+%d Tokens · %d Bausteine",
	Thinking:      "Denkt nach",
	ThoughtFor:    "Nachgedacht für %s",
	Sources:       "%d Quellen",
	FollowUps:     "Weitere Fragen",
	ToolCalls:     "%d Abfragen",
	Copy:          "Kopieren",
	Copied:        "Kopiert",
	Chunks:        "%d Abschnitte",
	Characters:    "%d Zeichen",
	Insights:      "Hinweise",
	Of:            "%d / %d",
	Previous:      "Zurück",
	Next:          "Weiter",
	Accept:        "Übernehmen",
	Alternatives:  "Alternativen",
	Confidence:    "Sicherheit: %s",
	High:          "hoch",
	Medium:        "mittel",
	Low:           "gering",
	Chose:         "Gewählt",
	Skip:          "Überspringen",
	Continue:      "Weiter",
	Back:          "Zurück",
	Skipped:       "übersprungen",
	Reject:        "Ablehnen",
	AcceptAll:     "Alle übernehmen",
	RejectAll:     "Alle ablehnen",
	Accepted:      "Übernommen",
	Rejected:      "Abgelehnt",
	Pending:       "%d offen",
	Model:         "Modell",
	Selection:     "Zur Auswahl fragen",
	Context:       "Kontext",
	Screen:        "Bildschirm des Assistenten",
	ActionOpen:    "Seite öffnen",
	ActionFill:    "Ausfüllen",
	ActionShow:    "Zeigen",
	RunAgain:      "Noch einmal",
	Filled:        "Vom Assistenten ausgefüllt: Bitte prüfen Sie die Werte und speichern Sie selbst.",
	NotOnPage:     "%s ist nicht auf dieser Seite.",
	NotFilled:     "Nicht ausgefüllt: %s. Bitte von Hand eintragen.",
	Unchanged:     "Das Formular hatte diese Werte schon; nichts geändert.",
	Refused:       "Nicht erlaubt",
	Up:            "Gestiegen um",
	Down:          "Gesunken um",
	Same:          "Unverändert,",
	Attach:        "Dateien anhängen",
	RemoveFile:    "%s entfernen",
	DropFiles:     "Dateien hier ablegen, um sie anzuhängen",
	FileTooLarge:  "%s ist größer als %s.",
	TooManyFiles:  "Höchstens %d Dateien.",
	Attached:      "%d Dateien angehängt",
	TasksDone:     "%d von %d",
	TaskPending:   "Offen",
	TaskRunning:   "Läuft",
	TaskDone:      "Erledigt",
	TaskFailed:    "Fehlgeschlagen",
	StreamingNow:  "Antwort wird geschrieben",
}
