package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Payment  PaymentConfig
	Email    EmailConfig
	SMS      SMSConfig
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
}

type PaymentConfig struct {
	StripeAPIKey          string
	StripeWebhookSecret   string
	RazorpayKeyID         string
	RazorpayKeySecret     string
	RazorpayWebhookSecret string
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

func Load() (*Config, error) {
	config := &Config{
		Server: ServerConfig{
			Port: getEnvOrDefault("PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:     getEnvOrDefault("DB_HOST", "localhost"),
			Port:     getEnvOrDefault("DB_PORT", "5432"),
			Name:     getEnvOrDefault("DB_NAME", "payment_handler"),
			User:     getEnvOrDefault("DB_USER", "postgres"),
			Password: getEnvOrDefault("DB_PASSWORD", "postgres"),
		},
		Payment: PaymentConfig{
			StripeAPIKey:          getEnvOrDefault("STRIPE_API_KEY", ""),
			StripeWebhookSecret:   getEnvOrDefault("STRIPE_WEBHOOK_SECRET", ""),
			RazorpayKeyID:         getEnvOrDefault("RAZORPAY_KEY_ID", ""),
			RazorpayKeySecret:     getEnvOrDefault("RAZORPAY_KEY_SECRET", ""),
			RazorpayWebhookSecret: getEnvOrDefault("RAZORPAY_WEBHOOK_SECRET", ""),
		},
		Email: EmailConfig{
			Host:     getEnvOrDefault("EMAIL_HOST", "smtp.gmail.com"),
			Port:     getEnvOrDefault("EMAIL_PORT", "587"),
			Username: getEnvOrDefault("EMAIL_USERNAME", ""),
			Password: getEnvOrDefault("EMAIL_PASSWORD", ""),
			From:     getEnvOrDefault("EMAIL_FROM", ""),
		},
		SMS: SMSConfig{
			Provider: getEnvOrDefault("SMS_PROVIDER", "TWILIO"),
			APIKey:   getEnvOrDefault("SMS_API_KEY", ""),
			From:     getEnvOrDefault("SMS_FROM", ""),
		},
	}

	// Validate required configurations
	if err := config.validate(); err != nil {
		return nil, err
	}

	return config, nil
}

func (c *Config) validate() error {
	// Validate database configuration
	if c.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if c.Database.Port == "" {
		return fmt.Errorf("database port is required")
	}
	if c.Database.Name == "" {
		return fmt.Errorf("database name is required")
	}
	if c.Database.User == "" {
		return fmt.Errorf("database user is required")
	}
	if c.Database.Password == "" {
		return fmt.Errorf("database password is required")
	}

	// Validate payment configuration
	if c.Payment.StripeAPIKey == "" && c.Payment.RazorpayKeyID == "" {
		return fmt.Errorf("at least one payment gateway configuration is required")
	}

	return nil
}

func (c *Config) GetDatabaseDSN() string {
	return fmt.Sprintf("host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
		c.Database.Host,
		c.Database.Port,
		c.Database.Name,
		c.Database.User,
		c.Database.Password,
	)
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
