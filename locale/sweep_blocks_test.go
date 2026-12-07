package locale_test

import (
	"net/url"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/avatar"
	"github.com/mind-vm/tabler-templ/blocks/apikeys"
	"github.com/mind-vm/tabler-templ/blocks/auth"
	"github.com/mind-vm/tabler-templ/blocks/billing"
	"github.com/mind-vm/tabler-templ/blocks/cookie"
	"github.com/mind-vm/tabler-templ/blocks/crm"
	"github.com/mind-vm/tabler-templ/blocks/errorpage"
	"github.com/mind-vm/tabler-templ/blocks/game"
	"github.com/mind-vm/tabler-templ/blocks/landing"
	"github.com/mind-vm/tabler-templ/blocks/layout"
	"github.com/mind-vm/tabler-templ/blocks/legal"
	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/blocks/modals"
	"github.com/mind-vm/tabler-templ/blocks/search"
	"github.com/mind-vm/tabler-templ/locale"
)

// The app blocks' cases for the German sweep (see sweep_test.go): auth, layout, modals, error page, search,
// legal, cookie banner, the page shells and the CRM deals' button. The Tabler-preview sample blocks
// (crypto, maps, marketing, music, ...) are not here: their texts are content the caller replaces.
func init() {
	entries := []layout.Entry{{Title: "Home", Href: "/", Active: true}, {Title: "Orders", Href: "/o"}}
	for name, c := range map[string]templ.Component{
		"auth signin card":       auth.SignInCard(auth.SignInCardProps{Providers: []auth.Provider{{Label: "Google", Href: "/g"}}, Form: auth.SignInFormProps{Action: "/in", ForgotHref: "/f"}}),
		"auth signup card":       auth.SignUpCard(auth.SignUpCardProps{Action: "/up", TermsHref: "/t"}),
		"auth forgot card":       auth.ForgotPasswordCard(auth.ForgotPasswordCardProps{Action: "/f"}),
		"auth lock card":         auth.LockCard(auth.LockCardProps{Action: "/l", Name: "Ada"}),
		"auth verify card":       auth.VerifyCard(auth.VerifyCardProps{Action: "/v", RememberName: "r"}),
		"auth page":              children(auth.Page(auth.PageProps{Title: "T"}), "<p>x</p>"),
		"layout page":            children(layout.Page(layout.PageProps{Title: "T"}), "<p>x</p>"),
		"layout navbar":          layout.Navbar(layout.NavbarProps{Search: layout.Search(layout.SearchProps{})}, entries),
		"layout sidebar":         layout.Sidebar(layout.SidebarProps{}, entries),
		"layout user menu":       layout.UserMenu(layout.UserProps{Name: "Ada"}),
		"layout footer":          layout.Footer(layout.FooterProps{Links: []layout.Link{{Text: "Imprint", Href: "/i"}}}),
		"layout settings":        layout.ThemeSettings(layout.ThemeSettingsProps{}),
		"layout notifications":   layout.Notifications(layout.NotificationsProps{}, []layout.Notification{{Title: "A", Href: "/a", Unread: true}, {Title: "B"}}),
		"layout apps":            layout.Apps(layout.AppsProps{SettingsHref: "/s"}, []layout.App{{Name: "Mail", Href: "/m"}}),
		"layout workspaces":      layout.WorkspaceSwitcher(layout.WorkspaceSwitcherProps{SearchFrom: 1, CreateHref: "/new"}, []layout.Workspace{{Name: "Acme", Plan: "Pro", Active: true}, {Name: "Beta", Href: "/b"}}),
		"apikeys list":           apikeys.List(apikeys.ListProps{RevokeURL: func(apikeys.Key) string { return "/r" }}, []apikeys.Key{{ID: "1", Name: "Prod", Prefix: "sk_live", Last4: "a1b2", Scopes: []string{"read"}, CreatedAt: time.Now()}}),
		"apikeys empty":          apikeys.List(apikeys.ListProps{}, nil),
		"apikeys create":         apikeys.CreateDialog(apikeys.CreateProps{Action: "/k", Scopes: []apikeys.Scope{{Value: "read", Label: "Lesen"}}}),
		"apikeys created":        apikeys.Created(apikeys.CreatedProps{Name: "Prod", Secret: "sk_live_x"}),
		"layout theme toggle":    layout.ThemeToggle(layout.ThemeToggleProps{URL: &url.URL{Path: "/"}}),
		"modals delete":          modals.ConfirmDelete(modals.ConfirmDeleteProps{Frame: modals.Frame{ID: "d"}, Items: []string{"A"}}),
		"modals password":        modals.ChangePassword(modals.ChangePasswordProps{Frame: modals.Frame{ID: "p"}, Action: "/p"}),
		"search filters":         search.Filters(search.FiltersProps{}),
		"search range":           search.Range(search.RangeProps{Title: "Price", FromName: "a", ToName: "b"}),
		"search buttons":         search.Buttons(search.ButtonsProps{}),
		"legal license":          legal.LicenseSummary(legal.LicenseProps{Permissions: []legal.Term{{Text: "Use"}}, Limitations: []legal.Term{{Text: "Liability"}}, Conditions: []legal.Term{{Text: "Notice"}}}),
		"cookie banner":          cookie.Banner(cookie.BannerProps{Text: templ.Raw("We use cookies"), LearnHref: "/c", Show: true}),
		"crm deals":              crm.Deals(crm.DealsProps{}, []crm.Deal{{Company: "Deal"}}),
		"errorpage":              children(errorpage.Page(errorpage.Props{Title: "T"}, errorpage.Error{Code: "404"}), ""),
		"errorpage loader":       errorpage.LoaderPage(errorpage.Props{Title: "T"}, errorpage.LoaderProps{}),
		"landing":                children(landing.Page(landing.Props{AppName: "Acme"}), "<p>x</p>"),
		"listpage loading":       listpage.Loading(sweepList("/x"), listpage.TableProps{Caption: "Kunden"}, 3),
		"checkout":               billing.CheckoutPage(billing.CheckoutProps{Title: "T"}),
		"game level":             game.Level(game.LevelProps{Level: 3, XP: 40, Need: 100, Title: "Rookie", Total: 340}),
		"game level max":         game.Level(game.LevelProps{Level: 9, Need: 0, Total: 9000, Size: game.SizeLarge}),
		"game badge":             game.LevelBadge(3),
		"game leaderboard":       game.Leaderboard(game.LeaderboardProps{Podium: true, Card: true, Self: &game.Entry{Rank: 9, Name: "Ada", Score: 10, Change: 2}}, []game.Entry{{Name: "A", Score: 5, Change: -1}, {Name: "B", Score: 4}, {Name: "C", Score: 3}, {Name: "D", Score: 2, Self: true}}),
		"game leaderboard empty": game.Leaderboard(game.LeaderboardProps{}, nil),
		"game streak":            game.Streak(game.StreakProps{Count: 3, Best: 9, AtRisk: true, Card: true, Title: "Streak", Days: game.Week(locale.German, time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), nil)}),
		"game streak empty":      game.Streak(game.StreakProps{}),
		"game avatar ring":       game.AvatarRing(avatar.Props{Initials: "AL"}, game.LevelProps{Level: 3, XP: 40, Need: 100}),
		"game achievements":      game.Achievements(game.AchievementsProps{Title: "Erfolge"}, []game.Achievement{{Title: "A", Rarity: game.RarityLegendary, Earned: true, EarnedAt: time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC), Share: 3.5, New: true}, {Title: "B", Progress: 1, Goal: 4, Rarity: game.RarityEpic}, {Secret: true}, {Title: "D", Rarity: game.RarityRare}}),
		"game achievements mini": game.Achievements(game.AchievementsProps{Compact: true}, []game.Achievement{{Title: "A", Earned: true}, {Title: "B"}}),
		"game quests":            game.Quests(game.QuestsProps{Title: "Aufgaben", Card: true, HTMX: true, Now: time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)}, []game.Quest{{Title: "A", Goal: 5, Progress: 2, Reward: "+5 XP", Due: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}, {Title: "B", Goal: 1, Progress: 1, State: game.QuestClaimable, Claim: &game.Claim{Action: "/c", Value: "b"}}, {Title: "C", State: game.QuestDone}, {Title: "D", Goal: 3, Due: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}}),
		"game reward":            game.Reward(game.RewardProps{Amount: 50, Text: "A", Show: true, Level: &game.LevelProps{Level: 3, XP: 40, Need: 100}}),
	} {
		sweepCases[name] = c
	}
}

