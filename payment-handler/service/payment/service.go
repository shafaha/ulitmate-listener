package payment

import (
	"errors"
	"fmt"
	"time"

	"github.com/ultimate-listener/payment-handler/handler/payment"
)

type PaymentService struct {
	store      PaymentStore
	processors map[string]PaymentProcessor
}

type PaymentStore interface {
	CreatePayment(payment *PaymentRecord) error
	GetPayment(paymentID string) (*PaymentRecord, error)
	UpdatePaymentStatus(paymentID, status string) error
}

type PaymentProcessor interface {
	Process(req *payment.PaymentRequest) (*payment.PaymentResponse, error)
	ValidateRequest(req *payment.PaymentRequest) error
}

type PaymentRecord struct {
	PaymentID     string
	Amount        float64
	Currency      string
	PaymentMode   string
	OrderID       string
	CustomerID    string
	Status        string
	TransactionID string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func NewPaymentService(store PaymentStore) *PaymentService {
	service := &PaymentService{
		store:      store,
		processors: make(map[string]PaymentProcessor),
	}

	// Register payment processors
	service.processors["CARD"] = NewCardProcessor()
	service.processors["UPI"] = NewUPIProcessor()
	service.processors["WALLET"] = NewWalletProcessor()

	return service
}

func (s *PaymentService) InitiatePayment(req *payment.PaymentRequest) (*payment.PaymentResponse, error) {
	// Validate payment mode
	processor, exists := s.processors[req.PaymentMode]
	if !exists {
		return nil, fmt.Errorf("unsupported payment mode: %s", req.PaymentMode)
	}

	// Validate request based on payment mode
	if err := processor.ValidateRequest(req); err != nil {
		return nil, err
	}

	// Create payment record
	paymentRecord := &PaymentRecord{
		PaymentID:   generatePaymentID(), // Implement this function
		Amount:      req.Amount,
		Currency:    req.Currency,
		PaymentMode: req.PaymentMode,
		OrderID:     req.OrderID,
		CustomerID:  req.CustomerID,
		Status:      "INITIATED",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Store payment record
	if err := s.store.CreatePayment(paymentRecord); err != nil {
		return nil, err
	}

	// Process payment
	resp, err := processor.Process(req)
	if err != nil {
		// Update payment status to FAILED
		s.store.UpdatePaymentStatus(paymentRecord.PaymentID, "FAILED")
		return nil, err
	}

	// Update payment record with transaction ID
	paymentRecord.TransactionID = resp.TransactionID
	paymentRecord.Status = resp.Status
	if err := s.store.UpdatePaymentStatus(paymentRecord.PaymentID, resp.Status); err != nil {
		return nil, err
	}

	return &payment.PaymentResponse{
		PaymentID:     paymentRecord.PaymentID,
		Status:        paymentRecord.Status,
		TransactionID: paymentRecord.TransactionID,
	}, nil
}

func (s *PaymentService) GetPaymentStatus(paymentID string) (*payment.PaymentStatus, error) {
	record, err := s.store.GetPayment(paymentID)
	if err != nil {
		return nil, err
	}

	if record == nil {
		return nil, errors.New("payment not found")
	}

	return &payment.PaymentStatus{
		PaymentID:     record.PaymentID,
		Status:        record.Status,
		Amount:        record.Amount,
		Currency:      record.Currency,
		TransactionID: record.TransactionID,
		CreatedAt:     record.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     record.UpdatedAt.Format(time.RFC3339),
	}, nil
}

// Payment processor implementations (to be moved to separate files)
type CardProcessor struct{}

func NewCardProcessor() *CardProcessor {
	return &CardProcessor{}
}

func (p *CardProcessor) ValidateRequest(req *payment.PaymentRequest) error {
	if req.CardDetails == nil {
		return errors.New("card details are required")
	}
	// Add more validation logic
	return nil
}

func (p *CardProcessor) Process(req *payment.PaymentRequest) (*payment.PaymentResponse, error) {
	// Implement card payment processing logic
	return &payment.PaymentResponse{
		Status:        "PENDING",
		TransactionID: "card_tx_" + generatePaymentID(),
	}, nil
}

type UPIProcessor struct{}

func NewUPIProcessor() *UPIProcessor {
	return &UPIProcessor{}
}

func (p *UPIProcessor) ValidateRequest(req *payment.PaymentRequest) error {
	if req.UPIDetails == nil {
		return errors.New("UPI details are required")
	}
	return nil
}

func (p *UPIProcessor) Process(req *payment.PaymentRequest) (*payment.PaymentResponse, error) {
	// Implement UPI payment processing logic
	return &payment.PaymentResponse{
		Status:        "PENDING",
		TransactionID: "upi_tx_" + generatePaymentID(),
	}, nil
}

type WalletProcessor struct{}

func NewWalletProcessor() *WalletProcessor {
	return &WalletProcessor{}
}

func (p *WalletProcessor) ValidateRequest(req *payment.PaymentRequest) error {
	if req.WalletDetails == nil {
		return errors.New("wallet details are required")
	}
	return nil
}

func (p *WalletProcessor) Process(req *payment.PaymentRequest) (*payment.PaymentResponse, error) {
	// Implement wallet payment processing logic
	return &payment.PaymentResponse{
		Status:        "PENDING",
		TransactionID: "wallet_tx_" + generatePaymentID(),
	}, nil
}

// Helper function to generate payment ID
func generatePaymentID() string {
	return fmt.Sprintf("PAY_%d", time.Now().UnixNano())
}
