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

func (r *Repository) ProcessPayment(orderID, userID string, amount int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Lock wallet and debit
	var walletID string
	err = tx.QueryRow(
		`UPDATE wallets SET current_amount = current_amount - $1, updated_at = NOW() 
		 WHERE user_id = $2 AND current_amount >= $1 RETURNING id`,
		amount, userID,
	).Scan(&walletID)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("insufficient funds for user %s", userID)
		}
		return fmt.Errorf("failed to debit wallet: %w", err)
	}

	// Record payment
	_, err = tx.Exec(
		`INSERT INTO user_payments (wallet_id, order_id, amount, type) 
		 VALUES ($1, $2, $3, 'debit')`,
		walletID, orderID, amount,
	)
	if err != nil {
		return fmt.Errorf("failed to record payment: %w", err)
	}

	return tx.Commit()
}

func (r *Repository) RefundPayment(orderID, userID string, amount int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Credit wallet back
	var walletID string
	err = tx.QueryRow(
		`UPDATE wallets SET current_amount = current_amount + $1, updated_at = NOW() 
		 WHERE user_id = $2 RETURNING id`,
		amount, userID,
	).Scan(&walletID)
	if err != nil {
		return fmt.Errorf("failed to credit wallet: %w", err)
	}

	// Record refund
	_, err = tx.Exec(
		`INSERT INTO user_payments (wallet_id, order_id, amount, type) 
		 VALUES ($1, $2, $3, 'credit')`,
		walletID, orderID, amount,
	)
	if err != nil {
		return fmt.Errorf("failed to record refund: %w", err)
	}

	return tx.Commit()
}
