package handler

import (
	"encoding/json"
	"net/http"

	"github.com/ultimate-listener/credit-service/models"
	"github.com/ultimate-listener/credit-service/service"
)

// CreditHandler handles HTTP requests for credit operations
type CreditHandler struct {
	creditService *service.CreditService
}

// NewCreditHandler creates a new CreditHandler
func NewCreditHandler(creditService *service.CreditService) *CreditHandler {
	return &CreditHandler{
		creditService: creditService,
	}
}

// CreateCreditAccount handles the creation of a new credit account
func (h *CreditHandler) CreateCreditAccount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get token from Authorization header
	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "Authorization header required", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var createReq models.CreditAccountCreate
	if err := json.NewDecoder(r.Body).Decode(&createReq); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Create credit account
	account, err := h.creditService.CreateCreditAccount(r.Context(), token, &createReq)
	if err != nil {
		switch err {
		case service.ErrUnauthorized:
			http.Error(w, err.Error(), http.StatusUnauthorized)
		case service.ErrUserNotFound:
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(account)
}

// UpdateCreditScore handles the update of a user's credit score
func (h *CreditHandler) UpdateCreditScore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get token from Authorization header
	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "Authorization header required", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var updateReq models.CreditScoreUpdate
	if err := json.NewDecoder(r.Body).Decode(&updateReq); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Update credit score
	err := h.creditService.UpdateCreditScore(r.Context(), token, &updateReq)
	if err != nil {
		switch err {
		case service.ErrUnauthorized:
			http.Error(w, err.Error(), http.StatusUnauthorized)
		case service.ErrUserNotFound:
			http.Error(w, err.Error(), http.StatusNotFound)
		case service.ErrInvalidOperation:
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
}
