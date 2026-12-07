package kit

// APIKeysTexts are the texts of package blocks/apikeys: the key list, the dialog that creates a key,
// the one-time display of the new key and the confirmation before a key is revoked. Group
// Messages.APIKeys; an empty field falls back to English. The block's own props override a text per call.
type APIKeysTexts struct {
	Title           string // heading of the list
	Subtitle        string // under it
	Create          string // button that opens the create dialog and its submit button
	CreateTitle     string // title of the create dialog
	Name            string // label of the name field
	NamePlaceholder string
	NameHint        string
	Scopes          string // label of the scopes group
	Expires         string // label of the expiry field
	ExpiresNever    string // option: the key does not expire
	Expires30       string
	Expires90       string
	Expires365      string
	ColName         string // the list's column labels (shown from md up)
	ColScopes       string
	ColCreated      string
	ColLastUsed     string
	ColExpires      string
	NeverUsed       string // "Never used"
	NoExpiry        string // "No expiry"
	Expired         string // badge of an expired key
	Ago             string // fmt with a span: "%s ago"
	In              string // fmt with a span: "in %s"
	Revoke          string // button and confirm button of the revoke dialog
	RevokeLabel     string // aria-label of a row's revoke button, fmt with the key's name: "Revoke key %s"
	RevokeTitle     string
	RevokeText      string // fmt with the key's name
	EmptyTitle      string
	EmptyText       string
	CreatedTitle    string // title of the one-time display
	CreatedWarning  string
	KeyLabel        string // aria-label of the field that holds the new key
	Copy            string
	Done            string
	Keys            string // aria-label of the list
}

var (
	apiKeysEnglish = APIKeysTexts{Title: "API keys", Subtitle: "Keys let your own code call the API. Keep them secret.",
		Create: "Create key", CreateTitle: "Create a new key", Name: "Name", NamePlaceholder: "e.g. Production server",
		NameHint: "Helps you recognise the key later.", Scopes: "Permissions", Expires: "Expires",
		ExpiresNever: "Never", Expires30: "In 30 days", Expires90: "In 90 days", Expires365: "In 1 year",
		ColName: "Key", ColScopes: "Permissions", ColCreated: "Created", ColLastUsed: "Last used", ColExpires: "Expires",
		NeverUsed: "Never used", NoExpiry: "No expiry", Expired: "Expired", Ago: "%s ago", In: "in %s",
		Revoke: "Revoke", RevokeLabel: "Revoke key %s", RevokeTitle: "Revoke this key?",
		RevokeText: "Everything that uses “%s” stops working at once. This cannot be undone.",
		EmptyTitle: "No API keys yet", EmptyText: "Create a key to let your own code call the API.",
		CreatedTitle: "Your new key", CreatedWarning: "Copy the key now. For your safety it is shown only once and cannot be displayed again.",
		KeyLabel: "New API key", Copy: "Copy", Done: "Done", Keys: "API keys"}
	apiKeysGerman = APIKeysTexts{Title: "API-Schlüssel", Subtitle: "Mit Schlüsseln ruft Ihr eigener Code die API auf. Halten Sie sie geheim.",
		Create: "Schlüssel erstellen", CreateTitle: "Neuen Schlüssel erstellen", Name: "Name", NamePlaceholder: "z. B. Produktivserver",
		NameHint: "Hilft Ihnen, den Schlüssel später wiederzuerkennen.", Scopes: "Berechtigungen", Expires: "Läuft ab",
		ExpiresNever: "Nie", Expires30: "In 30 Tagen", Expires90: "In 90 Tagen", Expires365: "In 1 Jahr",
		ColName: "Schlüssel", ColScopes: "Berechtigungen", ColCreated: "Erstellt", ColLastUsed: "Zuletzt benutzt", ColExpires: "Läuft ab",
		NeverUsed: "Nie benutzt", NoExpiry: "Läuft nicht ab", Expired: "Abgelaufen", Ago: "vor %s", In: "in %s",
		Revoke: "Widerrufen", RevokeLabel: "Schlüssel %s widerrufen", RevokeTitle: "Diesen Schlüssel widerrufen?",
		RevokeText: "Alles, was „%s“ verwendet, funktioniert sofort nicht mehr. Das lässt sich nicht rückgängig machen.",
		EmptyTitle: "Noch keine API-Schlüssel", EmptyText: "Erstellen Sie einen Schlüssel, damit Ihr eigener Code die API aufrufen kann.",
		CreatedTitle: "Ihr neuer Schlüssel", CreatedWarning: "Kopieren Sie den Schlüssel jetzt. Zu Ihrer Sicherheit wird er nur einmal angezeigt und kann nicht erneut angezeigt werden.",
		KeyLabel: "Neuer API-Schlüssel", Copy: "Kopieren", Done: "Fertig", Keys: "API-Schlüssel"}
)
