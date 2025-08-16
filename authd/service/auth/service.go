package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"math/big"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/ultimate-listener/authd/models"
	"github.com/ultimate-listener/authd/service/user"
	"github.com/ultimate-listener/authd/store"
	"github.com/ultimate-listener/authd/util"
	"golang.org/x/crypto/bcrypt"
)

// Common errors
type Error string

func (e Error) Error() string {
	return string(e)
}

var (
	ErrInvalidCredentials = Error("invalid credentials")
	ErrInvalidToken       = Error("invalid token")
	ErrExpiredToken       = Error("token has expired")
	ErrRevokedToken       = Error("token has been revoked")
	ErrUserNotFound       = Error("user not found")
	ErrClientNotFound     = Error("client not found")
)

type authService struct {
	userClient       *user.Client
	clientRepo       store.ClientRepository
	refreshTokenRepo store.RefreshTokenRepository
	privateKey       *rsa.PrivateKey
	publicKey        *rsa.PublicKey
	tokenExpiry      time.Duration
	refreshExpiry    time.Duration
	sharedSecret     []byte
}

// NewAuthService creates a new instance of AuthService
func NewAuthService(
	userClient *user.Client,
	clientRepo store.ClientRepository,
	refreshTokenRepo store.RefreshTokenRepository,
	privateKey *rsa.PrivateKey,
	publicKey *rsa.PublicKey,
	tokenExpiry time.Duration,
	refreshExpiry time.Duration,
	sharedSecret []byte,
) *authService {
	return &authService{
		userClient:       userClient,
		clientRepo:       clientRepo,
		refreshTokenRepo: refreshTokenRepo,
		privateKey:       privateKey,
		publicKey:        publicKey,
		tokenExpiry:      tokenExpiry,
		refreshExpiry:    refreshExpiry,
		sharedSecret:     sharedSecret,
	}
}

func (s *authService) Login(ctx context.Context, email, password string) (*models.TokenPair, error) {
	// Validate input parameters
	if email == "" || password == "" {
		return nil, util.ErrInvalidInput
	}

	// Validate credentials using user service
	userID, err := s.userClient.ValidateCredentials(ctx, email, password)
	if err != nil {
		return nil, util.ErrInvalidCredentials
	}

	// Parse UUID
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, util.ErrInvalidInput
	}

	// Generate token pair
	return s.generateTokenPair(ctx, userUUID, "user")
}

// ValidateUserAndGenerateToken is used by other services that have already validated the user
func (s *authService) ValidateUserAndGenerateToken(ctx context.Context, userID string) (*models.TokenPair, error) {
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, util.ErrInvalidInput
	}

	return s.generateTokenPair(ctx, userUUID, "user")
}

func (s *authService) ClientCredentials(ctx context.Context, clientID, clientSecret string) (*models.TokenPair, error) {
	client, err := s.clientRepo.GetByClientID(ctx, clientID)
	if err != nil {
		return nil, util.ErrClientNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(client.ClientSecret), []byte(clientSecret)); err != nil {
		return nil, util.ErrInvalidCredentials
	}

	return s.generateTokenPair(ctx, client.ID, "client")
}

func (s *authService) RefreshToken(ctx context.Context, refreshTokenStr string) (*models.TokenPair, error) {
	token, err := s.refreshTokenRepo.GetByToken(ctx, refreshTokenStr)
	if err != nil {
		return nil, util.ErrInvalidToken
	}

	if token.RevokedAt != nil {
		return nil, util.ErrRevokedToken
	}

	if time.Now().After(token.ExpiresAt) {
		return nil, util.ErrExpiredToken
	}

	// Generate new token pair
	return s.generateTokenPair(ctx, token.UserID, "user")
}

func (s *authService) Logout(ctx context.Context, refreshTokenStr string) error {
	token, err := s.refreshTokenRepo.GetByToken(ctx, refreshTokenStr)
	if err != nil {
		return util.ErrInvalidToken
	}

	return s.refreshTokenRepo.Revoke(ctx, token.ID)
}

func (s *authService) GetJWKS() map[string]interface{} {
	// Convert public key to JWKS format
	n := base64.RawURLEncoding.EncodeToString(s.publicKey.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(s.publicKey.E)).Bytes())

	return map[string]interface{}{
		"keys": []map[string]interface{}{
			{
				"kid": "1", // Key ID
				"kty": "RSA",
				"alg": "RS256",
				"use": "sig",
				"n":   n,
				"e":   e,
			},
		},
	}
}

func (s *authService) generateTokenPair(ctx context.Context, subjectID uuid.UUID, subjectType string) (*models.TokenPair, error) {
	now := time.Now()
	expiresAt := now.Add(s.tokenExpiry)

	// Get user information if the subject is a user
	var userName string
	if subjectType == "user" {
		// user, err := s.userClient.GetUserByID(ctx, subjectID.String())
		// if err != nil {
		// 	return nil, fmt.Errorf("failed to get user info: %w", err)
		// }
		// userName = user.Name
	}

	// Generate access token
	claims := jwt.MapClaims{
		// Standard JWT claims
		"iss": "authd",              // Issuer
		"sub": subjectID.String(),   // Subject (user/client ID)
		"aud": []string{"ultimate"}, // Audience
		"exp": expiresAt.Unix(),     // Expiration time
		"nbf": now.Unix(),           // Not before
		"iat": now.Unix(),           // Issued at
		"jti": uuid.New().String(),  // JWT ID

		// Custom claims
		"typ":  subjectType, // Subject type (user/client)
		"name": userName,    // User's name (if available)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token.Header["kid"] = "1" // Match with JWKS key ID

	accessToken, err := token.SignedString(s.sharedSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to sign token: %w", err)
	}

	// Generate refresh token
	refreshToken := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    subjectID,
		Token:     uuid.New().String(), // Use UUID as refresh token
		ExpiresAt: now.Add(s.refreshExpiry),
		CreatedAt: now,
	}

	if err := s.refreshTokenRepo.Create(ctx, refreshToken); err != nil {
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	return &models.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken.Token,
		ExpiresIn:    int64(s.tokenExpiry.Seconds()),
	}, nil
}