// Page shells take their <html lang> from the locale unless the app sets one.
func TestBlockShellsTakeLangFromLocale(t *testing.T) {
	de := locale.With(t.Context(), locale.German)
	for name, c := range map[string]templ.Component{
		"auth":      children(auth.Page(auth.PageProps{Title: "T"}), ""),
		"layout":    children(layout.Page(layout.PageProps{Title: "T"}), ""),
		"errorpage": children(errorpage.Page(errorpage.Props{Title: "T"}, errorpage.Error{Code: "404"}), ""),
		"landing":   children(landing.Page(landing.Props{AppName: "A"}), ""),
		"checkout":  billing.CheckoutPage(billing.CheckoutProps{Title: "T"}),
		"legal":     legal.Page(legal.PageProps{Title: "T"}),
	} {
		assert.Contains(t, renderIn(t, de, c), `lang="de-DE"`, name)
		assert.Contains(t, renderIn(t, t.Context(), c), `lang="en"`, name)
	}
	assert.Contains(t, renderIn(t, de, children(auth.Page(auth.PageProps{Title: "T", Lang: "fr"}), "")), `lang="fr"`)
}

// The list footer groups its numbers for German; English keeps the plain digits it always had.
func TestListFooterNumbers(t *testing.T) {
	l := sweepList("/x?page=2")
	listpage.Paginate(l, make([]int, 1234), nil)
	de := renderIn(t, locale.With(t.Context(), locale.German), listpage.Footer(l))
	en := renderIn(t, t.Context(), listpage.Footer(l))
	assert.Contains(t, de, "11–20 von 1.234")
	assert.Contains(t, en, "11–20 of 1234")
}

// The block texts with a German wording that the sweep (whole English texts) cannot judge.
func TestGermanBlockTexts(t *testing.T) {
	de := locale.With(t.Context(), locale.German)
	out := renderIn(t, de, auth.SignInCard(auth.SignInCardProps{Form: auth.SignInFormProps{Action: "/in", ForgotHref: "/f"}}))
	for _, want := range []string{"Bei Ihrem Konto anmelden", "E-Mail-Adresse", "Passwort vergessen", "Anmelden"} {
		assert.Contains(t, out, want)
	}
	assert.Contains(t, renderIn(t, de, layout.Footer(layout.FooterProps{Links: []layout.Link{{Text: "x", Href: "/"}}})), `aria-label="Fußbereich"`)
	assert.Contains(t, renderIn(t, de, crm.Deals(crm.DealsProps{}, []crm.Deal{{Company: "D"}})), `aria-label="Deal-Aktionen"`)
}
