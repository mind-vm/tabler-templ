package reference

import (
	"io"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	scriptOpen   = regexp.MustCompile(`<script\b[^>]*>`)
	styleOpen    = regexp.MustCompile(`<style\b[^>]*>`)
	nonceAttr    = regexp.MustCompile(`\bnonce="([^"]*)"`)
	headerNonce  = regexp.MustCompile(`script-src 'nonce-([^']+)'`)
	inlineHandle = regexp.MustCompile(`(?i)<[a-z][^>]*\son[a-z]+\s*=`)
)

// Every page sends a strict Content-Security-Policy with a new nonce, and the nonce in the header is the one
// on every <script> and <style> of the page (navigation 1/8, #145).
func TestCSP_NonceInHeaderEqualsNonceInPage(t *testing.T) {
	c := newClient(t)
	seen := map[string]bool{}
	for p := range pages {
		res, err := c.c.Get(c.srv.URL + p)
		require.NoError(t, err, p)
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		body := string(b)
		policy := res.Header.Get("Content-Security-Policy")
		m := headerNonce.FindStringSubmatch(policy)
		require.NotNil(t, m, "%s: no script-src nonce in %q", p, policy)
		nonce := m[1]
		assert.NotContains(t, policy, "unsafe-eval", p)
		assert.NotRegexp(t, `script-src[^;]*'unsafe-inline'`, policy, p)
		assert.NotRegexp(t, `https?://`, policy, p+": no external origin")
		assert.Equal(t, Policy(nonce), policy, p)
		assert.False(t, seen[nonce], "%s: nonce reused", p)
		seen[nonce] = true
		scripts := scriptOpen.FindAllString(body, -1)
		assert.NotEmpty(t, scripts, p)
		for _, tag := range append(scripts, styleOpen.FindAllString(body, -1)...) {
			n := nonceAttr.FindStringSubmatch(tag)
			if n == nil {
				t.Errorf("%s: %s has no nonce", p, tag)
				continue
			}
			assert.Equal(t, nonce, n[1], "%s: %s", p, tag)
		}
		assert.False(t, inlineHandle.MatchString(body), "%s: inline event handler: %s", p, inlineHandle.FindString(body))
	}
}
