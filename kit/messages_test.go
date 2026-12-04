package kit

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFillEmptyWalksNestedGroups(t *testing.T) {
	type group struct {
		Title string
		Count Plural
		Deep  struct{ Note string }
	}
	type texts struct {
		Flat  string
		Group group
	}
	var en texts
	en.Flat = "Flat"
	en.Group = group{Title: "Title", Count: Plural{One: "%d one", Other: "%d other"}}
	en.Group.Deep.Note = "Note"

	// Everything empty: all of English.
	var m texts
	fillEmpty(reflect.ValueOf(&m).Elem(), reflect.ValueOf(en))
	assert.Equal(t, en, m)

	// A set text stays, an empty one in the same group falls back; a Plural with any form stays whole.
	m = texts{Flat: "Eben"}
	m.Group.Title = "Titel"
	m.Group.Count = Plural{Other: "%d Stück"}
	fillEmpty(reflect.ValueOf(&m).Elem(), reflect.ValueOf(en))
	assert.Equal(t, "Eben", m.Flat)
	assert.Equal(t, "Titel", m.Group.Title)
	assert.Equal(t, Plural{Other: "%d Stück"}, m.Group.Count)
	assert.Equal(t, "Note", m.Group.Deep.Note)
}

func TestWithMessagesFillsOnce(t *testing.T) {
	ctx := WithMessages(t.Context(), Messages{Close: "Zu"})
	m := T(ctx)
	assert.Equal(t, "Zu", m.Close)
	assert.Equal(t, English.Next, m.Next)
	assert.Equal(t, English, T(t.Context()))
}

func TestPluralForm(t *testing.T) {
	p := Plural{Zero: "none", One: "one", Few: "few", Other: "other"}
	assert.Equal(t, "none", p.Form(PluralZero))
	assert.Equal(t, "one", p.Form(PluralOne))
	assert.Equal(t, "few", p.Form(PluralFew))
	assert.Equal(t, "other", p.Form(PluralMany), "an empty form reads as Other")
	assert.Equal(t, "other", p.Form(PluralTwo))
	assert.Equal(t, "other", p.Form(PluralOther))
}

// The page announcement exists in both languages and takes the title.
func TestPageLoadedTexts(t *testing.T) {
	for name, m := range map[string]Messages{"en": English, "de": German} {
		assert.Contains(t, m.PageLoaded, "%s", name)
	}
	assert.Equal(t, "Seite geladen: Kunden", fmt.Sprintf(German.PageLoaded, "Kunden"))
	assert.Equal(t, "Page loaded: Customers", fmt.Sprintf(English.PageLoaded, "Customers"))
}
