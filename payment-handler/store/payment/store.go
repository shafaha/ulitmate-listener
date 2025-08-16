package payment

import (
	"database/sql"
	"time"

	"github.com/ultimate-listener/payment-handler/service/payment"
)

type PaymentStore struct {
	db *sql.DB
}

func NewPaymentStore(db *sql.DB) *PaymentStore {
	return &PaymentStore{
		db: db,
	}
}

func (s *PaymentStore) CreatePayment(payment *payment.PaymentRecord) error {
	query := `
		INSERT INTO payments (
			payment_id, amount, currency, payment_mode, order_id,
			customer_id, status, transaction_id, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.Exec(
		query,
		payment.PaymentID,
		payment.Amount,
		payment.Currency,
		payment.PaymentMode,
		payment.OrderID,
		payment.CustomerID,
		payment.Status,
		payment.TransactionID,
		payment.CreatedAt,
		payment.UpdatedAt,
	)

	return err
}

func (s *PaymentStore) GetPayment(paymentID string) (*payment.PaymentRecord, error) {
	query := `
		SELECT payment_id, amount, currency, payment_mode, order_id,
			   customer_id, status, transaction_id, created_at, updated_at
		FROM payments
		WHERE payment_id = ?
	`

	record := &payment.PaymentRecord{}
	err := s.db.QueryRow(query, paymentID).Scan(
		&record.PaymentID,
		&record.Amount,
		&record.Currency,
		&record.PaymentMode,
		&record.OrderID,
		&record.CustomerID,
		&record.Status,
		&record.TransactionID,
		&record.CreatedAt,
		&record.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return record, nil
}

func (s *PaymentStore) UpdatePaymentStatus(paymentID, status string) error {
	query := `
		UPDATE payments
		SET status = ?, updated_at = ?
		WHERE payment_id = ?
	`

	_, err := s.db.Exec(query, status, time.Now(), paymentID)
	return err
}

// SQL schema for the payments table
/*
CREATE TABLE payments (
    payment_id VARCHAR(50) PRIMARY KEY,
    amount DECIMAL(10,2) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    payment_mode VARCHAR(20) NOT NULL,
    order_id VARCHAR(50) NOT NULL,
    customer_id VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL,
    transaction_id VARCHAR(50),
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    INDEX idx_order_id (order_id),
    INDEX idx_customer_id (customer_id),
    INDEX idx_status (status)
);
*/
