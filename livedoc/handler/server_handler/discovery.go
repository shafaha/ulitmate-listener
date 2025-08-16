package server_handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

const (
	serverRegistryKey  = "livedoc:servers"
	serverEventChannel = "livedoc:server_events"
)

type ServerInfo struct {
	ID   string `json:"id"`
	Addr string `json:"addr"`
}

type ServerEvent struct {
	Type   string     `json:"type"` // "register" or "unregister"
	Server ServerInfo `json:"server"`
}

type ServerDiscovery interface {
	Start(ctx context.Context)
	Stop()
	SetupWebSocketEndpoint(mux *http.ServeMux, upgrader websocket.Upgrader, serverHandler ServerHandler)
}

type serverDiscovery struct {
	redisClient *redis.Client
	mu          *sync.RWMutex
	logger      *zap.Logger
	serverID    string
	serverAddr  string
	handler     ServerHandler
	stopChan    chan struct{}
	serverInfo  ServerInfo
}

func NewServerDiscovery(logger *zap.Logger, redisClient *redis.Client, serverID string, serverAddr string, handler ServerHandler) *serverDiscovery {
	return &serverDiscovery{
		redisClient: redisClient,
		mu:          &sync.RWMutex{},
		logger:      logger,
		serverID:    serverID,
		serverAddr:  serverAddr,
		handler:     handler,
		stopChan:    make(chan struct{}),
		serverInfo: ServerInfo{
			ID:   serverID,
			Addr: serverAddr,
		},
	}
}

func (d *serverDiscovery) Start(ctx context.Context) {
	serverData, err := json.Marshal(d.serverInfo)
	if err != nil {
		d.logger.Fatal("Failed to marshal server info", zap.Error(err))
	}

	// Register this server
	if err := d.registerServer(ctx, serverData); err != nil {
		d.logger.Error("Failed to register server", zap.Error(err))
		return
	}

	// Connect to all existing servers (except self)
	servers, err := d.redisClient.HGetAll(ctx, serverRegistryKey).Result()
	if err != nil {
		d.logger.Error("Failed to fetch existing servers from registry", zap.Error(err))
	} else {
		for id, data := range servers {
			if id == d.serverID {
				continue
			}
			var info ServerInfo
			if err := json.Unmarshal([]byte(data), &info); err != nil {
				d.logger.Error("Failed to unmarshal server info", zap.String("serverID", id), zap.Error(err))
				continue
			}
			d.connectToServer(ctx, info.Addr, info.ID)
		}
	}

	// Start health check
	go d.healthCheck(ctx, serverData)

	// Start server event listener
	go d.listenServerEvents(ctx)
}

func (d *serverDiscovery) Stop() {
	close(d.stopChan)

	// Unregister server
	ctx := context.Background()
	if err := d.unregisterServer(ctx); err != nil {
		d.logger.Error("Failed to unregister server", zap.Error(err))
	}
}

func (d *serverDiscovery) registerServer(ctx context.Context, serverData []byte) error {
	d.logger.Info("Registering server", zap.String("serverID", d.serverID))

	d.logger.Info("Registering server", zap.String("serverID", d.serverID), zap.String("serverData", string(serverData)))
	// Add to server registry
	if err := d.redisClient.HSet(ctx, serverRegistryKey, d.serverID, serverData).Err(); err != nil {
		d.logger.Error("Failed to register server", zap.Error(err))
		return fmt.Errorf("failed to register server: %v", err)
	}

	// Publish registration event
	event := ServerEvent{
		Type:   "register",
		Server: d.serverInfo,
	}
	eventData, err := json.Marshal(event)
	if err != nil {
		d.logger.Error("Failed to marshal event", zap.Error(err))
		return fmt.Errorf("failed to marshal event: %v", err)
	}

	d.logger.Info("Publishing registration event", zap.String("eventData", string(eventData)))

	if err := d.redisClient.Publish(ctx, serverEventChannel, eventData).Err(); err != nil {
		d.logger.Error("Failed to publish registration event", zap.Error(err))
		return fmt.Errorf("failed to publish registration event: %v", err)
	}

	return nil
}

func (d *serverDiscovery) unregisterServer(ctx context.Context) error {
	d.logger.Info("Unregistering server", zap.String("serverID", d.serverID))
	// Remove server from Redis set
	if err := d.redisClient.HDel(ctx, serverRegistryKey, d.serverID).Err(); err != nil {
		return fmt.Errorf("failed to unregister server: %v", err)
	}

	// Publish unregistration event
	event := ServerEvent{
		Type:   "unregister",
		Server: d.serverInfo,
	}
	eventData, err := json.Marshal(event)
	if err != nil {
		d.logger.Error("Failed to marshal event", zap.Error(err))
		return fmt.Errorf("failed to marshal event: %v", err)
	}

	if err := d.redisClient.Publish(ctx, serverEventChannel, eventData).Err(); err != nil {
		d.logger.Error("Failed to publish unregistration event", zap.Error(err))
		return fmt.Errorf("failed to publish unregistration event: %v", err)
	}

	return nil
}

