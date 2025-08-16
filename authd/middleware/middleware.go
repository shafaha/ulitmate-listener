package middleware

import (
	"net/http"

	"github.com/gorilla/mux"
)

func CORS() mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Allow specific origin
			w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173") // Adjust if needed
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With") // Ensure these headers are allowed
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Max-Age", "3600") // 1 hour

			// Handle preflight requests (OPTIONS)
			if r.Method == "OPTIONS" {
				// Send status OK for preflight request
				w.WriteHeader(http.StatusOK)
				return
			}

			// Handle the actual request
			next.ServeHTTP(w, r)
		})
	}
}
