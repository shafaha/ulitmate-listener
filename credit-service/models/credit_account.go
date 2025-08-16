package models

import (
	"time"
)

// CreditAccount represents a user's credit account
type CreditAccount struct {
	ID          int64     `json:"id" db:"id"`
	UserID      string    `json:"user_id" db:"user_id"`
	CreditScore int       `json:"credit_score" db:"credit_score"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// CreditAccountCreate represents the data needed to create a credit account
type CreditAccountCreate struct {
	UserID string `json:"user_id" validate:"required"`
}

// CreditScoreUpdate represents the data needed to update a credit score
type CreditScoreUpdate struct {
	UserID string `json:"user_id" validate:"required"`
	Points int    `json:"points" validate:"required"`
}
