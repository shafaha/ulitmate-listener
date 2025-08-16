package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ultimate-listener/credit-service/models"
)

var (
	ErrCreditAccountNotFound = errors.New("credit account not found")
	ErrCreditAccountExists   = errors.New("credit account already exists")
)

// CreditRepository defines the interface for credit account data operations
type CreditRepository interface {
	Create(ctx context.Context, account *models.CreditAccountCreate) (*models.CreditAccount, error)
	GetByUserID(ctx context.Context, userID string) (*models.CreditAccount, error)
	UpdateCreditScore(ctx context.Context, userID string, points int) error
}

// PostgresCreditRepository implements CreditRepository interface
type PostgresCreditRepository struct {
	db *sql.DB
}

// NewPostgresCreditRepository creates a new PostgresCreditRepository
func NewPostgresCreditRepository(db *sql.DB) *PostgresCreditRepository {
	return &PostgresCreditRepository{db: db}
}

// Create creates a new credit account
func (r *PostgresCreditRepository) Create(ctx context.Context, account *models.CreditAccountCreate) (*models.CreditAccount, error) {
	query := `
		INSERT INTO credit_accounts (user_id, credit_score)
		VALUES ($1, 0)
		RETURNING id, user_id, credit_score, created_at, updated_at`

	creditAccount := &models.CreditAccount{}
	err := r.db.QueryRowContext(ctx, query, account.UserID).Scan(
		&creditAccount.ID,
		&creditAccount.UserID,
		&creditAccount.CreditScore,
		&creditAccount.CreatedAt,
		&creditAccount.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return creditAccount, nil
}

// GetByUserID retrieves a credit account by user ID
func (r *PostgresCreditRepository) GetByUserID(ctx context.Context, userID string) (*models.CreditAccount, error) {
	query := `
		SELECT id, user_id, credit_score, created_at, updated_at
		FROM credit_accounts
		WHERE user_id = $1`

	creditAccount := &models.CreditAccount{}
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&creditAccount.ID,
		&creditAccount.UserID,
		&creditAccount.CreditScore,
		&creditAccount.CreatedAt,
		&creditAccount.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrCreditAccountNotFound
	}
	if err != nil {
		return nil, err
	}

	return creditAccount, nil
}

// UpdateCreditScore updates the credit score for a user
func (r *PostgresCreditRepository) UpdateCreditScore(ctx context.Context, userID string, points int) error {
	query := `
		UPDATE credit_accounts
		SET credit_score = credit_score + $1, updated_at = $2
		WHERE user_id = $3`

	result, err := r.db.ExecContext(ctx, query, points, time.Now(), userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrCreditAccountNotFound
	}

	return nil
}
