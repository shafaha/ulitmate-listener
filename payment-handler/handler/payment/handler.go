package payment

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type PaymentHandler struct {
	service PaymentService
}

type PaymentService interface {
	InitiatePayment(req *PaymentRequest) (*PaymentResponse, error)
	GetPaymentStatus(paymentID string) (*PaymentStatus, error)
}

type PaymentRequest struct {
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	PaymentMode string  `json:"payment_mode"` // CARD, UPI, WALLET
	OrderID     string  `json:"order_id"`
	CustomerID  string  `json:"customer_id"`
	// Additional fields based on payment mode
	CardDetails   *CardDetails   `json:"card_details,omitempty"`
	UPIDetails    *UPIDetails    `json:"upi_details,omitempty"`
	WalletDetails *WalletDetails `json:"wallet_details,omitempty"`
}

type CardDetails struct {
	CardNumber  string `json:"card_number"`
	ExpiryMonth string `json:"expiry_month"`
	ExpiryYear  string `json:"expiry_year"`
	CVV         string `json:"cvv"`
}

type UPIDetails struct {
	UPIID string `json:"upi_id"`
}

type WalletDetails struct {
	WalletID string `json:"wallet_id"`
}

type PaymentResponse struct {
	PaymentID     string `json:"payment_id"`
	Status        string `json:"status"`
	TransactionID string `json:"transaction_id"`
}

type PaymentStatus struct {
	PaymentID     string  `json:"payment_id"`
	Status        string  `json:"status"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	TransactionID string  `json:"transaction_id"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

func NewPaymentHandler(service PaymentService) *PaymentHandler {
	return &PaymentHandler{
		service: service,
	}
}

func (h *PaymentHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/payments", h.InitiatePayment).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/payments/{paymentId}", h.GetPaymentStatus).Methods(http.MethodGet)
}

func (h *PaymentHandler) InitiatePayment(w http.ResponseWriter, r *http.Request) {
	var req PaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := h.service.InitiatePayment(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *PaymentHandler) GetPaymentStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	paymentID := vars["paymentId"]

	status, err := h.service.GetPaymentStatus(paymentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
