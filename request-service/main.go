package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/ultimate-listener/request-service/handlers/medical_request"
	requestHandler "github.com/ultimate-listener/request-service/handlers/requests"
	"github.com/ultimate-listener/request-service/kafka"
	"github.com/ultimate-listener/request-service/middleware"
	medicalRequestService "github.com/ultimate-listener/request-service/service/medical_requests"
	requestService "github.com/ultimate-listener/request-service/service/requests"
	medicalRequestStore "github.com/ultimate-listener/request-service/store/medical_request"
	requestStore "github.com/ultimate-listener/request-service/store/requests"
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

	// Initialize Kafka producer
	kafkaBrokers := strings.Split(os.Getenv("KAFKA_BROKERS"), ",")
	producer, err := kafka.NewProducer(kafkaBrokers)
	if err != nil {
		log.Fatal("Failed to create Kafka producer:", err)
	}
	defer producer.Close()

	// Initialize stores
	requestStore := requestStore.NewRequestStore(db)
	medicalRequestStore := medicalRequestStore.NewMedicalRequestStore(db)

	// Initialize services
	requestService := requestService.NewRequestService(requestStore, producer)
	medicalRequestService := medicalRequestService.NewMedicalRequestService(medicalRequestStore, producer)

	// Initialize handlers
	requestHandler := requestHandler.NewRequestHandler(requestService)
	medicalRequestHandler := medical_request.NewMedicalRequestHandler(medicalRequestService)

	// Create a subrouter for API routes that need authentication
	apiRouter := mux.NewRouter().PathPrefix("/api").Subrouter()
	protected := apiRouter.PathPrefix("").Subrouter()

	// Apply middleware to the API subrouter
	protected.Use(middleware.CORSMiddleware()) // CORS should be first
	authMiddleware := middleware.NewAuthMiddleware(os.Getenv("JWT_SECRET"))
	protected.Use(authMiddleware.Authenticate)

	// Register routes first
	requestHandler.RegisterRoutes(protected)
	medicalRequestHandler.RegisterRoutes(protected)

	// Start server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, apiRouter); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
