package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

type TransferRepo struct {
	DB *sql.DB
}

// Transfer performs the money movement and saves the idempotency key atomically.
func (r *TransferRepo) Transfer(ctx context.Context, fromID, toID int, amount float64, idemKey string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // Safely rolls back if Commit() isn't called

	// 1. Lock the sender's row specifically to prevent concurrent modifications
	var currentBalance float64
	err = tx.QueryRowContext(ctx, "SELECT balance FROM users WHERE id = $1 FOR UPDATE", fromID).Scan(&currentBalance)
	if err != nil {
		return err
	}

	if currentBalance < amount {
		return errors.New("insufficient funds")
	}

	// 2. Deduct from Sender
	_, err = tx.ExecContext(ctx, "UPDATE users SET balance = balance - $1 WHERE id = $2", amount, fromID)
	if err != nil {
		return err
	}

	// 3. Credit Receiver
	_, err = tx.ExecContext(ctx, "UPDATE users SET balance = balance + $1 WHERE id = $2", amount, toID)
	if err != nil {
		return err
	}

	// 4. Save the Idempotency Key in the SAME transaction
	responseBody, _ := json.Marshal(map[string]string{"message": "Transfer successful"})
	_, err = tx.ExecContext(ctx, 
		"INSERT INTO idempotency_keys (key, response_status, response_body) VALUES ($1, $2, $3)", 
		idemKey, 200, responseBody,
	)
	if err != nil {
		// If this violates the UNIQUE constraint, the whole transaction rolls back!
		return errors.New("idempotency key already exists") 
	}

	return tx.Commit()
}