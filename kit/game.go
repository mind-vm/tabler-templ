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
}

var (
	gameEnglish = GameTexts{Level: "Level %s", XP: "XP", XPOf: "%s of %s", ToNext: "%s to level %s", MaxLevel: "Max level", Total: "%s total"}
	gameGerman  = GameTexts{Level: "Level %s", XP: "XP", XPOf: "%s von %s", ToNext: "Noch %s bis Level %s", MaxLevel: "Höchstes Level", Total: "%s insgesamt"}
)
