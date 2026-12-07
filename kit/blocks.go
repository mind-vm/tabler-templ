package kit

// AuthTexts are the texts of package blocks/auth: the sign-in, sign-up, forgot-password, lock-screen and
// two-factor cards. Group Messages.Auth; an empty field falls back to English. The card's own props
// still override each text per call. Sign in, Password and Cancel are the flat fields of Messages.
type AuthTexts struct {
	Email               string // label of the user field
	EmailPlaceholder    string
	PasswordPlaceholder string
	Forgot              string // link beside the password label
	RememberDevice      string
	LoginTitle          string
	Or                  string // between the form and the social buttons
	CreateAccount       string // title and button of the sign-up card
	Name                string
	NamePlaceholder     string
	EnterEmail          string // placeholder of the sign-up and forgot-password email field
	TermsAgree          string // before the link: "Agree the terms and policy."
	TermsLink           string
	ForgotTitle         string
	ForgotIntro         string
	SendPassword        string
	LockTitle           string
	LockIntro           string
	LockPlaceholder     string
	Unlock              string
	CodeLabel           string // aria-label of the verification code
	CodeTitle           string
	RememberCodes       string
	Verify              string
}

// LayoutTexts are the texts of package blocks/layout: navbar, sidebar, footer, theme settings, the
// notification and app lists. Group Messages.Layout.
type LayoutTexts struct {
	TogglePrimary string // the navbar's burger
	ToggleSidebar string // the vertical navbar's burger
	PinSidebar    string
	UserMenu      string
	SearchHint    string // placeholder of the navbar search
	SearchSite    string // its aria-label
	NavPrimary    string // aria-label of the overflow menu
	NavSidebar    string
	NavFooter     string
	Customize     string // button that opens the theme settings
	SettingsTitle string
	SettingsText  string
	ResetChanges  string
	Save          string
	Notifications string
	Unread        string
	Read          string
	MyApps        string
	AppSettings   string
	EnableDark    string // tooltip of the theme toggle
	EnableLight   string
	// WorkspaceSwitcher.
	Workspaces       string // header of the menu
	SwitchWorkspace  string // aria-label of the button
	CreateWorkspace  string
	SearchWorkspaces string // placeholder and aria-label of the search
	NoWorkspaces     string // nothing matches the search
}

// FilterTexts are the texts of package blocks/search (range fields and the filter form's buttons).
type FilterTexts struct {
	From         string
	To           string
	Confirm      string
	ResetDefault string
}

// ModalsTexts are the texts of package blocks/modals: the delete confirmation and the password dialog.
type ModalsTexts struct {
	Delete          string
	AreYouSure      string
	DeleteText      string
	ItemsTitle      string
	ChangePassword  string
	CurrentPassword string
	EnterCurrent    string // placeholder of the current password
	NewPassword     string
	ConfirmPassword string
	PasswordHint    string
	Mismatch        string
	UpdatePassword  string
}

