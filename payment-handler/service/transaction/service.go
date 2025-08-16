package transaction

import (
	"fmt"
	"time"

	"github.com/ultimate-listener/payment-handler/handler/transaction"
)

type TransactionService struct {
	store TransactionStore
}

type TransactionStore interface {
	CreateTransaction(tx *TransactionRecord) error
	GetTransaction(transactionID string) (*TransactionRecord, error)
	ListTransactions(customerID string) ([]*TransactionRecord, error)
}

type TransactionRecord struct {
	TransactionID string
	PaymentID     string
	CustomerID    string
	Amount        float64
	Currency      string
	PaymentMode   string
	Status        string
	Metadata      map[string]interface{}
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func NewTransactionService(store TransactionStore) *TransactionService {
	return &TransactionService{
		store: store,
	}
}

func (s *TransactionService) CreateTransaction(req *transaction.TransactionRequest) (*transaction.TransactionResponse, error) {
	record := &TransactionRecord{
		TransactionID: fmt.Sprintf("TXN_%d", time.Now().UnixNano()),
		PaymentID:     req.PaymentID,
		CustomerID:    req.CustomerID,
		Amount:        req.Amount,
		Currency:      req.Currency,
		PaymentMode:   req.PaymentMode,
		Status:        req.Status,
		Metadata:      req.Metadata,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.store.CreateTransaction(record); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %v", err)
	}

	return s.convertToResponse(record), nil
}

func (s *TransactionService) GetTransaction(transactionID string) (*transaction.TransactionResponse, error) {
	record, err := s.store.GetTransaction(transactionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %v", err)
	}

	if record == nil {
		return nil, nil
	}

	return s.convertToResponse(record), nil
}

func (s *TransactionService) ListTransactions(customerID string) ([]*transaction.TransactionResponse, error) {
	records, err := s.store.ListTransactions(customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %v", err)
	}

	var responses []*transaction.TransactionResponse
	for _, record := range records {
		responses = append(responses, s.convertToResponse(record))
	}

	return responses, nil
}

func (s *TransactionService) convertToResponse(record *TransactionRecord) *transaction.TransactionResponse {
	return &transaction.TransactionResponse{
		TransactionID: record.TransactionID,
		PaymentID:     record.PaymentID,
		CustomerID:    record.CustomerID,
		Amount:        record.Amount,
		Currency:      record.Currency,
		PaymentMode:   record.PaymentMode,
		Status:        record.Status,
		Metadata:      record.Metadata,
		CreatedAt:     record.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     record.UpdatedAt.Format(time.RFC3339),
	}
}
