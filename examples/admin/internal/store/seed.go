package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/mind-vm/tabler-templ/examples/admin/internal/shop"
	"github.com/mind-vm/tabler-templ/examples/admin/internal/store/db"
)

// SeedDays is how many days of orders the seed creates, ending today.
const SeedDays = 120

// DemoPassword is the password of the three demo accounts (listed on the sign-in page; at least 12 characters, the minimum authit asks for).
const DemoPassword = "kontor-demo-2026"

// DemoUsers are the staff accounts of the seed (AD-18).
var DemoUsers = []shop.User{
	{Name: "Ada Admin", Email: "ada@kontor.test", Role: shop.RoleAdmin},
	{Name: "Grace Staff", Email: "grace@kontor.test", Role: shop.RoleStaff},
	{Name: "Alan Viewer", Email: "alan@kontor.test", Role: shop.RoleViewer},
}

// ErrNotEmpty is returned by Seed on a database that has data already.
var ErrNotEmpty = errors.New("store: the database has data already; use -reset")

// Empty reports whether the database holds no staff account yet, i.e. whether Seed may run.
func (s *Store) Empty(ctx context.Context) (bool, error) {
	n, err := s.Q.CountUsers(ctx)
	return n == 0, err
}

// Seed fills an empty database with the demo accounts, 24 products, 48 customers and SeedDays days of orders
// that end on today (a calendar day; its time of day is ignored). The data depends on today and on nothing
// else: a fixed random seed, no clock, no map iteration. The same today gives the same rows, so screenshots
// and tests are stable (AD-17); another today shifts the whole window.
//
// Everything runs in one transaction. Orders older than a few weeks are mostly delivered, the newest ones are
// open or paid; every order has the events that led to its status (order_events), none later than the end of
// today.
func (s *Store) Seed(ctx context.Context, today time.Time) error {
	if empty, err := s.Empty(ctx); err != nil {
		return err
	} else if !empty {
		return ErrNotEmpty
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := seed(ctx, s.Q.WithTx(tx), today); err != nil {
		return err
	}
	return tx.Commit()
}

func day(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func seed(ctx context.Context, q *db.Queries, today time.Time) error {
	today = day(today)
	end := today.Add(24 * time.Hour) // nothing happens after this
	r := rand.New(rand.NewPCG(1403, 2026))
	pick := func(n int) int { return r.IntN(n) }

	// staff
	var userIDs []int64
	for _, u := range DemoUsers {
		id, err := q.CreateUser(ctx, db.CreateUserParams{Name: u.Name, Email: u.Email, Role: string(u.Role), CreatedAt: today.AddDate(0, 0, -SeedDays-90)})
		if err != nil {
			return err
		}
		userIDs = append(userIDs, id)
	}
	adminID, staffID := userIDs[0], userIDs[1]

	// products
	type product struct {
		id    int64
		price int64
	}
	var products []product
	for i, p := range productNames {
		price := int64(p.cents)
		stock := 20 + pick(180)
		switch i % 8 { // some shelves are nearly or completely empty (dashboard "Knapp im Lager")
		case 3:
			stock = 1 + pick(8)
		case 6:
			stock = 0
		}
		id, err := q.CreateProduct(ctx, db.CreateProductParams{Sku: p.sku, Name: p.name, PriceCents: price, Stock: int64(stock),
			CreatedAt: today.AddDate(0, 0, -SeedDays-60)})
		if err != nil {
			return err
		}
		products = append(products, product{id, price})
	}

	// customers: most of them signed up before the window, some during its last 30 days
	type customer struct {
		id   int64
		ship string
	}
	var customers []customer
	used := map[string]bool{}
	for i := 0; len(customers) < 48; i++ {
		first := firstNames[i%len(firstNames)]
		last := lastNames[(i*7+i/len(firstNames))%len(lastNames)]
		email := mail(first, last)
		if used[email] {
			continue
		}
		used[email] = true
		city := cities[(i*5)%len(cities)]
		joined := today.AddDate(0, 0, -SeedDays-pick(400))
		if i%5 == 0 {
			joined = today.AddDate(0, 0, -pick(30))
		}
		id, err := q.CreateCustomer(ctx, db.CreateCustomerParams{Name: first + " " + last, Email: email, City: city.name, Country: "DE", CreatedAt: joined})
		if err != nil {
			return err
		}
		street := streets[pick(len(streets))]
		customers = append(customers, customer{id, fmt.Sprintf("%s %d, %s %s", street, 1+pick(120), city.zip, city.name)})
	}

	// orders, oldest first
	for age := SeedDays - 1; age >= 0; age-- {
		d := today.AddDate(0, 0, -age)
		n := 4 + pick(6)
		if wd := d.Weekday(); wd == time.Saturday || wd == time.Sunday {
			n = 2 + pick(3)
		}
		if age < 40 { // the shop grows
			n += 2
		}
		for k := 0; k < n; k++ {
			placed := d.Add(time.Duration(8*3600+pick(13*3600)) * time.Second)
			c := customers[pick(len(customers))]
			var total int64
			type line struct {
				product int64
				qty     int64
				price   int64
			}
			var lines []line
			taken := map[int]bool{}
			for l := 1 + pick(3); l > 0; l-- {
				pi := pick(len(products))
				if taken[pi] {
					continue
				}
				taken[pi] = true
				qty := int64(1 + pick(3))
				lines = append(lines, line{products[pi].id, qty, products[pi].price})
				total += qty * products[pi].price
			}
			// the life of the order: the event that placed it, then the steps of its path while they are in the past
			type event struct {
				at       time.Time
				from, to shop.OrderStatus
				by       sql.NullInt64
			}
			events := []event{{at: placed, to: shop.StatusOpen}}
			status, at := shop.StatusOpen, placed
			for _, step := range orderPath(r, age) {
				at = at.Add(step.after)
				if !at.Before(end) {
					break
				}
				by := sql.NullInt64{Int64: staffID, Valid: true}
				switch step.to {
				case shop.StatusRefunded:
					by.Int64 = adminID
				case shop.StatusDelivered:
					by.Valid = false // the carrier, not a person of the shop
				}
				events = append(events, event{at, status, step.to, by})
				status = step.to
			}

			id, err := q.CreateOrder(ctx, db.CreateOrderParams{CustomerID: c.id, Status: string(status), TotalCents: total, ShipTo: c.ship, PlacedAt: placed})
			if err != nil {
				return err
			}
			for _, l := range lines {
				if err := q.CreateOrderItem(ctx, db.CreateOrderItemParams{OrderID: id, ProductID: l.product, Quantity: l.qty, UnitPriceCents: l.price}); err != nil {
					return err
				}
			}
			for _, e := range events {
				p := db.CreateOrderEventParams{OrderID: id, UserID: e.by, At: e.at, ToStatus: string(e.to)}
				if e.from != "" {
					p.FromStatus = sql.NullString{String: string(e.from), Valid: true}
				}
				if err := q.CreateOrderEvent(ctx, p); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type step struct {
	to    shop.OrderStatus
	after time.Duration
}

// orderPath is the life an order of this age is going to have: one of the legal paths of the state machine,
// with the waiting time before each step. Which one depends on the age only through the weights, so old
// orders are mostly delivered and a path simply stops where today ends.
func orderPath(r *rand.Rand, age int) []step {
	h := time.Hour
	x := r.IntN(100)
	paid := step{shop.StatusPaid, time.Duration(1+r.IntN(8)) * h}
	shipped := step{shop.StatusShipped, time.Duration(10+r.IntN(40)) * h}
	delivered := step{shop.StatusDelivered, time.Duration(30+r.IntN(70)) * h}
	switch {
	case x < 6:
		return []step{{shop.StatusCancelled, time.Duration(1+r.IntN(30)) * h}}
	case x < 11:
		return []step{paid, {shop.StatusRefunded, time.Duration(24+r.IntN(120)) * h}}
	case age >= 14 || x < 70:
		return []step{paid, shipped, delivered}
	case x < 85:
		return []step{paid, shipped}
	case x < 95:
		return []step{paid}
	}
	return nil // still open
}

var mailFold = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss", "é", "e", " ", "")

func mail(first, last string) string {
	return strings.ToLower(mailFold.Replace(first)) + "." + strings.ToLower(mailFold.Replace(last)) + "@example.test"
}

var firstNames = []string{"Anna", "Ben", "Clara", "David", "Elif", "Felix", "Greta", "Hannes", "Ida", "Jonas", "Katrin", "Lukas",
	"Mia", "Noah", "Olga", "Paul", "Rosa", "Sven", "Tilda", "Uwe", "Vera", "Willi", "Yara", "Zoe"}

var lastNames = []string{"Müller", "Schmidt", "Schneider", "Fischer", "Weber", "Meyer", "Wagner", "Becker", "Schulz", "Hoffmann",
	"Koch", "Richter", "Klein", "Wolf", "Neumann", "Schwarz", "Zimmermann", "Braun", "Krüger", "Hofmann", "Lange", "Werner", "Krause"}

var streets = []string{"Lindenstraße", "Bahnhofstraße", "Gartenweg", "Hauptstraße", "Schulstraße", "Bergstraße", "Mühlenweg", "Ringstraße"}

var cities = []struct{ name, zip string }{
	{"Berlin", "10115"}, {"Hamburg", "20095"}, {"München", "80331"}, {"Köln", "50667"}, {"Leipzig", "04109"},
	{"Bremen", "28195"}, {"Dresden", "01067"}, {"Freiburg", "79098"}, {"Münster", "48143"},
}

var productNames = []struct {
	sku, name string
	cents     int
}{
	{"KAF-100", "Filterkaffee, 500 g", 949}, {"KAF-110", "Espresso, 1 kg", 1890}, {"TEE-200", "Schwarztee, 100 g", 650},
	{"TEE-210", "Kräutertee, 80 g", 580}, {"SCH-300", "Zartbitterschokolade", 295}, {"KEK-310", "Haferkekse, 250 g", 349},
	{"NOT-400", "Notizbuch A5, kariert", 890}, {"NOT-410", "Notizbuch A6, blanko", 590}, {"STI-420", "Kugelschreiber, 5er", 750},
	{"STI-430", "Bleistifte, 12er", 620}, {"ORD-500", "Ordner A4, breit", 480}, {"ORD-510", "Hängemappen, 25er", 1290},
	{"LAM-600", "Schreibtischlampe", 3490}, {"LAM-610", "Ersatzlampe LED", 890}, {"TAS-700", "Keramiktasse, weiß", 850},
	{"TAS-710", "Thermobecher, 350 ml", 2190}, {"PFL-800", "Zimmerpflanze Efeutute", 1450}, {"PFL-810", "Übertopf, Ton", 1090},
	{"KAL-900", "Wandkalender 2027", 1290}, {"KAL-910", "Tischkalender 2027", 990}, {"TAS-720", "Stoffbeutel, Baumwolle", 690},
	{"KER-950", "Duftkerze, Zeder", 1590}, {"BUE-960", "Locher, 2-fach", 1190}, {"BUE-970", "Tacker mit Klammern", 1390},
}
