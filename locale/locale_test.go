package locale_test

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/kit"
	"github.com/mind-vm/tabler-templ/locale"
)

func TestNumbers(t *testing.T) {
	en, de := locale.English, locale.German
	for _, c := range []struct {
		name      string
		got, want string
	}{
		{"en Num", en.Num(1234.5, 2), "1,234.50"},
		{"de Num", de.Num(1234.5, 2), "1.234,50"},
		{"de Num rounds", de.Num(1.236, 2), "1,24"},
		{"de Num negative", de.Num(-1234567.891, 1), "-1.234.567,9"},
		{"de Num negative zero", de.Num(-0.001, 2), "0,00"},
		{"en Num zero decimals", en.Num(2.6, 0), "3"},
		{"en NumberUpTo drops zeros", en.NumberUpTo(1234.5), "1,234.5"},
		{"de NumberUpTo", de.NumberUpTo(12400.5), "12.400,5"},
		{"de NumberUpTo whole", de.NumberUpTo(12400), "12.400"},
		{"de NumberUpTo caps decimals", de.NumberUpTo(0.12345), "0,12"},
		{"NumberUpTo NaN", en.NumberUpTo(nanValue()), ""},
		{"en Int", en.Int(1234567), "1,234,567"},
		{"de Int negative", de.Int(-1234), "-1.234"},
		{"de Int small", de.Int(999), "999"},
		{"en Pct", en.Pct(12.5, 1), "12.5%"},
		{"de Pct", de.Pct(12.5, 1), "12,5 %"},
		{"de Pct whole", de.Pct(8, 0), "8 %"},
		{"suffix en", en.PercentSuffix(), "%"},
		{"suffix de", de.PercentSuffix(), " %"},
		{"en Money", en.Money(1234.56, "EUR"), "€1,234.56"},
		{"de Money", de.Money(1234.56, "EUR"), "1.234,56 €"},
		{"en Money negative", en.Money(-5, "usd"), "-$5.00"},
		{"de Money negative", de.Money(-5, "EUR"), "-5,00 €"},
		{"Money own symbol", en.Money(3, "kr"), "kr3.00"},
		{"Money no currency", de.Money(3, ""), "3,00"},
		{"de Cents", de.Cents(123456, "EUR"), "1.234,56 €"},
		{"en Cents", en.Cents(123456, "EUR"), "€1,234.56"},
		{"de Cents small negative", de.Cents(-5, "EUR"), "-0,05 €"},
		{"en Cents negative", en.Cents(-123456, "USD"), "-$1,234.56"},
	} {
		assert.Equal(t, c.want, c.got, c.name)
	}
}

func nanValue() float64 { var z float64; return z / z }

func TestZeroLocaleWritesEnglish(t *testing.T) {
	var l locale.Locale
	assert.Equal(t, "1,234.5", l.NumberUpTo(1234.5))
	assert.Equal(t, "12.5%", l.Pct(12.5, 1))
	assert.Equal(t, "2026-03-05", l.Date(time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)))
	assert.Equal(t, "Mar 2026", l.MonthYear(time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)))
}

func TestDates(t *testing.T) {
	d := time.Date(2026, 3, 5, 14, 7, 0, 0, time.UTC)
	en, de := locale.English, locale.German
	assert.Equal(t, "2026-03-05", en.Date(d))
	assert.Equal(t, "2026-03-05 14:07", en.DateTime(d))
	assert.Equal(t, "14:07", en.Time(d))
	assert.Equal(t, "Mar 2026", en.MonthYear(d))
	assert.Equal(t, "05.03.2026", de.Date(d))
	assert.Equal(t, "05.03.2026, 14:07 Uhr", de.DateTime(d))
	assert.Equal(t, "März 2026", de.MonthYear(d))
	assert.Equal(t, "Sept. 2026", de.MonthYear(time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)))
	assert.Equal(t, "Jan. 2026", de.MonthYear(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)))
	// Names in a layout follow the language; everything else is Go's.
	assert.Equal(t, "Donnerstag, 5 März 2026", de.Format(d, "Monday, 2 January 2006"))
	assert.Equal(t, "Do., 7 Mai", de.Format(time.Date(2026, 5, 7, 0, 0, 0, 0, time.UTC), "Mon, 2 Jan"))
	assert.Equal(t, "Thursday, 5 March 2026", en.Format(d, "Monday, 2 January 2006"))
	assert.Equal(t, d.Format(time.RFC1123), en.Format(d, time.RFC1123))
}

func TestPlural(t *testing.T) {
	src := kit.Plural{One: "%d source", Other: "%d sources"}
	assert.Equal(t, "1 source", locale.English.N(src, 1))
	assert.Equal(t, "2 sources", locale.English.N(src, 2))
	assert.Equal(t, "0 sources", locale.English.N(src, 0))
	assert.Equal(t, "1 Quelle", locale.German.N(kit.Plural{One: "%d Quelle", Other: "%d Quellen"}, 1))
	none := kit.Plural{Zero: "No results", One: "%d result", Other: "%d results"}
	assert.Equal(t, "No results", locale.English.N(none, 0))
	assert.Equal(t, "5 results", locale.English.N(none, 5))
	assert.Equal(t, "2 files", locale.English.N(kit.Plural{Other: "%d files"}, 2), "an empty One reads as Other")

	// A language with more forms brings its own rule: Polish-like, few for 2..4.
	pl := locale.English
	pl.PluralRule = func(n int) locale.PluralForm {
		switch {
		case n == 1:
			return kit.PluralOne
		case n%10 >= 2 && n%10 <= 4 && (n%100 < 10 || n%100 >= 20):
			return kit.PluralFew
		}
		return kit.PluralMany
	}
	p := kit.Plural{One: "%d plik", Few: "%d pliki", Many: "%d plików"}
	assert.Equal(t, "1 plik", pl.N(p, 1))
	assert.Equal(t, "3 pliki", pl.N(p, 3))
	assert.Equal(t, "5 plików", pl.N(p, 5))
	assert.Equal(t, "22 pliki", pl.N(p, 22))
}

