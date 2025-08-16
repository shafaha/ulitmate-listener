package middleware

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/mux"
)

// CORSMiddleware handles CORS headers and preflight requests
func CORSMiddleware() mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get allowed origins from environment variable or use default
			allowedOrigins := strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",")
			if len(allowedOrigins) == 0 {
				allowedOrigins = []string{"http://localhost:5173"} // Default development origin
			}

			// Get the origin from the request
			origin := r.Header.Get("Origin")
			log.Printf("Request Origin: %s", origin)
			log.Printf("Allowed Origins: %v", allowedOrigins)

			// Always set CORS headers for preflight requests
			if r.Method == "OPTIONS" {
				// For preflight requests, we'll allow the origin if it's in our list
				for _, allowedOrigin := range allowedOrigins {
					if origin == strings.TrimSpace(allowedOrigin) {
						w.Header().Set("Access-Control-Allow-Origin", origin)
						w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
						w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Accept")
						w.Header().Set("Access-Control-Allow-Credentials", "true")
						w.Header().Set("Access-Control-Max-Age", "3600") // 1 hour
						w.WriteHeader(http.StatusOK)
						return
					}
				}
				// If origin is not allowed, still respond to preflight but without CORS headers
				w.WriteHeader(http.StatusOK)
				return
			}

			// For actual requests, check if the origin is allowed
			allowed := false
			for _, allowedOrigin := range allowedOrigins {
				if origin == strings.TrimSpace(allowedOrigin) {
					allowed = true
					break
				}
			}

			// Set CORS headers for actual requests if origin is allowed
			if allowed {
				log.Printf("Origin %s is allowed", origin)
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Max-Age", "3600") // 1 hour
			} else {
				log.Printf("Origin %s is not allowed", origin)
			}

			// Continue with the request
			next.ServeHTTP(w, r)
		})
	}
}
