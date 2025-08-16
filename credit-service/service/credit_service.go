package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/ultimate-listener/credit-service/models"
	"github.com/ultimate-listener/credit-service/store"
)

var (
	ErrUnauthorized     = errors.New("unauthorized")
	ErrUserNotFound     = errors.New("user not found in user service")
	ErrInvalidOperation = errors.New("invalid credit score operation")
)

// UserService represents the interface for user service client
type UserService interface {
	ValidateUser(ctx context.Context, userID string) (bool, error)
}

// AuthService represents the interface for authentication service client
type AuthService interface {
	ValidateToken(ctx context.Context, token string) (string, error)
}

// CreditService handles credit account business logic
type CreditService struct {
	repo        store.CreditRepository
	userService UserService
	authService AuthService
}

// NewCreditService creates a new CreditService
func NewCreditService(repo store.CreditRepository, userService UserService, authService AuthService) *CreditService {
	return &CreditService{
		repo:        repo,
		userService: userService,
		authService: authService,
	}
}

// CreateCreditAccount creates a new credit account after validating the user
func (s *CreditService) CreateCreditAccount(ctx context.Context, token string, account *models.CreditAccountCreate) (*models.CreditAccount, error) {
	// Validate token
	_, err := s.authService.ValidateToken(ctx, token)
	if err != nil {
		return nil, ErrUnauthorized
	}

	// Validate user exists in user service
	exists, err := s.userService.ValidateUser(ctx, account.UserID)
	if err != nil {
		return nil, fmt.Errorf("error validating user: %w", err)
	}
	if !exists {
		return nil, ErrUserNotFound
	}

	// Create credit account
	creditAccount, err := s.repo.Create(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("error creating credit account: %w", err)
	}

	return creditAccount, nil
}

// UpdateCreditScore updates the credit score for a user
func (s *CreditService) UpdateCreditScore(ctx context.Context, token string, update *models.CreditScoreUpdate) error {
	// Validate token
	_, err := s.authService.ValidateToken(ctx, token)
	if err != nil {
		return ErrUnauthorized
	}

	// Validate user exists in user service
	exists, err := s.userService.ValidateUser(ctx, update.UserID)
	if err != nil {
		return fmt.Errorf("error validating user: %w", err)
	}
	if !exists {
		return ErrUserNotFound
	}

	// Get current credit account
	account, err := s.repo.GetByUserID(ctx, update.UserID)
	if err != nil {
		return fmt.Errorf("error getting credit account: %w", err)
	}

	// Validate the operation won't result in negative score
	if account.CreditScore+update.Points < 0 {
		return ErrInvalidOperation
	}

	// Update credit score
	err = s.repo.UpdateCreditScore(ctx, update.UserID, update.Points)
	if err != nil {
		return fmt.Errorf("error updating credit score: %w", err)
	}

	return nil
}
