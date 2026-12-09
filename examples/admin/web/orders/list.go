package orders

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/mind-vm/tabler-templ/alert"
	"github.com/mind-vm/tabler-templ/blocks/listpage"
	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/accounts"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/i18n"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
	"github.com/mind-vm/tabler-templ/htmx"
)

// The order list: /orders with search, filters, sort and pages in the URL, and bulk status changes.
// (A-3; the detail page is A-4, see routes.go.)

const (
	listID   = "orders"      // id of the card, the target htmx swaps
	formBulk = "orders-bulk" // id of the bulk form the row checkboxes belong to
	// PathBulk is where the bulk form posts to.
	PathBulk = frame.PathOrders + "/bulk"

	filterStatus = "status"
	filterPeriod = "period"

	maxBulk = 200 // orders one bulk change takes: more ticked ids are ignored (a page is at most 100)
)

var periods = []int{7, 30, 90} // days, the values of the period filter

// handler serves the order pages.
type handler struct{ f *frame.Frame }

// view is what the list page and its htmx card render.
type view struct {
	l       *listpage.List
	t       *texts
	rows    []shop.OrderRow
	actions []action // the bulk actions this role may use; none: no selection column
}

// action is one bulk action: the status it moves to.
type action struct {
	to      shop.OrderStatus
	label   string
	confirm string
	danger  bool
}

// newList reads the list's state from the request: search, status, period, sort, page size and page.
func (h *handler) newList(r *http.Request) *listpage.List {
	t, st := textsOf(r.Context()), i18n.T(r.Context())
	statuses := make([]listpage.Option, len(shop.Statuses))
	for i, s := range shop.Statuses {
		statuses[i] = listpage.Option{Value: string(s), Label: st.StatusLabel(s)}
	}
	days := []string{t.Last7, t.Last30, t.Last90}
	var when []listpage.Option
	for i, d := range periods {
		when = append(when, listpage.Option{Value: strconv.Itoa(d), Label: days[i]})
	}
	return listpage.New(r, listpage.Config{
		ID: listID, HTMX: true, Live: true, Placeholder: t.Placeholder,
		PageSize: 20, PageSizes: []int{20, 50, 100},
		DefaultSort: "-" + shop.OrderSortDate,
		Columns: []listpage.Column{
			{Key: "order", Label: t.ColOrder},
			{Key: shop.OrderSortCustomer, Label: t.ColCustomer, Sort: true},
			{Key: shop.OrderSortDate, Label: t.ColDate, Sort: true, DescFirst: true},
			{Key: shop.OrderSortTotal, Label: t.ColTotal, Sort: true, DescFirst: true, Num: true},
			{Key: "status", Label: t.ColStatus},
		},
	},
		listpage.Filter{Name: filterStatus, Label: t.AllStatuses, Options: statuses},
		listpage.Filter{Name: filterPeriod, Label: t.AnyTime, Options: when},
	)
}

// since is the start of the period the filter names: the last n days with today, from midnight; the zero time
// for no filter. Today is the app's clock (Frame.Today).
func (h *handler) since(l *listpage.List) time.Time {
	n, _ := strconv.Atoi(l.Value(filterPeriod))
	if n <= 0 {
		return time.Time{}
	}
	now := h.f.Today().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(n - 1))
}

// load reads the list and fetches its page. A page beyond the last shows the last (listpage.List.SetTotal).
func (h *handler) load(r *http.Request) (*view, error) {
	l := h.newList(r)
	q := shop.OrderQuery{
		Patterns: l.Patterns(), Status: shop.OrderStatus(l.Value(filterStatus)), Since: h.since(l), OrderBy: l.OrderSQL,
	}
	q.Offset, q.Limit = l.Window()
	rows, total, err := h.f.Store.ListOrders(r.Context(), q)
	if err != nil {
		return nil, err
	}
	if !l.SetTotal(total) {
		q.Offset, q.Limit = l.Window()
		if rows, total, err = h.f.Store.ListOrders(r.Context(), q); err != nil {
			return nil, err
		}
		l.SetTotal(total)
	}
	v := &view{l: l, t: textsOf(r.Context()), rows: rows}
	if u, ok := accounts.From(r.Context()); ok {
		v.actions = actionsFor(u.Role, v.t)
	}
	return v, nil
}

