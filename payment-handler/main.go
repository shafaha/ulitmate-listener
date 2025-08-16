package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/ultimate-listener/payment-handler/config"
	notificationHandler "github.com/ultimate-listener/payment-handler/handler/notification"
	paymentHandler "github.com/ultimate-listener/payment-handler/handler/payment"
	transactionHandler "github.com/ultimate-listener/payment-handler/handler/transaction"
	webhookHandler "github.com/ultimate-listener/payment-handler/handler/webhook"
	notificationService "github.com/ultimate-listener/payment-handler/service/notification"
	paymentService "github.com/ultimate-listener/payment-handler/service/payment"
	transactionService "github.com/ultimate-listener/payment-handler/service/transaction"
	webhookService "github.com/ultimate-listener/payment-handler/service/webhook"
	paymentStore "github.com/ultimate-listener/payment-handler/store/payment"
	transactionStore "github.com/ultimate-listener/payment-handler/store/transaction"
)

func init() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		// Try loading from .local.env if .env doesn't exist
		if err := godotenv.Load(".local.env"); err != nil {
			log.Printf("No .env or .local.env file found: %v", err)
		}
	}
}

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database connection
	db, err := sql.Open("postgres", cfg.GetDatabaseDSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test database connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Initialize stores
	paymentStr := paymentStore.NewPaymentStore(db)
	transactionStr := transactionStore.NewTransactionStore(db)

	// Initialize services
	notificationSvc := notificationService.NewNotificationService()
	transactionSvc := transactionService.NewTransactionService(transactionStr)
	paymentSvc := paymentService.NewPaymentService(paymentStr)
	webhookSvc := webhookService.NewWebhookService(paymentStr)

	// Initialize handlers
	paymentHdlr := paymentHandler.NewPaymentHandler(paymentSvc)
	notificationHdlr := notificationHandler.NewNotificationHandler(notificationSvc)
	transactionHdlr := transactionHandler.NewTransactionHandler(transactionSvc)
	webhookHdlr := webhookHandler.NewWebhookHandler(webhookSvc)

	// Create router and register routes
	router := mux.NewRouter()

	// Register API routes
	paymentHdlr.RegisterRoutes(router)
	notificationHdlr.RegisterRoutes(router)
	transactionHdlr.RegisterRoutes(router)
	webhookHdlr.RegisterRoutes(router)

	// Add middleware
	router.Use(loggingMiddleware)

	// Create server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on port %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server is shutting down...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf(
			"%s %s %s",
			r.Method,
			r.RequestURI,
			time.Since(start),
		)
	})
}
