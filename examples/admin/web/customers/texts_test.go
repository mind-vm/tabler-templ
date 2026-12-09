package customers

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/locale"
)

// leaves walks a struct and returns every string field with its path (kit.Plural counts as its strings).
func leaves(v reflect.Value, path string, out map[string]string) {
	switch v.Kind() {
	case reflect.String:
		out[path] = v.String()
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			leaves(v.Field(i), path+"."+v.Type().Field(i).Name, out)
		}
	default:
		panic("customers: texts may only hold strings and structs of strings: " + path)
	}
}

func all(t *texts) map[string]string {
	m := map[string]string{}
	leaves(reflect.ValueOf(*t), "texts", m)
	return m
}

// Every text exists in both languages: a field added for English only fails here, like in internal/i18n.
func TestTextsComplete(t *testing.T) {
	for name, tt := range map[string]*texts{"en": &en, "de": &de} {
		got := all(tt)
		require.Greater(t, len(got), 25)
		for path, s := range got {
			// a plural keeps only the forms its language needs; One and Other are the ones both use
			if strings.Contains(path, "Zero") || strings.Contains(path, "Two") || strings.Contains(path, "Few") || strings.Contains(path, "Many") {
				continue
			}
			assert.NotEmpty(t, strings.TrimSpace(s), "%s: %s is empty", name, path)
		}
	}
}

// sameInGerman are the words that are the same in both languages.
var sameInGerman = map[string]bool{"texts.History.Cols.Status": true}

// German is not a copy of English, and it says "Sie".
func TestTextsGermanIsTranslated(t *testing.T) {
	e, d := all(&en), all(&de)
	for path, s := range e {
		if s == "" || sameInGerman[path] {
			continue
		}
		assert.NotEqual(t, s, d[path], "%s is the English text in German", path)
	}
	for path, s := range d {
		for _, w := range strings.Fields(strings.NewReplacer(".", " ", ",", " ").Replace(s)) {
			assert.NotContains(t, []string{"du", "dein", "deine", "dir", "dich"}, strings.ToLower(w), "%s: %q", path, s)
		}
	}
}

// The locale picks the language: German for de and de-DE, English for the rest.
func TestTxPicksByLocale(t *testing.T) {
	for tag, want := range map[string]*texts{"de": &de, "de-DE": &de, "en": &en, "fr": &en, "": &en} {
		got := tx(locale.With(context.Background(), locale.Locale{Tag: tag}))
		assert.Same(t, want, got, tag)
	}
}
