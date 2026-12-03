package kit

// GameTexts are the texts of package blocks/game: levels, XP and, in the later blocks, the leaderboard,
// achievements, streak and quests. Group Messages.Game; an empty field falls back to English. A block's own
// props still override a text per call. "Level" and "XP" stay English words in German, as they do in
// German games and apps.
type GameTexts struct {
	Level    string // the level's name and read-out, fmt with the number: "Level %s"
	XP       string // the unit of experience points: "XP"
	XPOf     string // progress in a level, fmt with the two numbers; the unit follows: "%s of %s" → "1,250 of 2,000 XP"
	ToNext   string // what is left, fmt with the amount (with its unit) and the next level: "%s to level %s"
	MaxLevel string // the top level, where there is no next one
	Total    string // lifetime points, fmt with the amount (with its unit): "%s total"

	Leaderboard string // the leaderboard's default title
	Podium      string // the label of the top three above the list: "Top 3"
	Rank        string // a place, read out, fmt with the number: "Rank %s"
	You         string // the label of the viewer's own row
	RankUp      string // before the places gained, read out: "Rank up by"
	RankDown    string // before the places lost, read out: "Rank down by"
	NoEntries   string // an empty leaderboard

	// Achievements.
	Achievements string // the list's label
	Earned       string // an earned achievement
	EarnedOn     string // an earned achievement with its date, fmt with the date: "Earned on %s"
	Locked       string // an achievement not earned yet
	Secret       string // the title of a secret one that is not earned
	SecretHint   string // its text
	New          string // the ribbon on a fresh achievement
	ShareOf      string // the share of members who have it, fmt with the percentage: "%s of members have this"
	EarnedCount  string // fmt with earned and total: "%s of %s earned"
	ProgressOf   string // progress toward a goal, fmt with the two numbers: "%s of %s"
	Rarity       RarityTexts

	Streak     Plural // the day count of a streak, with the count as %d: "12-day streak"; Zero: "No streak yet"
	BestStreak Plural // the record, with the count as %d: "Best: 30 days"
	AtRisk     string // the hint when today's activity is still missing
	ThisWeek   string // the label of the week strip
	DayDone    string // a day's state, read out after the weekday: "Monday: completed"
	DayMissed  string
	DayFrozen  string
	DayToday   string
	DayFuture  string

	// Celebrate.
	YouWin       string // the title of a win
	LevelUp      string // the title of a level-up
	LevelReached string // its text, fmt with the level: "You reached level %s"
	Unlocked     string // the title of an unlocked achievement
	Birthday     string // the title of a birthday card
	Continue     string // the default action's label
}

// RarityTexts are the names of the rarities of an achievement.
type RarityTexts struct{ Common, Rare, Epic, Legendary string }

var (
	gameEnglish = GameTexts{Level: "Level %s", XP: "XP", XPOf: "%s of %s", ToNext: "%s to level %s", MaxLevel: "Max level", Total: "%s total",
		Achievements: "Achievements", Earned: "Earned", EarnedOn: "Earned on %s", Locked: "Locked", Secret: "Hidden achievement", SecretHint: "Keep playing to find out.",
		New: "New", ShareOf: "%s of members have this", EarnedCount: "%s of %s earned", ProgressOf: "%s of %s",
		Rarity:      RarityTexts{Common: "Common", Rare: "Rare", Epic: "Epic", Legendary: "Legendary"},
		Leaderboard: "Leaderboard", Podium: "Top 3", Rank: "Rank %s", You: "You", RankUp: "Rank up by", RankDown: "Rank down by", NoEntries: "No entries yet",
		Streak: Plural{Zero: "No streak yet", One: "%d-day streak", Other: "%d-day streak"}, BestStreak: Plural{One: "Best: %d day", Other: "Best: %d days"},
		AtRisk: "Be active today to keep your streak", ThisWeek: "This week", DayDone: "completed", DayMissed: "missed", DayFrozen: "streak freeze", DayToday: "today", DayFuture: "upcoming",
		YouWin: "You won!", LevelUp: "Level up!", LevelReached: "You reached level %s", Unlocked: "Achievement unlocked", Birthday: "Happy birthday!", Continue: "Continue"}
	gameGerman = GameTexts{Level: "Level %s", XP: "XP", XPOf: "%s von %s", ToNext: "Noch %s bis Level %s", MaxLevel: "Höchstes Level", Total: "%s insgesamt",
		Achievements: "Erfolge", Earned: "Erreicht", EarnedOn: "Erreicht am %s", Locked: "Gesperrt", Secret: "Geheimer Erfolg", SecretHint: "Spielen Sie weiter, um ihn zu entdecken.",
		New: "Neu", ShareOf: "%s der Mitglieder haben diesen Erfolg", EarnedCount: "%s von %s erreicht", ProgressOf: "%s von %s",
		Rarity:      RarityTexts{Common: "Gewöhnlich", Rare: "Selten", Epic: "Episch", Legendary: "Legendär"},
		Leaderboard: "Bestenliste", Podium: "Top 3", Rank: "Platz %s", You: "Sie", RankUp: "Aufgestiegen um", RankDown: "Abgestiegen um", NoEntries: "Noch keine Einträge",
		Streak: Plural{Zero: "Noch keine Serie", One: "%d Tag in Folge", Other: "%d Tage in Folge"}, BestStreak: Plural{One: "Rekord: %d Tag", Other: "Rekord: %d Tage"},
		AtRisk: "Bleiben Sie heute aktiv, um Ihre Serie zu halten", ThisWeek: "Diese Woche", DayDone: "erledigt", DayMissed: "verpasst", DayFrozen: "Serienschutz", DayToday: "heute", DayFuture: "folgt noch",
		YouWin: "Gewonnen!", LevelUp: "Neues Level!", LevelReached: "Sie haben Level %s erreicht", Unlocked: "Erfolg freigeschaltet", Birthday: "Alles Gute zum Geburtstag!", Continue: "Weiter"}
)
