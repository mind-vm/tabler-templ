package products

import (
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// leaves returns every string of a struct of strings with its path.
func leaves(v reflect.Value, path string, out map[string]string) {
	switch v.Kind() {
	case reflect.String:
		out[path] = v.String()
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			leaves(v.Field(i), path+"."+v.Type().Field(i).Name, out)
		}
	default:
		panic("products: texts may only hold strings and structs of strings: " + path)
	}
}

// Every text exists in both languages, and German is not the English text with the language forgotten
// (words that are the same in both, like "Name", are listed).
func TestTextsComplete(t *testing.T) {
	same := map[string]bool{"texts.Col.Name": true, "texts.Form.Name": true, "texts.Form.Section": false}
	e, d := map[string]string{}, map[string]string{}
	leaves(reflect.ValueOf(en), "texts", e)
	leaves(reflect.ValueOf(de), "texts", d)
	assert.Greater(t, len(e), 20)
	for path, s := range e {
		assert.NotEmpty(t, strings.TrimSpace(s), "en %s is empty", path)
		assert.NotEmpty(t, strings.TrimSpace(d[path]), "de %s is empty", path)
		if !same[path] {
			assert.NotEqual(t, s, d[path], "%s is English in German", path)
		}
	}
}

// A text with a name in it takes exactly one, in both languages (fmt would print %!s(MISSING) otherwise).
func TestTextsTakeTheName(t *testing.T) {
	for _, tx := range []*texts{&en, &de} {
		for _, f := range []string{tx.EditHeading, tx.ViewHeading, tx.Flash.Created, tx.Flash.Saved} {
			assert.Equal(t, 1, strings.Count(f, "%s"), f)
		}
	}
}
