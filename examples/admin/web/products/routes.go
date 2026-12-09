// Package products is the area of products: the list with search, stock filter, sorting and pages, the form
// that edits a product and the form that creates one (A-5).
//
// Routes:
//
//	GET  /products          the list (htmx: the card alone)
//	GET  /products/new      the empty form          (needs shop.ActionCreateProduct)
//	POST /products          create                  (needs shop.ActionCreateProduct)
//	GET  /products/{id}     the form, read-only for a role that may not edit
//	POST /products/{id}     save                    (needs shop.ActionEditProduct)
//
// A form is posted the same way with and without JavaScript. Valid: the product is saved, a flash message is
// set and the answer is 303 to the list (htmx: HX-Redirect). Invalid: 422 with the form again, every field as
// the person typed it, the messages linked to their fields; with htmx only the form's region, without it the
// whole page.
package products

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/mind-vm/tabler-templ/alert"
	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/accounts"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/i18n"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
	"github.com/mind-vm/tabler-templ/htmx"
	"github.com/mind-vm/tabler-templ/locale"
)

// handler holds what the pages need.
type handler struct {
	f  *frame.Frame
	ps shop.ProductStore
}

// Register mounts the area's routes. The frame's store must also be a shop.ProductStore.
func Register(mux *http.ServeMux, f *frame.Frame) {
	ps, ok := f.Store.(shop.ProductStore)
	if !ok {
		panic("products: the store does not implement shop.ProductStore")
	}
	h := &handler{f: f, ps: ps}
	const base = frame.PathProducts
	mux.HandleFunc("GET "+base, h.list)
	mux.Handle("GET "+base+"/new", f.Allow(shop.ActionCreateProduct, http.HandlerFunc(h.newForm)))
	mux.Handle("POST "+base, f.Allow(shop.ActionCreateProduct, http.HandlerFunc(h.create)))
	mux.HandleFunc("GET "+base+"/{id}", h.edit)
	mux.Handle("POST "+base+"/{id}", f.Allow(shop.ActionEditProduct, http.HandlerFunc(h.save)))
}

// list is the product list. The state (search, stock filter, sort, page) lives in the URL; the products come
// from one fixed-shape query per request.
func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	t := textsFor(r.Context())
	l := listpage.New(r, listpage.Config{
		ID: "products", HTMX: true, Live: true, Placeholder: t.Search,
		PageSize: 10, PageSizes: []int{10, 25, 50},
		DefaultSort: shop.ProductSortName,
		Columns: []listpage.Column{
			{Key: shop.ProductSortName, Label: t.Col.Name, Sort: true},
			{Key: shop.ProductSortSKU, Label: t.Col.SKU, Sort: true, Hide: "lg"},
			{Key: shop.ProductSortPrice, Label: t.Col.Price, Sort: true, DescFirst: true, Num: true},
			{Key: shop.ProductSortStock, Label: t.Col.Stock, Sort: true, DescFirst: true},
		},
	}, listpage.Filter{Name: "stock", Label: t.StockFilter, Options: []listpage.Option{
		{Value: string(shop.LevelOK), Label: t.Level.OK},
		{Value: string(shop.LevelLow), Label: t.Level.Low},
		{Value: string(shop.LevelOut), Label: t.Level.Out},
	}})

	q := shop.ProductQuery{Patterns: l.Patterns(), Level: shop.StockLevel(l.Value("stock")), Sort: l.Sort, Desc: l.Desc}
	q.Offset, q.Limit = l.Window()
	rows, total, err := h.ps.Products(r.Context(), q)
	if err == nil && !l.SetTotal(total) { // a page beyond the last: fetch the last one
		q.Offset, q.Limit = l.Window()
		rows, total, err = h.ps.Products(r.Context(), q)
		l.SetTotal(total)
	}
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}

	l.Vary(w)
	if l.Partial(r) {
		htmx.Respond(w, r, listCard(l, rows))
		return
	}
	p := frame.Page{Area: frame.AreaProducts, Title: t.Heading, Crumbs: []shell.Crumb{{Text: t.Heading}}}
	if u, ok := accounts.From(r.Context()); ok && u.Role.Can(shop.ActionCreateProduct) {
		p.Actions = newButton(t.New)
	}
	h.f.Render(w, r, 0, p, listCard(l, rows))
}

// newForm is the empty form.
func (h *handler) newForm(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, 0, formView{Action: frame.PathProducts, Create: true}, shop.StoredProduct{})
}

// create saves a new product.
func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	v := formView{Action: frame.PathProducts, Create: true, In: input(r)}
	p, ok := h.valid(r, &v)
	if ok {
		_, err := h.ps.CreateProduct(r.Context(), p, h.f.Today())
		switch {
		case errors.Is(err, shop.ErrSKUTaken):
			v.Errors = map[string]string{shop.FieldSKU: textsFor(r.Context()).Form.SKUTaken}
		case err != nil:
			h.f.ServerError(w, r, err)
			return
		default:
			h.saved(w, r, textsFor(r.Context()).Flash.Created, p.Name)
			return
		}
	}
	h.render(w, r, http.StatusUnprocessableEntity, v, shop.StoredProduct{})
}

