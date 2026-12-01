package locale_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/locale"
)

// Plain keeps every decimal and never groups; English is strconv's shortest form.
func TestPlain(t *testing.T) {
	for _, c := range []struct {
		v          float64
		en, de     string
		enPc, dePc string
	}{
		{12.5, "12.5", "12,5", "12.5%", "12,5 %"},
		{82.54, "82.54", "82,54", "82.54%", "82,54 %"},
		{100, "100", "100", "100%", "100 %"},
		{1234567.125, "1234567.125", "1234567,125", "1234567.125%", "1234567,125 %"},
		{-0.5, "-0.5", "-0,5", "-0.5%", "-0,5 %"},
		{2026, "2026", "2026", "2026%", "2026 %"},
	} {
		assert.Equal(t, c.en, locale.English.Plain(c.v))
		assert.Equal(t, c.de, locale.German.Plain(c.v))
		assert.Equal(t, c.enPc, locale.English.PlainPct(c.v))
		assert.Equal(t, c.dePc, locale.German.PlainPct(c.v))
	}
	assert.Equal(t, "12.5", locale.Locale{}.Plain(12.5)) // an unset locale is English
}
