package transaction

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type TransactionHandler struct {
	service TransactionService
}

type TransactionService interface {
	CreateTransaction(req *TransactionRequest) (*TransactionResponse, error)
	GetTransaction(transactionID string) (*TransactionResponse, error)
	ListTransactions(customerID string) ([]*TransactionResponse, error)
}

type TransactionRequest struct {
	PaymentID   string                 `json:"payment_id"`
	CustomerID  string                 `json:"customer_id"`
	Amount      float64                `json:"amount"`
	Currency    string                 `json:"currency"`
	PaymentMode string                 `json:"payment_mode"`
	Status      string                 `json:"status"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type TransactionResponse struct {
	TransactionID string                 `json:"transaction_id"`
	PaymentID     string                 `json:"payment_id"`
	CustomerID    string                 `json:"customer_id"`
	Amount        float64                `json:"amount"`
	Currency      string                 `json:"currency"`
	PaymentMode   string                 `json:"payment_mode"`
	Status        string                 `json:"status"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt     string                 `json:"created_at"`
	UpdatedAt     string                 `json:"updated_at"`
}

func NewTransactionHandler(service TransactionService) *TransactionHandler {
	return &TransactionHandler{
		service: service,
	}
}

func (h *TransactionHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/transactions", h.CreateTransaction).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/transactions/{transactionId}", h.GetTransaction).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/transactions/customer/{customerId}", h.ListTransactions).Methods(http.MethodGet)
}

func (h *TransactionHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := h.service.CreateTransaction(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *TransactionHandler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	transactionID := vars["transactionId"]

	resp, err := h.service.GetTransaction(transactionID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if resp == nil {
		http.Error(w, "Transaction not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *TransactionHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	customerID := vars["customerId"]

	transactions, err := h.service.ListTransactions(customerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}
