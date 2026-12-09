package orders

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mind-vm/tabler-templ/locale"
)

func fields(t *texts) map[string]string {
	out := map[string]string{}
	v := reflect.ValueOf(*t)
	for i := 0; i < v.NumField(); i++ {
		out[v.Type().Field(i).Name] = v.Field(i).String()
	}
	return out
}

// Every text exists in both languages: a field added for English only fails here, like i18n.TestComplete.
func TestTextsComplete(t *testing.T) {
	for name, tx := range map[string]*texts{"en": &en, "de": &de} {
		got := fields(tx)
		require.Greater(t, len(got), 20)
		for field, s := range got {
			assert.NotEmpty(t, strings.TrimSpace(s), "%s: %s is empty", name, field)
		}
	}
}

// German is not a copy of English, and a text that takes a number or a status takes the same verbs in both.
func TestTextsGerman(t *testing.T) {
	e, d := fields(&en), fields(&de)
	same := map[string]bool{"ColStatus": true} // the word is the same in both languages
	for field, s := range e {
		if !same[field] {
			assert.NotEqual(t, s, d[field], "%s is the English text in German", field)
		}
		assert.Equal(t, strings.Count(s, "%"), strings.Count(d[field], "%"), "%s: the formats differ between languages", field)
	}
}

func TestTextsOf(t *testing.T) {
	assert.Equal(t, &de, textsOf(locale.With(context.Background(), locale.German)))
	assert.Equal(t, &en, textsOf(context.Background()))
}
