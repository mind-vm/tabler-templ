package i18n

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/locale"
)

// leaves walks a struct and returns every string field with its path.
func leaves(v reflect.Value, path string, out map[string]string) {
	switch v.Kind() {
	case reflect.String:
		out[path] = v.String()
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			leaves(v.Field(i), path+"."+v.Type().Field(i).Name, out)
		}
	default:
		panic("i18n: Texts may only hold strings and structs of strings: " + path)
	}
}

func all(t *Texts) map[string]string {
	m := map[string]string{}
	leaves(reflect.ValueOf(*t), "Texts", m)
	return m
}

// Every text exists in both languages (AD-13): a field added to Texts and filled for English only fails here.
func TestComplete(t *testing.T) {
	for name, texts := range map[string]*Texts{"en": &en, "de": &de} {
		got := all(texts)
		require.Greater(t, len(got), 40)
		for path, s := range got {
			assert.NotEmpty(t, strings.TrimSpace(s), "%s: %s is empty", name, path)
		}
	}
}

// German is not a copy of English: only the brand may read the same.
func TestGermanIsTranslated(t *testing.T) {
	e, d := all(&en), all(&de)
	for path, s := range e {
		if path == "Texts.AppName" {
			continue
		}
		assert.NotEqual(t, s, d[path], "%s is the English text in German", path)
	}
}

// The German texts address the reader with "Sie", never "du".
func TestGermanFormal(t *testing.T) {
	for path, s := range all(&de) {
		for _, w := range strings.Fields(strings.NewReplacer(".", " ", ",", " ", "!", " ").Replace(s)) {
			assert.NotContains(t, []string{"du", "dein", "deine", "dir", "dich"}, strings.ToLower(w), "%s: %q", path, s)
		}
	}
}

// Every status, role and problem has a label in both languages.
func TestLabels(t *testing.T) {
	for _, texts := range []*Texts{&en, &de} {
		seen := map[string]bool{}
		for _, s := range shop.Statuses {
			l := texts.StatusLabel(s)
			assert.NotEqual(t, string(s), l, "no label for status %s", s)
			assert.False(t, seen[l], "two statuses share the label %q", l)
			seen[l] = true
		}
		for _, r := range shop.Roles {
			assert.NotEqual(t, string(r), texts.RoleLabel(r))
		}
		for _, p := range []shop.Problem{shop.ProblemRequired, shop.ProblemTooLong, shop.ProblemSKUFormat, shop.ProblemPrice, shop.ProblemStock} {
			assert.NotEqual(t, string(p), texts.ProblemText(p))
		}
	}
}

func TestPickAndFor(t *testing.T) {
	assert.Equal(t, "de-DE", Pick("de-AT,de;q=0.9,en;q=0.5").Tag)
	assert.Equal(t, "en", Pick("fr-FR,fr;q=0.9").Tag, "a language the app has not: English")
	assert.Equal(t, "en", Pick("").Tag)
	assert.Equal(t, &de, T(locale.With(context.Background(), locale.German)))
	assert.Equal(t, &en, T(context.Background()), "no locale in the context: English")
}
