package orders

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/mind-vm/tabler-templ/alert"
	"github.com/mind-vm/tabler-templ/blocks/history"
	"github.com/mind-vm/tabler-templ/blocks/shell"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/accounts"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/i18n"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/web/frame"
	"github.com/mind-vm/tabler-templ/locale"
)

// The order page: /orders/{id} with the header, the lines, the moves the role may make and the history.
// (A-4.) A move is POST /orders/{id}/status with the status the person saw ("from") and the one they want
// ("to"). The store only moves an order that is still in "from" (optimistic concurrency, AD-8); when somebody
// else was first the answer is 409 with the order as it is now.

// StatusPath is where the buttons of an order's page post to.
func StatusPath(id int64) string { return OrderPath(id) + "/status" }

// orderID reads the {id} of the path. Only the plain decimal form of a positive number is an order number
// ("7", not "+7", "007" or "7 "): every order has exactly one address.
func orderID(r *http.Request) (int64, bool) {
	raw := r.PathValue("id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != raw {
		return 0, false
	}
	return id, true
}

// move is one button of the page: the status it moves the order to.
type move struct {
	to      shop.OrderStatus
	label   string
	confirm string // asked first; only for the destructive moves
	danger  bool
}

// detailView is what the page renders.
type detailView struct {
	o       shop.OrderDetail
	t       *texts
	moves   []move // the moves the signed-in role may make from the order's status
	history []history.Entry
}

// movesFor are the buttons for an order in status from: the transitions of the status machine whose action the
// role has (Role.CanMove). The server checks the same on the POST.
func movesFor(role shop.Role, from shop.OrderStatus, t *texts) []move {
	labels := map[shop.OrderStatus]move{
		shop.StatusPaid:      {label: t.ToPaid},
		shop.StatusShipped:   {label: t.ToShipped},
		shop.StatusDelivered: {label: t.ToDelivered},
		shop.StatusCancelled: {label: t.ToCancelled, confirm: t.ConfirmCancelOne, danger: true},
		shop.StatusRefunded:  {label: t.ToRefunded, confirm: t.ConfirmRefundOne, danger: true},
	}
	var out []move
	for _, to := range from.Next() {
		if role.CanMove(from, to) {
			m := labels[to]
			m.to = to
			out = append(out, m)
		}
	}
	return out
}

// timeline turns the events into the history block's entries, newest first as the store delivers them.
func timeline(o shop.OrderDetail, t *texts, st *i18n.Texts, loc locale.Locale) []history.Entry {
	entries := make([]history.Entry, 0, len(o.Events))
	for _, e := range o.Events {
		en := history.Entry{Time: loc.DateTime(e.At), Who: e.Who}
		if e.From == "" {
			en.Kind, en.Text = history.Created, t.EventPlaced
		} else {
			en.Kind, en.Text = history.Changed, fmt.Sprintf(t.EventMoved, st.StatusLabel(e.From), st.StatusLabel(e.To))
		}
		entries = append(entries, en)
	}
	return entries
}

// show renders the order's page with status (200, 409 or 422) and an optional message in place of the flash.
func (h *handler) show(w http.ResponseWriter, r *http.Request, status int, o shop.OrderDetail, flash *shell.Flash) {
	ctx := r.Context()
	t, st, loc := textsOf(ctx), i18n.T(ctx), locale.From(ctx)
	v := &detailView{o: o, t: t, history: timeline(o, t, st, loc)}
	if u, ok := accounts.From(ctx); ok {
		v.moves = movesFor(u.Role, o.Status, t)
	}
	title := fmt.Sprintf(t.OrderTitle, o.ID)
	h.f.Render(w, r, status, frame.Page{
		Area: frame.AreaOrders, Title: title,
		Crumbs:       []shell.Crumb{{Text: st.Area(string(frame.AreaOrders)).Heading, Href: frame.PathOrders}, {Text: "#" + strconv.FormatInt(o.ID, 10)}},
		Actions:      moveButtons(v),
		HeadingExtra: statusBadge(o.Status, st.StatusLabel(o.Status)),
		Flash:        flash,
	}, detailBody(v))
}

// detail is GET /orders/{id}.
func (h *handler) detail(w http.ResponseWriter, r *http.Request) {
	id, ok := orderID(r)
	if !ok {
		h.f.NotFound(w, r)
		return
	}
	o, err := h.f.Store.GetOrder(r.Context(), id)
	if errors.Is(err, shop.ErrNotFound) {
		h.f.NotFound(w, r)
		return
	}
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	h.show(w, r, 0, o, nil)
}

// status is POST /orders/{id}/status. The order of the checks: whoever may change nothing gets 403 whatever
// they send; a form without a valid "from" and "to" is 422; whoever may not make this kind of move (staff
// refunding) gets 403; an order that is gone is 404; an order that is no longer in "from" (or whose status may
// not become "to") is 409 and nothing is written. Success: the event is written with the move, a flash, 303 back.
func (h *handler) status(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	t, st := textsOf(ctx), i18n.T(ctx)
	user, ok := accounts.From(ctx)
	if !ok || user.Role.ReadOnly() {
		h.f.Forbidden(w, r)
		return
	}
	id, ok := orderID(r)
	if !ok {
		h.f.NotFound(w, r)
		return
	}
	from, to := shop.OrderStatus(r.PostFormValue("from")), shop.OrderStatus(r.PostFormValue("to"))
	act, valid := shop.ActionFor(to)
	if !from.Valid() || !valid {
		h.again(w, r, id, http.StatusUnprocessableEntity, func(shop.OrderDetail) string { return t.BadMove }, alert.VariantDanger)
		return
	}
	if _, ok := h.f.Require(w, r, act); !ok {
		return
	}
	err := h.f.Store.MoveOrder(ctx, user, id, from, to, h.f.Today())
	switch {
	case errors.Is(err, shop.ErrNotFound):
		h.f.NotFound(w, r)
	case errors.Is(err, shop.ErrConflict):
		h.again(w, r, id, http.StatusConflict, func(o shop.OrderDetail) string {
			return fmt.Sprintf(t.Conflict, o.ID, st.StatusLabel(o.Status))
		}, alert.VariantWarning)
	case err != nil:
		h.f.ServerError(w, r, err)
	default:
		shell.SetFlash(w, r, shell.Flash{Variant: alert.VariantSuccess, Text: fmt.Sprintf(t.MovedTo, id, st.StatusLabel(to))})
		http.Redirect(w, r, OrderPath(id), http.StatusSeeOther)
	}
}

// again answers a refused move with the order as it is now and a message above it.
func (h *handler) again(w http.ResponseWriter, r *http.Request, id int64, status int, text func(shop.OrderDetail) string, variant alert.Variant) {
	o, err := h.f.Store.GetOrder(r.Context(), id)
	if errors.Is(err, shop.ErrNotFound) {
		h.f.NotFound(w, r)
		return
	}
	if err != nil {
		h.f.ServerError(w, r, err)
		return
	}
	h.show(w, r, status, o, &shell.Flash{Variant: variant, Text: text(o)})
}
