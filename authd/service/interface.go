package service

import (
	"context"

	"github.com/ultimate-listener/authd/models"
)

// UserService represents the external user service
type UserService interface {
	ValidateCredentials(ctx context.Context, email, password string) (string, error) // Returns user ID if valid
	GetUserByID(ctx context.Context, userID string) (*models.User, error)
}

type AuthService interface {
	// User authentication
	Login(ctx context.Context, email, password string) (*models.TokenPair, error)
	ValidateUserAndGenerateToken(ctx context.Context, userID string) (*models.TokenPair, error)
	RefreshToken(ctx context.Context, refreshTokenStr string) (*models.TokenPair, error)
	Logout(ctx context.Context, refreshTokenStr string) error

	// Client (service-to-service) authentication
	ClientCredentials(ctx context.Context, clientID, clientSecret string) (*models.TokenPair, error)

	// JWT operations
	GetJWKS() map[string]interface{}
}
