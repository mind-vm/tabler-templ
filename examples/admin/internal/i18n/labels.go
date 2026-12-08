package i18n

import "github.com/mind-vm/tabler-templ/examples/admin/internal/shop"

// StatusLabel is the text of an order status.
func (t *Texts) StatusLabel(s shop.OrderStatus) string {
	switch s {
	case shop.StatusOpen:
		return t.Status.Open
	case shop.StatusPaid:
		return t.Status.Paid
	case shop.StatusShipped:
		return t.Status.Shipped
	case shop.StatusDelivered:
		return t.Status.Delivered
	case shop.StatusCancelled:
		return t.Status.Cancelled
	case shop.StatusRefunded:
		return t.Status.Refunded
	}
	return string(s)
}

// RoleLabel is the text of a role.
func (t *Texts) RoleLabel(r shop.Role) string {
	switch r {
	case shop.RoleAdmin:
		return t.Role.Admin
	case shop.RoleStaff:
		return t.Role.Staff
	case shop.RoleViewer:
		return t.Role.Viewer
	}
	return string(r)
}

// ProblemText is the error text of a product form problem.
func (t *Texts) ProblemText(p shop.Problem) string {
	switch p {
	case shop.ProblemRequired:
		return t.Problem.Required
	case shop.ProblemTooLong:
		return t.Problem.TooLong
	case shop.ProblemSKUFormat:
		return t.Problem.SKUFormat
	case shop.ProblemPrice:
		return t.Problem.Price
	case shop.ProblemStock:
		return t.Problem.Stock
	}
	return string(p)
}

// Area returns the placeholder texts of an area by its key ("dashboard", "orders", "products", "customers").
func (t *Texts) Area(key string) AreaTexts {
	switch key {
	case "dashboard":
		return t.Areas.Dashboard
	case "orders":
		return t.Areas.Orders
	case "products":
		return t.Areas.Products
	case "customers":
		return t.Areas.Customers
	}
	return AreaTexts{}
}
