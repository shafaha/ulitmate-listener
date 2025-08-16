package user

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/gofrs/uuid"
	"github.com/ultimate-listener/user-service/models"
)

type userStore struct {
	db *sql.DB
}

func NewUserStore(db *sql.DB) *userStore {
	return &userStore{db: db}
}

func (s *userStore) CreateUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (email, password, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	return s.db.QueryRowContext(ctx, query,
		user.Email,
		user.Password,
		user.Name,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(&user.ID)
}

func (s *userStore) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, email, password, name, created_at, updated_at
		FROM users
		WHERE id = $1`

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Name,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, email, password, name, created_at, updated_at
		FROM users
		WHERE email = $1`

	err := s.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Name,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *userStore) UpdateUser(ctx context.Context, userUpdate *models.UserUpdate, id uuid.UUID) error {
	// SQL query template
	query := "UPDATE users"
	// Initialize a slice to hold query parameters
	var params []interface{}
	var setClauses []string

	// Prepare the time of update
	updatedAt := time.Now()

	// Check each field and add to the query if it is not empty
	if userUpdate.Name != "" {
		setClauses = append(setClauses, "name = $"+fmt.Sprint(len(setClauses)+1))
		params = append(params, userUpdate.Name)
	}

	if userUpdate.Password != "" {
		setClauses = append(setClauses, "password = $"+fmt.Sprint(len(setClauses)+1))
		params = append(params, userUpdate.Password)
	}

	if userUpdate.Type != "" {
		setClauses = append(setClauses, "user_type = $"+fmt.Sprint(len(setClauses)+1))
		params = append(params, userUpdate.Type)
	}

	// If no fields to update, return early
	if len(setClauses) == 0 {
		return nil
	}

	// Always update the `updated_at` field
	setClauses = append(setClauses, "updated_at = $"+fmt.Sprint(len(setClauses)+1))
	params = append(params, updatedAt)

	// Construct the query
	query += " SET " + strings.Join(setClauses, ", ") + " WHERE id = $" + fmt.Sprint(len(setClauses)+1)
	params = append(params, id)
	result, err := s.db.ExecContext(ctx, query,
		params...,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *userStore) DeleteUser(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
