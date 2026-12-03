package game

import (
	"context"
	"time"

	"github.com/a-h/templ"

	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

// DayState is what a day of the week strip shows. Each state has its own glyph, so colour is never the only carrier.
type DayState string

const (
	DayDone   DayState = "done"   // active that day: a check
	DayMissed DayState = "missed" // not active: a cross
	DayFrozen DayState = "frozen" // skipped by a streak freeze: a snowflake
	DayToday  DayState = "today"  // today, not yet active: a flame in a ring
	DayFuture DayState = "future" // still to come: a dashed circle (also the zero value)
)

// Day is one day of the strip. The app gives the state; the kit writes the weekday from the locale.
type Day struct {
	Date  time.Time // the day; its weekday is the label
	State DayState
	// Today marks the current day with aria-current="date", also when it is already done. DayToday implies it.
	Today bool
}

// StreakProps describe a streak. The app computes the count and the days.
type StreakProps struct {
	Count, Best int
	Days        []Day // usually 7 (see Week); the order is the app's
	// AtRisk shows the hint that today's activity is missing, and lets the flame flicker.
	AtRisk     bool
	Card       bool
	Title      string // a heading of the card, optional
	Class      string
	Attributes templ.Attributes
}

// Week is the seven days of the week that holds today, starting with the locale's first weekday (Monday in
// German). state gives each day's state; where it returns the empty string, today is DayToday, a later day
// DayFuture and an earlier one DayMissed.
func Week(l locale.Locale, today time.Time, state func(day time.Time) DayState) []Day {
	back := (int(today.Weekday()) - int(l.FirstWeekday) + 7) % 7
	days := make([]Day, 7)
	for i := range days {
		d := time.Date(today.Year(), today.Month(), today.Day()-back+i, 0, 0, 0, 0, today.Location())
		isToday := d.Year() == today.Year() && d.YearDay() == today.YearDay()
		s := DayState("")
		if state != nil {
			s = state(d)
		}
		switch {
		case s != "":
		case isToday:
			s = DayToday
		case d.After(today):
			s = DayFuture
		default:
			s = DayMissed
		}
		days[i] = Day{Date: d, State: s, Today: isToday}
	}
	return days
}

func (d Day) isToday() bool { return d.Today || d.State == DayToday }

func (d Day) icon() string {
	switch d.State {
	case DayDone:
		return "ti-check"
	case DayMissed:
		return "ti-x"
	case DayFrozen:
		return "ti-snowflake"
	case DayToday:
		return "ti-flame"
	}
	return ""
}

func stateText(ctx context.Context, d Day) string {
	m := kit.T(ctx).Game
	switch d.State {
	case DayDone:
		return m.DayDone
	case DayMissed:
		return m.DayMissed
	case DayFrozen:
		return m.DayFrozen
	case DayToday:
		return m.DayToday
	}
	return m.DayFuture
}

// dayText is the read-out of a day: "Monday: completed", with "today" added to today's.
func dayText(ctx context.Context, d Day) string {
	s := locale.From(ctx).Weekdays[d.Date.Weekday()] + ": " + stateText(ctx, d)
	if d.Today && d.State != DayToday {
		s += ", " + kit.T(ctx).Game.DayToday
	}
	return s
}

func shortDay(ctx context.Context, d Day) string {
	return locale.From(ctx).WeekdaysShort[d.Date.Weekday()]
}

func dayState(d Day) string {
	if d.State == "" {
		return string(DayFuture)
	}
	return string(d.State)
}

func dayAttrs(d Day) templ.Attributes {
	if !d.isToday() {
		return nil
	}
	return templ.Attributes{"aria-current": "date"}
}

func streakText(ctx context.Context, p StreakProps) string {
	return locale.From(ctx).N(kit.T(ctx).Game.Streak, p.Count)
}

func bestText(ctx context.Context, p StreakProps) string {
	return locale.From(ctx).N(kit.T(ctx).Game.BestStreak, p.Best)
}

func streakClasses(p StreakProps) string {
	return kit.Classes("kit-game-streak", kit.If(p.Card, "card"), kit.If(p.AtRisk, "kit-game-risky"), p.Class)
}