func TestWithAndFrom(t *testing.T) {
	ctx := t.Context()
	assert.Equal(t, "en", locale.From(ctx).Tag, "English without With")
	assert.Equal(t, "Close", kit.T(ctx).Close)

	de := locale.With(ctx, locale.German)
	assert.Equal(t, "de-DE", locale.From(de).Tag)
	assert.Equal(t, "Schließen", kit.T(de).Close, "With also sets the kit's texts")
	assert.Equal(t, time.Monday, locale.From(de).FirstWeekday)

	// Only kit.WithMessages: texts change, numbers stay English.
	only := kit.WithMessages(ctx, kit.German)
	assert.Equal(t, "Schließen", locale.From(only).Messages.Close)
	assert.Equal(t, "12.5%", locale.From(only).Pct(12.5, 1))

	// A partial locale falls back to English field by field.
	part := locale.With(ctx, locale.Locale{Tag: "xx", Messages: kit.Messages{Close: "X"}})
	l := locale.From(part)
	assert.Equal(t, "xx", l.Tag)
	assert.Equal(t, "X", kit.T(part).Close)
	assert.Equal(t, "Next", kit.T(part).Next)
	assert.Equal(t, "Next", l.Messages.Next)
	assert.Equal(t, "1,234.5", l.NumberUpTo(1234.5))
	assert.Equal(t, "5%", l.Pct(5, 0))
	assert.Equal(t, "January", l.Months[0])
	assert.Equal(t, "Mar 2026", l.MonthYear(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)))
}

func TestGermanUsesSie(t *testing.T) {
	assert.Contains(t, kit.German.ErrorGeneric, "versuchen Sie")
	assert.NotContains(t, kit.German.ErrorGeneric, "versuche ")
}

func TestMiddleware(t *testing.T) {
	var got locale.Locale
	var text string
	h := locale.Middleware(func(r *http.Request) locale.Locale {
		return locale.Match(r.Header.Get("Accept-Language"), locale.English, locale.German)
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, text = locale.From(r.Context()), kit.T(r.Context()).Close
	}))
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Accept-Language", "de-AT,de;q=0.9,en;q=0.8")
	h.ServeHTTP(httptest.NewRecorder(), r)
	assert.Equal(t, "de-DE", got.Tag)
	assert.Equal(t, "Schließen", text)
}

func TestMatch(t *testing.T) {
	en, de := locale.English, locale.German
	for _, c := range []struct{ header, want string }{
		{"de-DE", "de-DE"},
		{"de-AT,de;q=0.9,en;q=0.8", "de-DE"},
		{"en;q=0.5, de;q=0.9", "de-DE"},
		{"EN-gb", "en"},
		{"fr-FR,fr;q=0.9", "en"},
		{"", "en"},
		{"*", "en"},
		{"de;q=0", "en"},
	} {
		assert.Equal(t, c.want, locale.Match(c.header, en, de).Tag, c.header)
	}
	assert.Equal(t, "de-DE", locale.Match("fr", de, en).Tag, "the first locale is the fallback")
	assert.Equal(t, "en", locale.Match("de").Tag, "no choices: English")
}

// Completeness: every text of locale.German, nested groups and name lists included, is set. Adding a
// text to English without a German one fails here. Optional ones are listed by path.
func TestGermanIsComplete(t *testing.T) {
	optional := map[string]bool{}
	var walk func(path string, v reflect.Value)
	walk = func(path string, v reflect.Value) {
		switch v.Kind() {
		case reflect.String:
			if v.String() == "" && !optional[path] {
				t.Errorf("German has no %s", path)
			}
		case reflect.Struct:
			if v.Type() == reflect.TypeOf(kit.Plural{}) { // a Plural is complete with one form set
				if v.Interface().(kit.Plural) == (kit.Plural{}) && !optional[path] {
					t.Errorf("%s has no %s", "German", path)
				}
				return
			}
			for i := range v.NumField() {
				walk(path+"."+v.Type().Field(i).Name, v.Field(i))
			}
		case reflect.Array:
			for i := range v.Len() {
				walk(path+"["+string(rune('0'+i%10))+"]", v.Index(i))
			}
		}
	}
	walk("German", reflect.ValueOf(locale.German))
}

// English is complete too, as it is the fallback of everything else.
func TestEnglishIsComplete(t *testing.T) {
	optional := map[string]bool{"Messages.DaysSince": true, "Currency.Space": true}
	var walk func(path string, v reflect.Value)
	walk = func(path string, v reflect.Value) {
		switch v.Kind() {
		case reflect.String:
			if v.String() == "" && !optional[path] {
				t.Errorf("English has no %s", path)
			}
		case reflect.Struct:
			if v.Type() == reflect.TypeOf(kit.Plural{}) { // a Plural is complete with one form set
				if v.Interface().(kit.Plural) == (kit.Plural{}) && !optional[path] {
					t.Errorf("%s has no %s", "English", path)
				}
				return
			}
			for i := range v.NumField() {
				p := v.Type().Field(i).Name
				if path != "" {
					p = path + "." + p
				}
				walk(p, v.Field(i))
			}
		case reflect.Array:
			for i := range v.Len() {
				walk(path, v.Index(i))
			}
		}
	}
	walk("", reflect.ValueOf(locale.English))
}
