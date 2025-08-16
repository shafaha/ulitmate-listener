package chat_handler

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gorilla/websocket"
	"github.com/ultimate-listener/livedoc/models"
	"github.com/ultimate-listener/livedoc/store"
	"go.uber.org/zap"
)

type Client struct {
	ID     string
	Conn   *websocket.Conn
	UserID string
}

type ChatHandler interface {
	HandleMessage(client *Client, messageType int, payload []byte) error
	AddClient(client *Client) error
	RemoveClient(clientID string)
	HandleServerMessage(msg *models.Message) error
	SetServerConnector(serverConn ServerConnector)
}

type ServerConnector interface {
	SendToServer(serverID string, msg *models.Message) error
}

type chatHandler struct {
	clients      map[string]*Client
	mu           *sync.RWMutex
	logger       *zap.Logger
	redisClient  store.CacheStore
	messageStore store.MessageStore
	serverID     string
	serverConn   ServerConnector
	jwtSecret    string
}

func NewChatHandler(logger *zap.Logger, redisClient store.CacheStore, dbClient store.MessageStore, serverID string, jwtSecret string) *chatHandler {
	return &chatHandler{
		clients:      make(map[string]*Client),
		mu:           &sync.RWMutex{},
		logger:       logger,
		redisClient:  redisClient,
		messageStore: dbClient,
		serverID:     serverID,
		jwtSecret:    jwtSecret,
	}
}

func (h *chatHandler) SetServerConnector(serverConn ServerConnector) {
	h.serverConn = serverConn
}

func (h *chatHandler) AddClient(client *Client) error {
	h.logger.Info("Adding client", zap.String("clientID", client.ID))
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client.ID] = client

	// Add to Redis
	ctx := context.Background()
	h.logger.Info("Adding client", zap.String("clientID", client.ID))
	return h.redisClient.AddUserConnection(ctx, client.UserID, client.ID)
}

func (h *chatHandler) RemoveClient(clientID string) {
	h.logger.Info("Removing client", zap.String("clientID", clientID))
	h.mu.Lock()
	client, exists := h.clients[clientID]
	if exists {
		delete(h.clients, clientID)
	}
	h.mu.Unlock()

	if exists {
		ctx := context.Background()
		if err := h.redisClient.RemoveUserConnection(ctx, client.UserID); err != nil {
			h.logger.Error("Failed to remove user connection from Redis",
				zap.String("userID", client.UserID),
				zap.Error(err))
		}
	}

	h.logger.Info("Removed client", zap.String("clientID", clientID))
}

func (h *chatHandler) HandleMessage(client *Client, messageType int, payload []byte) error {
	h.logger.Info("Handling message", zap.String("clientID", client.ID), zap.Int("messageType", messageType))
	if payload == nil {
		h.logger.Error("Payload is nil")
		return nil
	}

	var msg models.Message
	if err := json.Unmarshal(payload, &msg); err != nil {
		h.logger.Error("Failed to unmarshal message", zap.Error(err))
		return err
	}

	ctx := context.Background()

	switch msg.Type {
	case "chat":
		return h.handleChatMessage(ctx, client, &msg)
	case "history":
		return h.handleHistoryRequest(ctx, client, &msg)
	case "conversations":
		return h.handleConversationsRequest(ctx, client)
	case "auth":
		// Handle re-authentication
		var authPayload struct {
			Type  string `json:"type"`
			Token string `json:"token"`
		}
		if err := json.Unmarshal(payload, &authPayload); err != nil {
			h.logger.Error("Failed to unmarshal auth payload", zap.Error(err))
			return h.sendTypedResponse(client, "auth_response", "error", "Invalid auth payload")
		}

		if authPayload.Token == "" {
			h.logger.Info("Missing token in auth message", zap.String("clientID", client.ID))
			return h.sendTypedResponse(client, "auth_response", "error", "Missing token in auth message")
		}

		token, err := jwt.Parse(authPayload.Token, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				h.logger.Error("Unexpected signing method", zap.String("method", token.Method.Alg()))
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(h.jwtSecret), nil
		})

		if err != nil || !token.Valid {
			h.logger.Error("Invalid or expired token", zap.Error(err))
			return h.sendTypedResponse(client, "auth_response", "error", "Invalid or expired token")
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			h.logger.Error("Failed to extract claims from token")
			return h.sendTypedResponse(client, "auth_response", "error", "Failed to extract claims from token")
		}
		userID, ok := claims["sub"].(string)
		if !ok {
			h.logger.Error("Failed to get user_id from token claims")
			return h.sendTypedResponse(client, "auth_response", "error", "Failed to get user_id from token claims")
		}

		client.UserID = userID
		if err := h.redisClient.AddUserConnection(ctx, client.UserID, client.ID); err != nil {
			h.logger.Error("Failed to re-add client to Redis", zap.Error(err))
			return h.sendTypedResponse(client, "auth_response", "error", "Failed to reestablish connection")
		}
		h.logger.Info("Re-authenticated client", zap.String("clientID", client.ID), zap.String("userID", client.UserID))
		return h.sendTypedResponse(client, "auth_response", "success", "Re-authenticated successfully")
	default:
		return h.sendError(client, "Unknown message type: "+msg.Type)
	}
}