func (d *serverDiscovery) healthCheck(ctx context.Context, serverData []byte) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-d.stopChan:
			return
		case <-ticker.C:
			// Update server's last seen timestamp
			// d.logger.Info("Updating server health", zap.String("serverID", d.serverID))
			if err := d.redisClient.HSet(ctx, serverRegistryKey, d.serverID, serverData).Err(); err != nil {
				d.logger.Error("Failed to update server health", zap.Error(err))
			}
		}
	}
}

func (d *serverDiscovery) listenServerEvents(ctx context.Context) {
	pubsub := d.redisClient.Subscribe(ctx, serverEventChannel)
	defer pubsub.Close()

	for {
		select {
		case <-d.stopChan:
			return
		default:
			msg, err := pubsub.ReceiveMessage(ctx)
			if err != nil {
				d.logger.Error("Failed to receive message", zap.Error(err))
				continue
			}

			var event ServerEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				d.logger.Error("Failed to unmarshal event", zap.Error(err))
				continue
			}

			// Skip events from this server
			if event.Server.ID == d.serverID {
				continue
			}

			switch event.Type {
			case "register":
				// When a new server registers, connect to it
				d.connectToServer(ctx, event.Server.Addr, event.Server.ID)
			case "unregister":
				// Handle server unregistration
				d.handler.RemoveServer(event.Server.ID)
			}
		}
	}
}

func (d *serverDiscovery) connectToServer(ctx context.Context, addr string, serverID string) {
	d.logger.Info("Connecting to server", zap.String("addr", addr), zap.String("serverID", serverID))
	// Skip if already connected
	if d.handler.HasConnection(serverID) {
		return
	}

	u, err := url.Parse(addr + "/server/ws")
	if err != nil {
		d.logger.Error("Failed to parse server address",
			zap.String("addr", addr),
			zap.Error(err))
		return
	}

	// Add server_id query parameter
	q := u.Query()
	q.Set("server_id", d.serverID)
	u.RawQuery = q.Encode()

	// Connect to server
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, u.String(), nil)
	if err != nil {
		d.logger.Error("Failed to connect to server",
			zap.String("addr", addr),
			zap.String("serverID", serverID),
			zap.Error(err))
		return
	}

	// Create server client with outgoing flag
	serverClient := &ServerClient{
		ID:         fmt.Sprintf("%s-%s", d.serverID, serverID),
		Conn:       conn,
		ServerID:   serverID,
		IsOutgoing: true,
	}

	// Add to handler
	d.handler.AddServer(serverClient)

	d.logger.Info("Connected to server",
		zap.String("addr", addr),
		zap.String("serverID", serverID))
}

// Set up server-to-server WebSocket endpoint
func (d *serverDiscovery) SetupWebSocketEndpoint(mux *http.ServeMux, upgrader websocket.Upgrader, serverHandler ServerHandler) {
	mux.HandleFunc("/server/ws", func(w http.ResponseWriter, r *http.Request) {
		serverID := r.URL.Query().Get("server_id")
		if serverID == "" {
			d.logger.Error("Missing server_id parameter")
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			d.logger.Error("Failed to upgrade server connection", zap.Error(err))
			return
		}

		// Create server client with incoming flag
		serverClient := &ServerClient{
			ID:         fmt.Sprintf("%s-%s", serverID, d.serverID),
			Conn:       conn,
			ServerID:   serverID,
			IsOutgoing: false,
		}

		// Add to handler
		serverHandler.AddServer(serverClient)

		// Handle server connection
		go handleServerConnection(serverHandler, serverClient, d.logger)
	})
}

func handleServerConnection(handler ServerHandler, server *ServerClient, logger *zap.Logger) {
	defer func() {
		handler.RemoveServer(server.ServerID)
		server.Conn.Close()
	}()

	for {
		messageType, p, err := server.Conn.ReadMessage()
		logger.Info("Server connection read message",
			zap.Any("messageType", messageType),
			zap.Any("p", p),
			zap.Bool("isOutgoing", server.IsOutgoing))

		if err != nil {
			logger.Info("Server connection closed", zap.Error(err))
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Error("Unexpected close error", zap.Error(err))
			}
			break
		}

		if err := handler.HandleMessage(server, messageType, p); err != nil {
			logger.Error("Failed to handle server message", zap.Error(err))
			break
		}
	}
}
