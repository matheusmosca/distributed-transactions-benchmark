package main

import (
	"database/sql"
	"fmt"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateOrder(id, userID, productID string, amount int) error {
	query := `INSERT INTO orders (id, user_id, product_id, amount, status) VALUES ($1, $2, $3, $4, 'pending')`
	_, err := r.db.Exec(query, id, userID, productID, amount)
	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}
	return nil
}

func (r *Repository) UpdateOrderStatus(orderID string, status string) error {
	query := `UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.db.Exec(query, status, orderID)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}
	return nil
}
