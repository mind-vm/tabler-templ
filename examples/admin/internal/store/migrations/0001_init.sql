-- Kontor schema (AD-7). Forward only: a change is a new file 0002_*.sql, never an edit of this one.
-- Money is integer cents. Times are UTC, written by the driver as "YYYY-MM-DD HH:MM:SS" (_time_format=sqlite).

CREATE TABLE users (
    id           INTEGER PRIMARY KEY,
    name         TEXT NOT NULL,
    email        TEXT NOT NULL UNIQUE,
    role         TEXT NOT NULL CHECK (role IN ('admin', 'staff', 'viewer')),
    -- the sign-in's own user id (authit), bound in A-2; NULL until then
    auth_user_id TEXT UNIQUE,
    created_at   DATETIME NOT NULL
);

CREATE TABLE customers (
    id         INTEGER PRIMARY KEY,
    name       TEXT NOT NULL,
    email      TEXT NOT NULL UNIQUE,
    city       TEXT NOT NULL,
    country    TEXT NOT NULL DEFAULT 'DE',
    created_at DATETIME NOT NULL
);

CREATE TABLE products (
    id          INTEGER PRIMARY KEY,
    sku         TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    price_cents INTEGER NOT NULL CHECK (price_cents > 0),
    stock       INTEGER NOT NULL CHECK (stock >= 0),
    created_at  DATETIME NOT NULL
);

CREATE TABLE orders (
    id          INTEGER PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers (id),
    status      TEXT NOT NULL CHECK (status IN ('open', 'paid', 'shipped', 'delivered', 'cancelled', 'refunded')),
    total_cents INTEGER NOT NULL CHECK (total_cents >= 0),
    ship_to     TEXT NOT NULL,
    placed_at   DATETIME NOT NULL
);
CREATE INDEX orders_customer ON orders (customer_id, placed_at);
CREATE INDEX orders_status ON orders (status, placed_at);
CREATE INDEX orders_placed ON orders (placed_at);

CREATE TABLE order_items (
    id               INTEGER PRIMARY KEY,
    order_id         INTEGER NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    product_id       INTEGER NOT NULL REFERENCES products (id),
    quantity         INTEGER NOT NULL CHECK (quantity > 0),
    unit_price_cents INTEGER NOT NULL CHECK (unit_price_cents > 0)
);
CREATE INDEX order_items_order ON order_items (order_id);
CREATE INDEX order_items_product ON order_items (product_id);

-- Every status change of an order: who, when, from -> to. The source of blocks/history on the detail page.
-- from_status is NULL for the event that placed the order; user_id is NULL for the customer's own action.
CREATE TABLE order_events (
    id          INTEGER PRIMARY KEY,
    order_id    INTEGER NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    user_id     INTEGER REFERENCES users (id),
    at          DATETIME NOT NULL,
    from_status TEXT CHECK (from_status IN ('open', 'paid', 'shipped', 'delivered', 'cancelled', 'refunded')),
    to_status   TEXT NOT NULL CHECK (to_status IN ('open', 'paid', 'shipped', 'delivered', 'cancelled', 'refunded'))
);
CREATE INDEX order_events_order ON order_events (order_id, at);