// edit shows a product in a form; a role that may not edit gets the same form read-only.
func (h *handler) edit(w http.ResponseWriter, r *http.Request) {
	id, p, ok := h.find(w, r)
	if !ok {
		return
	}
	v := formView{Action: productPath(id), In: inputOf(r, p.Product), ReadOnly: !canEdit(r)}
	h.render(w, r, 0, v, p)
}

// save changes a product.
func (h *handler) save(w http.ResponseWriter, r *http.Request) {
	id, stored, ok := h.find(w, r)
	if !ok {
		return
	}
	v := formView{Action: productPath(id), In: input(r)}
	p, ok := h.valid(r, &v)
	if ok {
		err := h.ps.UpdateProduct(r.Context(), id, p)
		switch {
		case errors.Is(err, shop.ErrSKUTaken):
			v.Errors = map[string]string{shop.FieldSKU: textsFor(r.Context()).Form.SKUTaken}
		case errors.Is(err, shop.ErrNotFound):
			h.f.NotFound(w, r)
			return
		case err != nil:
			h.f.ServerError(w, r, err)
			return
		default:
			h.saved(w, r, textsFor(r.Context()).Flash.Saved, p.Name)
			return
		}
	}
	h.render(w, r, http.StatusUnprocessableEntity, v, stored)
}

// find reads the id of the path and the product; it answers 404 itself when there is none.
func (h *handler) find(w http.ResponseWriter, r *http.Request) (int64, shop.StoredProduct, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		h.f.NotFound(w, r)
		return 0, shop.StoredProduct{}, false
	}
	p, err := h.ps.Product(r.Context(), id)
	if errors.Is(err, shop.ErrNotFound) {
		h.f.NotFound(w, r)
		return 0, shop.StoredProduct{}, false
	}
	if err != nil {
		h.f.ServerError(w, r, err)
		return 0, shop.StoredProduct{}, false
	}
	return id, p, true
}

// valid validates the typed input; on problems it puts their texts into v.Errors and reports false.
func (h *handler) valid(r *http.Request, v *formView) (shop.Product, bool) {
	p, bad := v.In.Validate()
	if len(bad) == 0 {
		return p, true
	}
	tx := i18n.T(r.Context())
	v.Errors = make(map[string]string, len(bad))
	for field, problem := range bad {
		v.Errors[field] = tx.ProblemText(problem)
	}
	return p, false
}

// saved sets the flash message and leaves for the list: 303 for a browser, HX-Redirect for htmx.
func (h *handler) saved(w http.ResponseWriter, r *http.Request, format, name string) {
	shell.SetFlash(w, r, shell.Flash{Variant: alert.VariantSuccess, Text: fmt.Sprintf(format, name)})
	htmx.Redirect(w, r, frame.PathProducts)
}

// render answers the form page, or for htmx only the form's region. stored is the product on the edit page.
func (h *handler) render(w http.ResponseWriter, r *http.Request, status int, v formView, stored shop.StoredProduct) {
	if htmx.IsHTMX(r) && status != 0 {
		htmx.Respond(w, r, productForm(v), htmx.Status(status))
		return
	}
	htmx.Vary(w)
	t := textsFor(r.Context())
	p := frame.Page{Area: frame.AreaProducts, Crumbs: []shell.Crumb{{Text: t.Heading, Href: frame.PathProducts}}}
	if v.Create {
		p.Title = t.New
		p.Crumbs = append(p.Crumbs, shell.Crumb{Text: t.New})
	} else {
		p.Title = editHeading(t, stored.Name, v.ReadOnly)
		p.Crumbs = append(p.Crumbs, shell.Crumb{Text: stored.Name})
		p.HeadingExtra = levelBadge(stored.Level())
	}
	h.f.Render(w, r, status, p, productForm(v))
}

func canEdit(r *http.Request) bool {
	u, ok := accounts.From(r.Context())
	return ok && u.Role.Can(shop.ActionEditProduct)
}

// input reads the form as typed.
func input(r *http.Request) shop.ProductInput {
	return shop.ProductInput{
		Name: r.PostFormValue(shop.FieldName), SKU: r.PostFormValue(shop.FieldSKU),
		Price: r.PostFormValue(shop.FieldPrice), Stock: r.PostFormValue(shop.FieldStock),
	}
}

// inputOf is a stored product as the fields show it: the price the way this language writes it.
func inputOf(r *http.Request, p shop.Product) shop.ProductInput {
	return shop.ProductInput{Name: p.Name, SKU: p.SKU, Price: priceText(locale.From(r.Context()), p.PriceCents), Stock: strconv.Itoa(p.Stock)}
}

// priceText writes cents for an input field in the locale's decimal separator, without grouping and symbol:
// "12,50" in German, "12.50" in English. shop.ParseCents reads either.
func priceText(l locale.Locale, cents int64) string {
	dec := l.Number.Decimal
	if dec == "" {
		dec = locale.English.Number.Decimal
	}
	return fmt.Sprintf("%d%s%02d", cents/100, dec, cents%100)
}
