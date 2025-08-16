package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/ultimate-listener/livedoc/config"
	"github.com/ultimate-listener/livedoc/handler/chat_handler"
	"github.com/ultimate-listener/livedoc/handler/server_handler"
	"github.com/ultimate-listener/livedoc/models"
	"github.com/ultimate-listener/livedoc/store/connection_cache"
	"github.com/ultimate-listener/livedoc/store/message"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ultimate-listener/livedoc/middleware"
	"go.uber.org/zap"
)

var (
	upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true // In production, implement proper origin checking
		},
	}

	configPath = flag.String("config", "config/config.yaml", "path to config file")
	serverID   = flag.String("server-id", "", "server ID (overrides config)")
	serverAddr = flag.String("addr", "", "server address (overrides config)")
	serverPort = flag.Int("port", 0, "server port (overrides config)")
)

func createRedisClient(host string, port int, password string, db int) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", host, port),
		Password: password,
		DB:       db,
	})

	// Test connection
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return client, nil
}

func main() {
	// Parse command line flags
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// override the config with the command line flags
	if *serverID != "" {
		cfg.Server.ID = *serverID
	}
	if *serverAddr != "" {
		cfg.Server.Addr = *serverAddr
	}
	if *serverPort != 0 {
		cfg.Server.Port = *serverPort
	}

	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Sync()
	log.Println(cfg.Server.Addr, cfg.Server.ID, cfg.Server.Port)

	redisClient, err := createRedisClient(cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}

	// Initialize Redis client
	connCache, err := connection_cache.NewClient(redisClient, cfg.Server.ID)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()

	// Initialize ScyllaDB client
	messageStore, err := message.NewMessageStore(cfg.ScyllaDB.Hosts, cfg.ScyllaDB.Keyspace, logger)
	if err != nil {
		logger.Fatal("Failed to connect to ScyllaDB", zap.Error(err))
	}
	defer messageStore.Close()

	// Initialize chat handler
	chatHandler := chat_handler.NewChatHandler(logger, connCache, messageStore, cfg.Server.ID, cfg.Auth.JWTSecret)

	// Initialize server handler
	serverHandler := server_handler.NewServerHandler(logger, cfg.Server.ID, func(serverID string, msg *models.Message) error {
		// Handle incoming server messages
		if msg.Type == "server_chat" {
			// Forward message to the appropriate client
			return chatHandler.HandleServerMessage(msg)
		}
		return nil
	})

	chatHandler.SetServerConnector(serverHandler)

	// Initialize server discovery
	serverDiscovery := server_handler.NewServerDiscovery(
		logger,
		redisClient,
		cfg.Server.ID,
		"ws://"+cfg.Server.Addr,
		serverHandler,
	)

	// Start server discovery
	ctx := context.Background()
	serverDiscovery.Start(ctx)
	defer serverDiscovery.Stop()

	// Create a new mux for routing
	mux := http.NewServeMux()

	// Set up HTTP routes
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		// Try to get user ID from context (set by JWT middleware)
		userID, ok := middleware.GetUserID(r.Context())
		if !ok {
			// If not found, try to get token from query and validate it here
			tokenString := r.URL.Query().Get("token")
			if tokenString == "" {
				logger.Error("Missing token in query parameter and context")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// Parse and validate the token (reuse logic from middleware)
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					logger.Warn("Unexpected signing method", zap.String("method", token.Method.Alg()))
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(cfg.Auth.JWTSecret), nil
			})
			if err != nil {
				logger.Error("Failed to parse JWT token", zap.Error(err))
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			if !token.Valid {
				logger.Warn("Invalid JWT token")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				logger.Error("Failed to extract JWT claims")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			userIDVal, ok := claims["sub"].(string)
			if !ok {
				logger.Error("Failed to get user_id from JWT claims")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			userID = userIDVal
		}
		logger.Info("User ID", zap.String("userID", userID))

		// Create a new response writer that supports hijacking
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			logger.Error("Failed to upgrade connection", zap.Error(err))
			return
		}

		// Create new client
		client := &chat_handler.Client{
			ID:     uuid.New().String(),
			Conn:   conn,
			UserID: userID, // Use the authenticated user ID
		}

		// Add client to handler
		if err := chatHandler.AddClient(client); err != nil {
			logger.Error("Failed to add client", zap.Error(err))
			conn.Close()
			return
		}

		// Handle client connection
		go handleClientConnection(chatHandler, client, logger)
	})

	// Set up server-to-server WebSocket endpoint
	serverDiscovery.SetupWebSocketEndpoint(mux, upgrader, serverHandler)

	// Add health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Create server with middleware
	srv := &http.Server{
		Addr:    cfg.Server.Addr,
		Handler: middleware.JWTAuth(cfg.Auth.JWTSecret, logger)(mux),
	}

	// Start server in a goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Graceful shutdown
	logger.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited properly")
}

func handleClientConnection(handler chat_handler.ChatHandler, client *chat_handler.Client, logger *zap.Logger) {
	defer func() {
		handler.RemoveClient(client.ID)
		client.Conn.Close()
	}()

	for {
		messageType, p, err := client.Conn.ReadMessage()
		if err != nil {
			logger.Info("Client connection closed", zap.Error(err))
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				logger.Error("Unexpected close error", zap.Error(err))
			}
			break
		}

		if err := handler.HandleMessage(client, messageType, p); err != nil {
			logger.Error("Failed to handle message", zap.Error(err))
			break
		}
	}
}
