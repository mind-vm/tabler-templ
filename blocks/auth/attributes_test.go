package auth_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/assert"

	"github.com/mind-vm/tabler-templ/blocks/auth"
)

// noDuplicateAttrs fails when a tag of the HTML repeats an attribute name.
func noDuplicateAttrs(t *testing.T, h string) {
	t.Helper()
	attr := regexp.MustCompile(`\s([a-z][a-z0-9:_-]*)(?:=|\s|>|/)`)
	for _, tag := range regexp.MustCompile(`<[a-z][^>]*>`).FindAllString(h, -1) {
		seen := map[string]bool{}
		for _, m := range attr.FindAllStringSubmatch(tag, -1) {
			assert.False(t, seen[m[1]], "duplicate %q in %s", m[1], tag)
			seen[m[1]] = true
		}
	}
}

func TestCardAttributes(t *testing.T) {
	attrs := templ.Attributes{"hx-boost": "true", "id": "c"}
	fattrs := templ.Attributes{"hx-post": "/login", "method": "get", "action": "/other", "class": "mine"}

	h := render(t, auth.SignInCard(auth.SignInCardProps{Class: "extra", Attributes: attrs, FormAttributes: templ.Attributes{"hx-post": "/login", "method": "get", "action": "/other"},
		Form: auth.SignInFormProps{Action: "/login", Attributes: templ.Attributes{"hx-target": "#x"}}}))
	assert.Contains(t, h, `<div class="card card-md extra" hx-boost="true" id="c">`)
	assert.Contains(t, h, `action="/other"`)
	assert.Contains(t, h, `method="get"`)
	assert.NotContains(t, h, `method="post"`)
	assert.NotContains(t, h, `action="/login"`)
	assert.Contains(t, h, `hx-post="/login"`)
	assert.Contains(t, h, `hx-target="#x"`)
	noDuplicateAttrs(t, h)

	// The other cards are the <form> itself.
	cards := map[string]templ.Component{
		"signup": auth.SignUpCard(auth.SignUpCardProps{Action: "/a", Class: "extra", Attributes: attrs, FormAttributes: fattrs}),
		"forgot": auth.ForgotPasswordCard(auth.ForgotPasswordCardProps{Action: "/a", Class: "extra", Attributes: attrs, FormAttributes: fattrs}),
		"lock":   auth.LockCard(auth.LockCardProps{Action: "/a", Class: "extra", Attributes: attrs, FormAttributes: fattrs}),
		"verify": auth.VerifyCard(auth.VerifyCardProps{Action: "/a", Class: "extra", Attributes: attrs, FormAttributes: fattrs}),
		"form":   auth.FormCard(auth.FormCardProps{Action: "/a", Class: "extra", Attributes: attrs, FormAttributes: fattrs}),
	}
	for name, c := range cards {
		h := render(t, c)
		assert.Contains(t, h, `<form `, name)
		assert.Contains(t, h, `hx-boost="true"`, name)
		assert.Contains(t, h, `hx-post="/login"`, name)
		assert.Contains(t, h, `action="/other"`, name)
		assert.Contains(t, h, `method="get"`, name)
		assert.Contains(t, h, `class="mine"`, name) // a passed class replaces the default
		assert.NotContains(t, h, `action="/a"`, name)
		noDuplicateAttrs(t, h)
	}

	// Without attributes the markup is as before; Class adds to the card's.
	h = render(t, auth.VerifyCard(auth.VerifyCardProps{Action: "/v"}))
	assert.Contains(t, h, `<form action="/v" autocomplete="off" class="card card-md" method="post" novalidate>`)
	h = render(t, auth.SignUpCard(auth.SignUpCardProps{Action: "/s", Class: "extra"}))
	assert.Contains(t, h, `class="card card-md extra"`)
	// The action stays sanitized.
	assert.NotContains(t, render(t, auth.SignUpCard(auth.SignUpCardProps{Action: "javascript:alert(1)"})), `javascript:`)
}

func TestSignUpCardErrors(t *testing.T) {
	h := render(t, auth.SignUpCard(auth.SignUpCardProps{Action: "/signup", TermsHref: "/terms",
		Errors: map[string]string{"name": "Name is required", "email": "Not an email", "password": "Too short", "terms": "Please agree"},
		Values: map[string]string{"name": "Ann", "email": "ann@", "password": "secret"}}))
	for _, msg := range []string{"Name is required", "Not an email", "Too short", "Please agree"} {
		assert.Contains(t, h, `<div class="invalid-feedback d-block">`+msg+`</div>`)
	}
	assert.Contains(t, h, `value="Ann"`)
	assert.Contains(t, h, `value="ann@"`)
	assert.NotContains(t, h, "secret")
	assert.Equal(t, 3, strings.Count(h, `aria-invalid="true"`))
	assert.Equal(t, 3, strings.Count(h, `is-invalid`))
	noDuplicateAttrs(t, h)

	// The own props win over Values; no errors, no invalid fields.
	h = render(t, auth.SignUpCard(auth.SignUpCardProps{Action: "/signup", Name: "Bob", Values: map[string]string{"name": "Ann"}}))
	assert.Contains(t, h, `value="Bob"`)
	assert.NotContains(t, h, `value="Ann"`)
	assert.NotContains(t, h, `is-invalid`)
	assert.NotContains(t, h, `invalid-feedback`)
}

func TestSignInAndForgotErrors(t *testing.T) {
	h := render(t, auth.SignInCard(auth.SignInCardProps{Form: auth.SignInFormProps{Action: "/login",
		Errors: map[string]string{"email": "Unknown user", "password": "Wrong password"}, Values: map[string]string{"email": "ann@example.com", "password": "x"}}}))
	assert.Contains(t, h, `Unknown user`)
	assert.Contains(t, h, `Wrong password`)
	assert.Equal(t, 2, strings.Count(h, `is-invalid`))
	assert.Contains(t, h, `value="ann@example.com"`)
	assert.NotContains(t, h, `value="x"`)

	h = render(t, auth.ForgotPasswordCard(auth.ForgotPasswordCardProps{Action: "/f", Errors: map[string]string{"email": "Not found"}, Values: map[string]string{"email": "ann@example.com"}}))
	assert.Contains(t, h, `<div class="invalid-feedback d-block">Not found</div>`)
	assert.Contains(t, h, `is-invalid`)
	assert.Contains(t, h, `value="ann@example.com"`)
}
