package models

import (
	"time"

	"github.com/google/uuid"
)

type Request struct {
	ID          uuid.UUID  `json:"id"`
	Topic       string     `json:"topic"`
	CreditRate  int        `json:"creditRate"`
	Problem     string     `json:"problem"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	Status      string     `json:"status"`
	RequesterID uuid.UUID  `json:"requesterId"`
	CreatedBy   uuid.UUID  `json:"createdBy"`
	UpdatedBy   uuid.UUID  `json:"updatedBy"`
	ClaimedBy   *uuid.UUID `json:"claimedBy"`
	Type        string     `json:"type"`
}

type MedicalRequest struct {
	RequestID uuid.UUID `json:"requestId"`
	Disease   string    `json:"disease"`
	Symptoms  string    `json:"symptoms"`
	Request   Request   `json:"request"`
}
