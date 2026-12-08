package shop

// Role is what a staff member may do (AD-9).
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleStaff  Role = "staff"
	RoleViewer Role = "viewer"
)

// Roles lists every role, the most powerful first.
var Roles = []Role{RoleAdmin, RoleStaff, RoleViewer}

// Valid reports whether r is a known role.
func (r Role) Valid() bool {
	for _, k := range Roles {
		if r == k {
			return true
		}
	}
	return false
}

// Action is one thing a role may be allowed to do. Looking at pages needs none: every signed-in role may.
type Action string

const (
	ActionAdvanceOrder  Action = "order.advance"  // open -> paid, paid -> shipped, shipped -> delivered
	ActionCancelOrder   Action = "order.cancel"   // open -> cancelled
	ActionRefundOrder   Action = "order.refund"   // paid -> refunded
	ActionCreateProduct Action = "product.create" // a new product
	ActionEditProduct   Action = "product.edit"   // change a product
)

// Actions lists every action.
var Actions = []Action{ActionAdvanceOrder, ActionCancelOrder, ActionRefundOrder, ActionCreateProduct, ActionEditProduct}

// Can reports whether r may do a. Admin may do everything, staff everything but refunding, viewer nothing
// that writes. An unknown role may do nothing.
func (r Role) Can(a Action) bool {
	switch r {
	case RoleAdmin:
		return true
	case RoleStaff:
		return a != ActionRefundOrder
	}
	return false
}

// ActionFor is the action that moving an order to status to takes; ok is false for open (nothing moves
// into it).
func ActionFor(to OrderStatus) (Action, bool) {
	switch to {
	case StatusPaid, StatusShipped, StatusDelivered:
		return ActionAdvanceOrder, true
	case StatusCancelled:
		return ActionCancelOrder, true
	case StatusRefunded:
		return ActionRefundOrder, true
	}
	return "", false
}

// CanMove reports whether r may move an order from one status to another: the transition must exist
// (OrderStatus.CanMoveTo) and the role must be allowed its action. The server checks this on every POST;
// the interface mirrors it by showing only the buttons for which it is true.
func (r Role) CanMove(from, to OrderStatus) bool {
	if !from.CanMoveTo(to) {
		return false
	}
	a, ok := ActionFor(to)
	return ok && r.Can(a)
}

// ReadOnly reports whether r may change nothing at all, so the app tells the person so (a notice above every
// page) instead of letting them find out button by button.
func (r Role) ReadOnly() bool {
	for _, a := range Actions {
		if r.Can(a) {
			return false
		}
	}
	return true
}