func (h *chatHandler) handleChatMessage(ctx context.Context, client *Client, msg *models.Message) error {
	h.logger.Info("Handling chat message", zap.String("clientID", client.ID), zap.String("recipientID", msg.RecipientID))
	// Check if recipient is active
	isActive, err := h.redisClient.IsUserActive(ctx, msg.RecipientID)
	if err != nil {
		h.logger.Error("Failed to check if recipient is active", zap.Error(err))
		return err
	}
	h.logger.Info("Recipient is active", zap.String("recipientID", msg.RecipientID), zap.Bool("isActive", isActive))

	// Prepare message for storage
	msg.SenderID = client.UserID
	msg.Type = "chat"
	msg.CreatedAt = time.Now()

	// Save message to ScyllaDB (this will save for both sender and recipient)
	if err := h.messageStore.SaveMessage(ctx, msg); err != nil {
		h.logger.Error("Failed to save message", zap.Error(err))
		return err
	}

	// If recipient is not active, just store the message
	if !isActive {
		h.logger.Info("Recipient is offline", zap.String("recipientID", msg.RecipientID))
		return h.sendError(client, "Recipient is offline")
	}

	// Get recipient's connection details
	recipientConn, err := h.redisClient.GetUserConnection(ctx, msg.RecipientID)
	if err != nil {
		h.logger.Error("Failed to get recipient's connection details", zap.Error(err))
		return err
	}

	h.logger.Info("Recipient connection details", zap.Any("recipientConn", recipientConn))
	// If recipient is connected to this server, send directly
	h.mu.RLock()
	for _, c := range h.clients {
		if c.ID == recipientConn.ConnID {
			response := models.Message{
				Type:        "chat",
				ID:          msg.ID,
				SenderID:    msg.SenderID,
				RecipientID: msg.RecipientID,
				Content:     msg.Content,
				CreatedAt:   msg.CreatedAt,
			}
			data, err := json.Marshal(response)
			if err != nil {
				h.logger.Error("Failed to marshal response", zap.Error(err))
				h.mu.RUnlock()
				return err
			}
			h.logger.Info("Sending message to client", zap.String("clientID", c.ID), zap.String("recipientID", msg.RecipientID), zap.String("data", string(data)))
			h.mu.RUnlock()
			return c.Conn.WriteMessage(websocket.TextMessage, data)
		}
	}
	h.mu.RUnlock()

	// If recipient is connected to a different server, route through server-to-server
	if recipientConn.ServerID != h.serverID {
		serverMsg := &models.Message{
			Type:        "server_chat",
			ID:          msg.ID,
			SenderID:    msg.SenderID,
			RecipientID: msg.RecipientID,
			Content:     msg.Content,
			CreatedAt:   msg.CreatedAt,
		}
		return h.serverConn.SendToServer(recipientConn.ServerID, serverMsg)
	}

	return nil
}

