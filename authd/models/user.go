package models

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user in the system
type User struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// UserResponse represents the response from the user service
type UserResponse struct {
	Success bool `json:"success"`
	Data    struct {
		ID        uuid.UUID `json:"id"`
		Email     string    `json:"email"`
		Name      string    `json:"name"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
	} `json:"data"`
}
