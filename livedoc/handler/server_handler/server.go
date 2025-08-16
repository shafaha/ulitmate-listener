package server_handler

import (
	"encoding/json"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/ultimate-listener/livedoc/models"
	"go.uber.org/zap"
)

type ServerClient struct {
	ID         string
	Conn       *websocket.Conn
	ServerID   string
	IsOutgoing bool // true if this is an outgoing connection, false if incoming
}

type ServerHandler interface {
	AddServer(server *ServerClient)
	RemoveServer(serverID string)
	HandleMessage(server *ServerClient, messageType int, payload []byte) error
	BroadcastMessage(msg *models.Message) error
	SendToServer(serverID string, msg *models.Message) error
	HasConnection(serverID string) bool
}

type serverHandler struct {
	incomingServers map[string]*ServerClient // servers that connected to us
	outgoingServers map[string]*ServerClient // servers we connected to
	mu              *sync.RWMutex
	logger          *zap.Logger
	serverID        string
	onMessage       func(serverID string, msg *models.Message) error
}

func NewServerHandler(logger *zap.Logger, serverID string, onMessage func(serverID string, msg *models.Message) error) *serverHandler {
	return &serverHandler{
		incomingServers: make(map[string]*ServerClient),
		outgoingServers: make(map[string]*ServerClient),
		mu:              &sync.RWMutex{},
		logger:          logger,
		serverID:        serverID,
		onMessage:       onMessage,
	}
}

func (h *serverHandler) AddServer(server *ServerClient) {
	h.logger.Info("Adding server",
		zap.String("serverID", server.ServerID),
		zap.Bool("isOutgoing", server.IsOutgoing))

	h.mu.Lock()
	defer h.mu.Unlock()

	if server.IsOutgoing {
		h.outgoingServers[server.ServerID] = server
	} else {
		h.incomingServers[server.ServerID] = server
	}
}

func (h *serverHandler) RemoveServer(serverID string) {
	h.logger.Info("Removing server", zap.String("serverID", serverID))
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.incomingServers, serverID)
	delete(h.outgoingServers, serverID)
}

func (h *serverHandler) HandleMessage(server *ServerClient, messageType int, payload []byte) error {
	h.logger.Info("Handling message",
		zap.String("serverID", server.ServerID),
		zap.Bool("isOutgoing", server.IsOutgoing))

	var msg models.Message
	if err := json.Unmarshal(payload, &msg); err != nil {
		h.logger.Error("Failed to unmarshal message", zap.Error(err))
		return err
	}

	return h.onMessage(server.ServerID, &msg)
}

func (h *serverHandler) BroadcastMessage(msg *models.Message) error {
	h.logger.Info("Broadcasting message",
		zap.String("msg", msg.SenderID),
		zap.String("recipientID", msg.RecipientID))

	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(msg)
	if err != nil {
		h.logger.Error("Failed to marshal message", zap.Error(err))
		return err
	}

	// Send to all servers (both incoming and outgoing)
	for _, server := range h.incomingServers {
		if err := server.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
			h.logger.Error("Failed to send message to incoming server",
				zap.String("serverID", server.ServerID),
				zap.Error(err))
		}
	}

	for _, server := range h.outgoingServers {
		if err := server.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
			h.logger.Error("Failed to send message to outgoing server",
				zap.String("serverID", server.ServerID),
				zap.Error(err))
		}
	}

	return nil
}

func (h *serverHandler) SendToServer(serverID string, msg *models.Message) error {
	h.logger.Info("Sending message to server",
		zap.String("serverID", serverID),
		zap.String("msg", msg.SenderID),
		zap.String("recipientID", msg.RecipientID))

	h.mu.RLock()
	defer h.mu.RUnlock()

	// Try outgoing connection first
	server, exists := h.outgoingServers[serverID]
	if !exists {
		// If no outgoing connection, try incoming connection
		server, exists = h.incomingServers[serverID]
		if !exists {
			h.logger.Error("No connection to server", zap.String("serverID", serverID))
			return nil
		}
	}

	data, err := json.Marshal(msg)
	if err != nil {
		h.logger.Error("Failed to marshal message", zap.Error(err))
		return err
	}

	return server.Conn.WriteMessage(websocket.TextMessage, data)
}

func (h *serverHandler) HasConnection(serverID string) bool {
	h.logger.Info("Checking if server is connected", zap.String("serverID", serverID))
	h.mu.RLock()
	defer h.mu.RUnlock()

	_, hasIncoming := h.incomingServers[serverID]
	_, hasOutgoing := h.outgoingServers[serverID]
	return hasIncoming || hasOutgoing
}
