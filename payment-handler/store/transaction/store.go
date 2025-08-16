package transaction

import (
	"database/sql"
	"encoding/json"

	"github.com/ultimate-listener/payment-handler/service/transaction"
)

type TransactionStore struct {
	db *sql.DB
}

func NewTransactionStore(db *sql.DB) *TransactionStore {
	return &TransactionStore{
		db: db,
	}
}

func (s *TransactionStore) CreateTransaction(tx *transaction.TransactionRecord) error {
	metadata, err := json.Marshal(tx.Metadata)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO transactions (
			transaction_id, payment_id, customer_id, amount,
			currency, payment_mode, status, metadata,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = s.db.Exec(
		query,
		tx.TransactionID,
		tx.PaymentID,
		tx.CustomerID,
		tx.Amount,
		tx.Currency,
		tx.PaymentMode,
		tx.Status,
		metadata,
		tx.CreatedAt,
		tx.UpdatedAt,
	)

	return err
}

func (s *TransactionStore) GetTransaction(transactionID string) (*transaction.TransactionRecord, error) {
	query := `
		SELECT transaction_id, payment_id, customer_id, amount,
			   currency, payment_mode, status, metadata,
			   created_at, updated_at
		FROM transactions
		WHERE transaction_id = ?
	`

	var metadata []byte
	record := &transaction.TransactionRecord{}
	err := s.db.QueryRow(query, transactionID).Scan(
		&record.TransactionID,
		&record.PaymentID,
		&record.CustomerID,
		&record.Amount,
		&record.Currency,
		&record.PaymentMode,
		&record.Status,
		&metadata,
		&record.CreatedAt,
		&record.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &record.Metadata); err != nil {
			return nil, err
		}
	}

	return record, nil
}

func (s *TransactionStore) ListTransactions(customerID string) ([]*transaction.TransactionRecord, error) {
	query := `
		SELECT transaction_id, payment_id, customer_id, amount,
			   currency, payment_mode, status, metadata,
			   created_at, updated_at
		FROM transactions
		WHERE customer_id = ?
		ORDER BY created_at DESC
	`

	rows, err := s.db.Query(query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []*transaction.TransactionRecord
	for rows.Next() {
		var metadata []byte
		record := &transaction.TransactionRecord{}
		err := rows.Scan(
			&record.TransactionID,
			&record.PaymentID,
			&record.CustomerID,
			&record.Amount,
			&record.Currency,
			&record.PaymentMode,
			&record.Status,
			&metadata,
			&record.CreatedAt,
			&record.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if len(metadata) > 0 {
			if err := json.Unmarshal(metadata, &record.Metadata); err != nil {
				return nil, err
			}
		}

		transactions = append(transactions, record)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}

// SQL schema for the transactions table
/*
CREATE TABLE transactions (
    transaction_id VARCHAR(50) PRIMARY KEY,
    payment_id VARCHAR(50) NOT NULL,
    customer_id VARCHAR(50) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    payment_mode VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL,
    metadata JSON,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    INDEX idx_payment_id (payment_id),
    INDEX idx_customer_id (customer_id),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
);
*/
