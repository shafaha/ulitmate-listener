package store

import (
	"context"

	"github.com/gofrs/uuid"
	"github.com/ultimate-listener/user-service/models"
)

type UserStore interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.UserUpdate, id uuid.UUID) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
}
