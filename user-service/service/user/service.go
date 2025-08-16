package service

import (
	"context"
	"errors"

	"github.com/go-lib/pkg/validator"
	"github.com/gofrs/uuid"
	"github.com/ultimate-listener/user-service/models"
	"github.com/ultimate-listener/user-service/store"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrInvalidEmail    = errors.New("invalid email format")
	ErrEmailExists     = errors.New("email already exists")
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidPassword = errors.New("invalid password")
)

type userService struct {
	store store.UserStore
}

func NewUserService(store store.UserStore) *userService {
	return &userService{store: store}
}

func (s *userService) CreateUser(ctx context.Context, signup *models.UserSignup) (*models.UserResponse, error) {
	// Validate input
	v := validator.New()
	v.IsEmail("email", signup.Email)
	v.MinLength("name", signup.Name, 2)
	v.StrongPassword("password", signup.Password)

	if !v.Valid() {
		return nil, ErrInvalidInput
	}

	// Check if email already exists
	existingUser, err := s.store.GetUserByEmail(ctx, signup.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, ErrEmailExists
	}

	// Generate UUID
	userID, err := uuid.NewV4()
	if err != nil {
		return nil, err
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(signup.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		ID:       userID,
		Email:    signup.Email,
		Password: string(hashedPassword),
		Name:     signup.Name,
	}

	if err := s.store.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return &models.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (s *userService) GetUser(ctx context.Context, id uuid.UUID) (*models.UserResponse, error) {
	user, err := s.store.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	return &models.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (s *userService) UpdateUser(ctx context.Context, id uuid.UUID, update *models.UserUpdate) (*models.UserResponse, error) {
	// Validate input
	v := validator.New()
	if update.Name != "" {
		v.MinLength("name", update.Name, 2)
	}

	if update.Password != "" {
		v.StrongPassword("password", update.Password)
	}

	if update.Type != "" {
		v.IsType("type", update.Type)
	}

	if !v.Valid() {
		return nil, ErrInvalidInput
	}

	user, err := s.store.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	if err := s.store.UpdateUser(ctx, update, id); err != nil {
		return nil, err
	}

	return &models.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (s *userService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	user, err := s.store.GetUserByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}

	return s.store.DeleteUser(ctx, id)
}

func (s *userService) GetUserByEmail(ctx context.Context, email string) (*models.UserResponse, error) {
	// Validate email format
	v := validator.New()
	v.IsEmail("email", email)

	if !v.Valid() {
		return nil, ErrInvalidEmail
	}

	user, err := s.store.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	return &models.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (s *userService) ValidateCredentials(ctx context.Context, email, password string) (*models.UserResponse, error) {
	// Validate input
	v := validator.New()
	v.IsEmail("email", email)
	v.MinLength("password", password, 1) // Just check if password is not empty

	if !v.Valid() {
		return nil, ErrInvalidInput
	}

	user, err := s.store.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	// Compare passwords
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, ErrInvalidPassword
	}

	return &models.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}
