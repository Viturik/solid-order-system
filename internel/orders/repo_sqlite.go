package orders

import (
    "database/sql"
    "encoding/json"
)

type SQLiteRepo struct {
    db *sql.DB
}

func NewSQLiteRepo(db *sql.DB) *SQLiteRepo {
    return &SQLiteRepo{db: db}
}

func (r *SQLiteRepo) Init() error {
    _, err := r.db.Exec(`
CREATE TABLE IF NOT EXISTS orders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	customer TEXT NOT NULL,
	products TEXT NOT NULL,
	total REAL NOT NULL,
	status TEXT NOT NULL
)`)
    return err
}

func (r *SQLiteRepo) Create(order Order) error {
    productsJSON, err := json.Marshal(order.Products)
    if err != nil {
        return err
    }

    _, err = r.db.Exec("INSERT INTO orders (customer, products, total, status) VALUES (?, ?, ?, ?)",
        order.Customer,
        string(productsJSON),
        order.Total,
        order.Status,
    )
    return err
}
