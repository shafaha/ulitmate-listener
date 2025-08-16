package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

type contextKey string

const (
	UserIDKey contextKey = "user_id"
)

// JWTAuth middleware validates JWT tokens from the Authorization header
func JWTAuth(jwtSecret string, logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if r.URL.Path == "/server/ws" || r.URL.Path == "/health" {
				next.ServeHTTP(w, r)
				return
			}
			logger.Info("JWTAuth middleware", zap.String("path", r.URL.Path))
			logger.Info("JWTAuth middleware", zap.String("method", r.Method))

			// Get the Authorization header
			authHeader := r.Header.Get("Authorization")
			var tokenString string
			if authHeader != "" {
				// Check if it's a Bearer token
				parts := strings.Split(authHeader, " ")
				if len(parts) == 2 && parts[0] == "Bearer" {
					tokenString = parts[1]
				} else {
					logger.Warn("Invalid Authorization header format")
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
			} else {
				// If no Authorization header, check for token in query parameter
				tokenString = r.URL.Query().Get("token")
				if tokenString == "" {
					logger.Warn("Missing Authorization header and token query parameter")
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
			}

			// Parse and validate the token
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				// Validate the signing method
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					logger.Warn("Unexpected signing method",
						zap.String("method", token.Method.Alg()))
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(jwtSecret), nil
			})

			if err != nil {
				logger.Error("Failed to parse JWT token", zap.Error(err))
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// Check if the token is valid
			if !token.Valid {
				logger.Warn("Invalid JWT token")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// Extract claims
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				logger.Error("Failed to extract JWT claims")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// Get user ID from claims
			userID, ok := claims["sub"].(string)
			if !ok {
				logger.Error("Failed to get user_id from JWT claims")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// Add user ID to context
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserID extracts the user ID from the context
func GetUserID(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDKey).(string)
	return userID, ok
}
