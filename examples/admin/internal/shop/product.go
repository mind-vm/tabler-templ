package shop

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Problem names what is wrong with one field. Texts live in internal/i18n; a problem is a code so the same
// rule reads in both languages.
type Problem string

const (
	ProblemRequired  Problem = "required"
	ProblemTooLong   Problem = "too_long"
	ProblemSKUFormat Problem = "sku_format"
	ProblemPrice     Problem = "price"
	ProblemStock     Problem = "stock"
)

// Product limits.
const (
	MaxNameLength = 80
	MaxPriceCents = 100_000_000 // 1,000,000.00
	MaxStock      = 1_000_000
)

var skuPattern = regexp.MustCompile(`^[A-Z0-9]{2,6}-[0-9]{3,5}$`)

// Field names of ProductInput in a problem map.
const (
	FieldName  = "name"
	FieldSKU   = "sku"
	FieldPrice = "price"
	FieldStock = "stock"
)

// ProductInput is a product form as typed: strings, kept as they are to show them again next to an error.
type ProductInput struct {
	Name, SKU, Price, Stock string
}

// Product is a valid product.
type Product struct {
	Name       string
	SKU        string
	PriceCents int64
	Stock      int
}

// Validate checks in. The Product is only meaningful when the map is empty. Surrounding spaces are
// ignored; the SKU is upper-cased first, so "ab-123" is accepted.
func (in ProductInput) Validate() (Product, map[string]Problem) {
	var p Product
	bad := map[string]Problem{}

	p.Name = strings.TrimSpace(in.Name)
	switch {
	case p.Name == "":
		bad[FieldName] = ProblemRequired
	case utf8.RuneCountInString(p.Name) > MaxNameLength:
		bad[FieldName] = ProblemTooLong
	}

	p.SKU = strings.ToUpper(strings.TrimSpace(in.SKU))
	switch {
	case p.SKU == "":
		bad[FieldSKU] = ProblemRequired
	case !skuPattern.MatchString(p.SKU):
		bad[FieldSKU] = ProblemSKUFormat
	}

	if strings.TrimSpace(in.Price) == "" {
		bad[FieldPrice] = ProblemRequired
	} else if c, err := ParseCents(in.Price); err != nil || c <= 0 || c > MaxPriceCents {
		bad[FieldPrice] = ProblemPrice
	} else {
		p.PriceCents = c
	}

	if strings.TrimSpace(in.Stock) == "" {
		bad[FieldStock] = ProblemRequired
	} else if n, err := strconv.Atoi(strings.TrimSpace(in.Stock)); err != nil || n < 0 || n > MaxStock {
		bad[FieldStock] = ProblemStock
	} else {
		p.Stock = n
	}
	return p, bad
}

// ErrAmount is returned by ParseCents for text that is not an amount of money.
var ErrAmount = errors.New("shop: not an amount of money")

// ParseCents reads an amount as people type it in either language and returns cents: "12,50", "12.50",
// "12", "1.250,00", "1,250.00". A separator followed by one or two digits at the end is the decimal
// point; groups of exactly three digits after a first group of one to three are thousands. One separator
// followed by three digits ("1.250") could be thousands or decimals and is refused. A sign, a currency
// symbol, letters or spaces inside are refused.
func ParseCents(s string) (int64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, " ", ""))
	if s == "" || strings.Trim(s, "0123456789.,") != "" {
		return 0, ErrAmount
	}
	whole, frac := s, ""
	if i := strings.LastIndexAny(s, ".,"); i >= 0 {
		before, after := s[:i], s[i+1:]
		switch {
		case len(after) == 1 || len(after) == 2:
			whole, frac = before, after
		case len(after) == 3 && strings.ContainsAny(before, ".,"):
			// 1.250.000: the last group is a thousands group too
		default:
			return 0, ErrAmount // "12.", "1.2345" and the ambiguous "1.250"
		}
	}
	digits := whole
	if strings.ContainsAny(whole, ".,") {
		sep := whole[strings.IndexAny(whole, ".,")]
		groups := strings.Split(whole, string(sep))
		if len(groups[0]) < 1 || len(groups[0]) > 3 {
			return 0, ErrAmount
		}
		for _, g := range groups[1:] {
			if len(g) != 3 {
				return 0, ErrAmount // also catches the other separator inside a group
			}
		}
		digits = strings.Join(groups, "")
	}
	if digits == "" {
		return 0, ErrAmount
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || n > MaxPriceCents { // far above any price: stops overflow below
		return 0, ErrAmount
	}
	cents := n * 100
	if frac != "" {
		f, _ := strconv.ParseInt(frac, 10, 64)
		if len(frac) == 1 {
			f *= 10
		}
		cents += f
	}
	return cents, nil
}