// actionsFor are the bulk actions a role may use: one per status an order can be moved to, those whose
// action the role has (shop.ActionFor). The server checks again on the POST.
func actionsFor(role shop.Role, t *texts) []action {
	all := []action{
		{to: shop.StatusPaid, label: t.ToPaid},
		{to: shop.StatusShipped, label: t.ToShipped},
		{to: shop.StatusDelivered, label: t.ToDelivered},
		{to: shop.StatusCancelled, label: t.ToCancelled, confirm: t.ConfirmCancel, danger: true},
		{to: shop.StatusRefunded, label: t.ToRefunded, confirm: t.ConfirmRefund, danger: true},
	}
	var out []action
	for _, a := range all {
		if act, ok := shop.ActionFor(a.to); ok && role.Can(act) {
			out = append(out, a)
		}
	}
	return out
}

// list is GET /orders: the whole page, or only the card for the list's own htmx requests (Partial).
func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	v, err := h.load(r)
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	v.l.Vary(w)
	if v.l.Partial(r) {
		htmx.Respond(w, r, ordersCard(v))
		return
	}
	heading := i18n.T(r.Context()).Area(string(frame.AreaOrders)).Heading
	h.f.Render(w, r, 0, frame.Page{Area: frame.AreaOrders, Title: heading, Crumbs: []shell.Crumb{{Text: heading}}}, ordersCard(v))
}

// bulk is POST /orders/bulk: the ticked orders move to the status of the pressed button. Which moves happen is
// decided by the status rules and the role (Store.MoveOrders): an order that cannot make the move is skipped and
// counted. The answer is a flash on the list the form came from, with its search, sort and page.
func (h *handler) bulk(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	t := textsOf(ctx)
	user, ok := accounts.From(ctx)
	if !ok || user.Role.ReadOnly() {
		h.f.Forbidden(w, r)
		return
	}
	to := shop.OrderStatus(r.PostFormValue("action"))
	act, valid := shop.ActionFor(to)
	if !valid {
		h.back(w, r, shell.Flash{Variant: alert.VariantDanger, Text: t.BadAction})
		return
	}
	if _, ok := h.f.Require(w, r, act); !ok {
		return
	}
	var ids []int64
	for _, s := range listpage.Selected(r) {
		if id, err := strconv.ParseInt(s, 10, 64); err == nil && id > 0 && len(ids) < maxBulk {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		h.back(w, r, shell.Flash{Variant: alert.VariantWarning, Text: t.NoneSelected})
		return
	}
	res, err := h.f.Store.MoveOrders(ctx, user, to, ids, h.f.Today())
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	label := i18n.T(ctx).StatusLabel(to)
	if res.Moved == 0 {
		h.back(w, r, shell.Flash{Variant: alert.VariantWarning, Text: fmt.Sprintf(t.NoneMoved, label)})
		return
	}
	text := fmt.Sprintf(t.MovedMany, res.Moved, label)
	if res.Moved == 1 {
		text = fmt.Sprintf(t.MovedOne, label)
	}
	f := shell.Flash{Variant: alert.VariantSuccess, Text: text}
	if res.Skipped > 0 {
		f.Variant = alert.VariantWarning
		if res.Skipped == 1 {
			f.Text += t.SkippedOne
		} else {
			f.Text += fmt.Sprintf(t.SkippedMany, res.Skipped)
		}
	}
	h.back(w, r, f)
}

// back leaves a flash and returns to the list the bulk form was posted from (listpage.Return): the plain form
// gets a 303; htmx, which posts the form too, is sent to the same address with HX-Redirect, so the page is loaded
// anew and shows the flash (a swapped-in card would not).
func (h *handler) back(w http.ResponseWriter, r *http.Request, f shell.Flash) {
	shell.SetFlash(w, r, f)
	if htmx.IsHTMX(r) {
		to := frame.PathOrders
		if p, ok := listpage.LocalPath(r.PostFormValue(listpage.ReturnParam)); ok {
			to = p
		}
		htmx.Redirect(w, r, to)
		return
	}
	listpage.Return(w, r, frame.PathOrders)
}

// OrderPath is the address of an order's page (A-4).
func OrderPath(id int64) string { return frame.PathOrders + "/" + strconv.FormatInt(id, 10) }
