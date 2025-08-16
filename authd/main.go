package main

import (
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/ultimate-listener/authd/handler/auth"
	"github.com/ultimate-listener/authd/middleware"
	authsvc "github.com/ultimate-listener/authd/service/auth"
	"github.com/ultimate-listener/authd/service/user"
	"github.com/ultimate-listener/authd/store/client"
	"github.com/ultimate-listener/authd/store/refresh_token"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found")
	}

	err := godotenv.Overload(".local.env") // overrides existing variables
	if err != nil {
		log.Fatalf("No .local.env file found")
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("POSTGRES_HOST"),
		os.Getenv("POSTGRES_PORT"),
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"))
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test database connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Generate RSA key pair for JWT signing
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatalf("Failed to generate RSA key pair: %v", err)
	}

	// Initialize user service client
	userClient := user.NewClient(os.Getenv("USER_SERVICE_URL"))

	// Initialize repositories
	clientRepo := client.NewclientStore(db)
	refreshTokenRepo := refresh_token.NewTokenStore(db)

	// Initialize service
	authService := authsvc.NewAuthService(
		userClient,
		clientRepo,
		refreshTokenRepo,
		privateKey,
		&privateKey.PublicKey,
		time.Hour,      // Access token expiry
		time.Hour*24*7, // Refresh token expiry (7 days)
		[]byte(os.Getenv("SHARED_SECRET")),
	)

	// Initialize handler
	authHandler := auth.NewHandler(authService)

	// Setup router with base path
	r := mux.NewRouter().PathPrefix("/api/v1").Subrouter()
	// Protected routes (authentication required)
	protected := r.PathPrefix("").Subrouter()
	protected.Use(middleware.CORS())

	// Register routes
	authHandler.RegisterRoutes(protected)

	// Start server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Starting server on port %s", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