var (
	authEnglish = AuthTexts{Email: "Email address", EmailPlaceholder: "your@email.com", PasswordPlaceholder: "Your password",
		Forgot: "I forgot password", RememberDevice: "Remember me on this device", LoginTitle: "Login to your account", Or: "or",
		CreateAccount: "Create new account", Name: "Name", NamePlaceholder: "Enter name", EnterEmail: "Enter email",
		TermsAgree: "Agree the", TermsLink: "terms and policy", ForgotTitle: "Forgot password",
		ForgotIntro:  "Enter your email address and your password will be reset and emailed to you.",
		SendPassword: "Send me new password", LockTitle: "Account Locked", LockIntro: "Please enter your password to unlock your account",
		LockPlaceholder: "Password…", Unlock: "Unlock", CodeLabel: "Verification code", CodeTitle: "Authenticate Your Account",
		RememberCodes: "Don't ask for codes again on this device", Verify: "Verify"}
	authGerman = AuthTexts{Email: "E-Mail-Adresse", EmailPlaceholder: "ihre@email.de", PasswordPlaceholder: "Ihr Passwort",
		Forgot: "Passwort vergessen", RememberDevice: "Auf diesem Gerät angemeldet bleiben", LoginTitle: "Bei Ihrem Konto anmelden", Or: "oder",
		CreateAccount: "Neues Konto erstellen", Name: "Name", NamePlaceholder: "Namen eingeben", EnterEmail: "E-Mail-Adresse eingeben",
		TermsAgree: "Ich akzeptiere die", TermsLink: "Nutzungsbedingungen und Datenschutzerklärung", ForgotTitle: "Passwort vergessen",
		ForgotIntro:  "Geben Sie Ihre E-Mail-Adresse ein. Ihr Passwort wird zurückgesetzt und Ihnen per E-Mail zugeschickt.",
		SendPassword: "Neues Passwort senden", LockTitle: "Konto gesperrt", LockIntro: "Bitte geben Sie Ihr Passwort ein, um Ihr Konto zu entsperren",
		LockPlaceholder: "Passwort…", Unlock: "Entsperren", CodeLabel: "Bestätigungscode", CodeTitle: "Konto bestätigen",
		RememberCodes: "Auf diesem Gerät nicht erneut nach Codes fragen", Verify: "Bestätigen"}

	layoutEnglish = LayoutTexts{TogglePrimary: "Toggle primary navigation", ToggleSidebar: "Toggle sidebar navigation", PinSidebar: "Pin sidebar",
		UserMenu: "Open user menu", SearchHint: "Search…", SearchSite: "Search in website", NavPrimary: "Primary", NavSidebar: "Sidebar", NavFooter: "Footer",
		Customize: "Customize", SettingsTitle: "Make it your own", SettingsText: "Pick the look and layout. Your choices are saved in this browser.",
		ResetChanges: "Reset changes", Save: "Save", Notifications: "Notifications", Unread: "Unread", Read: "Read", MyApps: "My Apps",
		AppSettings: "App settings", EnableDark: "Enable dark mode", EnableLight: "Enable light mode",
		Workspaces: "Workspaces", SwitchWorkspace: "Switch workspace", CreateWorkspace: "Create workspace", SearchWorkspaces: "Search workspaces…",
		NoWorkspaces: "No workspace found."}
	layoutGerman = LayoutTexts{TogglePrimary: "Hauptnavigation ein- oder ausklappen", ToggleSidebar: "Seitennavigation ein- oder ausklappen", PinSidebar: "Seitenleiste anheften",
		UserMenu: "Benutzermenü öffnen", SearchHint: "Suchen…", SearchSite: "Auf der Website suchen", NavPrimary: "Hauptnavigation", NavSidebar: "Seitenleiste", NavFooter: "Fußbereich",
		Customize: "Anpassen", SettingsTitle: "Passen Sie es an", SettingsText: "Wählen Sie Aussehen und Aufbau. Ihre Auswahl wird in diesem Browser gespeichert.",
		ResetChanges: "Änderungen zurücksetzen", Save: "Speichern", Notifications: "Benachrichtigungen", Unread: "Ungelesen", Read: "Gelesen", MyApps: "Meine Apps",
		AppSettings: "App-Einstellungen", EnableDark: "Dunkelmodus aktivieren", EnableLight: "Hellmodus aktivieren",
		Workspaces: "Workspaces", SwitchWorkspace: "Workspace wechseln", CreateWorkspace: "Workspace erstellen", SearchWorkspaces: "Workspaces suchen…",
		NoWorkspaces: "Kein Workspace gefunden."}

	filterEnglish = FilterTexts{From: "from", To: "to", Confirm: "Confirm changes", ResetDefault: "Reset to defaults"}
	filterGerman  = FilterTexts{From: "von", To: "bis", Confirm: "Änderungen bestätigen", ResetDefault: "Auf Standard zurücksetzen"}

	modalsEnglish = ModalsTexts{Delete: "Delete", AreYouSure: "Are you sure?",
		DeleteText: "Do you really want to delete this item? This action cannot be undone.", ItemsTitle: "Items to be deleted:",
		ChangePassword: "Change password", CurrentPassword: "Current password", EnterCurrent: "Enter your current password",
		NewPassword: "New password", ConfirmPassword: "Confirm new password", PasswordHint: "Use 8 to 20 characters, with letters and numbers.",
		Mismatch: "Passwords do not match.", UpdatePassword: "Update password"}
	modalsGerman = ModalsTexts{Delete: "Löschen", AreYouSure: "Sind Sie sicher?",
		DeleteText: "Möchten Sie diesen Eintrag wirklich löschen? Diese Aktion kann nicht rückgängig gemacht werden.", ItemsTitle: "Zu löschende Einträge:",
		ChangePassword: "Passwort ändern", CurrentPassword: "Aktuelles Passwort", EnterCurrent: "Geben Sie Ihr aktuelles Passwort ein",
		NewPassword: "Neues Passwort", ConfirmPassword: "Neues Passwort bestätigen", PasswordHint: "Verwenden Sie 8 bis 20 Zeichen mit Buchstaben und Zahlen.",
		Mismatch: "Die Passwörter stimmen nicht überein.", UpdatePassword: "Passwort aktualisieren"}
)
