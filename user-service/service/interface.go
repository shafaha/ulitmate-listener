package service

import (
	"context"

	"github.com/gofrs/uuid"
	"github.com/ultimate-listener/user-service/models"
)

type UserService interface {
	// User operations
	CreateUser(ctx context.Context, signup *models.UserSignup) (*models.UserResponse, error)
	GetUser(ctx context.Context, id uuid.UUID) (*models.UserResponse, error)
	UpdateUser(ctx context.Context, id uuid.UUID, update *models.UserUpdate) (*models.UserResponse, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error

	// Additional operations that might be needed
	GetUserByEmail(ctx context.Context, email string) (*models.UserResponse, error)
	ValidateCredentials(ctx context.Context, email, password string) (*models.UserResponse, error)
}
