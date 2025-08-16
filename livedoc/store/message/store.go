package message

import (
	"context"
	"sort"
	"time"

	"github.com/gocql/gocql"
	"github.com/google/uuid"
	"github.com/ultimate-listener/livedoc/models"
	"go.uber.org/zap"
)

type messageStore struct {
	session *gocql.Session
	logger  *zap.Logger
}

func NewMessageStore(hosts []string, keyspace string, logger *zap.Logger) (*messageStore, error) {
	cluster := gocql.NewCluster(hosts...)
	cluster.Keyspace = keyspace
	cluster.Consistency = gocql.Quorum
	cluster.ProtoVersion = 4

	session, err := cluster.CreateSession()
	if err != nil {
		return nil, err
	}

	return &messageStore{session: session, logger: logger}, nil
}

func (c *messageStore) SaveMessage(ctx context.Context, msg *models.Message) error {
	// Generate UUID if not provided
	if msg.ID == "" {
		msg.ID = uuid.New().String()
	}

	// Set creation time if not provided
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now()
	}

	// Insert message for sender's perspective
	query := `INSERT INTO messages (type, id, sender_id, recipient_id, content, created_at, direction) 
			 VALUES (?, ?, ?, ?, ?, ?, ?)`
	if err := c.session.Query(query,
		msg.Type,
		msg.ID,
		msg.SenderID,
		msg.RecipientID,
		msg.Content,
		msg.CreatedAt,
		"outgoing",
	).WithContext(ctx).Exec(); err != nil {
		c.logger.Error("Failed to save message", zap.Error(err))
		return err
	}

	// Insert message for recipient's perspective (with reversed sender/recipient)
	query = `INSERT INTO messages (type, id, sender_id, recipient_id, content, created_at, direction) 
			 VALUES (?, ?, ?, ?, ?, ?)`
	return c.session.Query(query,
		msg.Type,
		msg.ID,
		msg.RecipientID,
		msg.SenderID,
		msg.Content,
		msg.CreatedAt,
		"incoming",
	).WithContext(ctx).Exec()
}

func (c *messageStore) GetMessages(ctx context.Context, userID string, otherUserID string, limit int) ([]*models.Message, error) {
	query := `SELECT type, id, sender_id, recipient_id, content, created_at, direction 
			 FROM messages 
			 WHERE sender_id = ? AND recipient_id = ?
			 PER PARTITION LIMIT ? ALLOW FILTERING`

	iter := c.session.Query(query, userID, otherUserID, limit).WithContext(ctx).Iter()

	var messages []*models.Message
	var msg models.Message
	for iter.Scan(&msg.Type, &msg.ID, &msg.SenderID, &msg.RecipientID, &msg.Content, &msg.CreatedAt, &msg.Direction) {
		if msg.Direction == "incoming" {
			temp := msg.SenderID
			msg.SenderID = msg.RecipientID
			msg.RecipientID = temp
		}
		messages = append(messages, &msg)
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}

	return messages, nil
}

func (c *messageStore) GetRecentConversations(ctx context.Context, userID string, limit int) ([]*models.Conversation, error) {
	// Get the most recent message for each conversation
	query := `SELECT type, id, sender_id, recipient_id, content, created_at 
			 FROM messages 
			 WHERE sender_id = ?
			 PER PARTITION LIMIT 1 ALLOW FILTERING`

	iter := c.session.Query(query, userID).WithContext(ctx).Iter()

	conversations := make(map[string]*models.Conversation)
	var msg models.Message
	for iter.Scan(&msg.Type, &msg.ID, &msg.SenderID, &msg.RecipientID, &msg.Content, &msg.CreatedAt) {
		otherUserID := msg.RecipientID
		if _, exists := conversations[otherUserID]; !exists {
			conversations[otherUserID] = &models.Conversation{
				UserID:      otherUserID,
				LastMessage: &msg,
			}
		}
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}

	// Convert map to slice and sort by last message time
	var result []*models.Conversation
	for _, conv := range conversations {
		result = append(result, conv)
	}

	// Sort conversations by last message time (descending)
	sort.Slice(result, func(i, j int) bool {
		return result[i].LastMessage.CreatedAt.After(result[j].LastMessage.CreatedAt)
	})

	// Limit the number of conversations
	if len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}

func (c *messageStore) Close() {
	c.session.Close()
}