func (h *chatHandler) handleHistoryRequest(ctx context.Context, client *Client, msg *models.Message) error {
	h.logger.Info("Handling history request", zap.String("clientID", client.ID), zap.String("recipientID", msg.RecipientID))
	messages, err := h.messageStore.GetMessages(ctx, client.UserID, msg.RecipientID, 50)
	if err != nil {
		h.logger.Error("Failed to get messages", zap.Error(err))
		return err
	}

	response := models.MessageResponse{
		Type:        "history",
		Messages:    messages,
		SenderID:    client.UserID,
		RecipientID: msg.RecipientID,
	}

	data, err := json.Marshal(response)
	if err != nil {
		h.logger.Error("Failed to marshal response", zap.Error(err))
		return err
	}

	return client.Conn.WriteMessage(websocket.TextMessage, data)
}

func (h *chatHandler) handleConversationsRequest(ctx context.Context, client *Client) error {
	h.logger.Info("Handling conversations request", zap.String("clientID", client.ID))
	conversations, err := h.messageStore.GetRecentConversations(ctx, client.UserID, 20)
	if err != nil {
		h.logger.Error("Failed to get conversations", zap.Error(err))
		return err
	}

	response := models.MessageResponse{
		Type:     "conversations",
		Messages: make([]*models.Message, len(conversations)),
	}

	for i, conv := range conversations {
		response.Messages[i] = conv.LastMessage
	}

	data, err := json.Marshal(response)
	if err != nil {
		h.logger.Error("Failed to marshal response", zap.Error(err))
		return err
	}

	return client.Conn.WriteMessage(websocket.TextMessage, data)
}

func (h *chatHandler) sendError(client *Client, errMsg string) error {
	h.logger.Info("Sending error", zap.String("clientID", client.ID), zap.String("errMsg", errMsg))
	response := models.MessageResponse{
		Type:        "error",
		Error:       errMsg,
		SenderID:    client.UserID,
		RecipientID: client.UserID,
	}

	data, err := json.Marshal(response)
	if err != nil {
		h.logger.Error("Failed to marshal response", zap.Error(err))
		return err
	}

	return client.Conn.WriteMessage(websocket.TextMessage, data)
}

func (h *chatHandler) HandleServerMessage(msg *models.Message) error {
	h.logger.Info("Handling server message", zap.String("msg", msg.SenderID), zap.String("recipientID", msg.RecipientID))
	ctx := context.Background()

	// Get recipient's connection details
	recipientConn, err := h.redisClient.GetUserConnection(ctx, msg.RecipientID)
	if err != nil {
		h.logger.Error("Failed to get recipient's connection details", zap.Error(err))
		return err
	}

	// Find recipient client and send message
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, c := range h.clients {
		if c.ID == recipientConn.ConnID {
			h.logger.Info("Sending message to client", zap.String("clientID", c.ID), zap.String("recipientID", msg.RecipientID))
			response := models.Message{
				Type:        "chat",
				ID:          msg.ID,
				SenderID:    msg.SenderID,
				RecipientID: msg.RecipientID,
				Content:     msg.Content,
				CreatedAt:   msg.CreatedAt,
			}
			data, err := json.Marshal(response)
			if err != nil {
				h.logger.Error("Failed to marshal response", zap.Error(err))
				return err
			}
			if err := c.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				h.logger.Error("Failed to send message to client", zap.Error(err))
				return err
			}
			return nil
		}
	}
	h.logger.Info("No client found", zap.String("recipientID", msg.RecipientID))
	return nil
}

func (h *chatHandler) sendTypedResponse(client *Client, msgType, status, message string) error {
	resp := map[string]interface{}{
		"type": msgType,
		"data": map[string]string{
			"status":  status,
			"message": message,
		},
	}
	data, _ := json.Marshal(resp)
	return client.Conn.WriteMessage(websocket.TextMessage, data)
}
