package entity

import "time"

// User represents the user table/data structure in the database
// This is the core domain model
type User struct {
	ID        int       `db:"id"`
	Username  string    `db:"username"`
	Email     string    `db:"email"`
	Password  string    `db:"password"` // Hashed password
	FullName  string    `db:"full_name"`
	IsActive  bool      `db:"is_active"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// Product represents the product table in the database
type Product struct {
	ID          int       `db:"id"`
	Name        string    `db:"name"`
	Description string    `db:"description"`
	Price       float64   `db:"price"`
	Stock       int       `db:"stock"`
	CategoryID  int       `db:"category_id"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

// Order represents the order table in the database
type Order struct {
	ID         int       `db:"id"`
	UserID     int       `db:"user_id"`
	TotalPrice float64   `db:"total_price"`
	Status     string    `db:"status"` // pending, completed, cancelled
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}

// OrderItem represents the order_items table in the database
type OrderItem struct {
	ID        int       `db:"id"`
	OrderID   int       `db:"order_id"`
	ProductID int       `db:"product_id"`
	Quantity  int       `db:"quantity"`
	Price     float64   `db:"price"`
	CreatedAt time.Time `db:"created_at"`
}
