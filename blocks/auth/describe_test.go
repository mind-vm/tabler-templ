package auth_test

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"

	"github.com/mind-vm/tabler-templ/blocks/auth"
)

func parse(t *testing.T, c templ.Component) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(render(t, c)))
	require.NoError(t, err)
	return doc
}

func find(n *html.Node, match func(*html.Node) bool) *html.Node {
	if n.Type == html.ElementNode && match(n) {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if r := find(c, match); r != nil {
			return r
		}
	}
	return nil
}

func attr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func byName(doc *html.Node, name string) *html.Node {
	return find(doc, func(n *html.Node) bool {
		v, _ := attr(n, "name")
		return n.Data == "input" && v == name
	})
}

func text(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	s := ""
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		s += text(c)
	}
	return s
}

// linked asserts that the control's aria-describedby resolves to an element with the error text and that
// the control is marked invalid.
func linked(t *testing.T, doc *html.Node, name, msg string) {
	t.Helper()
	in := byName(doc, name)
	require.NotNil(t, in, name)
	d, ok := attr(in, "aria-describedby")
	require.True(t, ok, "%s has no aria-describedby", name)
	found := false
	for _, id := range strings.Fields(d) {
		el := find(doc, func(n *html.Node) bool { v, _ := attr(n, "id"); return v == id })
		require.NotNil(t, el, "describedby id %q resolves to nothing", id)
		if strings.Contains(text(el), msg) {
			found = true
		}
	}
	assert.True(t, found, "%s: no described element carries the error", name)
	v, _ := attr(in, "aria-invalid")
	assert.Equal(t, "true", v, "%s aria-invalid", name)
}

func notDescribed(t *testing.T, doc *html.Node, name string) {
	t.Helper()
	in := byName(doc, name)
	require.NotNil(t, in, name)
	_, ok := attr(in, "aria-describedby")
	assert.False(t, ok, "%s: aria-describedby without an error", name)
}

func TestSignInFormFieldErrorsLinked(t *testing.T) {
	for _, noToggle := range []bool{false, true} {
		doc := parse(t, auth.SignInForm(auth.SignInFormProps{NoPasswordToggle: noToggle,
			Errors: map[string]string{"email": "E-ERR", "password": "P-ERR"}}))
		linked(t, doc, "email", "E-ERR")
		linked(t, doc, "password", "P-ERR")
	}
	// only the password has an error: the e-mail field stays unlinked
	doc := parse(t, auth.SignInForm(auth.SignInFormProps{Errors: map[string]string{"password": "P-ERR"}}))
	linked(t, doc, "password", "P-ERR")
	notDescribed(t, doc, "email")
	// no field errors: nothing linked
	doc = parse(t, auth.SignInForm(auth.SignInFormProps{Error: "form level"}))
	notDescribed(t, doc, "email")
	notDescribed(t, doc, "password")
}

func TestSignInFormCustomNames(t *testing.T) {
	doc := parse(t, auth.SignInForm(auth.SignInFormProps{UserName: "user", PasswordName: "pw",
		Errors: map[string]string{"user": "U-ERR", "pw": "P-ERR"}}))
	linked(t, doc, "user", "U-ERR")
	linked(t, doc, "pw", "P-ERR")
}

func TestSignUpCardFieldErrorsLinked(t *testing.T) {
	doc := parse(t, auth.SignUpCard(auth.SignUpCardProps{TermsHref: "/terms",
		Errors: map[string]string{"name": "N-ERR", "email": "E-ERR", "password": "P-ERR", "terms": "T-ERR"}}))
	linked(t, doc, "name", "N-ERR")
	linked(t, doc, "email", "E-ERR")
	linked(t, doc, "password", "P-ERR")
	linked(t, doc, "terms", "T-ERR")

	doc = parse(t, auth.SignUpCard(auth.SignUpCardProps{TermsHref: "/terms"}))
	for _, n := range []string{"name", "email", "password", "terms"} {
		notDescribed(t, doc, n)
		_, inv := attr(byName(doc, n), "aria-invalid")
		assert.False(t, inv, n)
	}
}

func TestForgotCardFieldErrorLinked(t *testing.T) {
	doc := parse(t, auth.ForgotPasswordCard(auth.ForgotPasswordCardProps{Errors: map[string]string{"email": "E-ERR"}}))
	linked(t, doc, "email", "E-ERR")
	doc = parse(t, auth.ForgotPasswordCard(auth.ForgotPasswordCardProps{}))
	notDescribed(t, doc, "email")
}
