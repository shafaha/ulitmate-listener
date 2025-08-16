package store

import (
	"context"

	"github.com/ultimate-listener/livedoc/models"
)

type CacheStore interface {
	AddUserConnection(ctx context.Context, userID, connID string) error
	GetUserConnection(ctx context.Context, userID string) (*models.UserConnection, error)
	RemoveUserConnection(ctx context.Context, userID string) error
	IsUserActive(ctx context.Context, userID string) (bool, error)
}

type MessageStore interface {
	SaveMessage(ctx context.Context, msg *models.Message) error
	GetMessages(ctx context.Context, userID string, otherUserID string, limit int) ([]*models.Message, error)
	GetRecentConversations(ctx context.Context, userID string, limit int) ([]*models.Conversation, error)
	Close()
}
