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

func (r *Repository) ReserveStock(orderID, productID string, quantity int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Lock and decrement stock
	var inventoryID string
	err = tx.QueryRow(
		`UPDATE products_inventory SET current_stock = current_stock - $1, updated_at = NOW() 
		 WHERE id = $2 AND current_stock >= $1 RETURNING id`,
		quantity, productID,
	).Scan(&inventoryID)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("insufficient stock for product %s", productID)
		}
		return fmt.Errorf("failed to reserve stock: %w", err)
	}

	// Record movement
	_, err = tx.Exec(
		`INSERT INTO inventory_movements (inventory_id, order_id, change_quantity, movement_type) 
		 VALUES ($1, $2, $3, 'decreased')`,
		inventoryID, orderID, quantity,
	)
	if err != nil {
		return fmt.Errorf("failed to record inventory movement: %w", err)
	}

	return tx.Commit()
}

func (r *Repository) ReleaseStock(orderID, productID string, quantity int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Increment stock back
	var inventoryID string
	err = tx.QueryRow(
		`UPDATE products_inventory SET current_stock = current_stock + $1, updated_at = NOW() 
		 WHERE id = $2 RETURNING id`,
		quantity, productID,
	).Scan(&inventoryID)
	if err != nil {
		return fmt.Errorf("failed to release stock: %w", err)
	}

	// Record movement
	_, err = tx.Exec(
		`INSERT INTO inventory_movements (inventory_id, order_id, change_quantity, movement_type) 
		 VALUES ($1, $2, $3, 'increased')`,
		inventoryID, orderID, quantity,
	)
	if err != nil {
		return fmt.Errorf("failed to record inventory movement: %w", err)
	}

	return tx.Commit()
}
