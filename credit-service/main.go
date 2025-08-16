package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
	"github.com/ultimate-listener/credit-service/handler"
	"github.com/ultimate-listener/credit-service/service"
	"github.com/ultimate-listener/credit-service/store"
)

func main() {
	// Initialize DB connection
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer db.Close()

	// Initialize repository
	creditRepo := store.NewPostgresCreditRepository(db)

	// Initialize external service clients
	userServiceURL := os.Getenv("USER_SERVICE_URL")
	if userServiceURL == "" {
		userServiceURL = "http://user-service:8080"
	}
	userService := service.NewUserServiceClient(userServiceURL)

	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		authServiceURL = "http://auth-service:8080"
	}
	authService := service.NewAuthServiceClient(authServiceURL)

	// Initialize service
	creditService := service.NewCreditService(creditRepo, userService, authService)

	// Initialize handler
	creditHandler := handler.NewCreditHandler(creditService)

	// Setup routes
	http.HandleFunc("/api/credit-accounts", creditHandler.CreateCreditAccount)
	http.HandleFunc("/api/credit-accounts/score", creditHandler.UpdateCreditScore)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
