package notification

import (
	"fmt"
	"net/smtp"
	"os"

	"github.com/ultimate-listener/payment-handler/handler/notification"
)

type NotificationService struct {
	emailConfig EmailConfig
	smsConfig   SMSConfig
}

type EmailConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type SMSConfig struct {
	Provider string
	APIKey   string
	From     string
}

func NewNotificationService() *NotificationService {
	return &NotificationService{
		emailConfig: EmailConfig{
			Host:     os.Getenv("EMAIL_HOST"),
			Port:     os.Getenv("EMAIL_PORT"),
			Username: os.Getenv("EMAIL_USERNAME"),
			Password: os.Getenv("EMAIL_PASSWORD"),
			From:     os.Getenv("EMAIL_FROM"),
		},
		smsConfig: SMSConfig{
			Provider: os.Getenv("SMS_PROVIDER"),
			APIKey:   os.Getenv("SMS_API_KEY"),
			From:     os.Getenv("SMS_FROM"),
		},
	}
}

func (s *NotificationService) SendPaymentConfirmation(req *notification.PaymentNotificationRequest) error {
	// Send email notification
	if req.Email != "" {
		if err := s.sendEmail(req.Email, s.buildPaymentEmailContent(req)); err != nil {
			return fmt.Errorf("failed to send email notification: %v", err)
		}
	}

	// Send SMS notification
	if req.PhoneNumber != "" {
		if err := s.sendSMS(req.PhoneNumber, s.buildPaymentSMSContent(req)); err != nil {
			return fmt.Errorf("failed to send SMS notification: %v", err)
		}
	}

	return nil
}

func (s *NotificationService) SendOTP(req *notification.OTPRequest) error {
	// Send OTP via email
	if req.Email != "" {
		if err := s.sendEmail(req.Email, s.buildOTPEmailContent(req)); err != nil {
			return fmt.Errorf("failed to send OTP via email: %v", err)
		}
	}

	// Send OTP via SMS
	if req.PhoneNumber != "" {
		if err := s.sendSMS(req.PhoneNumber, s.buildOTPSMSContent(req)); err != nil {
			return fmt.Errorf("failed to send OTP via SMS: %v", err)
		}
	}

	return nil
}

func (s *NotificationService) sendEmail(to, content string) error {
	auth := smtp.PlainAuth("", s.emailConfig.Username, s.emailConfig.Password, s.emailConfig.Host)
	addr := fmt.Sprintf("%s:%s", s.emailConfig.Host, s.emailConfig.Port)

	msg := []byte(fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: Payment Notification\r\n"+
		"Content-Type: text/plain; charset=UTF-8\r\n"+
		"\r\n"+
		"%s", s.emailConfig.From, to, content))

	return smtp.SendMail(addr, auth, s.emailConfig.From, []string{to}, msg)
}

func (s *NotificationService) sendSMS(to, content string) error {
	// Implement SMS sending logic based on the provider
	// This is a placeholder implementation
	switch s.smsConfig.Provider {
	case "TWILIO":
		return s.sendTwilioSMS(to, content)
	default:
		return fmt.Errorf("unsupported SMS provider: %s", s.smsConfig.Provider)
	}
}

func (s *NotificationService) sendTwilioSMS(to, content string) error {
	// Implement Twilio SMS sending logic
	// This is a placeholder implementation
	return nil
}

func (s *NotificationService) buildPaymentEmailContent(req *notification.PaymentNotificationRequest) string {
	return fmt.Sprintf(`Dear Customer,

Your payment of %v %s has been %s.
Payment ID: %s
Transaction Status: %s

Thank you for using our service.

Best regards,
Payment Team`,
		req.Amount, req.Currency, req.Status, req.PaymentID, req.Status)
}

func (s *NotificationService) buildPaymentSMSContent(req *notification.PaymentNotificationRequest) string {
	return fmt.Sprintf("Payment of %v %s is %s. ID: %s",
		req.Amount, req.Currency, req.Status, req.PaymentID)
}

func (s *NotificationService) buildOTPEmailContent(req *notification.OTPRequest) string {
	return fmt.Sprintf(`Dear Customer,

Your OTP for payment verification is: %s

This OTP will expire in 5 minutes.

Best regards,
Payment Team`,
		req.OTP)
}

func (s *NotificationService) buildOTPSMSContent(req *notification.OTPRequest) string {
	return fmt.Sprintf("Your payment verification OTP is: %s. Valid for 5 minutes.", req.OTP)
}
