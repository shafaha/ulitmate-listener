package notification

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type NotificationHandler struct {
	service NotificationService
}

type NotificationService interface {
	SendPaymentConfirmation(req *PaymentNotificationRequest) error
	SendOTP(req *OTPRequest) error
}

type PaymentNotificationRequest struct {
	PaymentID   string  `json:"payment_id"`
	CustomerID  string  `json:"customer_id"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	Status      string  `json:"status"`
	PhoneNumber string  `json:"phone_number"`
	Email       string  `json:"email"`
}

type OTPRequest struct {
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
	OTP         string `json:"otp"`
}

func NewNotificationHandler(service NotificationService) *NotificationHandler {
	return &NotificationHandler{
		service: service,
	}
}

func (h *NotificationHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/api/v1/notifications/payment", h.SendPaymentConfirmation).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/notifications/otp", h.SendOTP).Methods(http.MethodPost)
}

func (h *NotificationHandler) SendPaymentConfirmation(w http.ResponseWriter, r *http.Request) {
	var req PaymentNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.SendPaymentConfirmation(&req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (h *NotificationHandler) SendOTP(w http.ResponseWriter, r *http.Request) {
	var req OTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.SendOTP(&req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}
