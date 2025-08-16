package middleware

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
)

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

// Logger logs request details
func Logger() mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Create a custom response writer to capture status code
			rw := &responseWriter{w, http.StatusOK}

			next.ServeHTTP(rw, r)

			log.Printf(
				"%s %s %d %s",
				r.Method,
				r.RequestURI,
				rw.status,
				time.Since(start),
			)
		})
	}
}

type contextKey string

const UserIDContextKey contextKey = "user_id"

// Auth middleware for JWT authentication
func Auth(jwtSecret string) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// Extract token from Bearer header
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
				return
			}
			tokenString := parts[1]

			// Parse and validate JWT token
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				// Validate signing method
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(jwtSecret), nil
			})

			if err != nil {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
				// Extract user ID from claims
				userID, ok := claims["sub"].(string)
				if !ok {
					http.Error(w, "Invalid token claims", http.StatusUnauthorized)
					return
				}

				// Add user ID to context
				ctx := context.WithValue(r.Context(), UserIDContextKey, userID)
				next.ServeHTTP(w, r.WithContext(ctx))
			} else {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}
		})
	}
}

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

// RateLimit middleware for basic rate limiting
func RateLimit(requests int, duration time.Duration) mux.MiddlewareFunc {
	// Simple in-memory rate limiter - in production use Redis or similar
	limiters := make(map[string]*rateLimiter)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr
			limiter, exists := limiters[ip]
			if !exists {
				limiter = &rateLimiter{
					requests: requests,
					duration: duration,
					bucket:   make(chan struct{}, requests),
				}
				limiters[ip] = limiter
			}

			if !limiter.allow() {
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// Rate limiter implementation
type rateLimiter struct {
	requests int
	duration time.Duration
	bucket   chan struct{}
}

func (r *rateLimiter) allow() bool {
	select {
	case r.bucket <- struct{}{}:
		go func() {
			time.Sleep(r.duration)
			<-r.bucket
		}()
		return true
	default:
		return false
	}
}
