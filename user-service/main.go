package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	handler "github.com/ultimate-listener/user-service/handler/user"
	"github.com/ultimate-listener/user-service/middleware"
	service "github.com/ultimate-listener/user-service/service/user"
	store "github.com/ultimate-listener/user-service/store/user"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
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
		log.Fatal("Error connecting to the database:", err)
	}
	defer db.Close()

	// Initialize dependencies
	userStore := store.NewUserStore(db)
	userService := service.NewUserService(userStore)
	userHandler := handler.NewUserHandler(userService)

	// Setup router with base path
	r := mux.NewRouter().PathPrefix("/api/v1").Subrouter()

	// Public routes (no authentication required)
	public := r.PathPrefix("").Subrouter()
	public.HandleFunc("/signup", userHandler.SignUp).Methods("POST", "OPTIONS")
	public.HandleFunc("/validate-credentials", userHandler.ValidateCredentials).Methods("POST", "OPTIONS")

	// Protected routes (authentication required)
	protected := r.PathPrefix("").Subrouter()
	protected.HandleFunc("/me", userHandler.GetCurrentUser).Methods("GET", "OPTIONS")
	protected.HandleFunc("/me", userHandler.UpdateCurrentUser).Methods("PUT", "OPTIONS")
	protected.HandleFunc("/users/{id}", userHandler.GetUser).Methods("GET", "OPTIONS")
	protected.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods("DELETE", "OPTIONS")

	// Apply middleware chains
	// For public routes - only CORS and logging
	public.Use(middleware.CORS(), middleware.Logger())

	// For protected routes - CORS, logging, and JWT auth
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable is not set")
	}
	protected.Use(middleware.CORS(), middleware.Logger(), middleware.Auth(jwtSecret))

	// Create main router to handle all routes
	mainRouter := mux.NewRouter()
	mainRouter.PathPrefix("/api/v1").Handler(r)

	// Setup server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Handler:      mainRouter,
		Addr:         ":" + port,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	fmt.Printf("Server starting on port %s...\n", port)
	log.Fatal(srv.ListenAndServe())
}
