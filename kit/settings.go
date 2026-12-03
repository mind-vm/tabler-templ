package kit

// SettingsTexts are the texts of the theme settings panel's default sections (blocks/layout:
// AppearanceSectionIn and LayoutSectionIn): legends, hints and option labels. Group Messages.Settings.
// The font names are typefaces and stay as they are.
type SettingsTexts struct {
	Appearance, ColorScheme, SchemeHint                 string
	Auto, Light, Dark, DarkNav, Colored                 string
	Accent, AccentHint, Font, FontHint, Base, BaseHint  string
	Radius, RadiusHint                                  string
	Layout, Navigation, NavigationHint, Navbar, Sidebar string
	Width, WidthHint, Default, Fluid, Boxed             string
	NavbarBehavior, NavbarHint, Sticky                  string
	NavStyle, NavStyleHint, Attached, Floating          string
	Offcanvas, OffcanvasHint, SidebarHint               string
	Expanded, Folded, OnHover                           string
	Blue, Azure, Indigo, Purple, Pink, Red              string
	Orange, Yellow, Lime, Green, Teal, Cyan, Inverted   string
	Slate, Gray, Zinc, Neutral, Stone, Mist             string
}

var (
	settingsEnglish = SettingsTexts{Appearance: "Appearance", ColorScheme: "Color scheme", SchemeHint: "The page and its navigation, in one pick.",
		Auto: "Auto", Light: "Light", Dark: "Dark", DarkNav: "Dark nav", Colored: "Colored",
		Accent: "Accent color", AccentHint: "The accent color used across the app.", Font: "Font family", FontHint: "The typeface used across the app.",
		Base: "Theme base", BaseHint: "The gray palette behind every surface.", Radius: "Corner radius", RadiusHint: "How round corners are drawn.",
		Layout: "Layout", Navigation: "Navigation", NavigationHint: "Where the main menu lives.", Navbar: "Navbar", Sidebar: "Sidebar",
		Width: "Container width", WidthHint: "How wide the page content runs.", Default: "Default", Fluid: "Fluid", Boxed: "Boxed",
		NavbarBehavior: "Navbar behavior", NavbarHint: "Keep the navbar visible while scrolling.", Sticky: "Sticky",
		NavStyle: "Navigation style", NavStyleHint: "Attach the navigation to the edges, or let it float.", Attached: "Attached", Floating: "Floating",
		Offcanvas: "Offcanvas style", OffcanvasHint: "Attach side panels to the edges, or let them float.", SidebarHint: "How the sidebar behaves.",
		Expanded: "Expanded", Folded: "Folded", OnHover: "On hover",
		Blue: "Blue", Azure: "Azure", Indigo: "Indigo", Purple: "Purple", Pink: "Pink", Red: "Red",
		Orange: "Orange", Yellow: "Yellow", Lime: "Lime", Green: "Green", Teal: "Teal", Cyan: "Cyan", Inverted: "Inverted",
		Slate: "Slate", Gray: "Gray", Zinc: "Zinc", Neutral: "Neutral", Stone: "Stone", Mist: "Mist"}
	settingsGerman = SettingsTexts{Appearance: "Erscheinungsbild", ColorScheme: "Farbschema", SchemeHint: "Die Seite und ihre Navigation, mit einer Auswahl.",
		Auto: "Automatisch", Light: "Hell", Dark: "Dunkel", DarkNav: "Dunkle Navigation", Colored: "Farbig",
		Accent: "Akzentfarbe", AccentHint: "Die Akzentfarbe in der ganzen App.", Font: "Schriftfamilie", FontHint: "Die Schriftart in der ganzen App.",
		Base: "Farbbasis", BaseHint: "Die Graupalette hinter allen Flächen.", Radius: "Eckenradius", RadiusHint: "Wie rund die Ecken gezeichnet werden.",
		Layout: "Aufbau", Navigation: "Navigation", NavigationHint: "Wo das Hauptmenü steht.", Navbar: "Kopfleiste", Sidebar: "Seitenleiste",
		Width: "Inhaltsbreite", WidthHint: "Wie breit der Seiteninhalt läuft.", Default: "Standard", Fluid: "Volle Breite", Boxed: "Begrenzt",
		NavbarBehavior: "Verhalten der Kopfleiste", NavbarHint: "Die Kopfleiste beim Scrollen sichtbar lassen.", Sticky: "Fixiert",
		NavStyle: "Navigationsstil", NavStyleHint: "Die Navigation an den Rand setzen oder schweben lassen.", Attached: "Angedockt", Floating: "Schwebend",
		Offcanvas: "Stil der Seitenfenster", OffcanvasHint: "Seitenfenster an den Rand setzen oder schweben lassen.", SidebarHint: "Wie sich die Seitenleiste verhält.",
		Expanded: "Ausgeklappt", Folded: "Eingeklappt", OnHover: "Bei Mauskontakt",
		Blue: "Blau", Azure: "Azurblau", Indigo: "Indigo", Purple: "Violett", Pink: "Pink", Red: "Rot",
		Orange: "Orange", Yellow: "Gelb", Lime: "Limette", Green: "Grün", Teal: "Petrol", Cyan: "Türkis", Inverted: "Invertiert",
		Slate: "Schiefer", Gray: "Grau", Zinc: "Zink", Neutral: "Neutral", Stone: "Stein", Mist: "Nebel"}
)
