package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"

	"github.com/ultimate-listener/payment-handler/service/payment"
)

type WebhookService struct {
	paymentStore payment.PaymentStore
}

type StripeWebhookPayload struct {
	Type string `json:"type"`
	Data struct {
		Object struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"object"`
	} `json:"data"`
}

type RazorpayWebhookPayload struct {
	Event   string `json:"event"`
	Payload struct {
		Payment struct {
			Entity struct {
				ID     string `json:"id"`
				Status string `json:"status"`
			} `json:"entity"`
		} `json:"payment"`
	} `json:"payload"`
}

func NewWebhookService(paymentStore payment.PaymentStore) *WebhookService {
	return &WebhookService{
		paymentStore: paymentStore,
	}
}

func (s *WebhookService) HandleStripeWebhook(payload []byte, signature string) error {
	// Verify webhook signature
	if err := s.verifyStripeSignature(payload, signature); err != nil {
		return fmt.Errorf("invalid signature: %v", err)
	}

	// Parse webhook payload
	var event StripeWebhookPayload
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("failed to parse webhook payload: %v", err)
	}

	// Map Stripe status to internal status
	var status string
	switch event.Type {
	case "payment_intent.succeeded":
		status = "SUCCESS"
	case "payment_intent.payment_failed":
		status = "FAILED"
	default:
		return fmt.Errorf("unhandled event type: %s", event.Type)
	}

	// Update payment status
	if err := s.paymentStore.UpdatePaymentStatus(event.Data.Object.ID, status); err != nil {
		return fmt.Errorf("failed to update payment status: %v", err)
	}

	return nil
}

func (s *WebhookService) HandleRazorpayWebhook(payload []byte, signature string) error {
	// Verify webhook signature
	if err := s.verifyRazorpaySignature(payload, signature); err != nil {
		return fmt.Errorf("invalid signature: %v", err)
	}

	// Parse webhook payload
	var event RazorpayWebhookPayload
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("failed to parse webhook payload: %v", err)
	}

	// Map Razorpay status to internal status
	var status string
	switch event.Event {
	case "payment.captured":
		status = "SUCCESS"
	case "payment.failed":
		status = "FAILED"
	default:
		return fmt.Errorf("unhandled event type: %s", event.Event)
	}

	// Update payment status
	if err := s.paymentStore.UpdatePaymentStatus(event.Payload.Payment.Entity.ID, status); err != nil {
		return fmt.Errorf("failed to update payment status: %v", err)
	}

	return nil
}

func (s *WebhookService) verifyStripeSignature(payload []byte, signature string) error {
	secret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	if secret == "" {
		return fmt.Errorf("stripe webhook secret not configured")
	}

	// Implement Stripe signature verification logic
	// This is a simplified version. In production, use stripe-go library
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return fmt.Errorf("signature mismatch")
	}

	return nil
}

func (s *WebhookService) verifyRazorpaySignature(payload []byte, signature string) error {
	secret := os.Getenv("RAZORPAY_WEBHOOK_SECRET")
	if secret == "" {
		return fmt.Errorf("razorpay webhook secret not configured")
	}

	// Implement Razorpay signature verification logic
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return fmt.Errorf("signature mismatch")
	}

	return nil
}
